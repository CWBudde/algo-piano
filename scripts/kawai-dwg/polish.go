//go:build kawai_study

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"math/cmplx"
	"path/filepath"

	cma "github.com/CWBudde/go-cma-es"
)

// A complex gain per string changes the relative phases and beating.
// Render six basis signals once. Estimate level exactly on their linear
// span and optimize a sparse spectral objective, then check the full DSP.
func mix(v note, l int, w force) note {
	v = clone(v)
	for k := range 12 + len(v.ExtraHz) {
		for j := 0; j < 6; j += 2 {
			a, b := pair(&v, l, k, j), pair(&v, l, k, j+1)
			*a, *b = *a*w[j]-*b*w[j+1], *b*w[j]+*a*w[j+1]
		}
	}
	return v
}

type gram [6]force

func energy(x [6][]float32, start, end int) gram {
	var g gram
	for i := range 6 {
		for j := 0; j <= i; j++ {
			sum := 0.
			for k := start; k < end; k++ {
				sum += float64(x[i][k]) * float64(x[j][k])
			}
			g[i][j] = sum / float64(end-start)
			g[j][i] = g[i][j]
		}
	}
	return g
}
func (g *gram) rms(w force) float64 {
	p := 0.
	for i, u := range w {
		for j, v := range w {
			p += u * v * g[i][j]
		}
	}
	return math.Sqrt(max(p, 1e-18))
}

type band struct {
	r    [6]complex128
	want float64
}

func polishLayer(n, l int, b result, t target, decay float64) note {
	v := b.Note
	vel := velocities[l]
	var x [6][]float32
	for j := range x {
		var w force
		w[j] = 1
		q := mix(v, l, w)
		x[j] = render(n, vel, 48000, t.end, &q)
	}
	early := energy(x, 0, 9600)
	late := energy(x, 48000, 96000)
	var tail gram
	if t.end > 96000 {
		tail = energy(x, 96000, t.end)
	}
	var bins []band
	a := analysis(4096, nil)
	for i, frame := range t.long {
		if i > 2 && i%2 != 0 {
			continue
		}
		var cols [6][]complex128
		for j := range 6 {
			for k, y := range x[j][i*2048 : i*2048+4096] {
				a.in[k] = float64(y) * a.window[k]
			}
			cols[j] = make([]complex128, len(a.spec))
			must(a.plan.Forward(cols[j], a.in))
		}
		var energy float64
		for _, u := range frame.a {
			energy += u * u
		}
		g := 1 / math.Sqrt(max(.003, energy))
		if i < 2 {
			g *= 2.6
		}
		for k, u := range frame.a {
			if u*g < .04 {
				continue
			}
			z := band{want: u * g}
			for j := range 6 {
				z.r[j] = cols[j][k] * complex(g, 0)
			}
			bins = append(bins, z)
		}
	}
	weights := func(p []float64) force {
		var w force
		for j := range 3 {
			z := cmplx.Rect(math.Exp(p[j]), math.Pi*p[j+3])
			w[2*j] = real(z)
			w[2*j+1] = imag(z)
		}
		return w
	}
	best := b
	for trial := range 2 {
		seed := int64(77123 + 997*n + 13*l + trial)
		c := cma.NewDefaultConfig(6)
		c.LowerBound, c.UpperBound = -1, 1
		c.InitialMean = make([]float64, 6)
		c.InitialSigma = []float64{.055, .33}[trial]
		c.Seed = &seed
		c.MaxIterations = 240
		c.BoundaryMethod = cma.BoundaryReflect
		score := math.Inf(1)
		var winner force
		c.ObjectiveFunc = func(p []float64) float64 {
			w := weights(p)
			norm := 1 / early.rms(w)
			loss := (.04 + decay) * math.Abs(db(late.rms(w)*norm)-t.late)
			if t.end > 96000 {
				loss += .022 * math.Abs(db(tail.rms(w)*norm)-t.tail)
			}
			var spectrum float64
			for _, b := range bins {
				var z complex128
				for j, u := range b.r {
					z += complex(w[j], 0) * u
				}
				d := math.Sqrt(dot(z, z))*norm - b.want
				spectrum += d * d
			}
			loss += math.Sqrt(spectrum / 35)
			if loss < score {
				score = loss
				winner = w
			}
			return loss
		}
		_, e := cma.OptimizeContext(context.Background(), c)
		must(e)
		for _, f := range []float64{1, .5} {
			w := winner
			for j := range w {
				w[j] *= f
				if j%2 == 0 {
					w[j] += 1 - f
				}
			}
			q := mix(v, l, w)
			m := t.compare(render(n, vel, 48000, t.end, &q))
			if m.Score+decay*m.Late < best.Measures[l].Score+decay*best.Measures[l].Late {
				best.Measures[l] = m
				best.Note = q
			}
		}
	}
	return best.Note
}
func polish(n int, t [3]target) {
	name := fmt.Sprint(n, ".json")
	var job struct{ Winner result }
	must(json.Unmarshal(read(filepath.Join(filepath.Dir(out), "full", name)), &job))
	v := clone(job.Winner.Note)
	for l := range t {
		setLayer(&v, l, polishLayer(n, l, job.Winner, t[l], 0))
	}
	calibrate(n, &v)
	z := evaluate(n, v, t)
	if z.cost() > job.Winner.cost() {
		z = job.Winner
	}
	save(filepath.Join(out, name), z)
}

// Just below the old C6 cutoff the six sustained notes show pronounced
// beating. Search one loop at a time, keeping all three velocities together.
func unison(n int, t [3]target) {
	name := fmt.Sprint(n, ".json")
	var best result
	must(json.Unmarshal(read(filepath.Join(filepath.Dir(out), "polish", name)), &best))
	quality := func(r result) float64 {
		s := r.cost()
		for _, m := range r.Measures {
			s += .012 * m.Late
		}
		return s
	}
	initial := best
	for _, step := range []float64{1, .32, .1, .032} {
		for j := range 3 {
			base := best.Note
			for _, sign := range []float64{-1, 1} {
				for _, tune := range []bool{true, false} {
					v := base
					if tune {
						v.Loops[j][0] += step * sign
					} else {
						v.Loops[j][1] = max(.04, v.Loops[j][1]*math.Exp(step*sign))
					}
					r := evaluate(n, v, t)
					if quality(r) < quality(best) && r.cost() <= initial.cost() {
						best = r
					}
				}
			}
		}
	}
	best = refine(n, best, t, 0)
	v := clone(best.Note)
	for l := range t {
		setLayer(&v, l, polishLayer(n, l, best, t[l], 0))
	}
	calibrate(n, &v)
	z := evaluate(n, v, t)
	if z.cost() > initial.cost() {
		z = initial
	}
	save(filepath.Join(out, name), z)
}

// Give the six notes below C6 an extra chance to reduce late-level
// deviations. Only accept small spectral tradeoffs on these notes.
func balance(n int, t [3]target) {
	name := fmt.Sprint(n, ".json")
	var best result
	must(json.Unmarshal(read(filepath.Join(filepath.Dir(out), "unison", name)), &best))
	v := clone(best.Note)
	for l := range t {
		q := polishLayer(n, l, best, t[l], .085)
		m := t[l].compare(render(n, velocities[l], 48000, t[l].end, &q))
		old := best.Measures[l]
		if m.Score <= old.Score+.018 && m.Spectrum < old.Spectrum+.015 && m.Late < old.Late {
			setLayer(&v, l, q)
		}
	}
	calibrate(n, &v)
	save(filepath.Join(out, name), evaluate(n, v, t))
}

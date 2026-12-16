//go:build kawai_study

package main

import (
	"math"
	"math/cmplx"
	"math/rand/v2"
	"slices"
)

// Each partial has a complex strike on each of three strings.
type force [6]float64

func pair(v *note, l, k, j int) *float64 {
	if k < 12 {
		return &v.Force[l][24*(j/2)+2*k+j%2]
	}
	return &v.ExtraForce[l][2*len(v.ExtraHz)*(j/2)+2*(k-12)+j%2]
}

type observation struct {
	target   complex128
	response [6]complex128
	weight   float64
}

func dot(a, b complex128) float64 { return real(a)*real(b) + imag(a)*imag(b) }

// Alternate phase updates with a regularized six-variable least-squares
// solve. The matrix does not depend on the phases. Retain the best of
// the incumbent, recording phase and two seeded random initializations.
func solve(rows []observation, x0 force, rng *rand.Rand) force {
	var g [6]force
	for _, r := range rows {
		for j, u := range r.response {
			for k := 0; k <= j; k++ {
				g[j][k] += r.weight * dot(u, r.response[k])
			}
		}
	}
	const ridge = .01
	for j := range g {
		g[j][j] += ridge
		for k := 0; k <= j; k++ {
			v := g[j][k]
			for u := 0; u < k; u++ {
				v -= g[j][u] * g[k][u]
			}
			if k == j {
				g[j][k] = math.Sqrt(v)
			} else {
				g[j][k] = v / g[k][k]
			}
		}
	}
	best := math.Inf(1)
	winner := x0
	for trial := range 4 {
		x := x0
		if trial > 1 {
			for j := range x {
				x[j] = rng.NormFloat64() * .1
			}
		}
		for it := range 384 {
			var b force
			cost := 0.
			for _, r := range rows {
				var z complex128
				for j, u := range r.response {
					z += complex(x[j], 0) * u
				}
				mag := math.Sqrt(dot(z, z))
				a := math.Sqrt(dot(r.target, r.target))
				cost += r.weight * (a - mag) * (a - mag)
				if mag < 1e-12 || trial == 1 && it == 0 {
					z = r.target
				} else {
					z *= complex(a/mag, 0)
				}
				for j, u := range r.response {
					b[j] += r.weight * dot(u, z)
				}
			}
			for _, u := range x {
				cost += ridge * u * u
			}
			if cost < best {
				best = cost
				winner = x
			}
			for j := range b {
				for k := 0; k < j; k++ {
					b[j] -= g[j][k] * b[k]
				}
				b[j] /= g[j][j]
			}
			var change float64
			for j := 5; j >= 0; j-- {
				v := b[j]
				for k := j + 1; k < 6; k++ {
					v -= g[k][j] * x[k]
				}
				v /= g[j][j]
				change += math.Abs(v - x[j])
				x[j] = v
			}
			if change < 1e-9 {
				break
			}
		}
	}
	return winner
}
func extend(v *note, count int) {
	b := (math.Pow(v.Hz[1]/(2*v.Hz[0]), 2) - 1) / 3
	for k := 13; k <= count; k++ {
		v.ExtraHz = append(v.ExtraHz, v.Hz[0]*float64(k)*math.Sqrt(1+b*float64(k*k-1)))
	}
	for l := range 3 {
		v.ExtraForce[l] = make([]float64, 6*len(v.ExtraHz))
	}
}

// Probe a comb of separated orders together, then use narrow bands to
// estimate their responses independently. Only full renders decide whether
// a proposal wins, including interference between adjacent partials.
func project(n, l int, v note, t target, first int) note {
	v = clone(v)
	vel := velocities[l]
	hz := append(slices.Clone(v.Hz[:]), v.ExtraHz...)
	for len(hz) > 0 && hz[len(hz)-1] > 12000 {
		hz = hz[:len(hz)-1]
	}
	const size = 4096
	a := analysis(size, nil)
	var starts []int
	for i := 0; i+size <= t.end; i += size {
		starts = append(starts, i)
	}
	fftFrame := func(x []float32, start int) {
		for j, w := range a.window {
			a.in[j] = float64(x[start+j]) * w
		}
		must(a.plan.Forward(a.spec, a.in))
	}
	rows := make([][]observation, len(hz))
	center := func(k int) int { return int(math.Round(hz[k] * size / 48000)) }
	ref := rms(t.samples[:9600])
	for _, i := range starts {
		fftFrame(t.samples, i)
		scale := 1 / math.Max(.055, rms(t.samples[i:i+size])/ref)
		if i == 0 {
			scale *= 6
		} else if i < 9600 {
			scale *= 2
		} else if i >= 96000 {
			scale *= .35
		}
		for k := first; k < len(hz); k++ {
			for j := center(k) - 1; j <= center(k)+1; j++ {
				u := a.spec[j] / complex(ref, 0)
				rows[k] = append(rows[k], observation{target: u, weight: scale / (.009 + cmplx.Abs(u))})
			}
		}
	}
	groups := 1
	if hz[0] < 90 {
		groups = 2
	}
	for group := range groups {
		for col := range 6 {
			probe := clone(v)
			clear(probe.Force[l][:])
			clear(probe.ExtraForce[l])
			clear(probe.Adjust[:])
			for k := first + group; k < len(hz); k += groups {
				*pair(&probe, l, k, col) = 1
			}
			x := render(n, vel, 48000, t.end, &probe)
			for i, start := range starts {
				fftFrame(x, start)
				for k := first + group; k < len(hz); k += groups {
					for j := range 3 {
						rows[k][i*3+j].response[col] = a.spec[center(k)+j-1]
					}
				}
			}
		}
	}
	rng := rand.New(rand.NewPCG(uint64(1234+n), uint64(l+1)))
	gain := rms(render(n, vel, 48000, 9600, &v)[:9600])
	if v.Adjust[vel] > 0 {
		gain /= v.Adjust[vel]
	}
	for k := first; k < len(hz); k++ {
		var x force
		for j := range x {
			x[j] = *pair(&v, l, k, j) / gain
		}
		x = solve(rows[k], x, rng)
		for j, u := range x {
			*pair(&v, l, k, j) = gain * u
		}
	}
	return v
}
func refine(n int, b result, t [3]target, first int) result {
	r := b
	r.Note = clone(b.Note)
	for l, vel := range velocities {
		q := project(n, l, b.Note, t[l], first)
		for _, mix := range []float64{1, .5, .18} {
			z := clone(b.Note)
			for k := first; k < 12+len(z.ExtraHz); k++ {
				for j := range 6 {
					a := pair(&z, l, k, j)
					*a += mix * (*pair(&q, l, k, j) - *a)
				}
			}
			m := t[l].compare(render(n, vel, 48000, t[l].end, &z))
			if m.Score < r.Measures[l].Score {
				r.Measures[l] = m
				setLayer(&r.Note, l, z)
			}
		}
	}
	return r
}

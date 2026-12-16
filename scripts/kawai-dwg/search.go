//go:build kawai_study

package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/cmplx"
	"os"
	"path/filepath"
	"slices"
)

type result struct {
	Note     note
	Measures [3]metrics
}

func (r result) cost() float64 {
	return (r.Measures[0].Score + r.Measures[1].Score + r.Measures[2].Score) / 3
}
func clone(v note) note {
	for i := range 3 {
		v.ExtraForce[i] = slices.Clone(v.ExtraForce[i])
	}
	return v
}
func setLayer(v *note, l int, q note) {
	v.Attack[l] = q.Attack[l]
	v.Force[l] = q.Force[l]
	v.ExtraForce[l] = slices.Clone(q.ExtraForce[l])
}
func evaluate(n int, v note, t [3]target) result {
	r := result{Note: clone(v)}
	for l, vel := range velocities {
		r.Measures[l] = t[l].compare(render(n, vel, 48000, t[l].end, &v))
	}
	return r
}
func attack(n int, b result, t [3]target) result {
	r := b
	r.Note = clone(b.Note)
	for l, vel := range velocities {
		for _, ms := range []float64{5, 9, 13, 17, 25, 30, 36, 44, 55} {
			v := b.Note
			v.Attack[l] = ms * .001
			m := t[l].compare(render(n, vel, 48000, t[l].end, &v))
			if m.Score < r.Measures[l].Score {
				r.Measures[l] = m
				r.Note.Attack[l] = v.Attack[l]
			}
		}
	}
	return r
}
func calibrate(n int, v *note) {
	for l := range 2 {
		for k := range 12 {
			var z complex128
			for str := range 3 {
				q := 24*str + 2*k
				a, b := v.Force[l], v.Force[l+1]
				z += complex(a[q], -a[q+1]) * complex(b[q], b[q+1])
			}
			v.Rotate[l][k] = cmplx.Phase(z)
		}
	}
	clear(v.Adjust[:])
	clear(v.Adjust44[:])
	for vel := 1; vel <= 127; vel++ {
		want := levels[0] * float64(vel) / 32
		if vel > 32 {
			want = levels[0] + (levels[1]-levels[0])*float64(vel-32)/48
		}
		if vel > 80 {
			want = levels[1] + (levels[2]-levels[1])*float64(vel-80)/47
		}
		for _, sr := range []int{44100, 48000} {
			gain := want / rms(render(n, vel, sr, sr/5, v))
			if !(gain > 0 && gain < 1e6) {
				panic("invalid calibration")
			}
			if sr == 44100 {
				v.Adjust44[vel] = gain
			} else {
				v.Adjust[vel] = gain
			}
		}
	}
}
func screen(n int, v note, t [3]target) {
	log := map[string]any{}
	b := evaluate(n, v, t)
	log["original"] = b.Measures
	r := attack(n, b, t)
	log["attack"] = r.Measures
	log["end"] = []int{t[0].end, t[1].end, t[2].end}
	if n == 83 || n >= 95 {
		d := v
		d.Dispersive = true
		z := evaluate(n, d, t)
		log["dispersion"] = z.Measures
	}
	best := b
	for _, spread := range []float64{.5, 2, 8, 32} {
		d := v
		j := 0
		for i := range 3 {
			if v.Loops[i][1] > v.Loops[j][1] {
				j = i
			}
		}
		d.Spread[j] = spread
		d.Loops[j][1] = math.Max(.06, d.Loops[j][1]-.1*spread)
		d.Loops[j][2] *= .5
		z := evaluate(n, d, t)
		if z.cost() < best.cost() {
			best = z
		}
	}
	log["damping"] = best.Measures
	log["bestShelf"] = best.Note.Spread
	log["rise"] = r.Note.Attack
	save(filepath.Join(out, fmt.Sprint(n, ".json")), log)
}
func bass(n int, v note, t [3]target) {
	b := evaluate(n, v, t)
	log := map[string]any{"original": b.Measures}
	best := b
	for _, count := range []int{24, 48} {
		d := v
		extend(&d, count)
		z := refine(n, evaluate(n, d, t), t, 12)
		log[fmt.Sprint(count)] = z.Measures
		if z.cost() < best.cost() {
			best = z
		}
	}
	log["winner"] = best
	save(filepath.Join(out, fmt.Sprint(n, ".json")), log)
}

// Seed the fastest two loops from nearby measured modes. The third retains
// the slow component and the renderer continues to use three waveguides.
func seed(v note, m *note, slow bool) note {
	order := []int{0, 1, 2}
	slices.SortFunc(order, func(i, j int) int {
		if v.Loops[i][1] == v.Loops[j][1] {
			return 0
		}
		if v.Loops[i][1] < v.Loops[j][1] {
			return -1
		}
		return 1
	})
	var used []float64
	for _, j := range order[1:] {
		best := 0.
		for _, p := range m.Poles {
			if math.Abs(p.Hz/v.Hz[0]-1) > .024 || (!slow && p.Rate <= 2) {
				continue
			}
			if slices.ContainsFunc(used, func(f float64) bool { return math.Abs(f-p.Hz) < .7 }) {
				continue
			}
			w := 0.
			for l := range 3 {
				w += p.X[l]*p.X[l] + p.Y[l]*p.Y[l]
			}
			w *= math.Exp(-.024*p.Rate) / (1 + p.Rate)
			if w > best {
				best = w
				loop := &v.Loops[j]
				loop[0] = p.Hz
				loop[2] = min(loop[2], .002)
				damp := p.Hz * .5 * math.Log1p(4*loop[2]*math.Pow(math.Sin(math.Pi*p.Hz/48000), 2))
				loop[1] = max(.08, min(65., p.Rate-damp-p.Hz*.00047))
			}
		}
		if best > 0 {
			used = append(used, v.Loops[j][0])
		}
	}
	return v
}
func study(n int, v note, m *note, t [3]target) {
	switch os.Getenv("STAGE") {
	case "balance":
		balance(n, t)
		return
	case "unison":
		unison(n, t)
		return
	case "polish":
		polish(n, t)
		return
	case "screen":
		screen(n, v, t)
		return
	case "bass24":
		if n > 47 || len(v.ExtraHz) != 0 {
			panic("expected original 12-order bass key")
		}
		original := evaluate(n, v, t)
		extend(&v, 24)
		trial := refine(n, evaluate(n, v, t), t, 12)
		save(filepath.Join(out, fmt.Sprint(n, ".json")), map[string]any{"original": original.Measures, "trial": trial})
		return
	case "bass":
		bass(n, v, t)
		return
	case "full":
	default:
		panic("set STAGE to screen, bass, bass24, full, polish, unison or balance")
	}
	filename := fmt.Sprint(n, ".json")
	load := func(folder string, x any) {
		must(json.Unmarshal(read(filepath.Join(filepath.Dir(out), folder, filename)), x))
	}
	var trial struct{ Rise, BestShelf [3]float64 }
	load("screen", &trial)
	best := evaluate(n, v, t)
	log := map[string]any{"original": best.Measures}
	keep := func(name string, z result) {
		log[name] = z.Measures
		if z.cost() < best.cost() {
			best = z
		}
	}
	if n <= 47 {
		var b struct{ Winner result }
		load("bass", &b)
		keep("bass", b.Winner)
	}
	d := best.Note
	d.Attack = trial.Rise
	a := evaluate(n, d, t)
	for l := range 3 {
		if a.Measures[l].Score > best.Measures[l].Score {
			setLayer(&a.Note, l, best.Note)
			a.Measures[l] = best.Measures[l]
		}
	}
	keep("rise", a)
	d = best.Note
	for j, spread := range trial.BestShelf {
		if spread > 0 {
			d.Spread[j] = spread
			d.Loops[j][1] = math.Max(.06, d.Loops[j][1]-.1*spread)
			d.Loops[j][2] *= .5
			keep("shelf", evaluate(n, d, t))
		}
	}
	if n == 83 || n >= 95 {
		d = best.Note
		d.Dispersive = true
		keep("dispersion", evaluate(n, d, t))
	}
	keep("projection", refine(n, best, t, 0))
	if n >= 76 {
		base := best.Note
		for _, slow := range []bool{false, true} {
			d = seed(base, m, slow)
			z := refine(n, evaluate(n, d, t), t, 0)
			keep(fmt.Sprint("resonance", slow), z)
		}
	}
	// Explore progressively smaller shared loss corrections against the
	// measured sustain. Keep the attack and tuning for this coordinate.
	for _, step := range []float64{.24, .08, .025} {
		base := best.Note
		for _, delta := range []float64{-step, step} {
			d = base
			for j := range 3 {
				d.Loops[j][1] = max(.04, d.Loops[j][1]+delta)
			}
			keep(fmt.Sprintf("loss%+.3f", delta), evaluate(n, d, t))
		}
	}
	best = attack(n, best, t)
	calibrate(n, &best.Note)
	log["winner"] = evaluate(n, best.Note, t)
	save(filepath.Join(out, filename), log)
}

// fitRhodes starts from the measured tine frequency and decay, with no
// acoustic piano bank. Fit the excitations against the transposed strikes.
func fitRhodes(n int, t [3]target) {
	name := fmt.Sprint(n, ".json")
	var v note
	must(json.Unmarshal(read(filepath.Join(src, name)), &v))
	for l := range t {
		v = project(n, l, v, t[l], 0)
	}
	b := attack(n, evaluate(n, v, t), t)
	for _, step := range []float64{.24, .08, .025} {
		base := b.Note
		for _, delta := range []float64{-step, step} {
			q := base
			q.Loops[0][1] = max(.04, base.Loops[0][1]+delta)
			if z := evaluate(n, q, t); z.cost() < b.cost() {
				b = z
			}
		}
	}
	b = refine(n, b, t, 0)
	for l := range t {
		setLayer(&b.Note, l, polishLayer(n, l, b, t[l], 0))
	}
	calibrate(n, &b.Note)
	save(filepath.Join(out, name), evaluate(n, b.Note, t))
}

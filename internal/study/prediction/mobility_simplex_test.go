package main

import (
	"cmp"
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// The remaining dip is at the boundary of the original calibration
// box. Search along correlated directions instead of widening it.
type contactDelta [12]float64

func perturbContact(k, seed calibration, u contactDelta) calibration {
	offset := 1200 * math.Log2(k.Hz/seed.Hz)
	k = fundamentalShift(k, kit.Clip(offset+.3*u[0], -12, 12)-offset)
	k.Stiffness = kit.Clip(k.Stiffness*math.Exp2(.04*u[1]), 1e9, 64e9)
	k.Position = kit.Clip(k.Position+.002*u[2], .09, .165)
	k.GapLeft = kit.Clip(k.GapLeft+.000006*u[3], -.00015, .00015)
	k.GapRight = kit.Clip(k.GapRight+.000006*u[4], -.00015, .00015)
	k.Base = kit.Clip(k.Base+.2*u[5], .15, 12)
	k.Slope = kit.Clip(k.Slope+.05*u[6], 0, 2)
	k.Cents = kit.Clip(k.Cents+.15*u[7], .1, 4)
	k.Skew = kit.Clip(k.Skew+.05*u[8], -.32*k.Cents, .32*k.Cents)
	k.Strength = kit.Clip(k.Strength+.2*u[9], 0, 2)
	k.LossTilt = kit.Clip(k.LossTilt+.12*u[10], -.6, .6)
	k.Corner = kit.Clip(k.Corner*math.Exp2(.5*u[11]), 180, 5200)
	return k
}

// Nelder–Mead with inside contraction and a strict evaluation budget.
// Stop at a zero objective. The callback tracks feasible incumbents.
func searchContact(path, budget int, evaluate func(contactDelta) float64) {
	type vertex struct {
		u     contactDelta
		value float64
	}
	const n = len(contactDelta{})
	vertices := make([]vertex, n+1)
	rng := rand.New(rand.NewPCG(uint64(path), 377227))
	eval := func(u contactDelta) vertex {
		if budget <= 0 {
			return vertex{u, math.Inf(1)}
		}
		budget--
		v := evaluate(u)
		if v == 0 {
			budget = 0
		}
		return vertex{u, v}
	}
	vertices[0] = eval(contactDelta{})
	for i := range n {
		var u contactDelta
		u[i] = math.Exp2(float64(path%4) - 2)
		if rng.IntN(2) == 0 {
			u[i] = -u[i]
		}
		vertices[i+1] = eval(u)
	}
	for budget > 0 {
		slices.SortStableFunc(vertices, func(a, b vertex) int { return cmp.Compare(a.value, b.value) })
		var mid contactDelta
		for _, x := range vertices[:n] {
			for i, z := range x.u {
				mid[i] += z / float64(n)
			}
		}
		candidate := func(factor float64) vertex {
			u := mid
			for i := range u {
				u[i] += factor * (mid[i] - vertices[n].u[i])
			}
			return eval(u)
		}
		r := candidate(1)
		switch {
		case r.value < vertices[0].value:
			if q := candidate(2); q.value < r.value {
				r = q
			}
			vertices[n] = r
		case r.value < vertices[n-1].value:
			vertices[n] = r
		default:
			if r.value < vertices[n].value {
				vertices[n] = r
			}
			if q := candidate(-.5); q.value < vertices[n].value {
				vertices[n] = q
			} else {
				for i := 1; i <= n; i++ {
					u := vertices[i].u
					for j := range u {
						u[j] = .5 * (u[j] + vertices[0].u[j])
					}
					vertices[i] = eval(u)
				}
			}
		}
	}
}

func TestContactSearch(t *testing.T) {
	best := math.Inf(1)
	calls := 0
	searchContact(1, 800, func(u contactDelta) float64 {
		calls++
		var q float64
		for i, x := range u {
			d := x - float64(i)/10
			q += d * d
		}
		best = min(best, q)
		return q
	})
	if calls > 800 || best > .01 {
		t.Fatal(best, calls)
	}
}

func (b mobilityBoard) simplex(k, seed calibration, path, budget int, limit float64, cost func(calibration) float64, work *float64) (calibration, float64, float64) {
	best, score := k, cost(k)
	if k.Key < 81 {
		return best, score, 0
	}
	peak := b.jump(k, math.Inf(1), work)
	if peak <= 2.75 {
		return best, score, peak
	}
	if k.Count != 3 {
		panic("expected treble unison")
	}
	searchContact(path, budget, func(u contactDelta) float64 {
		x := perturbContact(k, seed, u)
		c := cost(x)
		m, sum := b.profile(x, math.Inf(1), work, 30, false)
		if m < peak && c <= limit {
			if y := b.jump(x, peak, work); y < peak {
				best, score, peak = x, c, y
				if y <= 2.75 {
					return 0
				}
			}
		}
		penalty := float64(1+path/4) * 24
		return 1 + m + .04*sum + penalty*max(0, c-limit+.0003)
	})
	return best, score, peak
}

func TestMobilitySimplex(t *testing.T) {
	dir, d, _ := fieldInput(t)
	seed := loadField(dir, "loop-07-strike")
	b := namedSupport(t, dir, "inferred")
	fit, baseline := b.valleyFit(t, dir, d, seed)
	parent := fit.State
	parent.Training = baseline
	label := "inferred-simplex"
	fit = b.fit(t, dir, label, seed, parent, d.Data.training(), mobilityStage{448, 24, "simplex", false}, 21)
	for i, c := range fit.Train {
		if c > baseline[i]+.020000001 {
			t.Fatal("budget", i)
		}
	}
	b.check(t, dir, label, d, fit)
	b.Name = label
	b.sweep(t, dir, fit.State)
}

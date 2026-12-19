package physical

import (
	"fmt"
	"math"
)

// The pilot mass represents the effective vibrating group. Split mass and
// contact stiffness equally so perfectly tuned wires reproduce one string.
// The shared hammer can leave and recontact each wire independently.
type group struct {
	stringMassKg float64 // total effective mass, zero uses the pitch law
	axis         polarization
	curve        strikeCurve
	wires        wireFit
	localLoad    ribLoad
	bridgeCorner float64
	resonance    modeLoad
	moderator    float64 // available compression in metres, zero bypasses the strip
	s            stringFit
	count        int
	cents        float64
	law          felt
	damping      lossShape
}

func (g group) render(v, frames int, wave bool) []float64 {
	return g.coupled(v, frames, wave, 0, hammer3{})
}

// Stage is a held-out prediction. Parameters are fixed across both solvers.
type Stage struct {
	Name       string
	Strings    int
	Cents      float64
	Body, Felt int
	Modal, DWG []float64
}

// Stages performs greedy, nested training. The callback scores only training
// renders. Each stage retains the previous configuration as its first choice.
func Stages(key int, vel []int, train [][]float64, target int, loss func(layer int, y []float64) (overall, attack float64)) ([]Stage, error) {
	var results []Stage
	err := selectStages(key, vel, train, target, loss, func(name string, g group, bi, fi int) {
		b := bodies()[bi]
		results = append(results, Stage{name, g.count, g.cents, bi, fi, b.apply(g.render(target, rate, false)), b.apply(g.render(target, rate, true))})
	})
	return results, err
}

func selectStages(key int, vel []int, train [][]float64, target int, loss func(int, []float64) (float64, float64), save func(string, group, int, int)) error {
	s, err := fitString(key, vel, train, target)
	if err != nil {
		return err
	}
	g := group{s: s, count: 1}
	boards, laws := bodies(), felts()
	var bi, fi int
	save("single", g, bi, fi)
	type signals [][2][]float64
	render := func(trial group) (out signals) {
		out = make(signals, len(vel))
		for i, v := range vel {
			for j := range 2 {
				out[i][j] = trial.render(v, rate, j == 1)
			}
		}
		return
	}
	evaluate := func(x signals, b body, focus bool) float64 {
		var total float64
		for i, pair := range x {
			for _, sig := range pair {
				full, start := loss(i, b.apply(sig))
				total += full
				if focus {
					total += start
				}
			}
		}
		return total
	}
	best := math.Inf(1)
	var chosen signals
	for _, n := range []int{1, 2, 3} {
		for _, c := range []float64{.35, .85, 1.65, 3} {
			if n == 1 {
				c = 0
			}
			trial := group{s: s, count: n, cents: c}
			x := render(trial)
			if cost := evaluate(x, boards[0], false); cost < best {
				best, g, chosen = cost, trial, x
			}
			if n == 1 {
				break
			}
		}
	}
	if math.IsInf(best, 1) {
		return fmt.Errorf("no stable unison for key %d", key)
	}
	save("unison", g, bi, fi)
	for i, b := range boards[1:] {
		if cost := evaluate(chosen, b, false); cost < best {
			best, bi = cost, i+1
		}
	}
	save("radiation", g, bi, fi)
	best = evaluate(chosen, boards[bi], true)
	for i, f := range laws[1:] {
		trial := g
		trial.law = f
		if cost := evaluate(render(trial), boards[bi], true); cost < best {
			best, fi, g = cost, i+1, trial
		}
	}
	save("contact", g, bi, fi)
	return nil
}

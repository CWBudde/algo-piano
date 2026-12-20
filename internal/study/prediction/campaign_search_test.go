package main

import (
	"math"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

type calibration = physical.CampaignKey
type view struct{ mono, power [][]float64 }
type trainingPair struct {
	velocity int
	ref      view
}

// Each trial fits the very same mechanism to both dynamics and both solvers.
// Deliberately pass the two training views only. No target signals, residual
// oscillators, independent layer gains or envelopes enter the optimizer.
func campaignCost(c calibration, train []trainingPair) float64 {
	if len(train) != 2 || train[0].velocity >= train[1].velocity {
		panic("expected two distinct training strikes")
	}
	var cost float64
	for _, x := range train {
		if x.velocity == c.Held {
			panic("campaign holdout leakage")
		}
		for _, wave := range []bool{false, true} {
			y := decaySpectra(c.Render(x.velocity, wave))
			a, _, _ := distance(x.ref.mono, y)
			b, _, _ := distance(x.ref.power, y)
			cost += a + b
		}
	}
	return cost / 8
}

// Variants are local physical hypotheses around the current reference.
// A shared search tries each variant index on all members of one group.
func variants(c calibration, family string) []calibration {
	out := []calibration{c}
	add := func(t calibration) {
		if t != c {
			out = append(out, t)
		}
	}
	switch family {
	case "launch":
		for _, top := range []float64{3, 4, 5} {
			for _, p := range []float64{.75, 1, 1.25} {
				if top == 4 && p == 1 {
					continue
				}
				t := c
				t.Top, t.Exponent = top, p
				add(t)
			}
		}
	case "joint":
		for _, ratio := range []float64{.8, 1, 1.25} {
			for _, k := range []float64{.7071067811865476, 1, math.Sqrt2} {
				t := c
				if ratio != 1 {
					t.Mass = ratio * .008 * math.Pow(260/c.Hz, .15)
				}
				t.Stiffness = kit.Clip(c.Stiffness*k, 1e9, 64e9)
				add(t)
			}
		}
	case "radiation":
		for _, lo := range []float64{.65, 1, 1.5} {
			for _, hi := range []float64{.65, 1, 1.5} {
				if lo == 1 && hi == 1 {
					continue
				}
				t := c
				t.Low = kit.Clip(c.Low*lo, 20, 400)
				t.High = kit.Clip(c.High*hi, 900, 20000)
				out = append(out, t)
			}
		}
	case "tuning", "stretch", "position", "slope", "detuning", "bridge", "damping", "mass", "stiffness":
		for _, d := range []float64{-2, -1, 1, 2} {
			t := c
			switch family {
			case "tuning":
				t.Hz *= math.Exp2(d / 1200)
			case "stretch":
				t.B = kit.Clip(c.B*math.Exp2(d/8), 1e-5, .01)
			case "position":
				t.Position = kit.Clip(c.Position+.005*d, .09, .165)
			case "slope":
				t.Slope = kit.Clip(c.Slope+.03*d, 0, 2)
			case "detuning":
				if c.Count > 1 {
					t.Cents = kit.Clip(c.Cents+.25*d, .1, 4)
				}
			case "bridge":
				t.Strength = kit.Clip(c.Strength+.2*d, 0, 2)
			case "damping":
				t.Base = kit.Clip(c.Base+.125*d, .15, 12)
			case "mass":
				base := c.Mass
				if base == 0 {
					base = .008 * math.Pow(260/c.Hz, .15)
				}
				t.Mass = base * (1 + .075*d)
			case "stiffness":
				t.Stiffness = kit.Clip(c.Stiffness*math.Exp2(.125*d), 1e9, 64e9)
			}
			add(t)
		}
	case "width":
		for h := 0; h < 5; h++ {
			t := c
			t.Hammer = h
			add(t)
		}
	case "felt":
		for _, n := range []int{-1, 0, 1} {
			for _, loss := range []float64{.25, .5} {
				t := c
				t.HalfSteps = n
				t.RateLoss = loss
				add(t)
			}
		}
	case "body-decay":
		for _, f := range []float64{.65, .85, 1.2, 1.5} {
			t := c
			t.Decay = kit.Clip(c.Decay*f, .15, 2)
			out = append(out, t)
		}
	case "body-bass", "body-treble":
		start := 0
		if family == "body-treble" {
			start = 4
		}
		for _, f := range []float64{.5, .75, 1.25, 1.5} {
			t := c
			for j := start; j < start+4; j++ {
				t.Weights[j] = min(4, t.Weights[j]*f)
			}
			out = append(out, t)
		}
	case "loss-shape":
		if c.Lag > 0 {
			for _, d := range []float64{-.5, -.25, .25, .5} {
				t := c
				t.Weight = kit.Clip(c.Weight+d, -4, 4)
				add(t)
			}
		}
	default:
		panic("unknown research family " + family)
	}
	return out
}

func searchCampaign(parent []calibration, train [][]trainingPair, family string) ([]calibration, int) {
	// launch law shared over the 24 keys in each fold, radiation over the six
	// keys used to calibrate each board. No cross-fold pooling.
	groups := map[int][]int{}
	costs := make([][]float64, len(parent))
	for i, c := range parent {
		group := i
		switch family {
		case "launch":
			group = c.Held
		case "radiation", "body-bass", "body-treble", "body-decay":
			group = i / 6
		}
		groups[group] = append(groups[group], i)
	}
	kit.Parallel(len(parent), 8, func(i int) {
		for _, c := range variants(parent[i], family) {
			costs[i] = append(costs[i], campaignCost(c, train[i]))
		}
	})
	out := make([]calibration, len(parent))
	trials := 0
	for _, indices := range groups {
		total := make([]float64, len(costs[indices[0]]))
		for _, i := range indices {
			if len(costs[i]) != len(total) {
				panic("inconsistent shared search")
			}
			for j, x := range costs[i] {
				total[j] += x
				trials++
			}
		}
		best := 0
		for j, v := range total {
			if v < total[best] {
				best = j
			}
		}
		for _, i := range indices {
			out[i] = variants(parent[i], family)[best]
		}
	}
	return out, trials * 4
}

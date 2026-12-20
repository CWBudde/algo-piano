package main

import (
	"math"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// The two joint rounds differ in the degree of pooling. A single exponent
// curve applies across the keyboard in each. Profile loss and local voicing
// *inside* the search over a panel-wide radiation response.
func jointOptions(seed, attack, staged calibration, partial bool) []calibration {
	out := []calibration{}
	for _, t := range []calibration{staged, attack} {
		if partial {
			t.Exponent = 1 + .25*(t.Exponent-1)
			t.RateLoss = seed.RateLoss + .25*(t.RateLoss-seed.RateLoss)
			t.HalfSteps = seed.HalfSteps
			t.Stiffness = seed.Stiffness * math.Pow(t.Stiffness/seed.Stiffness, .25)
			t.Base = seed.Base + .5*(t.Base-seed.Base)
			t.Slope = seed.Slope + .5*(t.Slope-seed.Slope)
		}
		for _, shift := range []float64{0, -.25, .25} {
			x := t
			x.Stiffness = kit.Clip(t.Stiffness*math.Exp2(shift), 1e9, 64e9)
			if !slices.Contains(out, x) {
				out = append(out, x)
			}
		}
	}
	return out
}

func boardOptions(c calibration) [7]calibration {
	var b [7]calibration
	for i := range b {
		t := c
		switch i {
		case 1, 2:
			t.High = kit.Clip(t.High*[]float64{.7, 1.4}[i-1], 900, 20000)
		case 3, 4:
			t.Low = kit.Clip(t.Low*[]float64{.7, 1.4}[i-3], 20, 400)
		case 5, 6:
			for j := range t.Weights {
				tilt := .5 * (float64(j)/3.5 - 1)
				if i == 6 {
					tilt = -tilt
				}
				t.Weights[j] = min(4, t.Weights[j]*math.Exp2(tilt))
			}
		}
		b[i] = t
	}
	return b
}

type jointChoice struct {
	key  calibration
	cost float64
}

func identifyJoint(seed, attack, staged []calibration, train [][]trainingPair, partial bool) ([]calibration, int) {
	checkIdentificationSplit(seed, train)
	best := make([][7]jointChoice, len(seed))
	counts := make([]int, len(seed))
	kit.Parallel(len(seed), 8, func(i int) {
		for b := range best[i] {
			best[i][b].cost = math.Inf(1)
		}
		for _, t := range jointOptions(seed[i], attack[i], staged[i], partial) {
			options := boardOptions(t)
			var cost [7]float64
			for _, x := range train[i] {
				for _, wave := range []bool{false, true} {
					drive := t.Drive(x.velocity, wave, frames)
					counts[i]++
					for j, c := range options {
						y := decaySpectra(c.Radiate(drive))
						mono, onset, _ := distance(x.ref.mono, y)
						power, _, _ := distance(x.ref.power, y)
						cost[j] += .4*(mono+power) + .2*onset
					}
				}
			}
			for j, v := range cost {
				if v < best[i][j].cost {
					best[i][j] = jointChoice{options[j], v}
				}
			}
		}
	})
	out := make([]calibration, len(seed))
	total := 0
	for start := 0; start < len(seed); start += 6 {
		var cost [7]float64
		for i := start; i < start+6; i++ {
			if seed[i].Held != seed[start].Held {
				panic("mixed board folds")
			}
			for b, r := range best[i] {
				cost[b] += r.cost
			}
			total += counts[i]
		}
		j := slices.Index(cost[:], slices.Min(cost[:]))
		for i := start; i < start+6; i++ {
			out[i] = best[i][j].key
		}
	}
	return out, total
}

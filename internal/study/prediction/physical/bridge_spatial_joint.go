package physical

import "math"

// Calibrate both mode shapes and impedances together. Q stays at the
// value from the pair fit. A unit step is 100 Hz, one octave of mass,
// or half a unit of slope or curvature.
func spatialJointSteps(r ReactiveProbe, step float64, coupled bool) []ReactiveProbe {
	var options []ReactiveProbe
	for mode := range 2 {
		add := func(df, dm, ds, dc float64) {
			t := r
			z := t.mode()
			if mode == 1 {
				z = t.Second
			}
			z.Frequency += 100 * step * df
			z.Mass *= math.Exp2(step * dm)
			slope, curve := t.Shape.coefficient(2*mode), t.Shape.coefficient(2*mode+1)
			*slope += .5 * step * ds
			*curve += .5 * step * dc
			if !(z.Frequency >= 1800 && z.Frequency <= 3000 && z.Mass >= .04 && z.Mass <= 2.56 &&
				math.Abs(*slope) <= 1.875 && math.Abs(*curve) <= 1.875) {
				return
			}
			if mode == 0 {
				t.Frequency, t.Mass = z.Frequency, z.Mass
				if df != 0 || dm != 0 {
					t.Trial = 61
				}
			} else {
				t.Second = z
			}
			options = append(options, t)
		}
		for _, sign := range []float64{-1, 1} {
			add(sign, 0, 0, 0)
			add(0, sign, 0, 0)
			add(0, 0, sign, 0)
			add(0, 0, 0, sign)
			if coupled {
				// Both signs of four orthogonal directions. These allow
				// simultaneous changes even when every axis alone loses.
				add(sign, sign, sign, sign)
				add(sign, -sign, sign, -sign)
				add(sign, sign, -sign, -sign)
				add(sign, -sign, -sign, sign)
			}
		}
	}
	return options
}

func searchSpatialJoint(seed ReactiveProbe, score func(ReactiveProbe) float64) ReactiveProbe {
	if seed.Second == (bridgeMode{}) {
		panic("expected spatial bridge pair")
	}
	best, cost := seed, score(seed)
	for _, step := range []float64{1, .5, .25, .125} {
		before := best
		best, cost = chooseBridge(best, cost, spatialJointSteps(best, step, true), score)
		if best != before {
			best, cost = chooseBridge(best, cost, spatialJointSteps(best, step, false), score)
		}
	}
	return best
}

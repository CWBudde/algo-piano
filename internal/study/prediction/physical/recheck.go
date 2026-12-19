package physical

// recheckMechanics revisits the early unison and bridge decision with the
// final board and training objective. Only the two training dynamics on the
// key and their two solver renders contribute to each score.
func recheckMechanics(k fittedKey, b board3) fittedKey {
	return recheckGrid(k, func(t fittedKey) float64 {
		return t.cost(t.strength, t.hammer, b.apply, false)
	})
}

func recheckGrid(k fittedKey, score func(fittedKey) float64) fittedKey {
	// Clipping and refinement can revisit the same trial. Evaluate it once,
	// keeping the incumbent on ties, including the original calibration.
	type point struct {
		count                         int
		cents, strength, loss, weight float64
	}
	seen := make(map[point]bool)
	best := k
	var cost float64
	try := func(t fittedKey) {
		t.s.loss = max(.15, min(12., t.s.loss))
		t.damping.weight = max(-4., min(4., t.damping.weight))
		p := point{t.count, t.cents, t.strength, t.s.loss, t.damping.weight}
		if seen[p] {
			return
		}
		if c := score(t); len(seen) == 0 || c < cost {
			best, cost = t, c
		}
		seen[p] = true
	}
	try(k)
	// Cross the full selectUnison grid with three levels of base loss.
	for n := 1; n <= 3; n++ {
		for _, cents := range []float64{0, .35, .85, 1.65, 3} {
			if (n == 1) != (cents == 0) {
				continue
			}
			for _, strength := range []float64{0, .25, 1, 2} {
				for _, shift := range []float64{0, -.5, .5} {
					t := k
					t.count, t.cents, t.strength = n, cents, strength
					t.s.loss += shift
					try(t)
				}
			}
		}
	}
	// Additive steps can restore a zeroed filter weight. At lag zero
	// there is no frequency-selective filter in the waveguide.
	for _, step := range []float64{.25, .125} {
		seed := best
		for _, base := range []float64{0, -step, step} {
			for _, shape := range []float64{0, -step, step} {
				if seed.damping.lag == 0 && shape != 0 {
					continue
				}
				t := seed
				t.s.loss += base
				t.damping.weight += shape
				try(t)
			}
		}
	}
	return best
}

package physical

import (
	"fmt"
	"math"
)

type wireFit struct {
	lossScale                 [3]float64 // per-wire base amplitude decay factor, zero bypasses
	tension                   [3]float64 // ratio relative to each wire, zero bypasses the tension experiment
	shift, gap, participation [3]float64
}

func (g group) offset(j int) float64 {
	if g.count < 2 {
		return 0
	}
	return (2*float64(j)/float64(g.count-1)-1)*g.cents + g.wires.shift[j]
}

// The same projection drives and receives the bridge reaction. Keep
// its squared norm equal to dim even for unequal modal coordinate counts.
func (w wireFit) projection(b *bridgeGroup) [3]float64 {
	if w.participation == [3]float64{} {
		return [3]float64{1, 1, 1}
	}
	p := w.participation
	var sum float64
	for j := range b.count {
		sum += float64(b.wires[j].dim) * p[j] * p[j]
	}
	for j := range b.count {
		p[j] *= math.Sqrt(float64(b.dim) / sum)
	}
	return p
}

func wireLoss(m keyMechanics, k fittedKey, b board3, loss Objective, samples int) float64 {
	var total float64
	for i, v := range k.Vel {
		for j := range 2 {
			e, _ := loss(i, b.apply(m.coupled(v, samples, j == 1, m.strength, m.hammer)))
			total += e
		}
	}
	return total / float64(2*len(k.Vel))
}

// Project onto equal intervals in cents without changing the mean pitch
// or outer span. With two wires the constraint is already satisfied.
func symmetricWires(m keyMechanics) keyMechanics {
	if m.count == 3 {
		x := m.wires.shift
		center := (x[0] + x[1] + x[2]) / 3
		half := (x[2] - x[0]) / 2
		m.wires.shift = [3]float64{center - half, center, center + half}
	}
	return m
}

// Independent searches. Wire count and all other calibration
// parameters are frozen. Always retain the control on ties.
func searchWires(base keyMechanics, stage string, score func(keyMechanics) float64) (keyMechanics, float64) {
	best, cost := base, score(base)
	n := base.count
	if n < 2 {
		return best, cost
	}
	try := func(m keyMechanics) {
		if c := score(m); c < cost {
			best, cost = m, c
		}
	}
	switch stage {
	case "tuning", "symmetric":
		tune := func(t keyMechanics) {
			if stage == "symmetric" {
				t = symmetricWires(t)
			}
			for j := 1; j < n; j++ {
				if t.offset(j-1) >= t.offset(j) {
					return
				}
			}
			try(t)
		}
		// Coarse independent lower and upper offsets, followed by refinement
		// of every wire, including the middle one. Preserve pitch ordering.
		for _, low := range []float64{.35, .85, 1.3, 1.65, 2.1, 2.6} {
			for _, high := range []float64{.35, .85, 1.3, 1.65, 2.1, 2.6} {
				t := base
				t.wires.shift[0] = base.cents - low
				t.wires.shift[n-1] = high - base.cents
				tune(t)
			}
		}
		for _, step := range []float64{.4, .2, .1} {
			for j := range n {
				seed := best
				for _, sign := range []float64{-1, 1} {
					t := seed
					t.wires.shift[j] += sign * step
					tune(t)
				}
			}
		}
	case "excitation", "tuned_contact":
		// Contact clearances in metres, relative to the first wire touched.
		for _, a := range []float64{0, 30, 80, 160} {
			for _, b := range []float64{0, 30, 80, 160} {
				for _, c := range []float64{0, 30, 80, 160} {
					if n == 2 && c != 0 || n == 2 && min(a, b) > 0 || min(a, b, c) > 0 {
						continue
					}
					t := base
					t.wires.gap = [3]float64{a * 1e-6, b * 1e-6, c * 1e-6}
					try(t)
				}
			}
		}
	case "coupling", "interaction", "tuned_bridge", "extended":
		// The extended search starts at the old grid winner and only
		// evaluates the added grid points.
		limit := 1.5
		if stage == "extended" {
			limit = 2
		}
		for a := .5; a <= limit; a += .25 {
			for c := .5; c <= limit; c += .25 {
				if n == 2 && c != 1 {
					continue
				}
				t := base
				t.wires.participation = [3]float64{a, 1, c}
				for _, strength := range []float64{.25, 1, 2, 4, 6, 8, 12} {
					if (stage == "extended") != (a > 1.5 || c > 1.5 || strength > 4) {
						continue
					}
					t.strength = strength
					try(t)
				}
			}
		}
	case "joint_bridge", "bounded":
		strengthLimit, weightLimit := 12., 2.
		if stage == "bounded" {
			strengthLimit, weightLimit = 4, 1.5
		}
		// Alternate pitches and bridge coordinates with decreasing steps.
		for _, scale := range []float64{1, .5, .25} {
			for j := range n {
				seed := best
				for _, sign := range []float64{-1, 1} {
					t := seed
					t.wires.shift[j] += sign * .2 * scale
					if (j == 0 || t.offset(j-1) < t.offset(j)) && (j == n-1 || t.offset(j) < t.offset(j+1)) {
						try(t)
					}
				}
			}
			seed := best
			for _, sign := range []float64{-1, 1} {
				t := seed
				t.strength = min(strengthLimit, max(0., seed.strength+sign*scale*max(.5, seed.strength*.25)))
				try(t)
			}
			for j := range n {
				if j == 1 {
					continue
				}
				seed := best
				if seed.wires.participation == [3]float64{} {
					seed.wires.participation = [3]float64{1, 1, 1}
				}
				for _, sign := range []float64{-1, 1} {
					t := seed
					t.wires.participation[j] = min(weightLimit, max(.5, seed.wires.participation[j]+sign*.25*scale))
					try(t)
				}
			}
		}
	}
	return best, cost
}

type wireResult struct {
	m     keyMechanics
	cost  float64
	stage string
}

// Chained fits freeze each block before fitting the next. Only the
// training objective is available to the search.
func wireSearches(base keyMechanics, study string, score func(keyMechanics) float64) []wireResult {
	stages := []string{"tuning", "excitation", "coupling"}
	chain := false
	switch study {
	case "symmetric":
		stages = []string{"tuning", "symmetric"}
	case "interaction":
		chain = true
		stages = []string{"tuning", "tuned_contact", "interaction"}
	case "tuned-bridge", "bridge-range", "bridge-validation":
		base.wires.gap = [3]float64{}
		chain = true
		stages = []string{"tuning", "tuned_bridge"}
		if study != "tuned-bridge" {
			stages = append(stages, "extended", "joint_bridge")
		}
	}
	var results []wireResult
	for _, stage := range stages {
		m, cost := searchWires(base, stage, score)
		if chain {
			base = m
		}
		results = append(results, wireResult{m, cost, stage})
	}
	return results
}

func fitWires(panel []fittedKey, b board3, target int, cfg Refinement) string {
	study, observe := cfg.WireStudy, cfg.TraceDecay
	if cfg.BeatLoss != nil {
		study = "tuned-bridge"
	}
	var report string
	for i, k := range panel {
		if k.Key < 60 {
			continue
		}
		base := k.mechanics()
		score := func(m keyMechanics) float64 { return wireLoss(m, k, b, cfg.WireLoss[i], rate) }
		report += fmt.Sprintf("\n%d %d combined train=%.9f", k.Key, target, score(base))
		emitDecay(k.Key, base, b, target, "combined", observe)
		results := wireSearches(base, study, score)
		if cfg.BeatLoss != nil {
			loss := cfg.BeatLoss(k.Train, base.s.hz, cfg.WireLoss[i])
			beats := func(m keyMechanics) float64 { return wireLoss(m, k, b, loss, rate*3/2) }
			seed := results[len(results)-1].m
			results = append(results, compareBeats(seed, score, beats)...)
		}
		for _, result := range results {
			m, cost, stage := result.m, result.cost, result.stage
			var offsets [3]float64
			for j := range m.count {
				offsets[j] = m.offset(j)
			}
			report += fmt.Sprintf("\n%d %d %s train=%.9f offsets=%.4f gap_um=%.1f participation=%v strength=%g", k.Key, target, stage, cost, offsets, [3]float64{m.wires.gap[0] * 1e6, m.wires.gap[1] * 1e6, m.wires.gap[2] * 1e6}, m.wires.participation, m.strength)
			emitDecay(k.Key, m, b, target, stage, observe)
		}
	}
	return report
}

// Both fits start from the same frozen reference and have the same search budget.
func compareBeats(seed keyMechanics, spectral, beats func(keyMechanics) float64) []wireResult {
	a, x := searchWires(seed, "bounded", spectral)
	b, y := searchWires(seed, "bounded", beats)
	return []wireResult{{a, x, "bounded"}, {b, y, "beats"}}
}

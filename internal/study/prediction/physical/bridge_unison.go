package physical

import (
	"math"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// The two projection indices refer to the original direction grid.
// Pitch coordinates are sorted cents from the frozen group reference.
type unisonPoint struct {
	cents [3]float64
	b, a  int
}

func (p unisonPoint) direction() DirectionProbe {
	return DirectionProbe{bridgeRatios[p.b], radiationRatios[p.a]}
}

func (p unisonPoint) valid(n int) bool {
	return p.b >= 0 && p.b < len(bridgeRatios) && p.a >= 0 && p.a < len(radiationRatios) &&
		p.cents[0] >= -12 && p.cents[n-1] <= 12 && slices.IsSorted(p.cents[:n]) && (n == 3 || p.cents[2] == 0)
}

// Compare complete settings. Keep the incumbent on ties, independent
// of worker completion order. This bounded search is not exhaustive.
func searchUnison(start unisonPoint, n int, score func(unisonPoint) float64) unisonPoint {
	if (n != 2 && n != 3) || !start.valid(n) {
		panic("invalid unison seed")
	}
	best, cost := start, math.Inf(1)
	seen := map[unisonPoint]bool{}
	var batch []unisonPoint
	add := func(p unisonPoint) {
		slices.Sort(p.cents[:n])
		if p.valid(n) && !seen[p] {
			batch = append(batch, p)
			seen[p] = true
		}
	}
	evaluate := func() {
		scores := make([]float64, len(batch))
		kit.Parallel(len(batch), 3, func(i int) { scores[i] = score(batch[i]) })
		for i, v := range scores {
			if math.IsInf(v, 0) || math.IsNaN(v) {
				panic("nonfinite unison cost")
			}
			if v < cost {
				best, cost = batch[i], v
			}
		}
		batch = batch[:0]
	}
	add(start)
	// Evaluate every coarse tuning at the previous projection and at
	// a second projection sampled across the grid by coprime strides.
	for i, c := range tensionGrid(n) {
		add(unisonPoint{c, start.b, start.a})
		add(unisonPoint{c, (i + 1) % len(bridgeRatios), (4*i + 1) % len(radiationRatios)})
	}
	evaluate()
	// Refine individual wires, center, width and both projections. Include
	// simultaneous width and projection changes in each poll.
	for _, step := range []float64{3, 1.5, .75, .375, .1875} {
		for _, sign := range []float64{-1, 1} {
			center := best
			for j := range n {
				p := best
				p.cents[j] += sign * step
				add(p)
				center.cents[j] += sign * step
			}
			add(center)
		}
		for _, width := range []float64{-step, 0, step} {
			p := best
			p.cents[0] -= width
			p.cents[n-1] += width
			for db := -1; db <= 1; db++ {
				for da := -1; da <= 1; da++ {
					if width != 0 && (db == 0) != (da == 0) {
						continue
					}
					add(unisonPoint{p.cents, p.b + db, p.a + da})
				}
			}
		}
		evaluate()
	}
	return best
}

// Reuse the earlier fold's training-only winner as an exact control.
// Key the diagnostics by stage, since equal projections can have
// different pooled output when the wire tensions change.
func (s *jointBridgeStudy) fitUnison(tuned bridgeModel, axis DualAxisProbe, seed DirectionProbe) (bridgeModel, DirectionProbe, []tailScores) {
	m := tuned.panel[s.receiver]
	wire := wireSettings(m)
	start := unisonPoint{[3]float64{wire.Wire1, wire.Wire2, wire.Wire3}, slices.Index(bridgeRatios, seed.BridgeRatio), slices.Index(radiationRatios, seed.RadiationRatio)}
	targets := s.tailTargets()
	modelAt := func(p unisonPoint) bridgeModel {
		if p.cents == start.cents {
			return tuned
		}
		model := tuned
		model.panel = slices.Clone(tuned.panel)
		model.panel[s.receiver] = tensionSetting(m, p.cents)
		return model
	}
	evaluate := func(model bridgeModel, d DirectionProbe) (float64, tailScores) {
		a := axis
		a.DirectionProbe = &d
		base, extra, stats := s.scoreWithTail(model, a, targets)
		return base + extra, stats
	}
	best := searchUnison(start, m.count, func(p unisonPoint) float64 {
		cost, _ := evaluate(modelAt(p), p.direction())
		return cost
	})
	model, d := modelAt(best), best.direction()
	_, base := evaluate(tuned, DirectionProbe{axis.Ratio, axis.Ratio})
	_, previous := evaluate(tuned, seed)
	_, winner := evaluate(model, d)
	return model, d, []tailScores{base, previous, winner}
}

package physical

import (
	"math"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// DirectionProbe separates the reciprocal bridge projection from the
// observation of the two axes. Ratios are secondary over primary.
// The mechanical projection is normalized and reciprocal. The readout
// may reverse polarity and never feeds back into the bridge.
type DirectionProbe struct {
	BridgeRatio, RadiationRatio float64
}

func projection(ratio float64) (float64, float64) {
	primary := 1 / math.Hypot(1, ratio)
	return primary, primary * ratio
}

// Restore the exact ratios, avoiding a round-trip via cents.
func restoreTensions(joint bridgeModel, receiver int, ratios [3]float64) bridgeModel {
	joint.panel = slices.Clone(joint.panel)
	m := &joint.panel[receiver]
	for j, r := range ratios {
		if j >= m.count {
			if r != 0 {
				panic("unexpected extra D7 tension")
			}
			continue
		}
		cents := m.offset(j) + 600*math.Log2((r+m.s.b)/(1+m.s.b))
		if !(r > 0 && math.Abs(cents) <= 12+1e-9) {
			panic("invalid D7 tension")
		}
	}
	m.wires.tension = ratios
	return joint
}

// One factorial search. Return the best coupling-only, radiation-only
// and joint settings using the same loss and training strikes. The
// previous fit wins ties, then the simpler settings take precedence.
func searchDirections(base float64, score func(DirectionProbe) float64) [3]DirectionProbe {
	grid := directionGrid(base)
	scores := make([]float64, len(grid))
	kit.Parallel(len(grid), 2, func(i int) { scores[i] = score(grid[i]) })
	return selectDirections(grid, scores)
}

var (
	bridgeRatios    = []float64{.05, .15, .35, .60, 1, 2}
	radiationRatios = []float64{-4, -2, -1, -.35, 0, .15, .35, .60, 1, 2, 4}
)

func directionGrid(base float64) []DirectionProbe {
	old := DirectionProbe{base, base}
	grid := []DirectionProbe{old}
	bridge, output := bridgeRatios, radiationRatios
	for _, b := range bridge {
		if b != base {
			grid = append(grid, DirectionProbe{b, base})
		}
	}
	for _, r := range output {
		if r == base {
			continue
		}
		grid = append(grid, DirectionProbe{base, r})
	}

	for _, b := range bridge {
		if b == base {
			continue
		}
		for _, r := range output {
			if r != base {
				grid = append(grid, DirectionProbe{b, r})
			}
		}
	}
	return grid
}

func selectDirections(grid []DirectionProbe, scores []float64) [3]DirectionProbe {
	base := grid[0].BridgeRatio
	var best [3]int
	for i, d := range grid {
		if math.IsNaN(scores[i]) || math.IsInf(scores[i], 0) {
			panic("invalid direction score")
		}
		if d.RadiationRatio == base && scores[i] < scores[best[0]] {
			best[0] = i
		}
		if d.BridgeRatio == base && scores[i] < scores[best[1]] {
			best[1] = i
		}
		if scores[i] < scores[best[2]] {
			best[2] = i
		}
	}
	return [3]DirectionProbe{grid[best[0]], grid[best[1]], grid[best[2]]}
}

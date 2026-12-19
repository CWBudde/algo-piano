package physical

import (
	"fmt"
	"math"
)

// The massless strip is a second, compressible element in series.
// At a total load of 5 N spread equally across n wires it reaches half
// its available travel. This is a fixed hypothesis, not a measurement.
const halfLoad = 5.0

func (h *hammer3) hammerDepth(law felt, k, total, previous, relaxed float64, n int) float64 {
	lo, hi := max(0., total-h.moderator), total
	for range 24 {
		x := (lo + hi) * .5
		f := h.force(law, k, x, previous, relaxed)
		strip := h.moderator * f / (f + halfLoad/float64(n))
		if x+strip > total {
			hi = x
		} else {
			lo = x
		}
	}
	return (lo + hi) * .5
}

// Choose a single nonzero travel across all keys, velocities and solvers.
// The matched combined arm tests zero travel with its own full refinement.
func fitModerator(panel []fittedKey, b board3) string {
	best, travel := math.Inf(1), 0.
	var trace string
	for _, mm := range []float64{.1, .25, .5, 1} {
		var score float64
		for _, k := range panel {
			k.moderator = mm * .001
			score += k.cost(k.strength, k.hammer, b.apply, false) / float64(2*len(k.Vel))
		}
		score /= float64(len(panel))
		trace += fmt.Sprintf(" %gmm=%.8f", mm, score)
		if score < best {
			best, travel = score, mm
		}
	}
	for i := range panel {
		panel[i].moderator = travel * .001
	}
	return trace + fmt.Sprintf(" selected=%gmm", travel)
}

package physical

import (
	"math"
	"slices"
)

// Each additional dB/s of mean absolute H1-H4 slope error costs 0.01
// spectral units. Bound each contribution because beating and noise can
// dominate the estimated slope of a weak partial. Scoring stays uncapped.
func decayPenalty(ref, got [4]float64) float64 {
	var total float64
	for i, v := range ref {
		total += min(12., math.Abs(v-got[i]))
	}
	return .01 * total / float64(len(ref))
}

// Cache slopes only from the training recordings. Evaluate the audible
// decay after radiation, including unison motion and board transients.
func decayTrainingLoss(start []fittedKey) func(int, int, []float64) float64 {
	refs := make([][][4]float64, len(start))
	for i, k := range start {
		for _, x := range k.Train {
			refs[i] = append(refs[i], PartialDecay(k.Key, x))
		}
	}
	return func(i, layer int, x []float64) float64 {
		spectrum, _ := start[i].Loss(layer, x)
		if !finiteCost(spectrum) {
			return math.Inf(1)
		}
		return spectrum + decayPenalty(refs[i][layer], PartialDecay(start[i].Key, x))
	}
}

// Match the unregularized joint search with the same objective in both blocks.
func optimizeDecay(start []fittedKey, initial board3) ([]fittedKey, board3) {
	panel, b := slices.Clone(start), initial
	loss := decayTrainingLoss(start)
	for _, step := range []float64{1, .5} {
		for i, k := range panel {
			panel[i] = refineWith(k, step, func(t fittedKey) float64 {
				// Only the local trial gets the composite objective. Retain the
				// original spectral loss on the selected keys for reporting.
				t.Loss = func(layer int, x []float64) (float64, float64) {
					return loss(i, layer, x), 0
				}
				return t.cost(t.strength, t.hammer, b.apply, false) / float64(2*len(t.Vel))
			})
		}
		b = timeBoardWith(panel, b, loss)
	}
	return panel, b
}

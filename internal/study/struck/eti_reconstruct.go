package struck

import (
	"fmt"
	"path/filepath"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// etiReconstruct compares target-conditioned reconstructions with predictions
// made solely from the bracketing training layers.
func etiReconstruct(k int, fitDir, directDir string) func(rank int, x []float64) map[string][]float64 {
	const n = 6 * sr
	j := etiFullJob(k)
	f := kit.PitchHz(k)
	anchors := make([][]gapMode, len(j.ranks))
	for i := range anchors {
		anchors[i] = loadGapRoot(k, f, i, j.path(fitDir)).modes
		kit.Assert(len(anchors[i]) == 144, "expected 144 shared poles for MIDI %d", k)
	}
	sharedGram := etiGram(anchors[0], n)
	predict := make([]func(float64) ([]float64, []float64), len(anchors))
	for i := 1; i < len(anchors); i++ {
		predict[i] = etiPredictPair(etiAlign(anchors[i-1], anchors[i], f).coherence(), n)
	}
	return func(rank int, x []float64) map[string][]float64 {
		kit.Assert(rank >= 1 && rank <= 42 && len(x) == n && kit.RMS(x[:opening]) > 0, "invalid strike MIDI %d rank %d", k, rank)
		path := filepath.Join(directDir, fmt.Sprintf("k%d-r%d.json", k, rank))
		native := loadGapRoot(k, f, 0, path).modes
		kit.Assert(len(native) == 144, "expected 144 independent poles for MIDI %d rank %d", k, rank)
		// Native fitting emphasizes the decay. Re-solve both bases with
		// the same unweighted least squares to isolate pole selection.
		direct := etiProject(etiGram(native, n), native, x)
		shared := etiProject(sharedGram, anchors[0], x)
		out := map[string][]float64{
			"native": gapRender(native, n, false),
			"direct": gapRender(direct, n, false),
			"shared": gapRender(shared, n, false),
		}
		if i, trained := slices.BinarySearch(j.ranks, rank); !trained {
			lo, hi := j.ranks[i-1], j.ranks[i]
			out["trajectory"], out["attack"] = predict[i](float64(rank-lo) / float64(hi-lo))
		}
		return out
	}
}

// Share the six-second sustain between the two predictions. Only the first
// 100 ms of the separate-attack prediction can differ.
func etiPredictPair(c etiCoherence, n int) func(float64) ([]float64, []float64) {
	render := c.renderer(n, true)
	return func(t float64) ([]float64, []float64) {
		trajectory := render(t)
		attack := slices.Clone(trajectory)
		if t > 0 && t < 1 && len(c.fallback) > 0 {
			etiJoinAttack(attack[:etiAttackSamples], gapRender(c.blend(t, true), etiAttackSamples, false))
		}
		return trajectory, attack
	}
}

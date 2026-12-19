package struck

import (
	"math"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const etiAttackSamples = sr / 10

// Use the lag- and harmonic-aligned prediction for the first 50 ms.
// The raised cosine ends at 100 ms with zero slope. Match the energy
// of the replaced interval so opening normalization leaves the tail alone.
func (c etiCoherence) attackRenderer(n int) func(float64) []float64 {
	sustain := c.renderer(n, true)
	return func(t float64) []float64 {
		out := sustain(t)
		if t == 0 || t == 1 || len(c.fallback) == 0 {
			return out
		}
		attack := gapRender(c.blend(t, true), etiAttackSamples, false)
		etiJoinAttack(out[:etiAttackSamples], attack)
		return out
	}
}

// Solve ||g*w*attack + (1-w)*sustain||² = ||sustain||² for
// nonnegative g. Scaling only the attack avoids a gain step at the join.
func etiJoinAttack(sustain, attack []float64) {
	var aa, ab, removed float64
	var tail [etiAttackSamples]float64
	half := len(attack) / 2
	for i, x := range attack {
		w := 1.
		if i > half {
			w = .5 + .5*math.Cos(math.Pi*float64(i-half)/float64(len(attack)-half))
		}
		a, b := w*x, (1-w)*sustain[i]
		tail[i] = b
		aa += a * a
		ab += a * b
		removed += sustain[i]*sustain[i] - b*b
		attack[i] = a
	}
	if aa == 0 {
		return
	}
	root := math.Sqrt(ab*ab + aa*removed)
	gain := (root - ab) / aa
	if ab > 0 {
		gain = removed / (root + ab)
	}
	kit.Assert(!math.IsNaN(gain) && !math.IsInf(gain, 0), "invalid attack gain")
	for i, a := range attack {
		sustain[i] = gain*a + tail[i]
	}
}

// A transient pole loses at least 20 dB during the attack interval.
// Both velocity anchors share the same poles and decay rates.
func etiTransientModes(modes []gapMode) []gapMode {
	var fast []gapMode
	for _, m := range modes {
		if m.rate*etiAttackSamples/sr >= math.Ln10 {
			fast = append(fast, m)
		}
	}
	return fast
}

func (c etiCoherence) transientRenderer(n int) func(float64) []float64 {
	tracks := c.tracks(n)
	render := c.trajectoryRenderer(n, tracks)
	// Coherent groups already use aligned blending. In the other groups
	// retain the full group's gain curve, even for mixed decay rates.
	var fast []etiTrack
	aligned := etiAlignment{delay: c.delay, residual: c.residual}
	for _, g := range tracks {
		g.lo, g.hi = etiTransientModes(g.lo), etiTransientModes(g.hi)
		if len(g.lo) == 0 {
			continue
		}
		fast = append(fast, g)
		aligned.lo = append(aligned.lo, g.lo...)
		aligned.hi = append(aligned.hi, g.hi...)
	}
	if len(fast) == 0 {
		return render
	}
	return func(t float64) []float64 {
		out := render(t)
		if t == 0 || t == 1 {
			return out
		}
		original := make([]float64, etiAttackSamples)
		for _, g := range fast {
			g.add(original, t)
		}
		replacement := slices.Clone(original)
		etiJoinAttack(replacement, gapRender(aligned.blend(t, true), etiAttackSamples, false))
		for i, v := range original {
			out[i] += replacement[i] - v
		}
		return out
	}
}

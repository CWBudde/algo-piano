package physical

import (
	"fmt"
	"math"
	"slices"
)

// radiation5 treats the bridge signal as a force proxy. A damped mode
// contributes velocity proportional to s/(s² + 2αs + ω²). The loss rate
// α = viscous + ηω/2 approximates structural damping near each resonance.
// Residues stay fixed as losses change. In board3 shorter decay also
// increased the numerator to maintain roughly constant peak gain.
// These are hypotheses about radiation, independent of bridge loading.
type radiation5 struct {
	low, high, viscous, eta float64
	weights                 [8]float64
}

func (b radiation5) apply(x []float64) []float64 {
	y := slices.Clone(x)
	for i, f := range boardFreq {
		if b.weights[i] == 0 {
			continue
		}
		w := 2 * math.Pi * f
		alpha := b.viscous + .5*b.eta*w
		// Bilinear transform prewarped at the mode. Normalize each residue
		// to the pilot T60 x 0.25 for comparable starting weights.
		k := w / math.Tan(w/(2*rate))
		den := k*k + 2*alpha*k + w*w
		reference := math.Log(1000) / (.25 * boardT60[i])
		gain := 2 * reference * k * b.weights[i] / den
		a := 2 * (k*k - w*w) / den
		c := (k*k - 2*alpha*k + w*w) / den
		var prev, older float64
		for j, u := range x {
			if j >= 2 {
				u -= x[j-2]
			}
			z := gain*u + a*prev - c*older
			y[j] += z
			older, prev = prev, z
		}
	}
	// Reuse the same broadband radiation path, with no board3 modes.
	return (board3{low: b.low, high: b.high}).apply(y)
}

// optimizeRadiation runs one coordinate pass, keeping each voice and
// its hammer fixed. Only dry training strikes enter either the probes
// or the search. Probe values change a single parameter at a time.
func optimizeRadiation(keys []fittedKey, initial board3) (apply func([]float64) []float64, report string) {
	train := dryStrikes(keys)
	cost := func(filter func([]float64) []float64) float64 {
		var total float64
		for _, s := range train {
			score, _ := keys[s.key].Loss(s.layer, filter(s.dry))
			total += score
		}
		return total / float64(len(train))
	}
	base := cost(initial.apply)
	probe := func(high, decay float64) float64 {
		b := initial
		b.high, b.decay = high, decay
		if b == initial {
			return base
		}
		return cost(b.apply)
	}
	report = fmt.Sprintf("base=%.8f LP[600,900,1200,1800]=[%.8f,%.8f,%.8f,%.8f] T60x[.125,.1875,.25,.5]=[%.8f,%.8f,%.8f,%.8f]",
		base, probe(600, initial.decay), probe(900, initial.decay), probe(1200, initial.decay), probe(1800, initial.decay),
		probe(initial.high, .125), probe(initial.high, .1875), probe(initial.high, .25), probe(initial.high, .5))
	b := radiation5{low: initial.low, high: initial.high, viscous: 40, eta: .02, weights: initial.weights}
	best := cost(b.apply)
	try := func(t radiation5) {
		if t != b {
			if score := cost(t.apply); score < best {
				b, best = t, score
			}
		}
	}
	for _, v := range []float64{10, 20, 40, 60, 90, 120} {
		t := b
		t.viscous = v
		try(t)
	}
	for _, eta := range []float64{0, .01, .02, .04, .08} {
		t := b
		t.eta = eta
		try(t)
	}
	for _, high := range []float64{600, 900, 1200, 1800, 3200, 6000} {
		t := b
		t.high = high
		try(t)
	}
	for i := range b.weights {
		for _, weight := range []float64{0, .35, .75, 1.5, 3} {
			t := b
			t.weights[i] = weight
			try(t)
		}
	}
	return b.apply, report + fmt.Sprintf(" alt=%.8f HP=%g LP=%g viscous=%g eta=%g weights=%v", best, b.low, b.high, b.viscous, b.eta, b.weights)
}

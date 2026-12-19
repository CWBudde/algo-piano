package physical

import (
	"math"
	"slices"
)

// body maps the bridge force proxy to radiated sound. It does not feed
// mechanical loading back into the strings. All values are hypotheses,
// with no parameters learned from an instrument bank.
type body struct {
	low, high float64 // radiation and bridge roll-off corners in Hz
	strength  float64 // shared gain of the resonant paths
}

// Zero is the dry control. Cross two low-frequency radiation efficiencies,
// two bridge bandwidths and two board resonance strengths. Select a single
// index across solvers and training velocities.
func bodies() []body {
	out := []body{{}}
	for _, low := range []float64{55, 160} {
		for _, high := range []float64{1800, 6000} {
			for _, strength := range []float64{.35, 1.5} {
				out = append(out, body{low, high, strength})
			}
		}
	}
	return out
}

func (b body) apply(x []float64) []float64 {
	// Broadband direct path approximates unresolved modes.
	y := slices.Clone(x)
	if b == (body{}) {
		return y
	}
	// Reuse the eight nominal resonance frequencies and T60 assumptions of
	// piano/passive.go. Each normalized bandpass models the velocity of a
	// damped oscillator driven by force. Its conjugate poles have radius
	// 10^(-3/(T60*rate)). Normalize the peak using the bilinear bandpass
	// numerator (1-r²)/2 * (1-z^-2).
	for j, hz := range [...]float64{91, 149, 263, 387, 529, 796, 1054, 1589} {
		t60 := [...]float64{.75, .64, .55, .42, .39, .32, .24, .18}[j]
		r := math.Exp(-math.Log(1000) / (rate * t60))
		a := 2 * r * math.Cos(2*math.Pi*hz/rate)
		gain := b.strength * (1 - r*r) / 2
		var prev, older float64
		for i, v := range x {
			if i >= 2 {
				v -= x[i-2]
			}
			z := a*prev - r*r*older + gain*v
			y[i] += z
			older, prev = prev, z
		}
	}
	// The board radiates inefficiently at long wavelengths. A first-order
	// high-pass approximates that loss. A low-pass models bridge inertia.
	slow := -math.Expm1(-2 * math.Pi * b.low / rate)
	fast := -math.Expm1(-2 * math.Pi * b.high / rate)
	var mean, output float64
	for i, v := range y {
		mean += slow * (v - mean)
		output += fast * (v - mean - output)
		y[i] = output
	}
	return y
}

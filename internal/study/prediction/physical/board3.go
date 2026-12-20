package physical

import (
	"fmt"
	"math"
	"math/cmplx"
	"slices"

	"gonum.org/v1/gonum/dsp/fourier"
)

var boardFreq = [...]float64{91, 149, 263, 387, 529, 796, 1054, 1589}

var boardT60 = [...]float64{.75, .64, .55, .42, .39, .32, .24, .18}

// board3 is the radiation transfer downstream of the bridge load. The
// direct term represents unresolved modes. Eight damped velocity modes
// retain the pilot's nominal frequencies but now have individual strengths
// and a common T60 multiplier. Geometry and microphone position are unknown.
// One fitted set serves the entire panel, at all velocities and in both cores.
type board3 struct {
	low, high, decay float64
	weights          [8]float64
}

func (b board3) String() string {
	if b == (board3{}) {
		return "dry"
	}
	return fmt.Sprintf("HP=%gHz LP=%gHz T60x%g gains=%v", b.low, b.high, b.decay, b.weights)
}

func (b board3) apply(x []float64) []float64 {
	y := slices.Clone(x)
	if b == (board3{}) {
		return y
	}
	return b.radiate(x, y)
}

// radiate adds the driven modes to the supplied direct path and
// applies the same broadband response to the sum.
func (b board3) radiate(x, y []float64) []float64 {
	for i, hz := range boardFreq {
		if b.weights[i] == 0 {
			continue
		}
		addBoardVelocity(x, y, hz, b.decay*boardT60[i], b.weights[i])
	}
	return b.bandpass(y)
}

func addBoardVelocity(x, y []float64, hz, t60, weight float64) {
	r := math.Exp(-math.Log(1000) / (rate * t60))
	a := 2 * r * math.Cos(2*math.Pi*hz/rate)
	gain := weight * (1 - r*r) / 2
	var prev, older float64
	for j, v := range x {
		if j >= 2 {
			v -= x[j-2]
		}
		z := a*prev - r*r*older + gain*v
		y[j] += z
		older, prev = prev, z
	}
}

func (b board3) bandpass(y []float64) []float64 {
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

// fitBoard3 uses bounded coordinate search. For speed the training proxy
// multiplies whole-second magnitude spectra by the impulse response magnitude.
// This includes the convolution tail and ignores truncation at one second.
// Final scoring instead uses causal waveforms and the original frame metric.
func fitBoard3(train, dry [][]float64) board3 {
	const n = 65536
	fft := fourier.NewFFT(n)
	buf := make([]float64, n)
	z := make([]complex128, n/2+1)
	spectrum := func(x []float64) []float64 {
		clear(buf)
		copy(buf, x[:min(len(x), rate)])
		fft.Coefficients(z, buf)
		p := make([]float64, n/4)
		for i := range p {
			p[i] = cmplx.Abs(z[i])
		}
		return p
	}
	type pair struct{ dot, power []float64 }
	var pairs []pair
	for i, x := range train {
		a, b := spectrum(x), spectrum(dry[i])
		var aa, bb float64
		for k := range a {
			aa += a[k] * a[k]
			bb += b[k] * b[k]
		}
		if aa == 0 || bb == 0 {
			continue
		}
		scale := 1 / math.Sqrt(aa)
		for k := range a {
			a[k] *= scale * b[k]
			b[k] *= b[k]
		}
		pairs = append(pairs, pair{a, b})
	}
	impulse := make([]float64, rate)
	impulse[0] = 1
	// Maximize average cosine similarity, equivalent to minimizing
	// summed squared distances between unit-norm magnitudes below 12 kHz.
	score := func(b board3) float64 {
		h := spectrum(b.apply(impulse))
		var sum float64
		for _, p := range pairs {
			var xy, yy float64
			for k, g := range h {
				xy += p.dot[k] * g
				yy += p.power[k] * g * g
			}
			sum += xy / math.Sqrt(yy)
		}
		return sum
	}
	var best board3
	peak := score(best)
	current := board3{low: 55, high: 6000, decay: 1}
	for i := range current.weights {
		current.weights[i] = .35
	}
	cost := score(current)
	if cost > peak {
		best, peak = current, cost
	}
	try := func(b board3) {
		if s := score(b); s > cost {
			current, cost = b, s
			if s > peak {
				best, peak = b, s
			}
		}
	}
	for range 2 {
		for _, lo := range []float64{25, 55, 100, 160, 240} {
			b := current
			b.low = lo
			try(b)
		}
		for _, hi := range []float64{1200, 1800, 3200, 6000, 10000, 16000} {
			b := current
			b.high = hi
			try(b)
		}
		for _, scale := range []float64{.25, .5, 1, 1.5} {
			b := current
			b.decay = scale
			try(b)
		}
		for i := range current.weights {
			for _, w := range []float64{0, .35, .75, 1.5, 3} {
				b := current
				b.weights[i] = w
				try(b)
			}
		}
	}
	return best
}

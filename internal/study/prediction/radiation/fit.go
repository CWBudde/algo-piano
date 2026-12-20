// Package radiation fits a shared observation of simulated board modes.
package radiation

import (
	"math"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const (
	samples = 48000
	attack  = 9600
	window  = 4096
	hop     = window / 2
	bins    = window / 4
	frames  = 1 + (samples-window)/hop
)

// Strike contains one second of simulated direct sound and unit-gain
// responses with their training targets. References contain magnitudes.
type Strike struct {
	Base        []float64
	Modes       [][]float64
	Mono, Power [][]float64
}

type frame struct {
	mono, power           []float64
	monoScale, powerScale float64
	// Contiguous spectra for the direct path followed by each mode.
	basis []complex128
}
type prepared struct {
	gram   [][]float64
	frames [frames]frame
}
type panel []prepared

// Only linear quantities are precomputed. The fitted waveform has a
// different attack gain at every step, and interference affects every bin.
func prepare(strikes []Strike, n int) panel {
	p := make(panel, len(strikes))
	hann := kit.Hann(window)
	for i, s := range strikes {
		if len(s.Modes) != n || len(s.Mono) != frames || len(s.Power) != frames {
			panic("invalid radiation strike")
		}
		a := &p[i]
		paths := append([][]float64{s.Base}, s.Modes...)
		a.gram = make([][]float64, len(paths))
		for j, x := range paths {
			if len(x) != samples {
				panic("expected one second per path")
			}
			a.gram[j] = make([]float64, len(paths))
			for k := 0; k <= j; k++ {
				d := kit.Dot(x[:attack], paths[k][:attack]) / attack
				a.gram[j][k], a.gram[k][j] = d, d
			}
		}
		for j := range a.frames {
			f := &a.frames[j]
			f.mono, f.power = s.Mono[j], s.Power[j]
			if len(f.mono) != bins || len(f.power) != bins {
				panic("invalid reference frame")
			}
			f.monoScale = 1 / max(1, kit.Norm(f.mono))
			f.powerScale = 1 / max(1, kit.Norm(f.power))
			f.basis = make([]complex128, bins*len(paths))
			offset := j * hop
			for k, x := range paths {
				z := kit.RFFT(kit.Windowed(x[offset:offset+window], hann), window)
				copy(f.basis[k*bins:], z[:bins])
			}
		}
	}
	return p
}

// Compute a frame loss and add its derivative with respect to the
// unnormalized mixture. Return the log-gain derivative separately so
// that the attack normalization can be differentiated once per strike.
func (f *frame) add(w, g []float64, gain float64) (score, logGain float64) {
	var mix [bins]complex128
	copy(mix[:], f.basis[:bins])
	for j, v := range w {
		if v == 0 {
			continue
		}
		start := (j + 1) * bins
		for k, z := range f.basis[start : start+bins] {
			mix[k] += complex(v*real(z), v*imag(z))
		}
	}
	var amplitude [bins]float64
	var em, ep float64
	for k, z := range mix {
		q := gain * math.Sqrt(real(z)*real(z)+imag(z)*imag(z))
		amplitude[k] = q
		m, p := q-f.mono[k], q-f.power[k]
		em += m * m
		ep += p * p
	}
	em, ep = math.Sqrt(em), math.Sqrt(ep)
	score = em*f.monoScale + ep*f.powerScale
	var dm, dp float64
	if em > 0 {
		dm = f.monoScale / em
	}
	if ep > 0 {
		dp = f.powerScale / ep
	}
	for k, q := range amplitude {
		if q == 0 {
			continue
		} // use the zero subgradient at a silent bin
		d := (q-f.mono[k])*dm + (q-f.power[k])*dp
		logGain += q * d
		// dq/dmix = gain² mix/q, in real and imaginary coordinates.
		scale := d * gain * gain / q
		z := mix[k]
		mix[k] = complex(scale*real(z), scale*imag(z))
	}
	for j := range g {
		var sum float64
		start := (j + 1) * bins
		for k, z := range f.basis[start : start+bins] {
			sum += real(z)*real(mix[k]) + imag(z)*imag(mix[k])
		}
		g[j] += sum
	}
	return score, logGain
}

func (p panel) evaluate(w, g []float64, penalty float64) float64 {
	clear(g)
	var score float64
	for i := range p {
		a := &p[i]
		// Attack mean square = u' G u, where u is [1,w].
		mean := a.gram[0][0] + kit.Dot(w, a.gram[0][1:])
		for j, v := range w {
			row := a.gram[j+1]
			mean += v * (row[0] + kit.Dot(w, row[1:]))
		}
		if !(mean > 0) {
			return math.Inf(1)
		}
		gain := 1 / math.Sqrt(mean)
		var correction float64
		for j := range a.frames {
			e, d := a.frames[j].add(w, g, gain)
			score += e
			correction += d
		}
		// d log(gain)/dw_j = -(G u)_{j+1} / mean.
		for j := range g {
			row := a.gram[j+1]
			g[j] -= correction * (row[0] + kit.Dot(w, row[1:])) / mean
		}
	}
	scale := 1 / float64(2*frames*len(p))
	for j, v := range w {
		g[j] = scale*g[j] + 2*penalty*v
	}
	return score*scale + penalty*kit.Energy(w)
}

// Fit minimizes the mean normalized spectral distance across both views,
// all frames and all strikes, plus penalty times the sum of squared gains.
// Projected Adam handles unequal column scales. Keep the best evaluated
// feasible vector, including the initial point, without mutating inputs.
func Fit(strikes []Strike, initial []float64, limit, penalty float64, steps int) []float64 {
	return FitGenerated(len(strikes), func(i int) Strike { return strikes[i] }, initial, limit, penalty, steps)
}

// FitGenerated is Fit with lazy strikes. The caller can release each
// waveform bank after preparation when fitting a complete keyboard.
func FitGenerated(count int, strike func(int) Strike, initial []float64, limit, penalty float64, steps int) []float64 {
	if count <= 0 || steps < 0 || !(limit > 0) || !(penalty >= 0) || math.IsInf(limit, 0) || math.IsInf(penalty, 0) || !kit.Finite(initial) || kit.Peak(initial) > limit {
		panic("invalid radiation fit")
	}
	best := slices.Clone(initial)
	if len(best) == 0 || steps == 0 {
		return best
	}
	p := generate(count, len(initial), strike)
	return minimize(best, limit, steps, func(w, g []float64) float64 { return p.evaluate(w, g, penalty) })
}

func generate(count, n int, strike func(int) Strike) panel {
	p := make(panel, count)
	for j := range p {
		p[j] = prepare([]Strike{strike(j)}, n)[0]
	}
	return p
}

func minimize(best []float64, limit float64, steps int, objective func(w, g []float64) float64) []float64 {
	w := slices.Clone(best)
	g, m, v := make([]float64, len(w)), make([]float64, len(w)), make([]float64, len(w))
	minimum := math.Inf(1)
	b1, b2 := 1., 1.
	for i := 0; i <= steps; i++ {
		value := objective(w, g)
		if value < minimum {
			minimum = value
			copy(best, w)
		}
		if i == steps || !kit.Finite(g) || math.IsNaN(value) || math.IsInf(value, 0) {
			break
		}
		b1 *= .9
		b2 *= .99
		// Cosine annealing over a fixed evaluation budget.
		step := limit * .04 * (1 + math.Cos(math.Pi*float64(i)/float64(steps)))
		for j, d := range g {
			m[j] = .9*m[j] + .1*d
			v[j] = .99*v[j] + .01*d*d
			delta := step * (m[j] / (1 - b1)) / (math.Sqrt(v[j]/(1-b2)) + 1e-12)
			w[j] = kit.Clip(w[j]-delta, -limit, limit)
		}
	}
	return best
}

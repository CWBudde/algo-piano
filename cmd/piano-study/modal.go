package main

import (
	"math"
	"math/cmplx"
	"math/rand/v2"
	"sort"

	fft "github.com/cwbudde/algo-fft"
	"github.com/cwbudde/algo-piano/analysis"
)

// A modal instrument for one isolated strike. Store slowly varying complex
// amplitudes in the frame rotating at each measured resonance. Residual
// radiation is specified by band levels only, with independent random phases.
type voice struct {
	RenderNote                   int
	RequestedModes, PolesPerMode int
	TailWeight                   float64
	Seed                         uint64
	Gain                         float64
	Poles                        []pole
	Rise                         float64
	Knots                        []int
	Rate, Note, Samples, Hop     int
	Modes                        []mode
	Noise                        [][]float32
}
type mode struct {
	Index    []int
	Hz       float64
	Controls [][2]float32
}

func phasor(a float64) complex128 { return cmplx.Rect(1, a) }
func fftPlan(n int) *fft.PlanReal[float64, complex128] {
	p, e := fft.NewPlanReal64(n)
	check(e)
	return p
}

// Locate one spectral peak per harmonic. Search wider towards the sharp
// side as dispersion stretches the upper series. Restrict each search to
// its own interval so an adjacent loud partial cannot be counted twice.
func peaks(x []float64, rate, note, count int) []float64 {
	const size = 32768
	p := fftPlan(size)
	in := make([]float64, size)
	spec := make([]complex128, size/2+1)
	energy := make([]float64, len(spec))
	for _, start := range []int{0, rate / 2, rate * 2} {
		if start >= len(x) {
			continue
		}
		clear(in)
		for i, s := range x[start:min(start+size, len(x))] {
			in[i] = s * (1 - math.Cos(2*math.Pi*float64(i)/size))
		}
		check(p.Forward(spec, in))
		for j, z := range spec {
			energy[j] += cmplx.Abs(z)
		}
	}
	hz := float64(rate) / size
	f := analysis.MIDIToHz(note)
	var out []float64
	for h := 1; h <= count; h++ {
		center := float64(h) * f
		lo := max(1, int((center-.25*f)/hz)+1)
		hi := min(len(spec)-2, int((center+.75*f)/hz))
		if hi <= lo {
			break
		}
		k := lo
		for i := lo + 1; i <= hi; i++ {
			if energy[i] > energy[k] {
				k = i
			}
		}
		out = append(out, float64(k)*hz)
	}
	return out
}

func fitVoice(x []float64, rate, note, count, hop, bands int) voice {
	v := voice{RequestedModes: count, Rate: rate, Note: note, Samples: len(x), Hop: hop}
	// The Hann low pass rejects adjacent modes even on short control hops.
	radius := max(hop, int(math.Ceil(2.1*float64(rate)/analysis.MIDIToHz(note))))
	window := make([]float64, 2*radius+1)
	for i := range window {
		window[i] = (1 - math.Cos(math.Pi*float64(i)/float64(radius))) / float64(radius)
	}
	demod := make([]complex128, len(x))
	for _, f := range peaks(x, rate, note, count) {
		m := mode{Hz: f}
		step := phasor(-2 * math.Pi * f / float64(rate))
		z := complex(1., 0)
		for i, s := range x {
			demod[i] = complex(s, 0) * z
			z *= step
		}
		for t := 0; t < len(x)+hop; t += hop {
			var a complex128
			for i := max(0, t-radius); i < min(len(x), t+radius); i++ {
				a += demod[i] * complex(window[i-t+radius], 0)
			}
			m.Controls = append(m.Controls, [2]float32{float32(real(a)), float32(imag(a))})
		}
		v.Modes = append(v.Modes, m)
	}
	if bands > 0 {
		v.Noise = fitNoise(x, bands)
	}
	return v
}

// Use a fixed-width filter bank, independent of the metric's windows.
const noiseN = 2048

func fitNoise(x []float64, bands int) [][]float32 {
	p := fftPlan(noiseN)
	in := make([]float64, noiseN)
	spec := make([]complex128, noiseN/2+1)
	var frames [][]float32
	for t := 0; t < len(x)+noiseN/2; t += noiseN / 2 {
		clear(in)
		for j := range in {
			i := t + j - noiseN/2
			if i >= 0 && i < len(x) {
				in[j] = x[i] * (1 - math.Cos(2*math.Pi*float64(j)/noiseN)) * .5
			}
		}
		check(p.Forward(spec, in))
		levels := make([]float32, bands)
		for b := range levels {
			lo, hi := b*(noiseN/2)/bands, (b+1)*(noiseN/2)/bands
			var values []float64
			for _, z := range spec[lo:hi] {
				values = append(values, cmplx.Abs(z))
			}
			sort.Float64s(values)
			// Infer RMS from the lower quartile of a Rayleigh magnitude.
			// The analysis Hann window has mean square 3/8.
			levels[b] = float32(values[len(values)/4] / math.Sqrt(-math.Log(.75)*.375))
		}
		frames = append(frames, levels)
	}
	return frames
}

// Invert the floor boundaries used by fitNoise, including uneven bands.
func bandForBin(k, bands int) int { return ((k+1)*bands - 1) / (noiseN / 2) }

func (v voice) render(note int, noiseGain float64, seed uint64) []float64 {
	y := make([]float64, v.Samples)
	ratio := math.Exp2(float64(note-v.Note) / 12)
	if len(v.Poles) > 0 {
		v.ring(y, ratio)
	}
	for _, m := range v.Modes {
		f := m.Hz * ratio
		if f >= float64(v.Rate)/2 {
			continue
		}
		step := phasor(2 * math.Pi * f / float64(v.Rate))
		z := complex(1., 0)
		for j := 1; j < len(m.Controls); j++ {
			lo, hi := j-1, j
			if len(m.Index) > 0 {
				lo, hi = m.Index[j-1], m.Index[j]
			}
			width := float64((hi - lo) * v.Hop)
			a, b := m.Controls[j-1], m.Controls[j]
			re, im := float64(a[0]), float64(a[1])
			dr, di := (float64(b[0])-re)/width, (float64(b[1])-im)/width
			for i := lo * v.Hop; i < min(len(y), hi*v.Hop); i++ {
				y[i] += real(z)*re - imag(z)*im
				z *= step
				re += dr
				im += di
			}
		}
	}
	if noiseGain == 0 || len(v.Noise) == 0 {
		return y
	}
	p := fftPlan(noiseN)
	buf := make([]float64, noiseN)
	spec := make([]complex128, noiseN/2+1)
	rng := rand.New(rand.NewPCG(seed, 29))
	var win [noiseN]float64
	for j := range win {
		win[j] = math.Sin(math.Pi * float64(j) / noiseN)
	}
	scratch := make([]float32, len(v.Noise[0]))
	for frame := 0; frame*(noiseN/2) < len(y)+noiseN/2; frame++ {
		levels := v.radiation(frame, scratch)
		for k := 1; k < noiseN/2; k++ {
			scale := float64(levels[bandForBin(k, len(levels))]) * noiseGain / math.Sqrt2
			spec[k] = complex(scale*rng.NormFloat64(), scale*rng.NormFloat64())
		}
		check(p.Inverse(buf, spec))
		for j, x := range buf {
			i := (frame-1)*(noiseN/2) + j
			if i >= 0 && i < len(y) {
				y[i] += x * win[j]
			}
		}
	}
	return y
}

// Validate all array bounds and oscillator stability before replay.
func (v voice) valid() bool {
	if v.RenderNote != 0 && (v.RenderNote < 21 || v.RenderNote > 108) {
		return false
	}
	if (v.Rate != 44100 && v.Rate != 48000) || v.Note < 21 || v.Note > 108 || v.Samples < v.Rate/4 || v.Samples > 60*v.Rate || v.Hop < 32 || v.Hop > 8192 || v.Gain < 0 || v.Gain > 100 {
		return false
	}
	if len(v.Poles) > 0 && !(v.Rise > 0 && v.Rise <= .2) {
		return false
	}
	for _, p := range v.Poles {
		if p.Hz <= 0 || p.Hz >= float64(v.Rate)/2 || p.Loss < 0 || p.Release < 0 {
			return false
		}
	}
	for _, m := range v.Modes {
		last := (v.Samples + v.Hop - 1) / v.Hop
		if len(m.Index) > 0 {
			if len(m.Index) != len(m.Controls) || m.Index[0] != 0 || m.Index[len(m.Index)-1] != last {
				return false
			}
			for i, k := range m.Index {
				if i > 0 && k <= m.Index[i-1] {
					return false
				}
			}
		} else if len(m.Controls) != last+1 {
			return false
		}
		if m.Hz <= 0 || m.Hz >= float64(v.Rate)/2 {
			return false
		}
	}
	if len(v.Noise) == 0 {
		return len(v.Knots) == 0
	}
	n := (v.Samples+noiseN/2-1)/(noiseN/2) + 1
	if len(v.Knots) > 0 {
		if v.Knots[0] != 0 || v.Knots[len(v.Knots)-1] != n-1 {
			return false
		}
		for i, k := range v.Knots {
			if i > 0 && k <= v.Knots[i-1] {
				return false
			}
		}
		n = len(v.Knots)
	}
	if len(v.Noise) != n || len(v.Noise[0]) == 0 || len(v.Noise[0]) > 256 {
		return false
	}
	for _, row := range v.Noise {
		if len(row) != len(v.Noise[0]) {
			return false
		}
		for _, x := range row {
			if x < 0 || len(v.Knots) > 0 && x == 0 {
				return false
			}
		}
	}
	return true
}

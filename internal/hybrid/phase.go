package hybrid

import (
	"math"
	"math/cmplx"

	"gonum.org/v1/gonum/dsp/fourier"
)

// Four interpolation nodes at 0, 1/3, 2/3 and 1. The endpoints are the
// unmodified strikes. Only the two interior nodes require extra storage.
// The streams are linear in their initial states, so interpolating those
// states costs no extra oscillators or delay lines during playback.
type blend struct {
	middle [2]phaseNode
	power  [4][4]float64
	linear bool
	groups []group
}

type phaseNode struct {
	states [2]excitation
	attack [attackSize]float32
}

type excitation struct {
	bins  [maxBins]complex128
	modes [corrections][2]float64
}

func weights(u float64) [4]float64 {
	x := 3 * u
	return [4]float64{
		(1 - x) * (2 - x) * (3 - x) / 6,
		x * (2 - x) * (3 - x) / 2,
		x * (x - 1) * (3 - x) / 2,
		x * (x - 1) * (x - 2) / 6,
	}
}

// The Gram matrix includes the transient and both ringing layers. This
// gives the exact 200 ms power of a cubic blend without rendering at NoteOn.
func (b *blend) rms(w [4]float64) float64 {
	var sum float64
	for i, a := range w {
		for j, c := range w {
			sum += a * c * b.power[i][j]
		}
	}
	return math.Sqrt(max(sum, 1e-12))
}

func (s *stream) interpolate(side int, b *blend, w [4]float64) {
	a, c := &b.middle[0].states[side], &b.middle[1].states[side]
	endpoint := w[3*side]
	for i := range s.l.bins {
		s.bins[i] = complex(endpoint, 0)*s.bins[i] + complex(w[1], 0)*a.bins[i] + complex(w[2], 0)*c.bins[i]
	}
	for i := range s.modes {
		m := &s.modes[i]
		m.x = endpoint*m.x + w[1]*a.modes[i][0] + w[2]*c.modes[i][0]
		m.next = endpoint*m.next + w[1]*a.modes[i][1] + w[2]*c.modes[i][1]
	}
	s.attackGain = endpoint
}

const (
	phaseFFT     = 16384
	probeSamples = Rate / 2
)

func spectrum(fft *fourier.FFT, x []float64) []complex128 {
	buf := make([]float64, phaseFFT)
	copy(buf, x[:Rate/5])
	// Fade the last 50 ms, well beyond the end of the attack.
	for i := 7200; i < Rate/5; i++ {
		buf[i] *= .5 + .5*math.Cos(math.Pi*float64(i-7200)/float64(Rate/5-7200))
	}
	return fft.Coefficients(nil, buf)
}

// Estimate phase from the full strike, including the hammer. Nearby
// unison components share a rotation so their beating is preserved.
func (b *blend) prepare(fft *fourier.FFT, f0 float64, lo, hi *layer, x, y []float64) [4][]float64 {
	a, c := spectrum(fft, x), spectrum(fft, y)
	band := func(hz float64) int { return int(math.Round(hz / f0)) }
	hz := func(i int) float64 { return float64(i) * Rate / phaseFFT }
	cross := make([]complex128, band(Rate/2)+1)
	for i, z := range a {
		cross[band(hz(i))] += cmplx.Conj(z) * c[i]
	}
	signals := [4][]float64{x, nil, nil, y}
	for j := range b.middle {
		node := &b.middle[j]
		u := float64(j+1) / 3
		// Follow the shorter phase arc in each band, rotating both strikes
		// toward the same phase before mixing their magnitudes.
		rot := make([][2]complex128, len(cross))
		for i, z := range cross {
			angle := cmplx.Phase(z)
			rot[i] = [2]complex128{cmplx.Rect(1-u, u*angle), cmplx.Rect(u, (u-1)*angle)}
		}
		signal := make([]float64, len(x))
		for side, l := range []*layer{lo, hi} {
			state := &node.states[side]
			var s stream
			s.start(l, l.scale)
			s.attackGain = 0
			for i, p := range l.poles {
				z := complex(p.X, p.Y) * rot[band(p.Hz)][side]
				if i < len(l.bins) {
					state.bins[i] = z
					s.bins[i] = z
				} else {
					idx := i - len(l.bins)
					m := &s.modes[idx]
					m.x, m.next = modeStart(p, z)
					state.modes[idx] = [2]float64{m.x, m.next}
				}
			}
			for i := 0; i < len(signal); i += quantum {
				s.add(signal[i : i+quantum])
			}
		}
		// Reconstruct the rotated hammer residual against the actual streaming
		// poles. Fade into the unwindowed feedback over the last 28 ms.
		spec := make([]complex128, len(a))
		for i, v := range a {
			r := rot[band(hz(i))]
			spec[i] = v*r[0] + c[i]*r[1]
		}
		strike := fft.Sequence(nil, spec)
		for i := range node.attack {
			node.attack[i] = float32((strike[i]/phaseFFT - signal[i]) * taper(i))
			signal[i] += float64(node.attack[i])
		}
		signals[j+1] = signal
	}
	for i, p := range signals {
		for j, q := range signals[:i+1] {
			var dot float64
			for n, v := range p[:Rate/5] {
				dot += v * q[n]
			}
			b.power[i][j] = dot / float64(Rate/5)
			b.power[j][i] = b.power[i][j]
		}
	}

	// When layers have unrelated spectra, rotating their phases can make
	// a blend less even. Check the midpoint in the attack, handoff and
	// ringing portions. Keep the original blend if it already fits better.
	w := weights(.5)
	mid := make([]float64, len(x))
	for i, v := range w {
		for j, z := range signals[i] {
			mid[j] += v * z
		}
	}
	linearGain := 1 / b.rms([4]float64{.5, 0, 0, .5})
	alignedGain := 1 / b.rms(w)
	for i := range mid {
		mid[i] *= alignedGain
	}
	var total float64
	for _, span := range [][2]int{{0, 5760}, {4480, 6528}, {7200, 7200 + phaseFFT}} {
		start, end := span[0], span[1]
		change := spectralChange(fft, x[start:end], y[start:end], mid[start:end], linearGain)
		// Reject a regression of more than two percentage points in any window.
		if change > .02 {
			b.linear = true
			return signals
		}
		total += change
	}
	b.linear = total >= 0
	return signals
}

// Compare relative magnitude errors against an equal blend of the two
// endpoint magnitudes. Negative values favor phase alignment.
func spectralChange(fft *fourier.FFT, x, y, mid []float64, linearGain float64) float64 {
	buf := make([]float64, fft.Len())
	window := make([]float64, len(x))
	for i := range window {
		window[i] = 1 - math.Cos(2*math.Pi*float64(i)/float64(len(window)))
	}
	transform := func(z []float64) []complex128 {
		for i, v := range z {
			buf[i] = window[i] * v
		}
		return fft.Coefficients(nil, buf)
	}
	a, c, m := transform(x), transform(y), transform(mid)
	var power, old, newErr float64
	for i, z := range a[:fft.Len()/4] {
		target := (cmplx.Abs(z) + cmplx.Abs(c[i])) * .5
		p := target - cmplx.Abs(z+c[i])*.5*linearGain
		q := target - cmplx.Abs(m[i])
		power += target * target
		old += p * p
		newErr += q * q
	}
	return (math.Sqrt(newErr) - math.Sqrt(old)) / math.Sqrt(max(power, 1e-20))
}

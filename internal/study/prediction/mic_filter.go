package main

import (
	"math"
	"math/cmplx"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"gonum.org/v1/gonum/dsp/fourier"
	"gonum.org/v1/gonum/mat"
)

const (
	micWindow = 4096
	micBins   = micWindow / 4
	micDelay  = frames / 1000 // common 1 ms direct path, including the 2 ms fit
)

type micPair [2][]float64
type micSpectrum [2][]complex128

// Flatten the existing 22 Hann frames, retaining interchannel phase.
func micFrames(pair micPair) micSpectrum {
	return scaleSpectra(pair, false)
}

// For microphones, normalize the pair to squared norm two. For board
// outputs normalize the mean to norm one as before, giving its moment
// exactly the same gain. A vanishing moment must remain silent.
func scaleSpectra(pair micPair, board bool) micSpectrum {
	var s micSpectrum
	var energy float64
	for c, x := range pair {
		if x == nil {
			continue
		}
		for i := 0; i+micWindow <= frames; i += micWindow / 2 {
			z := kit.RFFT(kit.Windowed(x[i:i+micWindow], kit.Hann(micWindow)), micWindow)[:micBins]
			z[0] = 0
			if !board || c == 0 {
				for _, a := range z {
					energy += real(a)*real(a) + imag(a)*imag(a)
				}
			}
			s[c] = append(s[c], z...)
		}
	}
	kit.Assert(energy > 0 && !math.IsInf(energy, 0), "invalid microphone pair")
	if !board {
		energy /= 2
	}
	for _, z := range s {
		for i := range z {
			z[i] /= complex(math.Sqrt(energy), 0)
		}
	}
	return s
}

// Unknown absolute phase per time-frequency cell. The optimal common
// rotation preserves the L:R complex ratio. Both spectra have norm sqrt(2).
func micError(a, b micSpectrum) float64 {
	var dot float64
	for i, l := range a[0] {
		dot += cmplx.Abs(cmplx.Conj(l)*b[0][i] + cmplx.Conj(a[1][i])*b[1][i])
	}
	return math.Sqrt(max(0, 2-dot))
}

type micTraining struct {
	key, velocity int
	x             micSpectrum
	ref           micSpectrum
}

func micExample(key, v int, x []float64, ref micSpectrum) micTraining {
	return micTraining{key, v, scaleSpectra(micPair{x, nil}, true), ref}
}

// Only the other velocities are eligible. With skip != 0 the filter
// must also generalize across keys, conditional on the frozen mechanics.
func micSplit(all []micTraining, held, skip int) []micTraining {
	var train []micTraining
	for _, e := range all {
		if e.velocity != held && e.key != skip {
			train = append(train, e)
		}
	}
	return train
}

func micIdentity(taps int) micPair {
	var pair micPair
	for c := range pair {
		pair[c] = make([]float64, taps)
		pair[c][micDelay] = 1
	}
	return pair
}

func fitMicPair(train []micTraining, ms int) (micPair, float64) {
	h, err := fitMicMatrix(train, ms, 1)
	return h[0], err
}

// Each entry contains both microphone paths from one board output.
type micMatrix []micPair

func (h micMatrix) predict(mean, moment []float64) micPair {
	out := h[0].filter(mean)
	if len(h) == 2 {
		extra := h[1].filter(moment)
		for c := range out {
			for i, v := range extra[c] {
				out[c][i] += v
			}
		}
	}
	return out
}

// The normal equations have one Toeplitz block per pair of inputs.
// Cross-correlations are directional, so preserve the sign of i-j.
func micGram(train []micTraining, n, inputs int, fft *fourier.FFT) (*mat.Cholesky, float64) {
	gram := mat.NewSymDense(n*inputs, nil)
	var ridge float64
	for u := range inputs {
		for v := 0; v <= u; v++ {
			power := make([]complex128, micWindow/2+1)
			for _, e := range train {
				for i, x := range e.x[u] {
					power[i%micBins] += cmplx.Conj(x) * e.x[v][i]
				}
			}
			// Sequence sums both frequency halves, with no division by window size.
			ac := fft.Sequence(nil, power)
			if u == 0 {
				ridge = .5 * ac[0]
			}
			for i := range n {
				for j := range n {
					if u == v && j > i {
						break
					}
					gram.SetSym(u*n+i, v*n+j, ac[(i-j+micWindow)%micWindow])
				}
				if u == v {
					t := float64(i-micDelay) / (frames * .005)
					gram.SetSym(u*n+i, u*n+i, ac[0]+ridge*(1+t*t))
				}
			}
		}
	}
	var factor mat.Cholesky
	kit.Assert(factor.Factorize(gram), "singular microphone regression")
	return &factor, ridge
}

// Alternate common phase updates and real FIR solves. Keep the same
// identity prior for the mean, zero for the additional radiation path.
func fitMicMatrix(train []micTraining, ms, inputs int) (micMatrix, float64) {
	n := max(2, ms) * frames / 1000
	h := make(micMatrix, inputs)
	h[0] = micIdentity(n)
	if inputs == 2 {
		h[1] = micPair{make([]float64, n), make([]float64, n)}
	}
	fft := fourier.NewFFT(micWindow)
	factor, ridge := micGram(train, n, inputs, fft)
	steps := 10
	if ms == 0 {
		steps = 0
	}
	for step := 0; ; step++ {
		H := make([]micSpectrum, inputs)
		rhs := make([]micSpectrum, inputs)
		for u := range h {
			for c := range h[u] {
				H[u][c] = kit.RFFT(h[u][c], micWindow)
				rhs[u][c] = make([]complex128, micWindow/2+1)
			}
		}
		var cost float64
		for _, e := range train {
			for i, x := range e.x[0] {
				j := i % micBins
				l, r := e.ref[0][i], e.ref[1][i]
				a, b := H[0][0][j]*x, H[0][1][j]*x
				if inputs == 2 {
					a += H[1][0][j] * e.x[1][i]
					b += H[1][1][j] * e.x[1][i]
				}
				cross := cmplx.Conj(l)*a + cmplx.Conj(r)*b
				m := cmplx.Abs(cross)
				if m != 0 {
					rot := cross / complex(m, 0)
					for u := range h {
						k := cmplx.Conj(e.x[u][i]) * rot
						rhs[u][0][j] += l * k
						rhs[u][1][j] += r * k
					}
				}
				cost += real(a*cmplx.Conj(a)+b*cmplx.Conj(b)) - 2*m
			}
		}
		if step == steps {
			return h, math.Sqrt(max(0, 1+cost/(2*float64(len(train)))))
		}
		for c := range h[0] {
			y := make([]float64, n*inputs)
			for u := range h {
				copy(y[u*n:], fft.Sequence(nil, rhs[u][c])[:n])
			}
			y[micDelay] += ridge
			var taps mat.VecDense
			kit.Check(factor.SolveVecTo(&taps, mat.NewVecDense(len(y), y)))
			for u := range h {
				copy(h[u][c], taps.RawVector().Data[u*n:])
			}
		}
	}
}

// Score linear convolution in the time domain, compensating only the
// known common delay. Keep the extra source samples needed at the end.
func (h micPair) filter(x []float64) micPair {
	const size = 65536
	fft := fourier.NewFFT(size)
	kit.Assert(len(x) >= frames+micDelay && frames+micDelay+len(h[0])-1 <= size, "invalid FIR input")
	z := kit.RFFT(x[:frames+micDelay], size)
	var out micPair
	for c, taps := range h {
		y := kit.RFFT(taps, size)
		for j := range y {
			y[j] *= z[j] / size
		}
		out[c] = fft.Sequence(nil, y)[micDelay : frames+micDelay]
	}
	return out
}

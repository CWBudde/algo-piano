package struck

import (
	"cmp"
	"math"
	"math/cmplx"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"gonum.org/v1/gonum/mat"
)

// One 50 ms control grid, with two real values per complex coefficient.
// Each track stores one more scalar for its carrier or base pole index.
const etiTrackHop = sr / 20

// Rank residual peaks by accumulated narrow-band amplitude above nearby
// background, so a sustained partial can outrank a short burst. Carrier
// selection uses the same search for every key and rank.
func etiTrackCarriers(residual []float64, modes []gapMode) []float64 {
	const n = 16384
	const binHz = float64(sr) / n
	const frame = sr / 4
	fft := etiPowerWindow(frame, n)
	type peak struct {
		hz, score float64
		hits      int
	}
	peaks := make([]peak, n/4)
	for len(residual) >= frame {
		p := fft(residual)
		for j := int(math.Ceil(300 / binHz)); j < len(peaks); j++ {
			center := kit.Mean(p[j-2 : j+3])
			side := (kit.Mean(p[j-14:j-6]) + kit.Mean(p[j+7:j+15])) / 2
			if center > 4*side && center > 1e-14 {
				peaks[j].hits++
				peaks[j].score += math.Sqrt(center - 4*side)
				peaks[j].hz = float64(j) * binHz
			}
		}
		residual = residual[frame/2:]
	}
	slices.SortStableFunc(peaks, func(a, b peak) int { return cmp.Compare(b.score, a.score) })
	var carriers []float64
	for _, p := range peaks {
		if p.hits < 3 {
			continue
		}
		// Prefer a nearby fitted frequency when present. New residual
		// components need not coincide with a pole in the base.
		hz, dist := p.hz, binHz
		for _, m := range modes {
			if d := math.Abs(m.hz - p.hz); d < dist {
				hz, dist = m.hz, d
			}
		}
		if slices.ContainsFunc(carriers, func(f float64) bool { return math.Abs(f-hz) < float64(sr)/etiTrackHop }) {
			continue
		}
		carriers = append(carriers, hz)
		if len(carriers) == 12 {
			break
		}
	}
	return carriers
}

// Cubic B-spline interpolation keeps phase and level continuous across
// knots, including at a phase wrap. The first 20 ms smoothly introduce
// the correction after the original opening.
func etiTrackBasis(i int) [4]float64 {
	t := float64(i%etiTrackHop) / etiTrackHop
	u := 1 - t
	scale := 1. / 6
	if i < sr/50 {
		scale *= .5 - .5*math.Cos(math.Pi*float64(i)/(sr/50))
	}
	return [4]float64{scale * u * u * u, scale * (4 - 6*t*t + 3*t*t*t), scale * (4 - 6*u*u + 3*u*u*u), scale * t * t * t}
}

// Project the real residual onto the complex envelope basis. At carriers
// above 300 Hz there are at least 15 cycles per knot, so the double-
// frequency terms are small. Approximate the quadrature Gram matrices
// by half the spline Gram matrix and share one solve across carriers.
func etiTrackGram(length int) *mat.Cholesky {
	count := (length+etiTrackHop-1)/etiTrackHop + 3
	gram := mat.NewSymDense(count, nil)
	for i := range length {
		w := etiTrackBasis(i)
		j := i / etiTrackHop
		for a, v := range w {
			for b, u := range w[:a+1] {
				gram.SetSym(j+a, j+b, gram.At(j+a, j+b)+.5*v*u)
			}
		}
	}
	var chol mat.Cholesky
	kit.Assert(chol.Factorize(gram), "singular track basis")
	return &chol
}

func etiTrackFit(residual []float64, hz float64, gram *mat.Cholesky) []complex128 {
	count := gram.SymmetricDim()
	rhs := make([]float64, 2*count)
	step := cmplx.Rect(1, 2*math.Pi*hz/sr)
	z := complex(1., 0)
	for i, y := range residual {
		a := complex(y, 0) * cmplx.Conj(z)
		for j, w := range etiTrackBasis(i) {
			k := 2 * (i/etiTrackHop + j)
			rhs[k] += w * real(a)
			rhs[k+1] += w * imag(a)
		}
		z *= step
	}
	var solution mat.Dense
	kit.Check(gram.SolveTo(&solution, mat.NewDense(count, 2, rhs)))
	knots := make([]complex128, count)
	for i := range knots {
		knots[i] = complex(solution.At(i, 0), solution.At(i, 1))
	}
	return knots
}

// Instantaneous frequency follows the envelope's phase derivative and
// damping follows its log-magnitude derivative. Use one uninterrupted
// oscillator, with no phase reset or audio sample storage at the knots.
func etiTrackRender(buf []float64, hz float64, knots []complex128) {
	step := cmplx.Rect(1, 2*math.Pi*hz/sr)
	z := complex(1., 0)
	for i := range buf {
		var a complex128
		for j, w := range etiTrackBasis(i) {
			a += complex(w, 0) * knots[i/etiTrackHop+j]
		}
		buf[i] = real(a * z)
		z *= step
	}
}

func etiDynamicTrack(x, base []float64, modes []gapMode) (out []float64, params int, ops int) {
	kit.Assert(len(x) == 6*sr && len(base) == len(x), "expected six-second strike and base")
	out = slices.Clone(base)
	residual := kit.Sub(x[opening:], base[opening:])
	carriers := etiTrackCarriers(residual, modes)
	if len(carriers) == 0 {
		return out, 0, 0
	}
	gram := etiTrackGram(len(residual))
	buf := make([]float64, len(residual))
	for _, hz := range carriers {
		knots := etiTrackFit(residual, hz, gram)
		etiTrackRender(buf, hz, knots)
		// Accept a track only if it reduces exact waveform error.
		if 2*kit.Dot(buf, residual) <= kit.Energy(buf) {
			continue
		}
		for i, v := range buf {
			out[opening+i] += v
			residual[i] -= v
		}
		params += 1 + 2*len(knots)
		ops += len(residual)
	}
	return out, params, ops
}

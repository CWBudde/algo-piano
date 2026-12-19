package struck

import (
	"math"
	"math/cmplx"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"gonum.org/v1/gonum/mat"
)

// Estimate the common deviation from equal temperament. Phase increments
// between overlapping 150 ms Hann windows give six estimates of the same
// fundamental. Weight by the product of adjacent amplitudes to suppress
// estimates across a beat null. Pin the ends to the nearest full window.
func etiHarmonicPitch(x []float64, nominal float64) []float64 {
	const hop = sr / 20
	window := kit.Hann(3 * hop)
	pitch := make([]float64, len(x)/hop+1)
	weight := make([]float64, len(pitch))
	for h := 1; h <= 6; h++ {
		step := cmplx.Rect(1, -2*math.Pi*nominal*float64(h)/sr)
		var prev complex128
		for start := 0; start+len(window) <= len(x); start += hop {
			z := cmplx.Rect(1, -2*math.Pi*nominal*float64(h*start)/sr)
			var a complex128
			for i, w := range window {
				a += complex(x[start+i]*w, 0) * z
				z *= step
			}
			cross := a * cmplx.Conj(prev)
			delta := cmplx.Phase(cross) * sr / (2 * math.Pi * float64(h*hop))
			if math.Abs(delta) < .03*nominal {
				j := start/hop + 1
				power := cmplx.Abs(cross)
				pitch[j] += power * delta
				weight[j] += power
			}
			prev = a
		}
	}
	for i := range pitch {
		if weight[i] > 1e-10 {
			pitch[i] /= weight[i]
		} else {
			pitch[i] = 0
		}
		pitch[i] += nominal
	}
	last := len(pitch) - 3
	pitch[0], pitch[1] = pitch[2], pitch[2]
	pitch[last+1], pitch[last+2] = pitch[last], pitch[last]
	return pitch
}

// Integrate a linearly interpolated common pitch without phase resets.
// The h-th pickup oscillator is the h-th power of this unit phasor.
func etiHarmonicCarrier(pitch []float64) []complex128 {
	const hop = sr / 20
	out := make([]complex128, (len(pitch)-1)*hop)
	phase := 0.
	for i := range out {
		j := i / hop
		hz := pitch[j] + (pitch[j+1]-pitch[j])*float64(i%hop)/hop
		out[i] = cmplx.Rect(1, phase)
		phase += 2 * math.Pi * hz / sr
	}
	return out
}

// Complex cubic envelopes share a banded normal matrix. The sustained
// partials use 25 ms knots. A separate set of short attack resonances
// uses faster controls and fades to zero before the sustain.
type etiHarmonicGrid struct {
	hop     int
	weights [][4]float64
	gram    mat.Cholesky
}

func etiNewHarmonicGrid(n, hop int, attack bool) *etiHarmonicGrid {
	g := &etiHarmonicGrid{hop: hop, weights: make([][4]float64, n)}
	count := (n+hop-1)/hop + 3
	gram := mat.NewSymDense(count, nil)
	for i := range n {
		t := float64(i%hop) / float64(hop)
		u := 1 - t
		rise := min(1., float64(i)/12)
		if attack {
			rise = min(rise, float64(n-1-i)/float64(2*hop))
		}
		gain := (1 - math.Cos(math.Pi*rise)) / 12
		w := [4]float64{gain * u * u * u, gain * (4 - 6*t*t + 3*t*t*t), gain * (4 - 6*u*u + 3*u*u*u), gain * t * t * t}
		g.weights[i] = w
		j := i / hop
		for a, v := range w {
			for b, s := range w[:a+1] {
				gram.SetSym(j+a, j+b, gram.At(j+a, j+b)+.5*v*s)
			}
		}
	}
	for i := range count {
		gram.SetSym(i, i, gram.At(i, i)+.001)
	}
	kit.Assert(g.gram.Factorize(gram), "invalid harmonic envelope basis")
	return g
}

// As in etiTrackFit use half-power quadratures. A final scalar projection
// compensates for imperfect orthogonality at low pitches and boundaries.
func (g *etiHarmonicGrid) project(residual []float64, carrier []complex128, buf []float64, minEnergy float64) bool {
	return g.accumulate(residual, carrier, buf, minEnergy, nil)
}

func (g *etiHarmonicGrid) accumulate(residual []float64, carrier []complex128, buf []float64, minEnergy float64, dst []float64) bool {
	count := g.gram.SymmetricDim()
	rhs := make([]float64, 2*count)
	for i, y := range residual {
		a := complex(y, 0) * cmplx.Conj(carrier[i])
		for k, w := range g.weights[i] {
			j := 2 * (i/g.hop + k)
			rhs[j] += w * real(a)
			rhs[j+1] += w * imag(a)
		}
	}
	var sol mat.Dense
	kit.Check(g.gram.SolveTo(&sol, mat.NewDense(count, 2, rhs)))
	knots := sol.RawMatrix().Data
	for i, z := range carrier {
		var envelope complex128
		for k, w := range g.weights[i] {
			j := 2 * (i/g.hop + k)
			envelope += complex(w*knots[j], w*knots[j+1])
		}
		buf[i] = real(envelope * z)
	}
	e, d := kit.Energy(buf), kit.Dot(buf, residual)
	if e == 0 || d*d <= minEnergy*e {
		return false
	}
	scale := d / e
	for i := range dst {
		dst[i] += scale * knots[i]
	}
	for i, y := range buf {
		residual[i] -= scale * y
	}
	return true
}

// Select attack carriers by residual power. Only their frequencies and
// short complex envelopes are model parameters. No FFT frames are replayed.
func etiHarmonicAttack(residual []float64) (params, updates int) {
	const hop = sr / 160
	const n = 24 * hop
	const fftSize = 2048
	r := residual[:n]
	grid := etiNewHarmonicGrid(n, hop, true)
	power := etiPowerWindow(2*hop, fftSize)
	buf := make([]float64, n)
	carrier := make([]complex128, n)
	var used []int
	threshold := kit.Energy(r) * 1e-7
	for range 32 {
		var score [fftSize / 4]float64
		for start := 0; start+2*hop <= n; start += hop {
			for j, p := range power(r[start:])[:len(score)] {
				score[j] += p
			}
		}
		for _, j := range used {
			clear(score[max(0, j-4):min(len(score), j+5)])
		}
		best := 5
		for j := 6; j < len(score); j++ {
			if score[j] > score[best] {
				best = j
			}
		}
		if score[best] == 0 {
			break
		}
		used = append(used, best)
		step := cmplx.Rect(1, 2*math.Pi*float64(best)/fftSize)
		z := complex(1., 0)
		for i := range carrier {
			carrier[i] = z
			z *= step
		}
		if grid.project(r, carrier, buf, threshold) {
			params += 1 + 2*grid.gram.SymmetricDim()
			updates += n
		}
	}
	return params, updates
}

// H retains a small independent modal foundation for nonharmonic motion.
// Fit moving harmonic envelopes to its remaining error, then off-harmonic
// resonances and an independent 150 ms strike. All stages use the target.
func etiNovelHarmonic(x []float64, key int, modes []gapMode) (out []float64, params int, updates int) {
	kit.Assert(len(x) == 6*sr, "expected six-second strike")
	n := len(x)
	nominal := kit.PitchHz(key)
	pitch := etiHarmonicPitch(x, nominal)
	fundamental := etiHarmonicCarrier(pitch)
	params = 4*len(modes) + len(pitch)
	updates = n * (len(modes) + 1)
	residual := kit.Sub(x, gapRender(modes, n, false))
	grid := etiNewHarmonicGrid(n, sr/40, false)
	buf := make([]float64, n)
	carrier := make([]complex128, n)
	threshold := kit.Energy(x) * 1e-9
	active := make([]bool, min(48, int(3600/nominal)))
	// Corrections on the second sweep add to the same spline coefficients.
	for range 2 {
		for h := range active {
			for i, z := range fundamental {
				if h == 0 {
					carrier[i] = z
				} else {
					carrier[i] *= z
				}
			}
			if grid.project(residual, carrier, buf, threshold) && !active[h] {
				active[h] = true
				params += 1 + 2*grid.gram.SymmetricDim()
				updates += n
			}
		}
	}
	out, p, u := etiDynamicTrack(x, kit.Sub(x, residual), modes)
	params += p
	updates += u
	residual = kit.Sub(x, out)
	p, u = etiHarmonicAttack(residual)
	return kit.Sub(x, residual), params + p, updates + u
}

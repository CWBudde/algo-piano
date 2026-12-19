package struck

import (
	"math"
	"math/cmplx"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"gonum.org/v1/gonum/mat"
)

// Infer a dimensionless tine displacement q by integrating the slow
// fundamental cluster as a velocity observation. The complex integral
// has no arbitrary DC offset and retains beating between nearby modes.
// Neither the broadband attack nor the DI overtones drive the pickup.
func etiPTine(modes []gapMode, f0 float64, n int) (q, v []float64, order, count int) {
	q, v = make([]float64, n), make([]float64, n)
	high := 0.
	for _, m := range modes {
		if math.Abs(m.hz-f0) > .2*f0 || m.rate > 5 || m.z == 0 {
			continue
		}
		count++
		high = max(high, m.hz)
		pole := complex(-m.rate, 2*math.Pi*m.hz)
		step := cmplx.Exp(pole / sr)
		integral := complex(2*math.Pi*f0, 0) / pole
		z := m.z
		for i := range q {
			q[i] += real(z * integral)
			v[i] += real(z)
			z *= step
		}
	}
	peak := kit.Peak(q)
	if peak < 1e-10 {
		return nil, nil, 0, 0
	}
	for i := range q {
		q[i] /= peak
		v[i] /= peak // v = q' / (2 pi f0)
	}
	// A degree-k polynomial of these damped sinusoids contains sums
	// and differences no higher than k*high. Reserve an octave below
	// Nyquist for the subsequent onset window and decay sidebands.
	order = min(18, int((sr/4)/high))
	return q, v, order, count
}

// Flux is a polynomial in position. Differentiating T_k(q)/k induces
// voltage v*U_{k-1}(q), up to a common scale. Even and odd orders allow
// off-axis voicing. A second flux path through a one-pole load gives a
// low-dimensional phase response. Both paths are empirical: a single
// DI strike cannot identify the physical gap or the coil impedance.
func etiPVoltage(b []float64, q, v, alpha float64) {
	n := len(b) / 2
	prev, curr := 0., v
	for k := range n {
		b[k] = curr
		b[n+k] += alpha * (curr - b[n+k])
		prev, curr = curr, 2*q*curr-prev
	}
}

// Fit both flux curves before projecting the remaining detail onto
// the fixed modes. Accumulate normal equations without an audio-sized
// design matrix. A small ridge stabilizes weakly excited orders.
func etiPFit(x, q, v []float64, f0 float64, order int) []float64 {
	alpha := 1 - math.Exp(-2*math.Pi*4*f0/sr)
	size := 2 * order
	rise := gapRender([]gapMode{{z: 1}}, 768, false)
	b := make([]float64, size)
	g := make([]float64, size*size)
	rhs := make([]float64, size)
	for i, y := range x {
		etiPVoltage(b, q[i], v[i], alpha)
		w := 1.
		if i < len(rise) {
			w = rise[i]
		}
		for j, a := range b {
			rhs[j] += w * a * y
			row := g[j*size : (j+1)*size]
			for k := j; k < size; k++ {
				row[k] += w * w * a * b[k]
			}
		}
	}
	for j := range size {
		g[j*size+j] += 1e-6 * float64(len(x))
	}
	var chol mat.Cholesky
	kit.Assert(chol.Factorize(mat.NewSymDense(size, g)), "singular pickup basis")
	var coeff mat.VecDense
	kit.Check(chol.SolveVecTo(&coeff, mat.NewVecDense(size, rhs)))
	clear(b)
	out := make([]float64, len(x))
	for i := range out {
		etiPVoltage(b, q[i], v[i], alpha)
		out[i] = kit.Dot(b, coeff.RawVector().Data)
		if i < len(rise) {
			out[i] *= rise[i]
		}
	}
	return out
}

// etiNovelPickup is a per-strike reconstruction. It counts every base
// pole, each selected tine index and complex excitation, both pickup
// curves and the D corrections. Updates count oscillator samples only,
// excluding polynomial evaluation and the load filter.
func etiNovelPickup(x []float64, key int, modes []gapMode) (out []float64, params int, updates int) {
	kit.Assert(len(x) == 6*sr, "expected six-second strike")
	f0 := kit.PitchHz(key)
	q, v, order, count := etiPTine(modes, f0, len(x))
	params, updates = 4*len(modes), len(modes)*len(x)
	detail := modes
	if order >= 2 {
		params += 3*count + 2*order
		updates += count * len(x)
		gram := etiGram(modes, len(x))
		// A nearby inharmonic pole can bias the nonlinear curve. Repeat
		// once with the recovered modal detail removed from the target.
		target := x
		for range 2 {
			out = etiPFit(target, q, v, f0, order)
			residual := kit.Sub(x, out)
			level := kit.RMS(residual[:opening])
			if level < 1e-12 {
				break
			}
			// etiProject normalizes by opening RMS. Restore the residual
			// scale so the pickup and detail add in the original units.
			detail = etiProject(gram, modes, residual)
			for i := range detail {
				detail[i].z *= complex(level, 0)
			}
			audio := gapRender(detail, len(x), false)
			target = kit.Sub(x, audio)
			for i, a := range audio {
				out[i] += a
			}
		}
	} else {
		out = gapRender(modes, len(x), false)
	}
	tracked, pt, ut := etiDynamicTrack(x, out, detail)
	out, pa, ua := etiDynamicAttack(x, tracked, detail)
	return out, params + pt + pa, updates + ut + ua
}

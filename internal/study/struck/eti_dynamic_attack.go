package struck

import (
	"math"
	"math/cmplx"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// etiDynamicAttack fits the residual with a separate real excitation on
// selected existing oscillators. Each retains the fitted frequency, phase
// and decay. The correction recedes as the original 16 ms onset comes in.
func etiDynamicAttack(x, base []float64, modes []gapMode) (out []float64, params int, ops int) {
	kit.Assert(len(x) == len(base), "attack target and base lengths differ")
	out = slices.Clone(base)
	const maxModes = 96
	n := min(len(x), 768)
	window := gapRender([]gapMode{{z: 1}}, n, false)
	residual := make([]float64, n)
	for i := range window {
		// Avoid an initial step while admitting the first millisecond.
		window[i] = (1 - window[i]) * (.5 - .5*math.Cos(math.Pi*min(1, float64(i)/12)))
		residual[i] = x[i] - base[i]
	}
	energy := kit.Dot(residual, residual)
	if energy == 0 {
		return out, 0, 0
	}
	var atoms [][]float64
	for _, m := range modes {
		if m.z == 0 {
			continue
		}
		v := make([]float64, n)
		z := m.z / complex(cmplx.Abs(m.z), 0)
		step := cmplx.Rect(math.Exp(-m.rate/sr), 2*math.Pi*m.hz/sr)
		for i, w := range window {
			v[i] = w * real(z)
			z *= step
		}
		if norm := kit.Norm(v); norm > 0 {
			for i := range v {
				v[i] /= norm
			}
			atoms = append(atoms, v)
		}
	}
	// Orthogonal matching pursuit. Projection onto the orthonormal span
	// yields the waveform of a joint least-squares fit to the selected
	// oscillators, without forming a nearly singular normal matrix.
	var basis [][]float64
	for len(basis) < maxModes && len(atoms) > 0 {
		best, index := 0., 0
		for i, v := range atoms {
			if score := math.Abs(kit.Dot(residual, v)); score > best {
				best, index = score, i
			}
		}
		if best*best < energy*1e-10 {
			break
		}
		q := atoms[index]
		atoms[index] = atoms[len(atoms)-1]
		atoms = atoms[:len(atoms)-1]
		for _, prev := range basis {
			d := kit.Dot(q, prev)
			for i := range q {
				q[i] -= d * prev[i]
			}
		}
		norm := kit.Norm(q)
		if norm < 1e-4 {
			continue
		}
		for i := range q {
			q[i] /= norm
		}
		gain := kit.Dot(residual, q)
		for i, v := range q {
			out[i] += gain * v
			residual[i] -= gain * v
		}
		basis = append(basis, q)
	}
	// One mode index and one gain per selected oscillator. Count synthesis
	// updates only, excluding the offline search and projection.
	return out, 2 * len(basis), n * len(basis)
}

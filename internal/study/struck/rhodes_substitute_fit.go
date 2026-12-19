package struck

import (
	"math"
	"math/cmplx"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"gonum.org/v1/gonum/dsp/fourier"
)

// Magnitude error with an analytic adjoint. The phase-sensitive
// opening term is used only when estimating the initial quadratures.
func subObjective(ref []float64, phase bool) func([]float64, []float64) float64 {
	const n = 4096
	fft := fourier.NewFFT(n)
	w := kit.Hann(n)
	x := make([]float64, n)
	z := make([]complex128, n/2+1)
	spectrum := func(y []float64) {
		for i, v := range w {
			x[i] = v * y[i]
		}
		fft.Coefficients(z, x)
	}
	target := kit.Scaled(ref, 1/kit.RMS(ref[:opening]))
	var mags []float64
	for y := target; len(y) >= n; y = y[n/2:] {
		spectrum(y)
		for _, v := range z[:n/4] {
			mags = append(mags, cmplx.Abs(v))
		}
	}
	norm := kit.Energy(mags)
	return func(y, grad []float64) float64 {
		clear(grad)
		level := kit.RMS(y[:opening])
		if !(level > 1e-14) {
			return math.Inf(1)
		}
		inv := 1 / level
		loss := 0.
		ix := 0
		for j := 0; j+n <= len(y); j += n / 2 {
			spectrum(y[j:])
			for i, v := range z[:n/4] {
				a := cmplx.Abs(v)
				e := a*inv - mags[ix]
				ix++
				loss += e * e
				z[i] = v * complex(e/(norm*max(a, 1e-20)), 0)
			}
			z[0] *= 2
			clear(z[n/4:])
			fft.Sequence(x, z)
			for i, v := range x {
				grad[j+i] += w[i] * v
			}
		}
		loss /= norm
		if phase {
			for i, v := range target[:opening] {
				e := inv*y[i] - v
				loss += .35 * e * e / opening
				grad[i] += .7 * e / opening
			}
		}
		proj := kit.Dot(y, grad) * inv * inv / opening
		for i := range opening {
			grad[i] -= y[i] * proj
		}
		for i := range grad {
			grad[i] *= inv
		}
		return loss
	}
}

// Inverse-distance field in clearance units, with the same four
// substeps and flux difference as orbitField.pickup. Store its
// two bidiagonal derivatives for the reverse pass.
func subFlux(x, y, left, right []float64, offset float64) {
	prev, old := 1/(1+offset*offset), 0.
	for i, v := range x {
		a, b, s := 0., 0., 0.
		for j := 1; j <= 4; j++ {
			t := float64(j) / 4
			u := offset + old + t*(v-old)
			f := 1 / (1 + u*u)
			s += .25 * f
			d := -.5 * u * f * f
			a += (1 - t) * d
			b += t * d
		}
		y[i], left[i], right[i] = s-prev, a, b
		prev, old = s, v
	}
}

func subAdjoint(g, left, right []float64) {
	for i := range g {
		if i+1 < len(g) {
			g[i] -= g[i+1]
		}
	}
	for i := range g {
		g[i] *= right[i]
		if i+1 < len(g) {
			g[i] += g[i+1] * left[i+1]
		}
	}
}

// Retain the best evaluated point, including the unmodified input.
func subSearch(dim, steps int, step float64, eval func([]float64, []float64) float64) []float64 {
	p, g := make([]float64, dim), make([]float64, dim)
	m, v := make([]float64, dim), make([]float64, dim)
	best, loss := slices.Clone(p), math.Inf(1)
	for it := 0; it <= steps; it++ {
		clear(g)
		score := eval(p, g)
		if score < loss {
			copy(best, p)
			loss = score
		}
		rate := step * (1 - .9*float64(it)/float64(steps))
		for i, d := range g {
			m[i] = .9*m[i] + .1*d
			v[i] = .99*v[i] + .01*d*d
			p[i] -= rate * m[i] / (math.Sqrt(v[i]) + 1e-10)
			p[i] = max(-1.5, min(1.5, p[i]))
		}
	}
	return best
}

// Only use existing static pickup controls. Keep the mechanical
// displacement, axial scale and offset fixed. Width integrates across
// three points of the face and focus controls flux concentration.
func subPickup(x, ref []float64, offset float64) ([]float64, orbitField) {
	score := subObjective(ref[:pilotLength], false)
	field := orbitField{Gap: 1, Offset: offset}
	best := math.Inf(1)
	y, g := make([]float64, pilotLength), make([]float64, pilotLength)
	for _, width := range []float64{0, .125, .25, .375, .5} {
		for _, focus := range []float64{0, .2, .4, .6, .8} {
			p := orbitField{Gap: 1, Offset: offset, Width: width, Focus: focus}
			p.pickup(y, x[:pilotLength], x[:pilotLength], 1, 4)
			if v := score(y, g); v < best {
				best, field = v, p
			}
		}
	}
	out := make([]float64, len(x))
	field.pickup(out, x, x, 1, 4)
	return out, field
}

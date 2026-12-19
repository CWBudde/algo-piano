package struck

import (
	"math"
	"math/cmplx"
)

// Real inner product of two analytic modal sums over the six-second
// study window, before the common onset ramp. Include cross terms so
// that cancellation and beating within a harmonic affect its level.
func etiInner(x, y []gapMode) float64 {
	return etiWindowInner(x, y, 6)
}

func etiWindowInner(x, y []gapMode, seconds float64) float64 {
	return real(etiWindowProduct(x, y, seconds))
}

func etiWindowProduct(x, y []gapMode, seconds float64) complex128 {
	var sum complex128
	for _, a := range x {
		for _, b := range y {
			w := complex(-a.rate-b.rate, 2*math.Pi*(a.hz-b.hz)) * complex(seconds, 0)
			mean := complex(1., 0)
			if cmplx.Abs(w) > 1e-8 {
				mean = (cmplx.Exp(w) - 1) / w
			}
			sum += a.z * cmplx.Conj(b.z) * mean
		}
	}
	return sum
}

type etiCoherence struct {
	etiAlignment
	// Only groups that fail the coherence check need replacement.
	fallback map[int][2]float64
}

func (a etiAlignment) coherence() etiCoherence {
	c := etiCoherence{a, make(map[int][2]float64)}
	groups := make(map[int][]int)
	for i, m := range a.lo {
		groups[m.harmonic] = append(groups[m.harmonic], i)
	}
	for h, ids := range groups {
		var lo, hi []gapMode
		for _, i := range ids {
			lo = append(lo, a.lo[i])
			hi = append(hi, a.hi[i])
		}
		left, right := math.Sqrt(max(0, etiInner(lo, lo))), math.Sqrt(max(0, etiInner(hi, hi)))
		// A silent anchor already fades linearly in the aligned blend.
		if left == 0 || right == 0 {
			continue
		}
		for i, m := range hi {
			hi[i].z *= cmplx.Rect(1, 2*math.Pi*m.hz*a.delay+a.residual[h])
		}
		aligned := math.Sqrt(max(0, etiInner(hi, hi)))
		if aligned == 0 || etiInner(lo, hi) < .95*left*aligned {
			c.fallback[h] = [2]float64{left, right}
		}
	}
	return c
}

func (c etiCoherence) interpolate(t float64) []gapMode {
	out := c.blend(t, true)
	if t == 0 || t == 1 {
		return out
	}
	for i, m := range out {
		levels, ok := c.fallback[m.harmonic]
		if !ok {
			continue
		}
		z, level := c.lo[i].z, levels[0]
		if t >= .5 {
			z, level = c.hi[i].z, levels[1]
		}
		// One real gain preserves the entire cluster's relative phases.
		out[i].z = z * complex(((1-t)*levels[0]+t*levels[1])/level, 0)
	}
	return out
}

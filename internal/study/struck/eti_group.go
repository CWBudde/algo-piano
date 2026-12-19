package struck

import (
	"math"
	"math/cmplx"
	"slices"
)

// Coherent groups already interpolate continuously. For groups that
// switch anchors, estimate a single upper-minus-lower phase angle from
// the analytic cross product over the first half of the attack.
func (c etiCoherence) groupRenderer(n int) func(float64) []float64 {
	tracks := c.tracks(n)
	for i, g := range tracks {
		z := etiWindowProduct(g.hi, g.lo, float64(etiAttackSamples)/(2*sr))
		if z != 0 {
			tracks[i].phaseOffset = cmplx.Phase(z)
		}
	}
	return c.trajectoryRenderer(n, tracks)
}

// Rotate all modes together along the short arc to the interpolated
// phase. Ease back to the selected anchor from 50 to 100 ms.
func etiRotateAttack(x []float64, near []gapMode, angle float64) {
	quadrature := slices.Clone(near)
	for i := range quadrature {
		quadrature[i].z *= -1i
	}
	y := gapRender(quadrature, min(len(x), etiAttackSamples), false)
	const half = etiAttackSamples / 2
	for i, v := range y {
		theta := angle
		if i > half {
			theta *= .5 + .5*math.Cos(math.Pi*float64(i-half)/half)
		}
		s, c := math.Sincos(theta)
		x[i] = c*x[i] - s*v
	}
}

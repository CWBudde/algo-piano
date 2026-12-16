package decay

import (
	"math"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// minimizeInBall finds a local minimum of a smooth function of n variables
// subject to |z|² <= limit, starting at zero. It is the sequential quadratic
// programming method of Kraft (SLSQP) for this single constraint, for which
// the quadratic subproblem has a closed solution. It reports false if the
// tolerance was not reached.
func minimizeInBall(f func(z []float64) (value float64, gradient []float64), n int, limit float64, iterations int, tolerance float64) ([]float64, bool) {
	z := make([]float64, n)
	value, gradient := f(z)
	// slack and its gradient describe the constraint limit - |z|² >= 0.
	slack := func(z []float64) float64 { return limit - kit.Energy(z) }
	normal := func(z []float64) []float64 { return kit.Scaled(z, -2) }
	c, a := slack(z), normal(z)

	// inverse approximates the inverse Hessian of the Lagrangian, hessian the
	// Hessian itself.
	var hessian, inverse [][]float64
	restart := func() {
		hessian, inverse = kit.Matrix(n, n), kit.Matrix(n, n)
		for i := range n {
			hessian[i][i], inverse[i][i] = 1, 1
		}
	}
	times := func(m [][]float64, x []float64) []float64 {
		return kit.Map(m, func(row []float64) float64 { return kit.Dot(row, x) })
	}
	restart()
	penalty, restarts := 0., 0
	for range iterations {
		// Minimize g·s + s·H·s/2 subject to a·s + c >= 0.
		step, multiplier := kit.Scaled(times(inverse, gradient), -1), 0.
		if violated := kit.Dot(a, step) + c; violated < 0 {
			toward := times(inverse, a)
			multiplier = -violated / kit.Dot(a, toward)
			step = kit.Added(step, kit.Scaled(toward, multiplier))
		}
		penalty = max(multiplier, (penalty+multiplier)/2)
		slope := kit.Dot(gradient, step)
		outside := max(0, -c)
		if math.Abs(slope)+multiplier*math.Abs(c) < tolerance && outside < tolerance {
			return z, true
		}
		descent := slope - penalty*outside
		if descent >= 0 {
			if restarts++; restarts > 5 {
				return z, math.Abs(slope) < 10*tolerance && outside < 10*tolerance
			}
			restart()
			continue
		}

		// Reduce the step until the merit function falls enough.
		start, merit := z, value+penalty*outside
		var next float64
		var nextGradient []float64
		alpha := 1.
		for line := 1; ; line++ {
			descent *= alpha
			step = kit.Scaled(step, alpha)
			z = kit.Added(start, step)
			next, nextGradient = f(z)
			change := next + penalty*max(0, -slack(z)) - merit
			if change <= descent/10 || line > 10 {
				break
			}
			alpha = max(descent/(2*(descent-change)), .1)
		}
		done := math.Abs(next-value) < tolerance || kit.Norm(step) < tolerance
		c = slack(z)
		if done && max(0, -c) < tolerance {
			return z, true
		}

		// Damped BFGS update with the gradient of the Lagrangian.
		nextNormal := normal(z)
		bend := make([]float64, n)
		for i := range bend {
			bend[i] = (nextGradient[i] - multiplier*nextNormal[i]) - (gradient[i] - multiplier*a[i])
		}
		hs := times(hessian, step)
		curvature, predicted := kit.Dot(step, bend), kit.Dot(step, hs)
		if curvature < .2*predicted {
			mix := .8 * predicted / (predicted - curvature)
			bend = kit.Added(kit.Scaled(bend, mix), kit.Scaled(hs, 1-mix))
			curvature = .2 * predicted
		}
		hb := times(inverse, bend)
		twice := 1 + kit.Dot(bend, hb)/curvature
		for i := range n {
			for j := range n {
				hessian[i][j] += bend[i]*bend[j]/curvature - hs[i]*hs[j]/predicted
				inverse[i][j] += (twice*step[i]*step[j] - hb[i]*step[j] - step[i]*hb[j]) / curvature
			}
		}
		value, gradient, a = next, nextGradient, nextNormal
	}
	return z, false
}

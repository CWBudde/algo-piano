package radiation

import (
	"math"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Shape is the contribution of each of four linearly spaced bridge
// locations. It depends only on position, never on velocity.
type Shape [4]float64

func (s Shape) mix(w []float64, dst []float64) {
	clear(dst)
	for i, a := range s {
		if a == 0 {
			continue
		}
		for j := range dst {
			dst[j] += a * w[i*len(dst)+j]
		}
	}
}

func (p panel) spatial(shapes []Shape, w, g []float64, penalty float64) float64 {
	clear(g)
	local := make([]float64, len(w)/4)
	grad := make([]float64, len(local))
	var score float64
	for i, s := range shapes {
		s.mix(w, local)
		score += p[i:i+1].evaluate(local, grad, 0)
		for k, a := range s {
			if a == 0 {
				continue
			}
			for j, d := range grad {
				g[k*len(grad)+j] += a * d
			}
		}
	}
	scale := 1 / float64(len(p))
	for j := range g {
		g[j] = scale*g[j] + 2*penalty*w[j]/4
	}
	return score*scale + penalty*kit.Energy(w)/4
}

// FitSpatial fits four shared mode-gain vectors from zero. The same
// convex interpolation applies during fitting and reconstruction.
// Return one interpolated vector for each input strike.
func FitSpatial(shapes []Shape, strike func(int) Strike, n int, limit, penalty float64, steps int) [][]float64 {
	if len(shapes) == 0 || n <= 0 || !(limit > 0) || !(penalty >= 0) || math.IsInf(limit, 0) || math.IsInf(penalty, 0) || steps < 0 {
		panic("invalid spatial fit")
	}
	for _, s := range shapes {
		sum := 0.
		for _, v := range s {
			if !(v >= 0) {
				panic("invalid shape")
			}
			sum += v
		}
		if math.Abs(sum-1) > 1e-12 {
			panic("shape must have unit sum")
		}
	}
	p := generate(len(shapes), n, strike)
	w := minimize(make([]float64, n*4), limit, steps, func(w, g []float64) float64 { return p.spatial(shapes, w, g, penalty) })
	out := make([][]float64, len(shapes))
	for i, s := range shapes {
		out[i] = make([]float64, n)
		s.mix(w, out[i])
	}
	return out
}

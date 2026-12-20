package radiation

import (
	"math"
	"runtime"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// FieldMix interpolates the gain of each resonance at a string's bridge
// position. The coefficients are stored node first, then resonance.
func FieldMix(shape, nodes []float64) []float64 {
	if len(shape) == 0 || len(nodes) == 0 || len(nodes)%len(shape) != 0 {
		panic("incomplete field")
	}
	x := make([]float64, len(nodes)/len(shape))
	for j, a := range shape {
		if a == 0 {
			continue
		}
		for k := range x {
			x[k] += a * nodes[j*len(x)+k]
		}
	}
	return x
}

// Compute in parallel but reduce in strike order for reproducible fits.
func (p panel) field(shapes [][]float64, w, g []float64, penalty float64) float64 {
	clear(g)
	scores := make([]float64, len(p))
	gradients := make([][]float64, len(p))
	kit.Parallel(len(p), runtime.GOMAXPROCS(0), func(i int) {
		local := FieldMix(shapes[i], w)
		gradients[i] = make([]float64, len(local))
		scores[i] = p[i:i+1].evaluate(local, gradients[i], 0)
	})
	var score float64
	for i, shape := range shapes {
		score += scores[i]
		for k, a := range shape {
			if a == 0 {
				continue
			}
			for j, d := range gradients[i] {
				g[k*len(gradients[i])+j] += a * d
			}
		}
	}
	scale := 1 / float64(len(p))
	count := float64(len(shapes[0]))
	for j := range g {
		g[j] = scale*g[j] + 2*penalty*w[j]/count
	}
	return score*scale + penalty*kit.Energy(w)/count
}

// FitField fits an arbitrary number of spatial support points. The caller
// supplies a convex shape per strike and a thread-safe strike generator.
func FitField(shapes [][]float64, strike func(int) Strike, initial []float64, limit, penalty float64, steps int) []float64 {
	return FitSmooth(shapes, strike, initial, limit, penalty, steps, 0, 0)
}

// FitSmooth penalizes differences of adjacent gain vectors within
// regions. Split is the first node of the second region.
func FitSmooth(shapes [][]float64, strike func(int) Strike, initial []float64, limit, penalty float64, steps, split int, smooth float64) []float64 {
	if !(smooth >= 0 && smooth < math.Inf(1)) {
		panic("invalid smoothing")
	}
	if len(shapes) == 0 || len(shapes[0]) == 0 || len(initial) == 0 || len(initial)%len(shapes[0]) != 0 || steps < 0 || !(limit > 0) || !(penalty >= 0) || math.IsInf(limit, 0) || math.IsInf(penalty, 0) || !kit.Finite(initial) || kit.Peak(initial) > limit {
		panic("invalid field fit")
	}
	for _, s := range shapes {
		if len(s) != len(shapes[0]) {
			panic("inconsistent shape")
		}
		var sum float64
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
	n := len(initial) / len(shapes[0])
	p := make(panel, len(shapes))
	kit.Parallel(len(p), runtime.GOMAXPROCS(0), func(i int) { p[i] = prepare([]Strike{strike(i)}, n)[0] })
	return minimize(slices.Clone(initial), limit, steps, func(w, g []float64) float64 {
		score := p.field(shapes, w, g, penalty)
		if smooth > 0 {
			score += differencePenalty(w, g, n, split, smooth)
		}
		return score
	})
}

func differencePenalty(w, g []float64, n, split int, smooth float64) float64 {
	nodes := len(w) / n
	if split < 1 || split >= nodes || nodes < 3 {
		panic("invalid split")
	}
	scale := smooth / float64(nodes-2)
	var sum float64
	for i := n; i < len(w); i++ {
		if i/n == split {
			continue
		}
		d := w[i] - w[i-n]
		g[i] += 2 * scale * d
		g[i-n] -= 2 * scale * d
		sum += d * d
	}
	return scale * sum
}

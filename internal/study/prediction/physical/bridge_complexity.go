package physical

import (
	"math"
	"math/cmplx"
	"sync"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"gonum.org/v1/gonum/mat"
)

// ComplexityProbe is shared by the six neighbors at one training dynamic
// and solver. The weight accounts for the rows excluded from this term.
type ComplexityProbe struct {
	TrainTail3, TargetTail3, TailCost float64
}

const (
	tailHalf    = 2880
	tailSpan    = 64
	tailSamples = 160
	tailWeight  = .125
)

// Match the D7 mode study's complex 2375 Hz demodulation with a 45 Hz
// low-pass and 200 Hz output rate. A common gain cancels per strike.
var tailKernel = sync.OnceValue(func() []complex128 {
	k := make([]complex128, 2*tailHalf+1)
	for i := range k {
		n := float64(i - tailHalf)
		x := 2 * math.Pi * 45 * n / rate
		sinc := 1.
		if n != 0 {
			sinc = math.Sin(x) / x
		}
		a := math.Pi * n / tailHalf
		window := .42 + .5*math.Cos(a) + .08*math.Cos(2*a)
		k[i] = cmplx.Rect(sinc*window, -2*math.Pi*2375*n/rate)
	}
	return k
})

func tailBand(x []float64) []complex128 {
	out := make([]complex128, tailSamples)
	k := tailKernel()
	var norm float64
	for i := range out {
		center := (20 + i) * (rate / 200)
		segment := x[center-tailHalf : center+tailHalf+1]
		var v complex128
		for j, h := range k {
			v += complex(segment[j], 0) * h
		}
		out[i] = v * cmplx.Rect(1, -2*math.Pi*2375*float64(center)/rate)
		norm += real(v)*real(v) + imag(v)*imag(v)
	}
	if !(norm > 0) {
		panic("empty D7 band")
	}
	scale := complex(1/math.Sqrt(norm), 0)
	for i := range out {
		out[i] *= scale
	}
	return out
}

// Stack normalized strikes horizontally in a complex delay matrix H.
// The real block representation of H H* has each squared singular
// value twice. This avoids an SVD of the much wider stacked matrix.
func tailThree(bands [][]complex128) float64 {
	const n = tailSpan
	gram := mat.NewSymDense(2*n, nil)
	for i := range n {
		for j := i; j < n; j++ {
			var v complex128
			for _, x := range bands {
				for l := 0; l <= len(x)-n; l++ {
					v += x[i+l] * cmplx.Conj(x[j+l])
				}
			}
			gram.SetSym(i, j, real(v))
			gram.SetSym(i+n, j+n, real(v))
			gram.SetSym(i, j+n, -imag(v))
			gram.SetSym(j, i+n, imag(v))
		}
	}
	var e mat.EigenSym
	if !e.Factorize(gram, false) {
		panic("D7 covariance eigensolve failed")
	}
	values := e.Values(nil)
	var total, remaining float64
	for i, v := range values {
		total += max(0., v)
		if i < 2*(n-3) {
			remaining += max(0., v)
		}
	}
	if !(total > 0) {
		panic("missing D7 training strikes")
	}
	return math.Sqrt(remaining / total)
}

type tailTargets map[int]float64
type tailScores map[[2]int]ComplexityProbe

func (s *jointBridgeStudy) tailTargets() tailTargets {
	groups := map[int][][]complex128{}
	for i, t := range s.targets {
		if i == s.receiver {
			continue
		}
		for l, v := range t.key.Vel {
			if v != 32 {
				groups[v] = append(groups[v], tailBand(t.key.Train[l]))
			}
		}
	}
	targets := tailTargets{}
	for v, group := range groups {
		if len(group) != len(s.targets)-1 {
			panic("incomplete D7 neighbors")
		}
		targets[v] = tailThree(group)
	}
	if len(targets) == 0 {
		panic("missing D7 complexity target")
	}
	return targets
}

// Evaluate the same grid once, with and without the complexity term.
// Training traces are discarded after estimating their pooled rank tail.
func (s *jointBridgeStudy) fitComplexity(model bridgeModel, axis DualAxisProbe) ([]DirectionProbe, map[DirectionProbe]tailScores) {
	targets := s.tailTargets()
	grid := directionGrid(axis.Ratio)
	original, augmented := make([]float64, len(grid)), make([]float64, len(grid))
	stats := make([]tailScores, len(grid))
	kit.Parallel(len(grid), 2, func(i int) {
		a := axis
		a.DirectionProbe = &grid[i]
		var cost float64
		original[i], cost, stats[i] = s.scoreWithTail(model, a, targets)
		augmented[i] = original[i] + cost
	})
	lookup := make(map[DirectionProbe]tailScores, len(grid))
	for i, d := range grid {
		lookup[d] = stats[i]
	}
	old := selectDirections(grid, original)
	newFit := selectDirections(grid, augmented)
	return append(old[:], newFit[:]...), lookup
}

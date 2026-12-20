package main

import (
	"math"

	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

// Match the first two strict fundamental-band minima in the treble-summary study.
type minimum struct {
	frame int
	db    float64
}

func minima(y []float64) [2]minimum {
	var out [2]minimum
	n := 0
	for i := 2; i <= 31 && n < len(out); i++ {
		if y[i] < y[i-1] && y[i] < y[i+1] {
			out[n] = minimum{i, 20 * math.Log10(max(1e-15, y[i]/max(1e-15, y[0])))}
			n++
		}
	}
	return out
}

func beatPenalty(ref, got [2]minimum) float64 {
	var cost float64
	for j, a := range ref {
		b := got[j]
		if a.frame == 0 || b.frame == 0 {
			if a.frame != b.frame {
				cost += .1
			}
			continue
		}
		cost += .05 * (min(1, math.Abs(float64(a.frame-b.frame))/5) + min(1, math.Abs(a.db-b.db)/12))
	}
	return cost
}

func beatObjective(train [][]float64, hz float64, spectral physical.Objective) physical.Objective {
	extract := func(x []float64) [2]minimum {
		var y [33]float64
		for i, s := range decaySpectra(x[:34*2048]) {
			y[i] = decayBand(s, hz)
		}
		return minima(y[:])
	}
	refs := make([][2]minimum, len(train))
	for i, x := range train {
		refs[i] = extract(x)
	}
	return func(i int, x []float64) (float64, float64) {
		e, aux := spectral(i, x)
		if math.IsInf(e, 1) {
			return e, aux
		}
		return e + beatPenalty(refs[i], extract(x)), aux
	}
}

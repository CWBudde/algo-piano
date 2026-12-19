package main

import (
	"fmt"
	"math"
	"os"

	"gonum.org/v1/gonum/mat"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// If the pp and mf rises are at least their lower limits and the ff
// rise is at most its upper limit, each normalized quadratic form below
// must be nonpositive on the same weights. A positive minimum eigenvalue
// of their sum rules this out. A nonpositive result is inconclusive.
func riseSeparation(takes [3][]wireFrame, toleranceDB float64) float64 {
	combined := mat.NewSymDense(6, nil)
	for l, take := range takes {
		a, b := take[6], take[9]
		sign := -1.
		if l == 2 {
			sign = 1
		}
		ratio := math.Pow(10, (b.ref-a.ref+sign*toleranceDB)/10)
		var before, after mat.SymDense
		x, y := a.band.matrix(true), b.band.matrix(true)
		before.SymOuterK(ratio, x.T())
		after.SymOuterK(1, y.T())
		scale := sign / (mat.Trace(&after) + mat.Trace(&before))
		for i := range 6 {
			for j := 0; j <= i; j++ {
				combined.SetSym(i, j, combined.At(i, j)+scale*(after.At(i, j)-before.At(i, j)))
			}
		}
	}
	var eigen mat.EigenSym
	kit.Assert(eigen.Factorize(combined, false), "invalid rise constraints")
	return eigen.Values(nil)[0]
}

// Capacity diagnostic only. This intentionally sees the two extremes,
// including pp. Neither the weights nor this diagnostic feeds training.
func reportGapCapacity(solver string, takes [3][]wireFrame) {
	w := envelopeMix([]wireFrame{takes[0][6], takes[0][9]}, []wireFrame{takes[2][6], takes[2][9]})
	var rises [3]float64
	for l, take := range takes {
		rises[l] = take[9].band.level(w) - take[6].band.level(w)
	}
	fmt.Fprintf(os.Stderr, "%s extremes_mix=%v rises_db=%.7f separation_2db=%.10g\n", solver, w, rises, riseSeparation(takes, 2))
}

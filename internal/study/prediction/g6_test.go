package main

import (
	"math"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestWireObjectiveIndependentTakeGain(t *testing.T) {
	l, r := make([]float64, frames), make([]float64, frames)
	for i := range l {
		l[i] = math.Sin(2 * math.Pi * 1579 * float64(i) / frames)
		r[i] = math.Sin(2 * math.Pi * 1576 * float64(i) / frames)
	}
	loss := func(a, b float64) float64 {
		x, y := kit.Scaled(l, a), kit.Scaled(r, a)
		score := wireObjective([][]float64{x}, [][][]float64{channelSpectra(x, y)})
		e, _ := score(0, kit.Scaled(r, b))
		return e
	}
	ref := loss(1, 1)
	if e := loss(.037, 2.6); !(ref > 0 && math.Abs(e-ref) < 1e-10) {
		t.Fatalf("gain changed score %g to %g", ref, e)
	}
}

package physical

import (
	"math"
	"math/cmplx"
	"slices"
	"testing"
)

func TestRadiation5Resonance(t *testing.T) {
	// The prewarped resonant gain of the isolated mode relative to the
	// direct path is reference/alpha. Double viscous loss halves its gain.
	x := make([]float64, 2*rate)
	x[0] = 1
	response := func(b radiation5) complex128 {
		var z complex128
		for i, y := range b.apply(x) {
			z += cmplx.Rect(y, -2*math.Pi*263*float64(i)/rate)
		}
		return z
	}
	b := radiation5{low: 160, high: 1200}
	dry := response(b)
	b.weights[2] = 1
	for _, b.viscous = range []float64{20, 40, 80} {
		for _, b.eta = range []float64{0, .02, .08} {
			got := response(b)/dry - 1
			want := math.Log(1000) / (.25 * .55) / (b.viscous + b.eta*math.Pi*263)
			if cmplx.Abs(got-complex(want, 0)) > 1e-8 {
				t.Fatalf("got %v want %g", got, want)
			}
		}
	}
}

func TestRadiation5Causal(t *testing.T) {
	for _, eta := range []float64{0, .08} {
		b := radiation5{low: 160, high: 600, viscous: 10, eta: eta}
		for i := range b.weights {
			b.weights[i] = 3
		}
		x := make([]float64, 3*rate)
		x[100] = 1
		copyX := slices.Clone(x)
		y := b.apply(x)
		if !slices.Equal(x, copyX) || !slices.Equal(y, b.apply(x)) {
			t.Fatal("modified input or retained state")
		}
		for i, v := range y {
			if !finiteCost(v) || i < 100 && v != 0 || i > 2*rate && math.Abs(v) > 1e-8 {
				t.Fatalf("sample %d: %g", i, v)
			}
		}
	}
}

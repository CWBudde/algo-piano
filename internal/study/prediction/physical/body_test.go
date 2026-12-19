package physical

import (
	"math"
	"slices"
	"testing"
)

func TestRadiation(t *testing.T) {
	x := make([]float64, 2*rate)
	x[37] = 1
	original := slices.Clone(x)
	for index, b := range bodies() {
		y := b.apply(x)
		if !slices.Equal(x, original) || !slices.Equal(y, b.apply(x)) || len(y) != len(x) {
			t.Fatalf("body %d changed input, length or state", index)
		}
		if slices.Equal(y, x) != (index == 0) || y[37] == 0 {
			t.Fatalf("body %d incorrect direct path", index)
		}
		for i, v := range y {
			if math.IsNaN(v) || math.Abs(v) > 2 || (i < 37 && v != 0) || (i >= len(y)-1000 && math.Abs(v) > 1e-8) {
				t.Fatalf("body %d unstable or noncausal impulse response at %d: %g", index, i, v)
			}
		}
	}
}

func TestRadiationIsLinear(t *testing.T) {
	x := make([]float64, 2048)
	for i := range x {
		x[i] = math.Sin(float64(i) * .052)
	}
	for index, b := range bodies() {
		y := b.apply(x)
		inverted := slices.Clone(x)
		for i := range inverted {
			inverted[i] *= -2
		}
		for i, v := range b.apply(inverted) {
			if math.Abs(v+2*y[i]) > 1e-10 {
				t.Fatalf("body %d nonlinear at %d", index, i)
			}
		}
	}
}

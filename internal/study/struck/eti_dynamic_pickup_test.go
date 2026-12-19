package struck

import (
	"math"
	"slices"
	"testing"
)

func TestDynamicPickup(t *testing.T) {
	y := make([]float64, sr/5)
	for i := range y {
		y[i] = math.Sin(2 * math.Pi * 440 * float64(i) / sr)
	}
	q, c := etiPickupTerms(y)
	x := make([]float64, len(y))
	for i, v := range y {
		x[i] = v + .02*q[i] - .07*c[i]
	}
	out, a, b := etiDynamicPickup(x, y)
	if math.Abs(a-.02) > 1e-9 || math.Abs(b+.07) > 1e-9 {
		t.Fatalf("transfer %g %g", a, b)
	}
	for i := range out {
		if math.Abs(out[i]-x[i]) > 1e-9 {
			t.Fatal("failed reconstruction")
		}
	}
	for _, base := range [][]float64{y, make([]float64, 256)} {
		z, _, _ := etiDynamicPickup(base, base)
		if !slices.Equal(z, base) {
			t.Fatal("changed exact fit")
		}
	}
}

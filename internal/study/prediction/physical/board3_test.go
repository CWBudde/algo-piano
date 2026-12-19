package physical

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestBoard3Dynamics(t *testing.T) {
	b := board3{low: 160, high: 1800, decay: 1}
	for i := range b.weights {
		b.weights[i] = 1.5
	}
	x := make([]float64, 2*rate)
	x[100] = 1
	y := b.apply(x)
	if !slices.Equal(y, (body{160, 1800, 1.5}).apply(x)) {
		t.Fatal("failed to reproduce fixed pilot board")
	}
	if !slices.Equal(y, b.apply(x)) || x[100] != 1 {
		t.Fatal("leaking board state")
	}
	for i, v := range y {
		if math.IsNaN(v) || math.IsInf(v, 0) || i < 100 && v != 0 || i > rate && math.Abs(v) > 1e-5 {
			t.Fatal(i, v)
		}
	}
}
func TestBoard3Fit(t *testing.T) {
	rng := rand.New(rand.NewPCG(4, 8))
	b := board3{low: 100, high: 1800, decay: .5, weights: [8]float64{1.5, 0, .35, 1.5, .75, 0, .75, 3}}
	var train, dry [][]float64
	for range 3 {
		x := make([]float64, rate)
		for i := range rate / 3 {
			x[i] = rng.NormFloat64()
		}
		dry = append(dry, x)
		train = append(train, append(b.apply(x), make([]float64, rate)...))
	}
	got := fitBoard3(train, dry)
	if got.low != b.low || got.high != b.high {
		t.Fatalf("fit %v", got)
	}
	for _, x := range train {
		for i := rate; i < len(x); i++ {
			x[i] = math.NaN()
		}
	}
	if fitBoard3(train, dry) != got {
		t.Fatal("read outside training window")
	}
	if fitBoard3(dry, dry) != (board3{}) {
		t.Fatal("dry control")
	}
}

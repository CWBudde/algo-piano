package modal

import (
	"math"
	"testing"
)

func TestExtend(t *testing.T) {
	x := make([]float64, sr)
	for i := range x {
		sec := float64(i) / sr
		x[i] = math.Exp(-2*sec) * (math.Cos(2*math.Pi*660*sec) + .1*math.Cos(2*math.Pi*440*sec))
	}
	seed := []Pole{{Hz: 440, Rate: 2, X: []float64{.1}, Y: []float64{0}}}
	got, err := Extend(x, seed, 2, 30)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Hz != 440 || got[0].Rate != 2 || got[0].X[0] != .1 || math.Abs(got[1].Hz-660) > 1 {
		t.Fatalf("unexpected poles %v", got)
	}
	if _, err := Extend(x, seed, 1, 30); err == nil {
		t.Fatal("accepted unchanged count")
	}
}

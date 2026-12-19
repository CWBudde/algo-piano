package physical

import (
	"math"
	"testing"
)

func TestDecayPenalty(t *testing.T) {
	ref := [4]float64{2, 4, 6, 8}
	if d := decayPenalty(ref, ref); d != 0 {
		t.Fatal(d)
	}
	// Both signs contribute. The last partial is clipped at 12 dB/s.
	got := [4]float64{4, 2, 6, 80}
	if d := decayPenalty(ref, got); math.Abs(d-.04) > 1e-12 || d != decayPenalty(got, ref) {
		t.Fatal(d)
	}
}

func TestDecayTrainingLoss(t *testing.T) {
	strike := func(db float64) []float64 {
		x := make([]float64, rate)
		for j := range x {
			s := float64(j) / rate
			for n := 1; n <= 4; n++ {
				x[j] += math.Sin(2*math.Pi*440*float64(n)*s) * math.Pow(10, -db*s/20)
			}
		}
		return x
	}
	a, b := strike(5), strike(10)
	base := func(i int, _ []float64) (float64, float64) { return .2 + float64(i), .5 }
	key := fittedKey{selected: selected{TrainingKey: TrainingKey{Key: 69, Train: [][]float64{a, b}, Loss: base}}}
	loss := decayTrainingLoss([]fittedKey{key})
	if got := loss(0, 0, a); got != .2 {
		t.Fatal(got)
	}
	if got := loss(0, 1, b); got != 1.2 {
		t.Fatal(got)
	}
	if got := loss(0, 1, a); math.Abs(got-1.25) > .0001 {
		t.Fatal(got)
	}
}

package physical

import (
	"math"
	"testing"
)

func TestSmoothScale(t *testing.T) {
	raw := map[int]float64{}
	for n := 21; n <= 108; n++ {
		raw[n] = 4e9
	}
	for _, v := range smoothScale(raw) {
		if math.Abs(v-4e9) > 1 {
			t.Fatal(v)
		}
	}
	raw[40] = 64e9
	scale := smoothScale(raw)
	if !(4e9 < scale[39] && scale[39] < scale[40] && scale[40] < 6e9) {
		t.Fatal(scale[39], scale[40])
	}
}

func TestStiffnessBounds(t *testing.T) {
	for _, c := range []float64{1e9, 4e9, 64e9} {
		for _, v := range []float64{1e8, c, 100e9} {
			x := boundStiffness(v, c)
			if x < 1e9 || x > 64e9 || math.Abs(math.Log2(x/c)) > .500001 || (v == c && x != v) {
				t.Fatal(x, c, v)
			}
		}
	}
	if _, err := StiffnessScale([]TrainingKey{{Key: 39, Vel: []int{32}}}, 32); err == nil {
		t.Fatal("held velocity accepted")
	}
}

// A single calibration must excite the strings directly at an arbitrary
// input speed, including between the recorded layers.
func TestMechanicalPrediction(t *testing.T) {
	var fit fittedKey
	fit.group = group{s: stringFit{260, .0003, 1, .04, 4e9, .115}, count: 3, cents: 1.65}
	fit.hammer = 3
	fit.strength = .25
	fit.Vel = []int{32, 56, 127}
	fit.Loss = func(int, []float64) (float64, float64) { panic("training loss during prediction") }
	key := fit.mechanics()
	board := board3{low: 55, high: 6000, decay: 1}
	lo := key.predictWith(56, board.apply)
	mid := key.predictWith(73, board.apply)
	hi := key.predictWith(90, board.apply)
	for j, y := range mid.Audio {
		direct := board.apply(key.coupled(73, rate, j == 1, key.strength, key.hammer))
		var residual, energy float64
		for i, sample := range y {
			if sample != direct[i] {
				t.Fatalf("solver %d differs from direct strike at %d", j, i)
			}
			d := sample - (lo.Audio[j][i]+hi.Audio[j][i])/2
			residual += d * d
			energy += sample * sample
		}
		if !(energy > 0 && residual > 1e-8*energy) {
			t.Fatalf("solver %d lacks nonlinear velocity response", j)
		}
	}
}

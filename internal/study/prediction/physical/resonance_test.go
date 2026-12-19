package physical

import (
	"math"
	"testing"
)

func TestSharedMode(t *testing.T) {
	keys := []int{85, 87, 88, 89, 90, 91, 92}
	want := sharedMode{440 * math.Exp2(20./12), 12, .5, 86, 4}
	if want.load(90).strength != 0 || want.load(88).strength != 4 || want.load(87) != want.load(89) {
		t.Fatal("wrong node, peak or symmetry")
	}
	got := searchMode(keys, func(i int, l modeLoad) float64 {
		x := want.load(keys[i])
		cost := math.Abs(l.strength-x.strength) + math.Abs(l.mix-x.mix)
		if x.strength > 0 {
			cost += math.Abs(l.hz-x.hz) + math.Abs(l.q-x.q)
		}
		return cost
	})
	if got != want {
		t.Fatal(got, want)
	}
	if tie := searchMode(keys, func(int, modeLoad) float64 { return 1 }); tie != (sharedMode{}) {
		t.Fatal(tie)
	}
}

func TestModePortPassivity(t *testing.T) {
	for _, wave := range []bool{false, true} {
		for _, q := range []float64{4, 12, 24} {
			for _, mix := range []float64{.25, .5, .75, 1} {
				for _, dim := range []int{3, 42, 1000} {
					base := newPort(1400, 4./3, wave, rate)
					p := modeLoad{1400, q, mix, 4}.port(1400, 3, wave, rate)
					energy := 0.
					for i := range 4096 {
						x := 0.
						if i < 2048 {
							x = math.Cos(2 * math.Pi * 1400 * float64(i) / rate)
						}
						y := x + float64(dim)*p.blend(x, dim, base.feedback(x, dim))
						energy += x*x - y*y
						if !(energy >= -1e-10) {
							t.Fatal(wave, q, mix, dim, energy)
						}
					}
				}
			}
		}
	}
}

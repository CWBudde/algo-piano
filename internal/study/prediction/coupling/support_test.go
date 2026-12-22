package coupling

import (
	"math"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

// The reduced solve must reproduce every sample of the complete one after
// all string parameters of the source have changed.
func TestSupportKernel(t *testing.T) {
	var modes []Mode
	for i := range 40 {
		modes = append(modes, Mode{60 * math.Pow(1.13, float64(i)), .4 + .1*float64(i%3), 8 + float64(i)})
	}
	var keys []physical.CampaignKey
	var shape [][]float64
	var mass []float64
	for i, n := range []int{40, 60, 84} {
		k := physical.CampaignKey{Key: n, Count: wireCount(n), Hz: 440 * math.Exp2(float64(n-69)/12), Cents: .9, Skew: .1, B: .0004, Base: 1, Slope: .1, Position: .13, Stiffness: 5e9, Strength: 1, Corner: 700, CouplingTilt: -.4}
		x := make([]float64, len(modes))
		for j := range x {
			x[j] = math.Sin(float64((i+2)*(j+1)) * .7)
		}
		keys, shape, mass = append(keys, k), append(shape, x), append(mass, ScaleMass(n))
	}
	source := 2
	s := NewSupport(keys, source, modes, shape, 120, mass)
	k := &keys[source]
	k.Cents, k.Skew, k.Slope, k.Strength, k.Corner, k.CouplingTilt = 2.1, -.5, .6, 1.7, 2500, .8
	wire := WireLoss{.6, 1.4, 1.1}
	want, got := wire.NewKernel(keys, source, modes, shape, 120, mass), s.NewKernel(*k, wire)
	if got.h != want.h || got.key != want.key || len(got.Reaction) != 3 {
		t.Fatal("kernel layout")
	}
	for j, r := range want.Reaction {
		var diff, norm float64
		for i, x := range r {
			diff, norm = diff+(x-got.Reaction[j][i])*(x-got.Reaction[j][i]), norm+x*x
		}
		if !(norm > 0 && math.Sqrt(diff/norm) < 1e-11) {
			t.Fatal("reaction", j, math.Sqrt(diff/norm))
		}
		for i, v := range want.velocity[j] {
			for l, x := range v {
				if math.Abs(x-got.velocity[j][i][l]) > 1e-12*math.Abs(want.velocity[j][0][j]) {
					t.Fatal("velocity", j, i, l)
				}
			}
		}
	}
}

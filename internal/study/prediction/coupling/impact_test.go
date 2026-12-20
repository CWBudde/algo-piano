package coupling

import (
	"math"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

func TestImpactPanel(t *testing.T) {
	k := physical.CampaignKey{Key: 70, Count: 3, Hz: 466, B: .0008, Cents: .6, Base: 2, Position: .12, Stiffness: 8e9, Strength: .7, Mass: .007, GapLeft: .00012, GapRight: -.00003, RateLoss: .5}
	keys := []physical.CampaignKey{k}
	shape := [][]float64{nil}
	mass := []float64{ScaleMass(70)}
	h, z, w := AttackPanel(keys, 0, 32, nil, shape, 0, mass)
	p, q, b := ImpactPanel(keys, 0, 4.*32/127, 0, .0012, nil, shape, 0, mass, true)
	if !slices.Equal(h, p) || !slices.Equal(z, q) || w != b {
		t.Fatal("zero gravity drift")
	}
	for _, speed := range []float64{.012, .12, .32, 1, 5} {
		a, _, u := ImpactPanel(keys, 0, speed, 9.81, .0012, nil, shape, 0, mass, true)
		if !(u.Work > 0 && u.Potential < 0 && u.MaxResidual < 1e-10 && u.FeltStored == 0 && math.Abs(u.Input-u.FeltLoss-u.Rebound-u.Potential-u.Work) < 1e-10) {
			t.Fatal(speed, u)
		}
		// The acceleration changes the load even on a quiet strike.
		c, _, _ := ImpactPanel(keys, 0, speed, 0, .0012, nil, shape, 0, mass, true)
		if slices.Equal(a, c) {
			t.Fatal("gravity omitted")
		}
	}
}

package physical

import (
	"math"
	"testing"
)

func TestSpatialJointSteps(t *testing.T) {
	seed := ReactiveProbe{Trial: 61, Frequency: 2400, Mass: .64, Q: 120, Second: bridgeMode{.32, 2150, 300}}
	for _, coupled := range []bool{false, true} {
		options := spatialJointSteps(seed, 1, coupled)
		seen := map[ReactiveProbe]bool{}
		for _, r := range options {
			if seen[r] || r == seed || r.Q != seed.Q || r.Second.Q != seed.Second.Q {
				t.Fatal("duplicate or changed Q", r)
			}
			seen[r] = true
		}
		want := 16
		if coupled {
			want = 32
		}
		if len(seen) != want {
			t.Fatal(len(seen), want)
		}
	}
	seed.Mass, seed.Frequency = .04, 3000
	seed.Second.Mass, seed.Second.Frequency = 2.56, 1800
	seed.Shape = SpatialProbe{1.875, -1.875, -1.875, 1.875}
	for _, r := range spatialJointSteps(seed, 1, true) {
		for _, z := range []bridgeMode{r.mode(), r.Second} {
			if z.Mass < .04 || z.Mass > 2.56 || z.Frequency < 1800 || z.Frequency > 3000 {
				t.Fatal(z)
			}
		}
		for i := range 4 {
			if math.Abs(*r.Shape.coefficient(i)) > 1.875 {
				t.Fatal(r.Shape)
			}
		}
	}
}

func TestSpatialJointSearch(t *testing.T) {
	seed := ReactiveProbe{Trial: 44, Frequency: 2600, Mass: .64, Q: 120, Second: bridgeMode{.64, 2200, 300}}
	if got := searchSpatialJoint(seed, func(ReactiveProbe) float64 { return 1 }); got != seed {
		t.Fatal("failed to keep incumbent on tie", got)
	}
	// Require a simultaneous change of all four parameters per mode.
	first := seed
	first.Trial, first.Frequency, first.Mass = 61, 2700, 1.28
	first.Shape = SpatialProbe{Slope1: .5, Curve1: .5}
	both := first
	both.Second = bridgeMode{.64 * math.Exp2(-.5), 2250, 300}
	both.Shape.Slope2, both.Shape.Curve2 = .25, -.25
	got := searchSpatialJoint(seed, func(r ReactiveProbe) float64 {
		switch r {
		case first:
			return 1
		case both:
			return 0
		default:
			return 2
		}
	})
	if got != both {
		t.Fatal("failed to find joint move", got, both)
	}
}

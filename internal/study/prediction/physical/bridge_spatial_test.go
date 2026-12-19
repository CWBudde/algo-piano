package physical

import (
	"math"
	"testing"
)

func TestSpatialWeights(t *testing.T) {
	for _, wave := range []bool{false, true} {
		axis := DualAxisProbe{Ratio: .35, DirectionProbe: &DirectionProbe{.6, -.35}}
		b := makeStringBridge(sympatheticFixture(), wave, 0, &axis)
		flat := b.spatialWeights(SpatialProbe{}, 2, 3)
		c := b.spatialWeights(SpatialProbe{1.25, -.5, -1.5, .25}, 2, 3)
		var a, z float64
		for i, k := range b.keys {
			if math.Abs(flat[i].first-2*k.weight) > 1e-14 || math.Abs(flat[i].second-3*k.weight) > 1e-14 {
				t.Fatal("flat limit", wave, i)
			}
			if i < 3 && (math.Abs(c[i].first*.6-c[i+3].first) > 1e-14 || math.Abs(c[i].second*.6-c[i+3].second) > 1e-14) {
				t.Fatal("axis projection", wave, i)
			}
			a += c[i].first * c[i].first
			z += c[i].second * c[i].second
		}
		if !(math.Abs(a-4) < 1e-13 && math.Abs(z-9) < 1e-13 && c[0].first < 0 && c[0].second > 0 && c[2].first > 0 && c[2].second < 0) {
			t.Fatal(wave, a, z, c)
		}
	}
}

func TestSpatialSearch(t *testing.T) {
	seed := ReactiveProbe{Trial: 1, Mass: 2.56, Frequency: 2200, Q: 120, Second: bridgeMode{.64, 2375, 300}}
	if got := searchSpatial(seed, func(ReactiveProbe) float64 { return 1 }); got != seed {
		t.Fatal("changed bridge on tie", got)
	}
	want := seed
	want.Shape = SpatialProbe{1.5, -1.25, .125, 1}
	got := searchSpatial(seed, func(r ReactiveProbe) float64 {
		s := r.Shape
		return math.Abs(s.Slope1-1.5) + math.Abs(s.Curve1+1.25) + math.Abs(s.Slope2-.125) + math.Abs(s.Curve2-1)
	})
	if got != want {
		t.Fatal(got, want)
	}
}

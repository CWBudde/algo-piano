package struck

import (
	"math"
	"math/cmplx"
	"slices"
	"testing"
)

func TestETIInner(t *testing.T) {
	// Opposite phases on identical poles cancel even for decaying modes.
	x := []gapMode{{hz: 60, rate: .5, z: 3i}, {hz: 60, rate: .5, z: -2i}}
	if got, want := etiInner(x, x), (1-math.Exp(-6))/6; !(math.Abs(got-want) < 1e-12) {
		t.Fatalf("power %g want %g", got, want)
	}
}

func TestETICoherence(t *testing.T) {
	// The fundamentals drift by three cycles. H2 differs only in phase
	// and gain. H3 is absent in the upper anchor.
	lo := []gapMode{{hz: 60, harmonic: 1, z: 1}, {hz: 60.5, harmonic: 1}, {hz: 120, harmonic: 2, z: 1}, {hz: 180, harmonic: 3, z: 1}}
	hi := slices.Clone(lo)
	hi[0].z, hi[1].z, hi[2].z, hi[3].z = 0, 3i, -2, 0
	a := etiAlignment{lo: lo, hi: hi, residual: map[int]float64{2: math.Pi}}
	c := a.coherence()
	if _, ok := c.fallback[1]; !ok || len(c.fallback) != 1 {
		t.Fatalf("fallback groups %v", c.fallback)
	}
	if !slices.Equal(c.interpolate(0), lo) || !slices.Equal(c.interpolate(1), hi) {
		t.Fatal("changed anchor")
	}
	for _, v := range []float64{.25, math.Nextafter(.5, 0), .5, .75} {
		got := c.interpolate(v)
		want := complex(1+2*v, 0)
		if v < .5 && (cmplx.Abs(got[0].z-want) > 1e-12 || got[1].z != 0) || v >= .5 && (got[0].z != 0 || cmplx.Abs(got[1].z-1i*want) > 1e-12) {
			t.Errorf("at %g unexpected fundamental %v", v, got[:2])
		}
		if !(cmplx.Abs(got[2].z-cmplx.Rect(1+v, -v*math.Pi)) < 1e-12) || got[3].z != complex(1-v, 0) {
			t.Errorf("at %g unexpected upper harmonics %v", v, got[2:])
		}
	}
}

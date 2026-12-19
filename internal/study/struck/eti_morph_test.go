package struck

import (
	"math"
	"math/cmplx"
	"slices"
	"testing"
)

func TestETIAssign(t *testing.T) {
	// Greedy assignment would strand the second row on a dummy column.
	got := etiAssign([][]float64{{1, 2, 9, 9}, {1, 15, 9, 9}})
	if !slices.Equal(got, []int{1, 0}) {
		t.Fatal(got)
	}
}

func TestETIMorph(t *testing.T) {
	lo := []gapMode{{hz: 60, rate: 1, z: cmplx.Rect(1, 3), harmonic: 1}, {hz: 120, rate: 1, z: 1, harmonic: 2}}
	hi := []gapMode{{hz: 60.1, rate: 4, z: cmplx.Rect(3, -3), harmonic: 1}, {hz: 180, rate: 1, z: 1i, harmonic: 3}}
	g := etiMorphPair(lo, hi, opening)
	if len(g) != 3 {
		t.Fatal("mixed harmonic groups")
	}
	m := g[0].modes(.5)[0]
	if cmplx.Abs(m.z+2) > 1e-10 || math.Abs(m.hz-60.05) > 1e-8 || math.Abs(m.rate-2) > 1e-5 {
		t.Fatal(m)
	}
	if g[1].modes(.5)[0].z != .5 || g[2].modes(.5)[0].z != .5i {
		t.Fatal("incorrect unmatched gain")
	}
	for i, x := range [][]gapMode{lo, hi} {
		got, want := etiMorphRender(g, float64(i), opening), gapRender(x, opening, false)
		// The onset ramp is applied before summing separate harmonic groups.
		if !slices.EqualFunc(got, want, func(a, b float64) bool { return math.Abs(a-b) < 1e-12 }) {
			t.Fatal("changed endpoint")
		}
	}
	// An unrelated pole in the same nominal harmonic must fade separately.
	hi[0].hz = 80
	if len(etiMorphPair(lo, hi, opening)[0].modes(.5)) != 2 {
		t.Fatal("forced a distant match")
	}
}

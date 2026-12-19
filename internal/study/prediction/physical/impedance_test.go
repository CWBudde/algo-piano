package physical

import (
	"math"
	"testing"
)

func TestBridgeProfile(t *testing.T) {
	keys := []int{85, 87, 88, 89, 90, 91, 92}
	want := bridgeProfile{600, [3]float64{1, 4, 0}}
	strengths := []float64{1, 3, 4, 3, 2, 1, 0}
	seen := map[[3]float64]bool{}
	got := searchProfile(keys, func(i int, corner, gain float64) float64 {
		x := [3]float64{float64(i), corner, gain}
		if seen[x] || !(gain >= 0 && gain <= 4) {
			t.Fatal(x)
		}
		seen[x] = true
		return math.Abs(strengths[i]-gain) + math.Abs(corner-want.corner)
	})
	if got != want {
		t.Fatal(got)
	}
}

func TestProfilePassivity(t *testing.T) {
	for _, wave := range []bool{false, true} {
		for _, corner := range []float64{600, 1200, 2400} {
			p := portAtCorner(1300, 4, wave, rate, corner)
			if corner == 1200 && p != newPort(1300, 4, wave, rate) {
				t.Fatal("reference changed")
			}
			for _, dim := range []int{3, 42, 1000} {
				q := p
				energy := 0.
				for i := range 2048 {
					x := 0.
					if i < 1024 {
						x = math.Cos(.2 * float64(i))
					}
					y := x + float64(dim)*q.feedback(x, dim)
					energy += x*x - y*y
					if !(energy >= -1e-10) {
						t.Fatal(wave, corner, dim, energy)
					}
				}
			}
		}
	}
}

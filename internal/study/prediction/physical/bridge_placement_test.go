package physical

import (
	"math"
	"testing"
)

func TestPlacementSearch(t *testing.T) {
	seed := ReactiveProbe{Trial: 22, Frequency: 2200, Mass: 2.56, Q: 120, Second: bridgeMode{1.522, 1850, 424}, Shape: SpatialProbe{0, .125, .25, .25}}
	got, rows := profilePlacement(seed, func(r ReactiveProbe) PlacementScore {
		if r != seed.placed(r.Frequency, r.Second.Frequency) {
			t.Errorf("changed mechanics %+v", r)
		}
		if r.Frequency == 1800 && r.Second.Frequency == 3000 {
			return PlacementScore{Transfer: 0, Decay: 1.01}
		}
		return PlacementScore{Transfer: 1 + math.Abs(r.Frequency-2368.75) + math.Abs(r.Second.Frequency-2731.25), Decay: 1}
	})
	if got != seed.placed(2368.75, 2731.25) || got.Trial != 61 || rows[0].Frequency != seed.Frequency || rows[0].Frequency2 != seed.Second.Frequency {
		t.Fatal(got, rows[0])
	}
	seen := map[[2]float64]bool{}
	for _, p := range rows {
		key := [2]float64{p.Frequency, p.Frequency2}
		if seen[key] || key[0] < 1800 || key[0] > 3000 || key[1] < 1800 || key[1] > 3000 {
			t.Fatal(key)
		}
		seen[key] = true
	}
	for _, k := range [][2]float64{{1800, 3000}, {3000, 1800}, {2375, 2375}, {2200, 2375}, {2375, 1850}} {
		if !seen[k] {
			t.Fatal("missing", k)
		}
	}
}

func TestPlacementTie(t *testing.T) {
	seed := ReactiveProbe{Trial: 61, Frequency: 1800, Second: bridgeMode{1, 3000, 120}}
	got, rows := profilePlacement(seed, func(ReactiveProbe) PlacementScore { return PlacementScore{Transfer: 1, Decay: 2} })
	if got != seed {
		t.Fatal(got)
	}
	for _, p := range rows {
		if p.Frequency < 1800 || p.Frequency2 > 3000 {
			t.Fatal(p)
		}
	}
}

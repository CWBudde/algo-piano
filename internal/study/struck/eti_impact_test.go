package struck

import (
	"math"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func impactFixture() impactPatch {
	f := forkPatch{Modes: []float64{292, 859}, Position: .27, Hardness: .5, Damping: .18, Gap: .7, Anchors: []forkAnchor{{1, 44, .01}, {11, 44, .1}, {21, 44, 1}}}
	modes, _ := tineBeam{}.modes(f)
	m := impactPatch{Tine: tinePatch{Profiles: map[string][]tineMode{"both": modes}}}
	m.Tine.Base.Orbit = orbitPatch{Fork: f, Fields: map[string]orbitField{"both": {Gap: 1, Offset: .4, Angle: 3, Split: .1}}}
	m.Tine.Base.Models = map[string]resonatorParams{"both": {BarHz: 33, BarLoss: 2, Coupling: 7, TipLoss: .2, Recontact: true}}
	m.Tine.Base.Slopes = []float64{0, 0, 0}
	m.prepare()
	return m
}

func TestImpactHertzLimit(t *testing.T) {
	m := impactFixture()
	for _, rank := range []int{1, 8, 21} {
		got, s := m.render(rank, impactLaw{1, 1.5, 0}, tineLength)
		want := m.Tine.Base.renderTine(rank, m.Tine.Base.Models["both"], nil, m.Tine.Profiles["both"], tineLength)
		if !slices.Equal(got, want) || s.HalfWidth != 0 || s.DurationMS <= 0 {
			t.Fatal(rank, s)
		}
	}
}
func TestImpactSpeedAndWidth(t *testing.T) {
	m := impactFixture()
	m.Stiffness = []float64{1, 4, 1}
	m.Models = map[string]impactLaw{"both": {1, 1.5, .1}}
	if math.Abs(m.law(6, "velocity").Stiffness-2) > 1e-8 {
		t.Fatal("expected geometric midpoint")
	}
	law := m.Models["both"]
	_, soft := m.render(1, law, tineLength)
	_, loud := m.render(21, law, tineLength)
	if soft.DurationMS <= loud.DurationMS || soft.HalfWidth >= loud.HalfWidth || soft.Compression >= loud.Compression {
		t.Fatal(soft, loud)
	}
	for _, p := range []impactLaw{{16, 1, .18}, {.25, 1.9, .18}, {16, 1.9, .18}} {
		for _, r := range []int{1, 21} {
			y, s := m.render(r, p, tineLength)
			if !kit.Finite(y) || kit.Peak(y) == 0 || s.DurationMS >= 99 || s.HalfWidth > impactLimit {
				t.Fatal(p, r, s)
			}
		}
	}
}

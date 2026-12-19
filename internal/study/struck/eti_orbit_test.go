package struck

import (
	"math"
	"slices"
	"testing"
)

func TestOrbitReducesToFork(t *testing.T) {
	m := forkPatch{Modes: []float64{292, 859}, Gap: .7, Offset: .4, Damping: .18, Hardness: .5, Position: .27, Anchors: []forkAnchor{{1, 44, .03}, {42, 43.6, 1}}}
	e := forkNeutral()
	e.Position = m.Position
	want := m.render(41, e)
	for _, p := range []orbitField{{Gap: 1, Offset: m.Offset}, {Gap: 1, Offset: m.Offset, Angle: 15, Side: .4}, {Gap: 1, Offset: m.Offset, Split: .2, Side: .5}} {
		got := (orbitPatch{Fork: m}).render(41, p, e)
		for i, v := range got {
			if math.Abs(v-want[i]) > 1e-12 {
				t.Fatalf("frame %d got %g want %g", i, v, want[i])
			}
		}
	}
}

func TestOrbitExcerpt(t *testing.T) {
	x, z := make([]float64, 6*sr), make([]float64, 6*sr)
	for i := range x {
		x[i] = math.Sin(2 * math.Pi * 44 * float64(i) / sr)
		z[i] = math.Sin(2 * math.Pi * 44.2 * float64(i) / sr)
	}
	p := orbitField{Gap: .8, Offset: .1, Angle: 15, Split: .2, Width: .5, Side: -.65, Focus: .4}
	full := make([]float64, len(x))
	p.pickup(full, x, z, .5, 4)
	small := orbitExcerpt(x)
	p.pickup(small, small, orbitExcerpt(z), .5, 4)
	for j, start := range orbitStarts {
		i := j*(orbitSize+2) + 2
		if !slices.Equal(small[i:i+orbitSize], full[start:start+orbitSize]) {
			t.Fatalf("excerpt at %d differs from full render", start)
		}
	}
}

func TestOrbitSymmetry(t *testing.T) {
	p := orbitField{Gap: 1, Width: .4, Offset: .2}
	if p.flux(1, .4) != p.flux(1, -.4) {
		t.Fatal("centered pickup is asymmetric")
	}
	p.Side = .5
	if p.flux(1, .4) == p.flux(1, -.4) {
		t.Fatal("lateral offset had no effect")
	}
}

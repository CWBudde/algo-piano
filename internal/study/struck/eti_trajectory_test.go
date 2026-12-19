package struck

import (
	"math"
	"slices"
	"testing"
)

func TestETILevels(t *testing.T) {
	// Analytic RMS of 2 exp(-3t) over successive overlapping windows.
	levels := etiLevels([]gapMode{{hz: 60, rate: 3, z: 2i}}, sr)
	if len(levels) != 39 {
		t.Fatalf("got %d windows", len(levels))
	}
	for i, v := range levels {
		want := 2 * math.Exp(-3*.025*float64(i)) * math.Sqrt(-math.Expm1(-6*.05)/(6*.05))
		if !(math.Abs(v-want) < 1e-12) {
			t.Fatalf("window %d got %g want %g", i, v, want)
		}
	}
}

func TestETITrajectory(t *testing.T) {
	// Distinct decay rates and opposite phase on H1. H2 remains coherent.
	lo := []gapMode{{hz: 80, rate: 1, harmonic: 1, z: 1}, {hz: 160, harmonic: 2, z: .2}}
	hi := []gapMode{{hz: 80, rate: 1, harmonic: 1}, {hz: 160, harmonic: 2, z: .2}}
	lo = append(lo, gapMode{hz: 80, rate: 2, harmonic: 1})
	hi = append(hi, gapMode{hz: 80, rate: 2, harmonic: 1, z: -1})
	a := etiAlignment{lo: lo, hi: hi, residual: map[int]float64{1: math.Pi}}
	c := a.coherence()
	if _, ok := c.fallback[1]; !ok {
		t.Fatal("expected fallback")
	}
	render := c.renderer(sr, true)
	if !slices.Equal(render(0), gapRender(lo, sr, false)) || !slices.Equal(render(1), gapRender(hi, sr, false)) {
		t.Fatal("anchor changed")
	}
	for _, v := range []float64{.25, .5, .75} {
		x := render(v)
		sign := 1.
		if v >= .5 {
			sign = -1
		}
		for _, i := range []int{etiHop, sr / 2, sr - etiHop} {
			// All cosines peak here. Window RMS differs slightly from the
			// instantaneous amplitude at its center for exponential decays.
			sec := float64(i) / sr
			want := .2 + sign*((1-v)*math.Exp(-sec)+v*math.Exp(-2*sec))
			if !(math.Abs(x[i]-want) < .001) {
				t.Errorf("rank fraction %g sample %d got %g want %g", v, i, x[i], want)
			}
		}
	}
}

func TestETITrackGain(t *testing.T) {
	g := etiTrack{lo: []gapMode{{z: 1}}, left: []float64{0, 1, 1}, right: []float64{1, 100, 1}}
	x := make([]float64, 4*etiHop)
	g.add(x, .25)
	for i, want := range map[int]float64{etiHop: 1, etiHop * 3 / 2: 2.5, 2 * etiHop: 4, len(x) - 1: 1} {
		if x[i] != want {
			t.Errorf("sample %d got %g want %g", i, x[i], want)
		}
	}
}

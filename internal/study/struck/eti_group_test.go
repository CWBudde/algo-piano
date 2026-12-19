package struck

import (
	"math"
	"math/cmplx"
	"slices"
	"testing"
)

func TestETIGroupRenderer(t *testing.T) {
	// Force the trajectory path for a mixed group with a known phase
	// difference crossing the +/-pi boundary. Leave H2 on the aligned path.
	const delta = 0.8
	lo := []gapMode{{hz: 60, harmonic: 1, z: cmplx.Rect(1, 3)}, {hz: 63, harmonic: 1, rate: 35, z: .6i}, {hz: 120, harmonic: 2, z: .3}}
	hi := slices.Clone(lo)
	for i := range 2 {
		hi[i].z *= cmplx.Rect(1, delta)
	}
	c := etiCoherence{etiAlignment: etiAlignment{lo: lo, hi: hi}, fallback: map[int][2]float64{1: {1, 1}}}
	render, reference := c.groupRenderer(opening), c.renderer(opening, true)
	for _, v := range []float64{0, .25, math.Nextafter(.5, 0), .5, .75, 1} {
		got, want := render(v), reference(v)
		if !slices.Equal(got[etiAttackSamples:], want[etiAttackSamples:]) {
			t.Fatalf("changed sustain at %g", v)
		}
		if v == 0 || v == 1 {
			if !slices.Equal(got, want) {
				t.Fatalf("changed anchor at %g", v)
			}
			continue
		}
		for _, i := range []int{sr / 40, sr / 20, 3 * sr / 40} {
			angle := v * delta
			if i == 3*sr/40 {
				angle = (angle + math.Round(v)*delta) / 2
			}
			sec := float64(i) / sr
			var expected float64
			for _, m := range lo {
				p := 2 * math.Pi * m.hz * sec
				if m.harmonic == 1 {
					p += angle
				}
				expected += real(m.z * cmplx.Rect(math.Exp(-m.rate*sec), p))
			}
			if !(math.Abs(got[i]-expected) < 1e-10) {
				t.Errorf("fraction %g sample %d got %g want %g", v, i, got[i], expected)
			}
		}
	}
}

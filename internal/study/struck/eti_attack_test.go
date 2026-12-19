package struck

import (
	"math"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestETIJoinAttack(t *testing.T) {
	for _, scale := range []float64{0, 1, -1, 2} {
		x, y := make([]float64, etiAttackSamples), make([]float64, etiAttackSamples)
		for i := range x {
			x[i] = 1
			y[i] = scale
		}
		etiJoinAttack(x, y)
		if rms := kit.RMS(x); !(math.Abs(rms-1) < 1e-12) {
			t.Errorf("scale %g RMS %g", scale, rms)
		}
		if scale < 0 && x[0] >= 0 {
			t.Error("attack polarity lost")
		}
		if scale >= 0 && math.Abs(x[0]-1) > 1e-12 {
			t.Error("wrong attack gain")
		}
		if x[0] != x[len(x)/2] || math.Abs(x[len(x)-1]-1) > 2e-6 {
			t.Error("unexpected fade endpoints")
		}
		if math.Abs(x[len(x)*3/4]-(x[0]+1)/2) > 1e-12 {
			t.Error("wrong fade midpoint")
		}
	}
}

func TestETIAttackRenderer(t *testing.T) {
	lo := []gapMode{{hz: 60, harmonic: 1, z: 1}, {hz: 60.5, harmonic: 1}}
	hi := slices.Clone(lo)
	hi[0].z, hi[1].z = 0, 1i
	c := etiAlign(lo, hi, 60).coherence()
	render, reference := c.attackRenderer(opening), c.renderer(opening, true)
	for _, v := range []float64{0, .25, .5, .75, 1} {
		got, want := render(v), reference(v)
		if !slices.Equal(got[etiAttackSamples:], want[etiAttackSamples:]) {
			t.Fatalf("changed sustain at %g", v)
		}
		if same := slices.Equal(got, want); same != (v == 0 || v == 1) {
			t.Fatalf("unexpected attack at %g", v)
		}
		if !(math.Abs(kit.RMS(got)-kit.RMS(want)) < 1e-12) {
			t.Fatalf("changed opening RMS at %g", v)
		}
	}
}

func TestETITransientModes(t *testing.T) {
	modes := []gapMode{{rate: 23}, {rate: 23.1}, {rate: 0}, {rate: 100}}
	if !slices.Equal(etiTransientModes(modes), []gapMode{modes[1], modes[3]}) {
		t.Fatal("expected only modes losing at least 20 dB in 100 ms")
	}
}

func TestETITransientRenderer(t *testing.T) {
	// Both poles occupy one harmonic. Only the fast one changes phase.
	lo := []gapMode{{hz: 60, harmonic: 1, z: 1}, {hz: 63, harmonic: 1, rate: 30, z: 1}}
	hi := slices.Clone(lo)
	hi[0].z, hi[1].z = .5i, -1i
	c := etiCoherence{etiAlignment: etiAlignment{lo: lo, hi: hi}, fallback: map[int][2]float64{1: {1, 1}}}
	render, reference := c.transientRenderer(opening), c.renderer(opening, true)
	group := c.tracks(opening)[0]
	group.lo, group.hi = lo[:1], hi[:1]
	for _, v := range []float64{0, .25, .5, .75, 1} {
		got, want := render(v), reference(v)
		if !slices.Equal(got[etiAttackSamples:], want[etiAttackSamples:]) {
			t.Fatalf("changed sustain at %g", v)
		}
		if same := slices.Equal(got, want); same != (v == 0 || v == 1) {
			t.Fatalf("unexpected attack at %g", v)
		}
		// Subtract the slow pole using the original group gain. The residual
		// should retain transient energy across the phase change.
		slow := make([]float64, etiAttackSamples)
		group.add(slow, v)
		for i, s := range slow {
			got[i] -= s
			want[i] -= s
		}
		if !(math.Abs(kit.RMS(got[:etiAttackSamples])-kit.RMS(want[:etiAttackSamples])) < 1e-12) {
			t.Fatalf("changed transient energy at %g", v)
		}
	}
	c.lo, c.hi = lo[:1], hi[:1]
	if !slices.Equal(c.transientRenderer(opening)(.5), c.renderer(opening, true)(.5)) {
		t.Fatal("changed a sustained-only group")
	}
}

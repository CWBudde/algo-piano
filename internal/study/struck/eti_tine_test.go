package struck

import (
	"math"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestTineUnloadedLimit(t *testing.T) {
	f := forkPatch{Position: .27, Damping: .18, Modes: []float64{292, 859, 2799}, Anchors: []forkAnchor{{1, 44, .03}}}
	modes, _ := tineBeam{}.modes(f)
	for i, j := range []int{1, 2, 4} {
		m := modes[i]
		if math.Abs(m.Tip-1) > 1e-10 || math.Abs(m.Contact-forkParticipation(j, .27)) > 1e-10 {
			t.Fatalf("mode %d: %+v", j, m)
		}
	}
	p := resonatorParams{BarHz: 33, BarLoss: 2, Coupling: 7, Recontact: true, TipLoss: .2}
	base := resonatorMotion(44, f.Modes, .1, .5, .27, .18, p, nil)
	y := tineMotion(44, f.Modes, .1, .5, .27, .18, p, nil, modes, tineLength)
	if kit.Peak(kit.Sub(base[:len(y)], y)) > 1e-9 {
		t.Fatal("unloaded shapes changed contact or readout")
	}
}

func TestTineLoadingAndBounds(t *testing.T) {
	f := forkPatch{Position: .27, Damping: .2, Modes: []float64{280, 835, 1658, 2709}, Anchors: []forkAnchor{{1, 40.4, .01}}}
	_, before := tineBeam{}.modes(f)
	b := tineFitBeam(f)
	profile, after := b.modes(f)
	if !(after < before && after < .02) {
		t.Fatalf("log ratio error %g -> %g", before, after)
	}
	for _, mass := range []float64{.15, 8} {
		for _, decay := range []float64{.5, 80} {
			for i := range profile {
				profile[i].Mass = mass
				profile[i].Decay = decay
			}
			y := tineMotion(41, f.Modes, 1, .5, .27, .2, resonatorParams{}, nil, profile, tineLength)
			if !kit.Finite(y) || kit.Peak(y) > 10 || kit.Peak(y) == 0 {
				t.Fatal("invalid modal response")
			}
		}
	}
}

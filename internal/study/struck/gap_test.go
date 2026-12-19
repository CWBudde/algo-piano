package struck

import (
	"math"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestGapMix(t *testing.T) {
	lo := gapRoot{key: 48, hz: 130, level: 1, modes: []gapMode{
		{130, 1, 1, 1, 1}, {130.2, .5, .5, .1, 1}, {260, 2, 2, .4, 2}, {390, 3, 3, .3, 3},
	}}
	hi := gapRoot{key: 72, hz: 520, level: 1, modes: []gapMode{
		{520, 3, 3, 1i, 1}, {1040, 6, 6, .3, 2}, {1560, 9, 9, .0001, 3},
	}}
	mix := gapMix(lo, hi, 60, false)
	for i, want := range []float64{2, 1, 4, 3, 2, 4, 9} {
		if mix[i].sustain != want {
			t.Errorf("mode %d rate %g, want %g", i, mix[i].sustain, want)
		}
	}
	if mix[0].hz != 260 || math.Abs(mix[1].hz-260.2) > 1e-10 {
		t.Fatal("incorrect harmonic shift")
	}
	plain := gapRender(mix, sr, false)
	damped := gapRender(mix, sr, true)
	if !slices.Equal(plain[:opening+1], damped[:opening+1]) || slices.Equal(plain, damped) {
		t.Fatal("expected identical opening and different decay")
	}
	if math.Abs(kit.RMS(damped[:opening])-1) > 1e-10 {
		t.Fatal("unexpected opening RMS")
	}
	for _, k := range []int{47, 48, 72, 73} {
		if kit.Run(func() { gapMix(lo, hi, k, false) }) == nil {
			t.Errorf("accepted target %d", k)
		}
	}
}

func TestGapRateSwitch(t *testing.T) {
	m := gapMode{hz: 440, rate: 1, sustain: 3, z: 1}
	x := gapRender([]gapMode{m}, sr+1, true)
	// At one second the oscillator has completed 440 cycles.
	if math.Abs(x[sr]-math.Exp(-.2-3*.8)) > 1e-10 {
		t.Fatalf("incorrect accumulated damping %g", x[sr])
	}
}

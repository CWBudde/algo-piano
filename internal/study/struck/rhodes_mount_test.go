package struck

import (
	"math"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestMountEnergyUnits(t *testing.T) {
	// Unit launch energy, half left in the hammer. Damped oscillator
	// frequency 3 and decay rate 4 imply a natural frequency of 5.
	var h mountHandoff
	h.capture([]forkCoordinate{{omega: 3, decay: 4, q: .2}}, sr/50, 2, math.Sqrt2, .5)
	if math.Abs(h.Hammer-.5) > 1e-12 || math.Abs(h.Modes[0]-.5) > 1e-12 || h.TimeMS != 20 {
		t.Fatal(h)
	}
}

func TestMountReadout(t *testing.T) {
	m := impactFixture()
	m.Models = map[string]impactLaw{"both": {1, 1.5, .1}}
	v := mountBasis(29, .27, 1000)
	want, _ := v.render(m, 8, opening)
	var full, bend mountTrace
	v.renderMount(m, 8, opening, mountReadout{}, &full)
	v.renderMount(m, 8, opening, mountReadout{elastic: true}, &bend)
	if !slices.Equal(full.Handoff.Modes, bend.Handoff.Modes) {
		t.Fatal("readout changed mechanics")
	}
	if !slices.Equal(want, v.pickup(m, full, bend, 0)) {
		t.Fatal("baseline changed")
	}
	e := v.energy(29, 8, "test", full, bend)
	sum := e.Fundamental + e.FirstOvertone + e.Higher + e.Other
	if math.Abs(sum-kit.Sum(e.Handoff.Modes)) > 1e-12 || sum <= 0 || sum+e.Handoff.Hammer > 1.001 {
		t.Fatal(e)
	}
	// Pure translation and rotation must cancel before nonlinear pickup.
	for j := range v.modes {
		mode := &v.modes[j]
		mode.Tip = mode.Root + mode.length*mode.Slope
	}
	x, z := v.mountWeights(mountReadout{elastic: true})
	if kit.Peak(x) > 1e-12 || kit.Peak(z) > 1e-12 {
		t.Fatal("rigid motion leaked into bending", kit.Peak(x), kit.Peak(z), v.modes[0].Tip)
	}
}

func TestMountHoldout(t *testing.T) {
	for _, r := range etiHeldRanks(etiJob{key: 28, ranks: jointDense}) {
		if slices.Contains(etiTrain[2], r) {
			t.Fatalf("training rank %d in holdout", r)
		}
	}
}

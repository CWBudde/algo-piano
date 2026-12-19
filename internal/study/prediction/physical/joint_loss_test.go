package physical

import (
	"math"
	"slices"
	"testing"
)

func TestJointLoss(t *testing.T) {
	keys := []int{85, 88, 92}
	seed := keyMechanics{group: group{count: 3, cents: .85, s: stringFit{hz: 1400, loss: 2, slope: .5}, damping: lossShape{lag: 3, weight: 1}}}
	start := lossFit{bridgeProfile{1200, [3]float64{2, 2, 2}}, sharedMode{1400, 12, .5, 85, 4}, []keyMechanics{seed, seed, seed}}
	score := func(i int, m keyMechanics) float64 {
		if m.s.loss < .15 || m.s.loss > 12 || m.s.slope < 0 || m.s.slope > 1.5 || math.Abs(m.damping.weight) > 4 || m.strength < 0 || m.strength > 4 || m.resonance.mix < 0 || m.resonance.mix > 1 || m.s.hz != seed.s.hz || m.wires != seed.wires || m.cents != seed.cents {
			t.Fatal(m)
		}
		return math.Abs(m.s.loss-1) + math.Abs(m.s.slope-.25) + math.Abs(m.damping.weight-.5) + math.Abs(m.strength-float64(i+1)) + math.Abs(m.resonance.mix-.75)
	}
	fixed := start.refine(keys, score, false)
	joint := start.refine(keys, score, true)
	if start.strings[0] != seed || fixed.profile != start.profile || fixed.mode != start.mode || joint.profile.gain != [3]float64{1, 2, 3} {
		t.Fatal(start, fixed, joint)
	}
	for i, k := range keys {
		if score(i, joint.at(i, k)) != 0 || score(i, fixed.at(i, k)) >= score(i, start.at(i, k)) {
			t.Fatal(k)
		}
	}
	tie := start.refine(keys, func(int, keyMechanics) float64 { return 1 }, true)
	if tie.profile != start.profile || tie.mode != start.mode || !slices.Equal(tie.strings, []keyMechanics{start.at(0, 85), start.at(1, 88), start.at(2, 92)}) {
		t.Fatal("tie changed model")
	}
}

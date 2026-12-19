package physical

import (
	"math"
	"testing"
)

func TestJointBridgeStereo(t *testing.T) {
	// Opposite phase in the microphones should not erase D7.
	left, right := make([]float64, rate), make([]float64, rate)
	for i := range left {
		phase := 2 * math.Pi * float64(i) / rate
		main := math.Sin(2100 * phase)
		remote := .01 * math.Sin(2375*phase)
		if i >= rate*2/5 {
			remote *= .1
		}
		left[i], right[i] = main+remote, main-remote
	}
	b := StereoBridgeBands(left, right)
	if math.Abs(b.main.hz-2100) > .02 || math.Abs(b.level+40) > .12 || math.Abs(b.decay+20) > .01 {
		t.Fatal("wrong pooled spectrum", b)
	}
}

func TestJointBridgeLimits(t *testing.T) {
	for _, r := range reactiveGrid()[1:] {
		for _, step := range []float64{1, .5, .25} {
			for _, trial := range bridgeSteps(r, step) {
				if trial.Frequency < 1800 || trial.Frequency > 3000 || trial.Q < 12 || trial.Q > 600 || trial.Mass < .04 || trial.Mass > 2.56 {
					t.Fatal(r, trial)
				}
				changes := 0
				for _, changed := range []bool{r.Mass != trial.Mass, r.Frequency != trial.Frequency, r.Q != trial.Q} {
					if changed {
						changes++
					}
				}
				if changes != 1 {
					t.Fatal("expected a single coordinate step")
				}
			}
		}
	}
}

func TestJointBridgeHoldout(t *testing.T) {
	k := fittedKey{}
	k.Key = 97
	k.Vel = []int{32, 127}
	targets := []bridgeTarget{{key: k}}
	// Include an unavailable velocity in place of a training strike.
	refs := map[[2]int]BridgeBands{{97, 80}: {}, {97, 127}: {}}
	defer func() {
		if recover() != "missing stereo bridge reference" {
			t.Fatal("mismatched training velocities accepted")
		}
	}()
	newJointStudy(sympatheticFixture()[:1], 0, board3{}, targets, refs)
}

func TestJointBridgeChoice(t *testing.T) {
	panel := sympatheticFixture()[:2]
	targets := make([]bridgeTarget, len(panel))
	refs := map[[2]int]BridgeBands{}
	truth := fixedBridge(80)
	for i := range panel {
		k := &targets[i].key
		k.Key = 97 + i
		k.Vel = []int{32, 127}
		k.Loss = func(int, []float64) (float64, float64) { return .1, 0 }
		for _, v := range k.Vel {
			r := truth
			p := bridgeStrike(panel, i, 1, v, false, 0, &r)
			refs[[2]int{k.Key, v}] = StereoBridgeBands(p.Total, p.Total)
		}
	}
	study := newJointStudy(panel, 1, board3{}, targets, refs)
	if study.remoteWeight != 4 {
		t.Fatal("expected one eligible neighbor strike")
	}
	for i := range panel {
		for l, v := range targets[i].key.Vel {
			p := sympatheticStrike(panel, i, 1, v, false, 0)
			c := study.cost(i, l, 0, p.Total)
			if (c.RemoteLevel > 0) != (i == 0 && v == 127) || c.PeakChange != 0 {
				t.Fatal("wrong sympathetic or opening term", i, v, c)
			}
		}
	}
	start := bridgeModel{panel: panel, bridge: reactiveGrid()[1]}
	chosen := study.choose(start, []ReactiveProbe{truth, fixedBridge(127)})
	if chosen.bridge != truth || !(study.score(chosen) < study.score(start)) {
		t.Fatal(chosen.bridge)
	}
}

func TestJointBridgeRollsBackSweep(t *testing.T) {
	original := sympatheticFixture()[:2]
	panel := append([]keyMechanics(nil), original...)
	settings := []stringAdjustment{{scale: 1}, {scale: 1}}
	// The first key wants higher pitch by itself. That move raises
	// the cost of the second key by more than the local improvement.
	score := func(i int) float64 {
		shift := panel[0].s.hz - original[0].s.hz
		if i == 0 {
			return math.Abs(shift - 6)
		}
		return 3 * math.Abs(shift)
	}
	got := adjustStrings(panel, original, settings, score, 0, 1)
	if panel[0].s.hz != original[0].s.hz || got[0].cents != 0 {
		t.Fatal("accepted a worse full-panel score")
	}
}

package physical

import (
	"slices"
	"testing"
)

func TestRecheckGrid(t *testing.T) {
	var k fittedKey
	k.group = group{s: stringFit{467, .0008, 1, .37, 1.7e9, .09}, count: 2, cents: 1.65, damping: lossShape{lag: 15}}
	k.strength, k.hammer = 2, 4
	// A loss that only improves when unison, strength and damping all
	// change together. The local search must then move weight off zero.
	seen := map[keyMechanics]bool{}
	got := recheckGrid(k, func(trial fittedKey) float64 {
		m := trial.mechanics()
		if seen[m] {
			t.Fatal("duplicate evaluation", m)
		}
		seen[m] = true
		if m.count == 3 && m.cents == .85 && m.strength == .25 && m.s.loss >= 1.5 {
			d, w := m.s.loss-1.625, m.damping.weight+.375
			return d*d + w*w
		}
		return 1
	})
	want := k.mechanics()
	want.count, want.cents, want.strength = 3, .85, .25
	want.s.loss, want.damping.weight = 1.625, -.375
	if got.mechanics() != want {
		t.Fatal(got.mechanics())
	}
	var coarse int
	for m := range seen {
		if m.damping.weight == 0 && (m.s.loss == .5 || m.s.loss == 1 || m.s.loss == 1.5) {
			coarse++
		}
	}
	if coarse != 36*3 {
		t.Fatalf("evaluated %d coarse settings, want 108", coarse)
	}
}

func TestRecheckBoundsAndTies(t *testing.T) {
	for _, d := range []lossShape{{}, {10, -4}, {10, 4}} {
		for _, loss := range []float64{.15, 12} {
			var k fittedKey
			k.count, k.cents, k.strength = 3, 3, 2
			k.damping, k.s.loss = d, loss
			got := recheckGrid(k, func(trial fittedKey) float64 {
				if trial.s.loss < .15 || trial.s.loss > 12 || trial.damping.weight < -4 || trial.damping.weight > 4 ||
					(d.lag == 0 && trial.damping.weight != 0) {
					t.Fatal(trial.mechanics())
				}
				return 1
			})
			if got.mechanics() != k.mechanics() {
				t.Fatal("changed incumbent on tie", got.mechanics())
			}
		}
	}
}

func TestRecheckUsesTrainingPair(t *testing.T) {
	var k fittedKey
	k.group = group{s: stringFit{2093, .003, .15, .12, 4e9, .115}, count: 1}
	k.Vel = []int{32, 127}
	k.hammer = 2
	b := board3{low: 240, high: 10000, decay: .25}
	want := k
	want.count, want.cents, want.strength, want.s.loss = 2, .85, 1, .65
	refs := [2]Estimate{want.predict(32, b), want.predict(127, b)}
	var calls [2]int
	k.Loss = func(layer int, y []float64) (float64, float64) {
		solver := calls[layer] % 2
		calls[layer]++
		if slices.Equal(y, refs[layer].Audio[solver]) {
			return 0, 0
		}
		return 1, 0
	}
	before := k.mechanics()
	got := recheckMechanics(k, b)
	if got.mechanics() != want.mechanics() || k.mechanics() != before ||
		calls[0] != calls[1] || calls[0] < 2*36*2 {
		t.Fatal(got.mechanics(), calls)
	}
}

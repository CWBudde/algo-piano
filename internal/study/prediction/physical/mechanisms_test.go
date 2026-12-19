package physical

import (
	"math"
	"slices"
	"strings"
	"testing"
)

func TestMechanismIsolation(t *testing.T) {
	base := keyMechanics{group: group{s: stringFit{2370, .004, 7, .1, 9e9, .115}, count: 2, cents: .85}, strength: 1}
	for key, count := range map[int]int{28: 13, 57: 1, 98: 74} {
		m := base
		if key == 28 {
			m.s.hz = 41
		}
		trials := mechanismTrials(key, m)
		if len(trials) != count || trials[0] != (mechanismTrial{name: "joint", m: m}) {
			t.Fatalf("key %d has %d trials", key, len(trials))
		}
		names := make(map[string]bool)
		for _, trial := range trials {
			if names[trial.name] {
				t.Fatal("duplicate trial", trial.name)
			}
			names[trial.name] = true
			want := m
			switch {
			case strings.HasPrefix(trial.name, "attack"):
				if !(trial.mobility > 0) {
					t.Fatal(trial)
				}
			case strings.HasPrefix(trial.name, "spacing"):
				want.cents = trial.m.cents
				if want.cents < 0 || want.cents > 3 || want.cents == m.cents {
					t.Fatal(trial)
				}
			case strings.HasPrefix(trial.name, "ratio"):
				want.hammer.massKg = trial.m.hammer.massKg
				if math.Abs(want.hammer.massKg-.008*math.Pow(260/m.s.hz, .15+trial.exponent)) > 1e-14 {
					t.Fatal(trial)
				}
			}
			if trial.m != want {
				t.Fatal(trial.name, trial.m)
			}
		}
	}
}

func TestMechanicalRadiation(t *testing.T) {
	m := keyMechanics{group: group{s: stringFit{2370, .004, 7, .1, 9e9, .115}, count: 2, cents: .85}, strength: 1}
	b := board3{low: 240, high: 6000, decay: .5, weights: [8]float64{1, 2, .5}}
	for _, wave := range []bool{false, true} {
		force := make([]float64, rate)
		y := b.apply(m.coupledTrace(32, rate, wave, m.strength, m.hammer, force))
		modes := b.radiate(force, make([]float64, rate))
		p := (mechanismTrial{m: m}).strike(32, wave, b)
		q := (mechanismTrial{m: m, mobility: .25}).strike(32, wave, b)
		if !slices.Equal(y, p.Signal) || slices.Equal(y, q.Signal) || p.Exit != q.Exit || p.Impulse != q.Impulse {
			t.Fatal("force observation changed contact or failed to radiate", wave)
		}
		var impulse float64
		for i, x := range y {
			impulse += force[i] / rate
			if q.Signal[i] != x+.25*modes[i] {
				t.Fatal("incorrect force path", wave, i)
			}
		}
		if math.Abs(impulse-q.Impulse) > 1e-12 {
			t.Fatal("inconsistent impulse", wave)
		}
	}
}

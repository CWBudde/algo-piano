package physical

import (
	"math"
	"slices"
	"testing"
)

func TestGeometryChanges(t *testing.T) {
	m := keyMechanics{group: group{s: stringFit{2370, .004, 7, .1, 9e9, .115}, count: 2, cents: .85, law: felt{loss: .25}}, hammer: hammers3()[3]}
	seen := map[string]bool{}
	geometryChanges(m, func(stage string, p keyMechanics) {
		if seen[stage] {
			t.Fatal("duplicate", stage)
		}
		seen[stage] = true
		want := m
		if stage != "joint" {
			step := -1.
			if stage[len(stage)-1] == '+' {
				step = 1
			}
			switch stage[:len(stage)-1] {
			case "hammer":
				want.hammer.massKg = m.hammer.massAt(m.s.hz) * (1 + .25*step)
			case "string":
				want.stringMassKg = .012 * math.Pow(260/m.s.hz, .65) * (1 + .25*step)
			case "position":
				want.s.position += step * .025
			case "stretch":
				want.s.b *= math.Exp2(step)
			case "felt":
				want.s.stiffness *= math.Exp2(step)
			case "width":
				want.hammer.width = (step + 1) * .012
			default:
				t.Fatal(stage)
			}
		}
		if want != p {
			t.Fatal(stage, p, want)
		}
	})
	if len(seen) != 13 || !seen["joint"] {
		t.Fatal(seen)
	}
}

func TestGeometryReference(t *testing.T) {
	for _, hz := range []float64{41, 262, 2370} {
		m := keyMechanics{group: group{s: stringFit{hz, .0004, 1, .04, 4e9, .115}, count: 3, cents: .85, law: felt{loss: .25}}, strength: 1, hammer: hammers3()[3]}
		for _, wave := range []bool{false, true} {
			ref := m.coupled(32, rate, wave, m.strength, m.hammer)
			p := m.feedbackStrike(32, wave, contactCase{name: "native"})
			if !slices.Equal(ref, p.Signal) {
				t.Fatal("trace changed prediction", hz, wave)
			}
			g := m.group
			g.stringMassKg = m.wireGroupMass()
			if !slices.Equal(ref, g.coupled(32, rate, wave, m.strength, m.hammer)) {
				t.Fatal("mass mismatch", hz, wave)
			}
			g.stringMassKg *= 1.25
			if slices.Equal(ref, g.coupled(32, rate, wave, m.strength, m.hammer)) {
				t.Fatal("mass ignored", hz, wave)
			}
		}
	}
}

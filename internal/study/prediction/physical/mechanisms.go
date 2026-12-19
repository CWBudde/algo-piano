package physical

import (
	"fmt"
	"math"
)

// MechanismStudy enumerates independent trials. The reducer pools costs
// across both panels before selecting a common attack gain or mass slope.
type MechanismStudy struct {
	TrebleLoss func(key, velocity int, hz float64, signal []float64) (attack, beat float64)
	Emit       func(GeometryProbe, *MechanismMetrics)
}

type MechanismMetrics struct {
	Mobility, MassExponentDelta, TrainAttack, TrainBeat float64
}

type mechanismTrial struct {
	name               string
	m                  keyMechanics
	mobility, exponent float64
}

func mechanismTrials(key int, base keyMechanics) []mechanismTrial {
	trials := []mechanismTrial{{name: "joint", m: base}}
	switch {
	case key >= 81:
		// Transfer force to the board modes only. The gain is shared across
		// keys, solvers and dynamics. Zero is the joint reference.
		for i := -12; i <= 0; i++ {
			trials = append(trials, mechanismTrial{name: fmt.Sprintf("attack%d", i), m: base, mobility: math.Exp2(float64(i))})
		}
		if base.count >= 2 {
			for i := 0; i <= 60; i++ {
				m := base
				m.cents = float64(i) / 20
				if m.cents != base.cents {
					trials = append(trials, mechanismTrial{name: fmt.Sprintf("spacing%03d", i*5), m: m})
				}
			}
		}
	case key <= 43:
		// Preserve the 8 g anchor at 260 Hz and positive mass slopes
		// for both hammer and wire group. The launch curve stays fixed.
		for i := -6; i <= 6; i++ {
			if i == 0 {
				continue
			}
			m := base
			d := float64(i) / 50
			m.hammer.massKg = base.hammer.massAt(m.s.hz) * math.Pow(260/m.s.hz, d)
			trials = append(trials, mechanismTrial{name: fmt.Sprintf("ratio%+d", i*2), m: m, exponent: d})
		}
	}
	return trials
}

// The extra path is an observation of force, with no mechanical feedback.
// Exclude the direct term to avoid injecting an unfiltered copy of contact.
func (t mechanismTrial) strike(v int, wave bool, b board3) ContactProbe {
	var load []float64
	if t.mobility != 0 {
		load = make([]float64, rate)
	}
	p := t.m.feedbackLoad(v, wave, contactCase{name: "native"}, load)
	p.Signal = b.apply(p.Signal)
	if load != nil {
		modes := b.radiate(load, make([]float64, rate))
		for i, x := range modes {
			p.Signal[i] += t.mobility * x
		}
	}
	return p
}

func (study MechanismStudy) trace(k fittedKey, b board3, target int) {
	for _, t := range mechanismTrials(k.Key, k.mechanics()) {
		var train float64
		metrics := MechanismMetrics{Mobility: t.mobility, MassExponentDelta: t.exponent}
		n := float64(2 * len(k.Vel))
		for i, v := range k.Vel {
			for j := range 2 {
				p := t.strike(v, j == 1, b)
				loss, _ := k.Loss(i, p.Signal)
				train += loss
				if k.Key >= 81 {
					attack, beat := study.TrebleLoss(k.Key, v, p.Hz, p.Signal)
					metrics.TrainAttack += attack / n
					metrics.TrainBeat += beat / n
				}
			}
		}
		for j, solver := range []string{"modal", "dwg"} {
			p := t.strike(target, j == 1, b)
			p.Key, p.Stage, p.Solver = k.Key, t.name, solver
			study.Emit(t.m.geometryProbe(p, train/n), &metrics)
		}
	}
}

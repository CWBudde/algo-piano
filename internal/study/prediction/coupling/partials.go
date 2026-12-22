package coupling

import (
	"math"

	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

// PartialBalance tracks the energy of one relative sine coordinate summed
// over the struck wires (J). The moving endpoint's kinetic cross term is
// outside this subsystem. Endpoint and Load are signed work into it.
type PartialBalance struct {
	Energy, Endpoint, Load float64
	Intrinsic              [3]float64 // energy dissipated per struck wire
}

// PartialTrace observes a direct strike without changing its state.
// Each step covers the fundamental and second partial respectively.
type PartialTrace struct {
	Force, Reaction [][]float64
	Steps           [][2]PartialBalance
	MaxResidual     float64
	previous        [3][2]float64
}

// TraceImpact is the one-second Impact solve with additional measurements.
func (wire WireLoss) TraceImpact(s Surface, keys []physical.CampaignKey, source int, impact, gravity, gap float64, modes []Mode, shape [][]float64, loss float64, mass []float64) (hammer, reaction []float64, audit Audit, trace *PartialTrace) {
	trace = &PartialTrace{Steps: make([][2]PartialBalance, 48000)}
	hammer, reaction, audit = wire.impact(s, keys, source, impact, gravity, gap, modes, shape, loss, mass, false, trace)
	return
}

func (t *PartialTrace) record(s *System, i, start, count int, loads [3]float64) {
	if i == 0 {
		for j := range count {
			if len(s.wires[start+j].modes) < 2 {
				panic("missing second partial")
			}
			t.Force = append(t.Force, make([]float64, len(t.Steps)))
			t.Reaction = append(t.Reaction, make([]float64, len(t.Steps)))
		}
	}
	var input [2]float64
	for j := range count {
		t.Force[j][i] = loads[j]
		t.Reaction[j][i] = s.Reaction(start + j)
		w := &s.wires[start+j]
		du, _ := s.motion(w)
		for n := range t.Steps[i] {
			p := &t.Steps[i][n]
			m := &w.modes[n]
			// advance leaves dv intact. The common load acts on velocity
			// after the midpoint solve, without moving the coordinate.
			v := t.previous[j][n]
			mid, pre := v+m.dv, v+2*m.dv
			input[n] += 2 * s.h * m.patch * loads[j] * mid
			p.Energy += m.energy()
			p.Intrinsic[j] = 2 * s.h * m.damping * mid * mid
			p.Endpoint -= 2 * m.cross * du * mid
			p.Load += .5 * m.mass * (m.v - pre) * (m.v + pre)
			t.previous[j][n] = m.v
		}
	}
	for n, p := range t.Steps[i] {
		old := 0.
		if i > 0 {
			old = t.Steps[i-1][n].Energy
		}
		loss := p.Intrinsic[0] + p.Intrinsic[1] + p.Intrinsic[2]
		t.MaxResidual = max(t.MaxResidual, math.Abs(p.Energy-old-input[n]+loss-p.Endpoint-p.Load))
	}
}

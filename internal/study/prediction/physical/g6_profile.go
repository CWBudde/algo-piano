package physical

import (
	"fmt"
	"math"
)

func emitG6Wires(k fittedKey, m keyMechanics, b board3, target int, stage string, observe func(DecayProbe)) {
	for _, v := range []int{k.Vel[0], k.Vel[1], target} {
		for j, solver := range []string{"modal", "dwg"} {
			t := m.endpoints(v, j == 1, rate)
			observe(DecayProbe{Key: k.Key, Velocity: v, Hz: m.s.hz, Strength: m.strength, Wires: m.count, Stage: stage, Solver: solver, Signal: b.apply(t.Mean), Endpoints: t})
		}
	}
}

// Excite only the middle wire. With no hammer interaction, every
// nonzero response on the other two wires came through the bridge.
func (m keyMechanics) bridgeTransfer(wave bool) float64 {
	b := m.ports(wave, m.strength, m.hammer.width)
	var energy [3]float64
	for j := range b.count {
		advance := b.wires[j].advance
		b.wires[j].advance = func(f float64) (float64, float64) {
			x, out := advance(f)
			energy[j] += out * out
			return x, out
		}
	}
	force := [3]float64{0, 1, 0}
	var wire [3]float64
	for range rate {
		b.step(force, &wire)
		force[1] = 0
	}
	return math.Sqrt((energy[0] + energy[2]) / energy[1])
}

// Only the gap choice sees the training objective. The two profiles
// change one mechanical variable at a time from the same reference.
func profileG6(k fittedKey, base keyMechanics, b board3, target int, score func(keyMechanics) float64, observe func(DecayProbe), lowest float64) string {
	if k.Key != 91 || target != 32 || base.strength != 0 || base.count != 3 || len(k.Vel) != 2 || k.Vel[0] != 80 || k.Vel[1] != 127 {
		panic("expected uncoupled G6 pp reference")
	}
	gap, _ := searchWires(base, "tuned_contact", score)
	report := fmt.Sprintf(" center=%.8f initial_cents=%g lowest_tried=%.8f participation=%v gaps_m=%v", base.s.hz, k.cents, lowest, base.wires.participation, gap.wires.gap)
	for _, strength := range []float64{0, .25, 1, 2, 4, 6, 8, 12} {
		m := base
		m.strength = strength
		report += fmt.Sprintf("\nstrength=%g modal_transfer=%.9g dwg_transfer=%.9g", strength, m.bridgeTransfer(false), m.bridgeTransfer(true))
		emitG6Wires(k, m, b, target, "bridge", observe)
		m.wires.gap = gap.wires.gap
		emitG6Wires(k, m, b, target, "bridge_gap", observe)
	}
	for i := 0; i <= 32; i++ {
		hz := 1574.5 + float64(i)/8
		m := base
		m.wires.shift[0] += 1200*math.Log2(hz/base.s.hz) - m.offset(0)
		if m.offset(0) >= m.offset(1) {
			panic("wire order changed")
		}
		emitG6Wires(k, m, b, target, "pitch", observe)
		m.wires.gap = gap.wires.gap
		emitG6Wires(k, m, b, target, "pitch_gap", observe)
	}
	return report
}

package physical

import (
	"math"
	"slices"
	"testing"
)

func TestWireEndpoints(t *testing.T) {
	for _, wave := range []bool{false, true} {
		for _, strength := range []float64{0, 2} {
			m := keyMechanics{group: group{s: stringFit{1579, .004, 1.14, .037, 4e9, .115}, count: 3, cents: 1.6, law: felts()[0]}, strength: strength}
			const n = 12000
			trace := m.endpoints(32, wave, n)
			force := make([]float64, n)
			ref := m.coupledTrace(32, n, wave, strength, m.hammer, force)
			if !slices.Equal(ref, trace.Mean) {
				t.Fatalf("observer changed output wave=%v strength=%v", wave, strength)
			}
			for i, x := range ref {
				if x != (trace.Out[0][i]+trace.Out[1][i]+trace.Out[2][i])/3 {
					t.Fatalf("sum mismatch %d", i)
				}
			}
			last := slices.Max(trace.LastContact[:])
			if last < 1 || last >= n-1 || force[last] <= 0 || slices.Max(force[last+1:]) != 0 {
				t.Fatal("contact mismatch", last)
			}
			if math.IsNaN(trace.PeakCorrection) || (strength == 0) != (trace.PeakCorrection == 0) {
				t.Fatalf("strength %g, correction %g", strength, trace.PeakCorrection)
			}
		}
	}
}

func TestWireTransfer(t *testing.T) {
	m := keyMechanics{group: group{s: stringFit{1579, .004, 1.14, .037, 4e9, .115}, count: 3, cents: 1.6}}
	for _, wave := range []bool{false, true} {
		m.strength = 0
		if m.bridgeTransfer(wave) != 0 {
			t.Fatal("transfer without feedback")
		}
		m.strength = 1
		if !(m.bridgeTransfer(wave) > 0) {
			t.Fatal("no bridge transmission")
		}
		m.wires.participation = [3]float64{0, 1, 0}
		if m.bridgeTransfer(wave) != 0 {
			t.Fatal("disconnected receivers")
		}
		m.wires.participation = [3]float64{}
	}
}

package physical

import (
	"math"
	"slices"
	"testing"
)

func sympatheticFixture() []keyMechanics {
	return []keyMechanics{
		{group: group{s: stringFit{2230, .001, 4, .02, 4e9, .115}, count: 2, cents: 1.65, law: felt{loss: .25}}, strength: 2, hammer: hammers3()[4]},
		{group: group{s: stringFit{2376, .003, 6, .05, 8e9, .135}, count: 3, cents: .85, damping: lossShape{lag: 2, weight: -.25}}, strength: .25},
		{group: group{s: stringFit{2680, .002, 5, .04, 4e9, .155}, count: 1}},
	}
}

func TestSympatheticBypass(t *testing.T) {
	panel := sympatheticFixture()
	m := panel[0]
	m.cents = 0 // equal scale for comparison with the nominal local DWG port
	panel[0] = m
	for _, wave := range []bool{false, true} {
		p := sympatheticStrike(panel, 0, 1, 80, wave, 0)
		if p.ReceiverEnergy != 0 || slices.Max(p.Receiver) != 0 || slices.Min(p.Receiver) != 0 {
			t.Fatal("unconnected key moved", wave)
		}
		ref := m.coupled(80, rate, wave, m.strength, m.hammer)
		for j, x := range ref {
			if !(math.Abs(x-p.Total[j]) < 1e-10) {
				t.Fatal(wave, j, x, p.Total[j])
			}
		}
		q := sympatheticStrike(panel, 0, 1, 80, wave, 2)
		if !(q.ReceiverEnergy > 0 && q.ReceiverEnergy < q.Work && slices.Max(q.Receiver) > 0) {
			t.Fatal("no sympathetic transfer", wave)
		}
	}
}

func TestSympatheticReciprocity(t *testing.T) {
	for _, wave := range []bool{false, true} {
		var h [3][3][200]float64
		for source := range h {
			b := newSympatheticBridge(sympatheticFixture(), wave, 8)
			b.keys[source].outgoing = 1
			for i := range 200 {
				b.scatter()
				for j := range b.keys {
					b.keys[j].local()
				}
				b.scatter()
				for j := range b.keys {
					h[source][j][i] = b.keys[j].outgoing
					b.keys[j].outgoing = 0
				}
			}
		}
		for a := range h {
			for b := range h {
				for i, v := range h[a][b] {
					if !(math.Abs(v-h[b][a][i]) < 1e-14) {
						t.Fatal(wave, a, b, i, v, h[b][a][i])
					}
				}
			}
		}
	}
}

// Include different modal counts, unequal guide impedances and memory in
// the local loads. Audit each step, including the first reflected pulse.
func TestSympatheticEnergy(t *testing.T) {
	for _, wave := range []bool{false, true} {
		for _, c := range []float64{0, .25, 8, 64, 1e8} {
			b := newSympatheticBridge(sympatheticFixture(), wave, c)
			var work, loss float64
			for i := range 1500 {
				var f [3]float64
				if i < 200 {
					f[0] = math.Cos(float64(i) * .27)
				}
				_, _, l := b.step(0, 1, f)
				work += f[0] * b.keys[0].meter.wires[0].speed / rate
				loss += l
				residual := loss - work
				for j := range b.keys {
					stored, dissipated := b.keys[j].energy()
					residual += stored + dissipated
				}
				if !(math.Abs(residual) < 1e-14 && l >= 0) {
					t.Fatal(wave, c, i, residual, l)
				}
			}
		}
	}
}

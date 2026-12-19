package physical

import (
	"math"
	"testing"
)

func TestPolarBridgeEnergy(t *testing.T) {
	panel := sympatheticFixture()
	for _, wave := range []bool{false, true} {
		for _, c := range []float64{-12, 12} {
			axis := DualAxisProbe{Ratio: .6, AxisCents: c}
			b := makeStringBridge(panel, wave, 0, &axis)
			r := fixedBridge(80)
			b.connect(&r)
			var norm float64
			for i := range b.keys {
				norm += b.keys[i].weight * b.keys[i].weight
			}
			if math.Abs(norm-1) > 1e-14 {
				t.Fatal("unnormalized projection", norm)
			}
			for i := range panel {
				if math.Abs(b.keys[i+len(panel)].weight/b.keys[i].weight-axis.Ratio) > 1e-14 {
					t.Fatal("wrong ratio")
				}
			}
			var work, loss float64
			for i := range 2400 {
				var f [3]float64
				if i < 200 {
					f[0] = math.Cos(float64(i) * .27)
				}
				_, _, l := b.step(0, 1, f)
				work += f[0] * b.keys[0].meter.wires[0].speed / rate
				loss += l
				residual := loss + r.FinalStorage - work
				for j := range b.keys {
					stored, dissipated := b.keys[j].energy()
					residual += stored + dissipated
				}
				if !(math.Abs(residual) < 1e-14 && l >= 0) {
					t.Fatal(wave, c, i, residual, l)
				}
			}
			stored, dissipated := b.keys[1+len(panel)].energy()
			if !(stored+dissipated > 0) {
				t.Fatal("no secondary transfer")
			}
		}
	}
}

func TestPolarBridgeForceAndReturn(t *testing.T) {
	panel := sympatheticFixture()
	for _, wave := range []bool{false, true} {
		axis := DualAxisProbe{Ratio: .35, AxisCents: -6}
		direct := sympatheticStrike(panel, 0, 1, 80, wave, 0)
		off := axisStrike(panel, 0, 1, 80, wave, 0, nil, &axis)
		if off.Work != direct.Work || off.SideEnergy != 0 || off.ReceiverEnergy != 0 {
			t.Fatal("secondary moved without bridge drive", wave)
		}
		for i, sample := range direct.Total {
			if math.Abs(off.Total[i]-sample/math.Hypot(1, axis.Ratio)) > 1e-12 {
				t.Fatal("unexpected observation", i)
			}
		}
		r := fixedBridge(127)
		p := axisStrike(panel, 0, 1, 80, wave, 0, &r, &axis)
		if !(p.Returned > 0 && p.SideReceiverEnergy > 0 && p.SideReceiverEnergy < p.ReceiverEnergy &&
			p.SideEnergy > p.SideReceiverEnergy && p.SideEnergy < p.Work) {
			t.Fatal("missing transfer", wave, axis)
		}
	}
}

// The shared mass and local filters must scatter reciprocally even
// between different axes with distinct impedances and local strengths.
func TestPolarBridgeReciprocity(t *testing.T) {
	for _, wave := range []bool{false, true} {
		var h [6][6][200]float64
		for source := range h {
			b := makeStringBridge(sympatheticFixture(), wave, 0, &DualAxisProbe{Ratio: .6, AxisCents: 3})
			r := fixedBridge(32)
			b.connect(&r)
			b.keys[source].incident = 1
			for i := range 200 {
				b.osc.scatter(b.keys)
				for j := range b.keys {
					h[source][j][i] = b.keys[j].outgoing
					b.keys[j].incident = 0
				}
			}
		}
		for a := range h {
			for b := range h {
				for i, v := range h[a][b] {
					if !(math.Abs(v-h[b][a][i]) < 1e-14) {
						t.Fatal(wave, a, b, i)
					}
				}
			}
		}
	}
}

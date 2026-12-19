package physical

import (
	"math"
	"slices"
	"testing"
)

func TestReactiveBypassAndReturn(t *testing.T) {
	panel := sympatheticFixture()
	for _, wave := range []bool{false, true} {
		p := bridgeStrike(panel, 0, 1, 80, wave, 0, &ReactiveProbe{})
		ref := sympatheticStrike(panel, 0, 1, 80, wave, 0)
		if !slices.Equal(p.Total, ref.Total) || !slices.Equal(p.Receiver, ref.Receiver) || p.Stored != ref.Stored || p.ReceiverEnergy != 0 {
			t.Fatal("disconnected control changed", wave)
		}
		r := ReactiveProbe{Trial: 1, Mass: .16, Frequency: 2400, Q: 120}
		x := bridgeStrike(panel, 0, 1, 80, wave, 0, &r)
		if !(x.ReceiverEnergy > 0 && r.PeakStorage > r.FinalStorage && r.Returned > 0 && r.Sent > r.Returned && r.Dissipated > 0 && x.BridgeLoss > r.Dissipated) {
			t.Fatal("expected transfer, storage, return and local loss", wave, r)
		}
	}
}

func TestReactiveStepEnergy(t *testing.T) {
	for _, wave := range []bool{false, true} {
		for _, q := range []float64{12, 600, math.Inf(1)} {
			b := newSympatheticBridge(sympatheticFixture(), wave, 0)
			r := ReactiveProbe{Mass: .04, Frequency: 2400, Q: q}
			b.connect(&r)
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
				shared := r.Sent - r.Returned - r.Dissipated - r.FinalStorage
				if !(math.Abs(residual) < 1e-14 && math.Abs(shared) < 1e-14 && l >= 0) {
					t.Fatal(wave, q, i, residual, shared, l)
				}
			}
			if math.IsInf(q, 1) && (r.Dissipated != 0 || r.Returned == 0) {
				t.Fatal("undamped mode", r)
			}
		}
	}
}

func TestReactiveReciprocity(t *testing.T) {
	for _, wave := range []bool{false, true} {
		var h [3][3][300]float64
		for source := range h {
			b := newSympatheticBridge(sympatheticFixture(), wave, 0)
			b.connect(&ReactiveProbe{Mass: .04, Frequency: 2400, Q: 600})
			b.keys[source].incident = 1
			for i := range 300 {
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
						t.Fatal(wave, a, b, i, v, h[b][a][i])
					}
				}
			}
		}
	}
}

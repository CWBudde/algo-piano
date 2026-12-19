package physical

import (
	"math"
	"slices"
	"testing"
)

func TestTransferAudit(t *testing.T) {
	checkTransferAudit(t, SpatialProbe{})
}

func TestSpatialTransferAudit(t *testing.T) {
	checkTransferAudit(t, SpatialProbe{1.25, -.5, -1.5, .25})
}

func checkTransferAudit(t *testing.T, shape SpatialProbe) {
	t.Helper()
	panel := sympatheticFixture()
	for _, wave := range []bool{false, true} {
		for _, ratio := range []float64{-.35, .35} {
			axis := DualAxisProbe{Ratio: .35, AxisCents: -3, DirectionProbe: &DirectionProbe{.6, ratio}}
			r := fixedBridge(80)
			if shape != (SpatialProbe{}) {
				r.Second = bridgeMode{.64, 2375, 300}
				r.Shape = shape
			}
			original, old := axis, r
			want := axisStrike(panel, 0, 1, 80, wave, 0, &old, &original)
			trace := &TransferProbe{}
			got := observedStrike(panel, 0, 1, 80, wave, 0, &r, &axis, trace)
			if r != old || got.Work != want.Work || !slices.Equal(got.Total, want.Total) || !slices.Equal(got.Receiver, want.Receiver) {
				t.Fatal("observation changed the strike")
			}
			if len(trace.Windows) != 7 || len(trace.Streams) != 15 || trace.PeakJ <= 0 {
				t.Fatal("missing measurements")
			}
			for _, w := range trace.Windows {
				w.check()
				if w.D7.Stored > trace.PeakJ+1e-14 {
					t.Fatal(w.D7.Stored, trace.PeakJ)
				}
			}
			p := trace.Windows[6].D7
			var exchange, wire float64
			a, b := projection(ratio)
			x := trace.Streams
			for i, y := range got.Receiver {
				primary := x[1][i] + x[2][i] + x[3][i]
				secondary := x[4][i] + x[5][i] + x[6][i]
				if math.Abs(a*primary+b*secondary-y) > 1e-12*max(1., math.Abs(y)) {
					t.Fatal("wire projection", i)
				}
				for _, j := range []int{7, 11} {
					exchange += x[j][i] * x[j+1][i]
					wire += x[j+3][i]*x[j+3][i] - x[j+2][i]*x[j+2][i]
				}
			}
			if !(math.Abs(exchange-p.In+p.Back) < 1e-13 && math.Abs(wire+p.LocalLoss-exchange) < 1e-13 &&
				p.In > p.Back && p.Back > 0 && math.Abs(p.Stored+p.WireLoss-got.ReceiverEnergy) < 1e-13) {
				t.Fatal(wave, p, wire, exchange)
			}
		}
	}
}

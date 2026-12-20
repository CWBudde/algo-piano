package physical

import (
	"math"
	"testing"
)

func TestMobilityProjection(t *testing.T) {
	for _, wave := range []bool{false, true} {
		for _, shape := range []SpatialProbe{{}, {1.25, -.5, -1.5, .25}} {
			a := DualAxisProbe{Ratio: .35, AxisCents: -3, DirectionProbe: &DirectionProbe{BridgeRatio: .6, RadiationRatio: -.35}}
			r := ReactiveProbe{Trial: 61, Mass: .64, Frequency: 2200, Q: 120, Second: bridgeMode{.32, 2600, 300}, Shape: shape}
			m := &MobilityProbe{}
			trace := &TransferProbe{MobilityProbe: m}
			observedStrike(sympatheticFixture(), 0, 1, 80, wave, 0, &r, &a, trace)
			n := len(m.Coefficients)
			if n != 3 || len(m.traces) != n+3 {
				t.Fatal(n)
			}
			var work, exchange float64
			for i, e := range m.traces[n] {
				for j, c := range m.Coefficients {
					reaction := c[0]*m.traces[n+1][i] + c[1]*m.traces[n+2][i]
					if j == 1 && math.Abs(reaction-e) > 1e-14 {
						t.Fatal(i, e, reaction)
					}
					exchange += 2 * reaction * m.traces[j][i]
				}
				work -= 2 * e * m.traces[1][i]
			}
			d := trace.Windows[len(trace.Windows)-1].D7
			if !(work > 0 && math.Abs(work-d.In+d.Back) < 1e-13 && math.Abs(exchange-r.Dissipated-r.FinalStorage) < 1e-13) {
				t.Fatal(wave, shape, work, exchange)
			}
		}
	}
}

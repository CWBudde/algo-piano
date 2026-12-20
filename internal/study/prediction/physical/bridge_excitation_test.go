package physical

import (
	"math"
	"slices"
	"testing"
)

func TestExcitationDecomposition(t *testing.T) {
	for _, wave := range []bool{false, true} {
		panel := sympatheticFixture()
		a := DualAxisProbe{Ratio: .35, AxisCents: -3, DirectionProbe: &DirectionProbe{BridgeRatio: .6, RadiationRatio: -.35}}
		r := ReactiveProbe{Trial: 61, Mass: .64, Frequency: 2200, Q: 120, Second: bridgeMode{.32, 2600, 300}, Shape: SpatialProbe{1.25, -.5, -1.5, .25}}
		aa, rr := a, r
		control := axisStrike(panel, 0, 1, 80, wave, 0, &rr, &aa)
		x := newExcitationProbe(panel, 0, wave, a, r)
		m := &MobilityProbe{}
		p := observedStrike(panel, 0, 1, 80, wave, 0, &r, &a, &TransferProbe{ExcitationProbe: x, MobilityProbe: m})
		if !slices.Equal(control.Total, p.Total) || !slices.Equal(control.Receiver, p.Receiver) || p.Work != control.Work || !slices.Equal(x.traces[7], m.traces[0]) {
			t.Fatal("probe perturbed strike or flow", wave)
		}
		if !(x.MaxSpeedError < 1e-10 && math.Abs(x.LaunchWork+x.AllReturnWork-p.Work) < 1e-13 && x.FirstWork != 0) {
			t.Fatal(wave, x.MaxSpeedError, x.LaunchWork, x.FirstWork, x.AllReturnWork, p.Work)
		}
		if wave {
			// No first return before the outgoing strike reaches the right delay.
			for i, v := range x.traces[5] {
				if v != 0 {
					if i < 2 || i >= int(rate/panel[0].s.hz) {
						t.Fatal(i)
					}
					break
				}
			}
		}
	}
}

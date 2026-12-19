package physical

import (
	"math"
	"testing"
)

func TestDirectionReadout(t *testing.T) {
	panel := sympatheticFixture()
	for _, wave := range []bool{false, true} {
		strike := func(ratio float64) SympatheticProbe {
			axis := DualAxisProbe{Ratio: .35, AxisCents: -3, DirectionProbe: &DirectionProbe{2, ratio}}
			r := fixedBridge(80)
			return axisStrike(panel, 0, 1, 80, wave, 0, &r, &axis)
		}
		pos, neg, primary := strike(4), strike(-4), strike(0)
		for _, p := range []SympatheticProbe{pos, neg} {
			if p.Work != primary.Work || p.WireLoss != primary.WireLoss || p.Stored != primary.Stored ||
				*p.ReactiveProbe != *primary.ReactiveProbe || p.SideEnergy != primary.SideEnergy || p.SideReceiverEnergy != primary.SideReceiverEnergy || p.SideReceiverEnergy <= 0 {
				t.Fatal("observation changed mechanics", wave)
			}
		}
		check := func(x, y, z []float64) {
			var diff float64
			for i := range x {
				if math.Abs((x[i]+y[i])*math.Hypot(1, 4)/2-z[i]) > 1e-12*max(1., math.Abs(z[i])) {
					t.Fatal("polarity cancellation", wave, i)
				}
				diff += math.Abs(x[i] - y[i])
			}
			if !(diff > 0) {
				t.Fatal("secondary missing", wave)
			}
		}
		check(pos.Total, neg.Total, primary.Total)
		check(pos.Receiver, neg.Receiver, primary.Receiver)
	}
}

func TestDirectionCoupling(t *testing.T) {
	panel := sympatheticFixture()
	for _, wave := range []bool{false, true} {
		var last float64
		for _, c := range []float64{.05, 2} {
			axis := DualAxisProbe{Ratio: .15, AxisCents: 3, DirectionProbe: &DirectionProbe{c, -1}}
			b := makeStringBridge(panel, wave, 0, &axis)
			var norm float64
			for i := range b.keys {
				norm += b.keys[i].weight * b.keys[i].weight
			}
			if math.Abs(norm-1) > 1e-14 || math.Abs(b.keys[len(panel)].weight/b.keys[0].weight-c) > 1e-14 || b.primary != -b.secondary {
				t.Fatal("projection", wave, c, norm)
			}
			r := fixedBridge(127)
			p := axisStrike(panel, 0, 1, 127, wave, 0, &r, &axis)
			if p.SideEnergy == last || math.Abs(p.Stored+p.WireLoss+p.BridgeLoss-p.Work) > 1e-12 {
				t.Fatal("energy", wave, c)
			}
			last = p.SideEnergy
		}
	}
}

func TestDirectionSearch(t *testing.T) {
	got := searchDirections(.15, func(d DirectionProbe) float64 {
		return math.Abs(d.BridgeRatio-.6) + math.Abs(d.RadiationRatio+2)
	})
	if got != [3]DirectionProbe{{.6, .15}, {.15, -2}, {.6, -2}} {
		t.Fatal(got)
	}
	for _, d := range searchDirections(.35, func(DirectionProbe) float64 { return 1 }) {
		if d != (DirectionProbe{.35, .35}) {
			t.Fatal("lost baseline on tie")
		}
	}
}

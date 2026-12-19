package physical

import (
	"math"
	"testing"
)

func TestTensionFixedBendingRigidity(t *testing.T) {
	s := sympatheticFixture()[1].s
	for _, r := range []float64{.98, 1, 1.02} {
		x := retension(s, r)
		for n := 1.; n <= 6; n++ {
			got := x.partial(n) / s.partial(n)
			want := math.Sqrt((r + s.b*n*n) / (1 + s.b*n*n))
			if math.Abs(got-want) > 1e-12 {
				t.Fatal(n, r, got, want)
			}
		}
		if x.loss != s.loss || x.slope != s.slope || x.stiffness != s.stiffness || x.position != s.position {
			t.Fatal("other mechanics changed")
		}
	}
}

func TestTensionBothDirections(t *testing.T) {
	panel := sympatheticFixture()
	original := panel[1]
	want := [3]float64{-9, .75, 12}
	m := tensionSetting(original, want)
	probe := wireSettings(m)
	for j, c := range []float64{probe.Wire1, probe.Wire2, probe.Wire3} {
		if math.Abs(c-want[j]) > 1e-10 {
			t.Fatal(j, c)
		}
	}
	panel[1] = m
	for _, wave := range []bool{false, true} {
		a := DualAxisProbe{Ratio: .35, AxisCents: -3}
		b := makeStringBridge(panel, wave, 0, &a)
		if wave {
			// A guide's energy scale is proportional to frequency for the
			// same wire mass. Inspect both guide ports after retensioning.
			for j, c := range want {
				for _, side := range []int{0, 1} {
					got := b.keys[1+side*len(panel)].meter.wires[j].scale
					hz := m.s.hz * math.Exp2((c+float64(side)*a.AxisCents)/1200)
					scale := 2 * m.wireGroupMass() * hz / (3 * rate)
					if math.Abs(got/scale-1) > 1e-12 {
						t.Fatal(side, j, got, scale)
					}
				}
			}
		}
		r := fixedBridge(80)
		p := axisStrike(panel, 0, 1, 80, wave, 0, &r, &a)
		if !(p.SideReceiverEnergy > 0 && math.Abs(p.Stored+p.WireLoss+p.BridgeLoss-p.Work) < 1e-12) {
			t.Fatal("energy or transfer", wave)
		}
	}
}

func TestTensionSearch(t *testing.T) {
	for _, n := range []int{2, 3} {
		start := [3]float64{-3, 3}
		if n == 3 {
			start = [3]float64{-.85, 0, .85}
		}
		want := [3]float64{-9, 6.75}
		if n == 3 {
			want = [3]float64{-9, 1.5, 6.75}
		}
		fit := searchTensions(start, n, func(c [3]float64) float64 {
			var score float64
			for j := range n {
				delta := c[j] - want[j]
				score += delta * delta
			}
			return score
		})
		if fit != want {
			t.Fatal(fit, want)
		}
		if got := searchTensions(start, n, func([3]float64) float64 { return 1 }); got != start {
			t.Fatal("changed on tie", got)
		}
	}
}

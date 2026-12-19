package physical

import (
	"math"
	"testing"
)

func TestPairPassivity(t *testing.T) {
	checkPairPassivity(t, SpatialProbe{})
}

func TestSpatialPairPassivity(t *testing.T) {
	checkPairPassivity(t, SpatialProbe{1.25, -.5, -1.5, .25})
}

func checkPairPassivity(t *testing.T, shape SpatialProbe) {
	t.Helper()
	for _, wave := range []bool{false, true} {
		for _, q := range []float64{12, 600, math.Inf(1)} {
			b := makeStringBridge(sympatheticFixture(), wave, 0, &DualAxisProbe{Ratio: .35, AxisCents: -3})
			r := ReactiveProbe{Shape: shape, Mass: .04, Frequency: 2100, Q: q, Second: bridgeMode{.16, 2375, q}}
			b.connect(&r)
			var work, loss float64
			var first, second float64
			for i := range 4800 {
				var f [3]float64
				if i < 200 {
					f[0] = math.Cos(float64(i) * .27)
				}
				_, _, l := b.step(0, 1, f)
				work += f[0] * b.keys[0].meter.wires[0].speed / rate
				loss += l
				residual := loss + r.FinalStorage - work
				for j := range b.keys {
					stored, lost := b.keys[j].energy()
					residual += stored + lost
				}
				common := r.Sent - r.Returned - r.Dissipated - r.FinalStorage
				if !(math.Abs(residual) < 1e-14 && math.Abs(common) < 1e-14 && l >= 0 &&
					r.FinalStorage >= r.SecondStorage && r.SecondStorage >= 0 &&
					r.SecondLoss >= second && r.Dissipated-r.SecondLoss >= first-1e-18) {
					t.Fatal(wave, q, i, residual, common, r)
				}
				first, second = r.Dissipated-r.SecondLoss, r.SecondLoss
			}
			if r.Returned <= 0 || (math.IsInf(q, 1) && r.Dissipated != 0) ||
				(!math.IsInf(q, 1) && (first <= 0 || second <= 0)) {
				t.Fatal(wave, q, r)
			}
		}
	}
}

func TestPairReciprocity(t *testing.T) {
	checkPairReciprocity(t, SpatialProbe{})
}

func TestSpatialPairReciprocity(t *testing.T) {
	checkPairReciprocity(t, SpatialProbe{1.25, -.5, -1.5, .25})
}

func checkPairReciprocity(t *testing.T, shape SpatialProbe) {
	t.Helper()
	for _, wave := range []bool{false, true} {
		var h [6][6][350]float64
		for source := range h {
			b := makeStringBridge(sympatheticFixture(), wave, 0, &DualAxisProbe{Ratio: .6, AxisCents: 3})
			b.connect(&ReactiveProbe{Shape: shape, Mass: .16, Frequency: 2600, Q: 120, Second: bridgeMode{.64, 2375, 300}})
			b.keys[source].incident = 1
			for i := range 350 {
				b.osc.scatter(b.keys)
				for j := range b.keys {
					h[source][j][i] = b.keys[j].outgoing
					b.keys[j].incident = 0
				}
			}
		}
		for a := range h {
			for b := range h {
				for i, x := range h[a][b] {
					if !(math.Abs(x-h[b][a][i]) < 1e-14) {
						t.Fatal(wave, a, b, i)
					}
				}
			}
		}
	}
}

// Two modes with the same frequency and Q add their inverse masses.
// This catches a missing off-diagonal term or sequential scattering.
func TestPairCoincidentModes(t *testing.T) {
	for _, wave := range []bool{false, true} {
		a := newSympatheticBridge(sympatheticFixture(), wave, 0)
		b := newSympatheticBridge(sympatheticFixture(), wave, 0)
		a.connect(&ReactiveProbe{Mass: .16, Frequency: 2400, Q: 600})
		b.connect(&ReactiveProbe{Mass: .32, Frequency: 2400, Q: 600, Second: bridgeMode{.32, 2400, 600}})
		for i := range 2400 {
			for j := range a.keys {
				x := math.Sin(float64(i+j) * .31)
				a.keys[j].incident = x
				b.keys[j].incident = x
			}
			a.osc.scatter(a.keys)
			b.osc.scatter(b.keys)
			if math.Abs(a.osc.effort-b.osc.effort) > 1e-11 {
				t.Fatal(wave, i)
			}
		}
	}
}

func TestPairSearch(t *testing.T) {
	seed := ReactiveProbe{Trial: 1, Mass: 2.56, Frequency: 1800, Q: 12}
	a, b := searchPair(seed, func(r ReactiveProbe) float64 {
		total := math.Abs(r.Mass-.64) + math.Abs(r.Frequency-2300) + math.Abs(r.Q-120)
		if r.Second != (bridgeMode{}) {
			total += math.Abs(r.Second.Mass-.32) + math.Abs(r.Second.Frequency-2375) + math.Abs(r.Second.Q-300)
		}
		return total
	})
	if a.mode() != (bridgeMode{.64, 2300, 120}) || a.Second != (bridgeMode{}) ||
		b.mode() != a.mode() || b.Second != (bridgeMode{.32, 2375, 300}) {
		t.Fatal(a, b)
	}
}

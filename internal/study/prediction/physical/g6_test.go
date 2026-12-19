package physical

import (
	"math"
	"slices"
	"testing"
)

func TestWireForceTrace(t *testing.T) {
	g := group{s: stringFit{1579, .004, 1, .04, 4e9, .115}, count: 3, cents: 1.65}
	g.wires.gap = [3]float64{0, 30e-6, 80e-6}
	for _, wave := range []bool{false, true} {
		var shares [2]float64
		for j, v := range []int{32, 127} {
			load := make([]float64, 4096)
			y := g.coupledTrace(v, len(load), wave, 1, hammer3{}, load)
			var total, third float64
			x := g.traceWires(v, len(load), wave, 1, hammer3{}, nil, func(i int, f [3]float64) {
				if f[0]+f[1]+f[2] != load[i] {
					t.Fatal("wire forces disagree with hammer load")
				}
				total += load[i]
				third += f[2]
			})
			if !slices.Equal(x, y) || !(total > 0) {
				t.Fatal("trace changed prediction or no contact")
			}
			shares[j] = third / total
		}
		if !(shares[0] < shares[1]) {
			t.Fatalf("expected greater relative drive of last wire at higher speed, got %v", shares)
		}
	}
}

func TestStrikeCurve(t *testing.T) {
	for v := 1; v <= 127; v++ {
		nominal := 4 * float64(v) / 127
		for _, c := range []strikeCurve{{}, {4, 1}} {
			if c.speed(v) != nominal {
				t.Fatalf("nominal speed changed at %d", v)
			}
		}
	}
	g := group{s: stringFit{1579, .004, 1, .04, 4e9, .115}, count: 3, cents: 1.65}
	slow := g
	slow.curve = strikeCurve{3, 1}
	for _, wave := range []bool{false, true} {
		x := slow.coupled(80, 4096, wave, 1, hammer3{})
		if !slices.Equal(x, g.coupled(60, 4096, wave, 1, hammer3{})) || slices.Equal(x, g.coupled(80, 4096, wave, 1, hammer3{})) {
			t.Fatal("wrong strike speed")
		}
	}
}

func TestG6GapProfile(t *testing.T) {
	var m keyMechanics
	m.count = 3
	seen := map[[3]float64]bool{}
	small, fit := gapProfile(m, func(k keyMechanics) float64 {
		g := gapMicrons(k)
		seen[g] = true
		return 320 - g[0] - g[1] + g[2]
	})
	if len(seen) != 37 || gapMicrons(small.m) != [3]float64{80, 80, 0} || small.cost != 160 || gapMicrons(fit.m) != [3]float64{160, 160, 0} || fit.cost != 0 {
		t.Fatal(len(seen), small, fit)
	}
}

func TestG6FeltCycle(t *testing.T) {
	// Drive a fixed loading/unloading cycle through the force law. All
	// exponents meet at referenceDepth. Dissipation should lower return work.
	for _, step := range []int{-1, 0, 1} {
		for _, loss := range []float64{0, .25, .5} {
			for _, mix := range []float64{0, .35} {
				law := felt{halfSteps: step, loss: loss}
				h := hammer3{mix: mix}
				const d = referenceDepth
				ref := felt{}.force(4e9, d, d)
				if math.Abs(law.force(4e9, d, d)-ref) > 1e-10 {
					t.Fatal("elastic reference changed", law)
				}
				var wire, prev [3]float64
				var work, lastForce, lastDepth float64
				for i := 0; i <= 96; i++ {
					depth := d * float64(min(i, 96-i)) / 48
					_, _, f := h.contact(law, 4e9, math.Inf(1), 0, depth, &wire, &prev, 1)
					if !(f[0] >= 0) || (depth == 0 && f[0] != 0) {
						t.Fatal("invalid contact", f)
					}
					work += .5 * (lastForce + f[0]) * (depth - lastDepth)
					lastDepth, lastForce = depth, f[0]
				}
				if (loss+mix == 0 && math.Abs(work) > 1e-12) || (loss+mix > 0 && !(work > 0)) {
					t.Fatal(law, mix, work)
				}
			}
		}
	}
}

func TestG6HammerMass(t *testing.T) {
	g := group{s: stringFit{1579, .004, 1, .04, 4e9, .115}, count: 3, cents: 1.65}
	g.wires.gap = [3]float64{160e-6, 160e-6, 0}
	nominal := .008 * math.Pow(260/g.s.hz, .15)
	for _, wave := range []bool{false, true} {
		impulse := func(m float64) float64 {
			load := make([]float64, 4096)
			g.coupledTrace(32, len(load), wave, 0, hammer3{massKg: m}, load)
			var sum float64
			for _, f := range load {
				sum += f / rate
			}
			return sum
		}
		a, b, c := impulse(.75*nominal), impulse(nominal), impulse(1.25*nominal)
		if impulse(0) != b || !(0 < a && a < b && b < c) {
			t.Fatal(wave, a, b, c)
		}
	}
}

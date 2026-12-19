package physical

import (
	"math"
	"testing"
)

func TestModeratorSeriesBalance(t *testing.T) {
	for _, law := range felts() {
		for _, k := range []float64{1e9, 64e9} {
			for _, travel := range []float64{.0001, .001} {
				h := hammer3{moderator: travel, mix: .35}
				for _, depth := range []float64{.00001, .0003, .0005, .0015} {
					for _, prev := range []float64{0, .0003, .001} {
						const relaxed = .0002
						x := h.hammerDepth(law, k, depth, prev, relaxed, 1)
						f := h.force(law, k, x, prev, relaxed)
						if !(x > 0 && x < depth && f > 0 && f < h.force(law, k, depth, prev, relaxed)) {
							t.Fatalf("inconsistent compression %g of %g, force %g", x, depth, f)
						}
						if residual := x + travel*f/(halfLoad+f) - depth; math.Abs(residual) > 1e-8 {
							t.Fatalf("series displacement residual %g", residual)
						}
						for _, n := range []int{2, 3} {
							y := h.hammerDepth(law, k/float64(n), depth, prev, relaxed, n)
							if math.Abs(y-x) > 1e-10 {
								t.Fatal("identical wires changed compression", x, y)
							}
						}
					}
				}
			}
		}
	}
}

func TestModeratorStrike(t *testing.T) {
	for _, law := range felts() {
		for _, h := range hammers3() {
			h.moderator = .0005
			var wire, prev [3]float64
			v, x := 4., 0.
			var peak float64
			for range rate / 20 {
				before := v
				var forces [3]float64
				v, x, forces = h.contact(law, 4e9, .008, v, x, &wire, &prev, 3)
				sum := forces[0] + forces[1] + forces[2]
				if !(sum >= 0 && math.Abs(.008*(before-v)-sum/rate) < 1e-14) {
					t.Fatal("impulse", sum)
				}
				peak = max(peak, sum)
			}
			if !(peak > 0 && x < 0 && v < 0 && prev == [3]float64{}) {
				t.Fatal("failed to release", peak, x, v, prev)
			}
		}
	}
}

func TestModeratorAffectsBothSolvers(t *testing.T) {
	g := group{s: stringFit{82, .0003, 1, .04, 4e9, .115}, count: 2, cents: .85}
	for _, wave := range []bool{false, true} {
		strip := g
		strip.moderator = .0005
		dry := g.coupled(73, rate, wave, .25, hammers3()[3])
		wet := strip.coupled(73, rate, wave, .25, hammers3()[3])
		var difference, energy float64
		for i, s := range wet {
			if !(math.Abs(s) < 100) {
				t.Fatal("unstable", i, s)
			}
			difference += math.Abs(s - dry[i])
			energy += s * s
		}
		if !(energy > 0 && difference > 0) {
			t.Fatal("missing response", wave)
		}
	}
}

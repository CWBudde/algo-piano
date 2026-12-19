package physical

import (
	"math"
	"slices"
	"testing"
)

func TestRibPosition(t *testing.T) {
	r := ribBoard{span: 130, gain: -.5, load: 2}
	if r.shape(21) != 0 || r.shape(26) != 1 || math.Abs(r.shape(24)-r.shape(34)) > 1e-14 {
		t.Fatal("wrong node, antinode or periodicity")
	}
	x := make([]float64, 4096)
	x[0] = 1
	b := board3{high: 3200, low: 55, decay: 1}
	if !slices.Equal(b.apply(x), r.radiate(21, b, x)) || r.drivingPoint(21).strength != 0 {
		t.Fatal("rib node changed signal")
	}
	if slices.Equal(b.apply(x), r.radiate(26, b, x)) {
		t.Fatal("no local response")
	}
	if math.Abs(r.drivingPoint(24).strength-2*r.shape(24)*r.shape(24)) > 1e-14 {
		t.Fatal("wrong driving point")
	}
	before := r.drivingPoint(24)
	r.gain = 2
	if r.drivingPoint(24) != before {
		t.Fatal("observation changed feedback")
	}
	r.uniform = true
	if !slices.Equal(r.radiate(21, b, x), r.radiate(26, b, x)) {
		t.Fatal("uniform control varies")
	}
}

func TestRibPassiveReflection(t *testing.T) {
	for _, span := range []float64{104, 130, 156} {
		for _, dim := range []int{1, 3, 128, 384} {
			for _, loss := range []float64{0, .001, 1} {
				p := ribPort{bank: newRibBank(span, rate), loss: loss}
				var in, out float64
				for i := range 8192 {
					x := 0.
					if i < 4096 {
						x = math.Sin(.0001 * float64(i*i))
					}
					y := x + float64(dim)*p.feedback(x, dim)
					in += x * x
					out += y * y
					if !(out <= in+1e-9) {
						t.Fatal(span, dim, loss, i, in, out)
					}
				}
				if loss != 0 && out >= in {
					t.Fatal("expected dissipation")
				}
			}
		}
	}
}

func TestLocalFeedbackReachesWires(t *testing.T) {
	for _, wave := range []bool{false, true} {
		for _, hz := range []float64{55, 260, 1318} {
			g := group{s: stringFit{hz, .0003, 1, .04, 4e9, .115}, count: 3, cents: 1.65}
			reference := g.coupled(97, rate, wave, 1, hammers3()[3])
			g.localLoad = ribLoad{span: 104, strength: 8}
			result := g.coupled(97, rate, wave, 1, hammers3()[3])
			if slices.Equal(result, reference) {
				t.Fatal("feedback absent", wave, hz)
			}
			for _, x := range result {
				if !(math.Abs(x) < 100) {
					t.Fatal("unstable", wave, hz)
				}
			}
		}
	}
}

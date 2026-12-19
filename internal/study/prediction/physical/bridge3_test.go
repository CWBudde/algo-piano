package physical

import (
	"math"
	"slices"
	"testing"
)

func TestBridge3ControlAndTransfer(t *testing.T) {
	for _, wave := range []bool{false, true} {
		g := group{s: stringFit{260, .0003, 1, .04, 4e9, .115}, count: 3, cents: 1.65}
		for _, law := range felts() {
			g.law = law
			// With the load disabled, a dry three-wire trace must equal
			// the mean of independent ports given the same wire forces.
			ports := g.ports(wave, 0, 0)
			want := make([]float64, 4096)
			got := g.traceWires(97, len(want), wave, 0, hammer3{}, nil, func(i int, forces [3]float64) {
				for j := range ports.count {
					_, out := ports.wires[j].advance(forces[j])
					ports.wires[j].reflect(0)
					want[i] += out
				}
				want[i] /= float64(ports.count)
			})
			if !slices.Equal(got, want) {
				t.Fatalf("dry control mismatch wave=%v", wave)
			}
		}
		for _, strength := range []float64{0, .25, 1, 2} {
			b := g.ports(wave, strength, 0)
			var wire [3]float64
			var peak, tail float64
			force := [3]float64{100}
			for i := range 5 * rate {
				b.step(force, &wire)
				force[0] = 0
				peak = max(peak, math.Abs(wire[1]))
				if i > 4*rate {
					tail = max(tail, math.Abs(wire[1]))
				}
			}
			if strength == 0 && peak != 0 || strength > 0 && (!(peak > 1e-10) || !(tail < peak/5)) {
				t.Fatalf("wave=%v strength=%v receiver peak=%g tail=%g", wave, strength, peak, tail)
			}
		}
	}
}

func TestBridge3Stability(t *testing.T) {
	for _, hz := range []float64{55, 260, 1318} {
		g := group{s: stringFit{hz, .0003, 1, .04, 64e9, .115}, count: 2, cents: 1.65}
		for _, wave := range []bool{false, true} {
			for _, h := range hammers3() {
				for _, a := range g.coupled(127, rate, wave, 2, h) {
					if !(math.Abs(a) < 100) {
						t.Fatalf("unstable hz=%v wave=%v h=%v", hz, wave, h)
					}
				}
			}
		}
	}
}

func TestBridgeMoment(t *testing.T) {
	for _, wave := range []bool{false, true} {
		g := group{s: stringFit{1578, .001, 2, .04, 4e9, .115}, count: 3, law: felts()[0]}
		const n = 12000
		for _, cents := range []float64{0, 1.65} {
			g.cents = cents
			h := hammers3()[0]
			before, after, moment := make([]float64, n), make([]float64, n), make([]float64, n)
			ref := g.coupledTrace(80, n, wave, 2, h, before)
			mean := g.traceOutputs(80, n, wave, 2, h, after, nil, moment)
			if !slices.Equal(ref, mean) || !slices.Equal(before, after) {
				t.Fatalf("observer changed trajectory wave=%v cents=%g", wave, cents)
			}
			var peak float64
			for _, x := range moment {
				peak = max(peak, math.Abs(x))
			}
			if cents == 0 && peak != 0 || cents > 0 && !(peak > 1e-10) {
				t.Fatalf("wave=%v cents=%g moment=%g", wave, cents, peak)
			}
		}
	}
}

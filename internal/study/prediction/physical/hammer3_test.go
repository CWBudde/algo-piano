package physical

import (
	"math"
	"testing"
)

func TestHammer3Baseline(t *testing.T) {
	for _, law := range felts() {
		var h hammer3
		wire := [3]float64{0, .0001, .001}
		prev := [3]float64{.0005, .0001, 0}
		initial := prev
		v, x, f := h.contact(law, 4e9, .008, 2, .0003, &wire, &prev, 3)
		var sum float64
		for j := range wire {
			d := max(0., .0003-wire[j])
			want := law.force(4e9/float64(len(wire)), d, initial[j])
			if prev[j] != d || f[j] != want {
				t.Fatal(j, prev, f, want)
			}
			sum += want
		}
		expected := 2 - sum/(.008*rate)
		if v != expected || x != .0003+v/rate {
			t.Fatal(v, x)
		}
	}
}

func TestHammer3ImpulseAndRelease(t *testing.T) {
	for i, base := range hammers3() {
		for _, law := range felts() {
			for _, k := range []float64{1e9, 64e9} {
				for _, speed := range []float64{.1, 1, 4} {
					h := base
					var wire, prev [3]float64
					v, x := speed, 0.
					for range rate / 10 {
						var forces [3]float64
						before := v
						v, x, forces = h.contact(law, k, .008, v, x, &wire, &prev, 3)
						for _, f := range forces {
							if !(f >= 0) {
								t.Fatal(i, f)
							}
						}
						if math.Abs(.008*(before-v)-(forces[0]+forces[1]+forces[2])/rate) > 1e-14 {
							t.Fatal(i, "impulse")
						}
						if x <= 0 {
							break
						}
					}
					if !(x <= 0 && v < 0 && -v <= speed*1.01) || (h.mix > 0 && -v >= speed) {
						t.Fatal(i, law, k, speed, v, x)
					}
					_, _, f := h.contact(law, k, .008, v, x, &wire, &prev, 3)
					if f != [3]float64{} {
						t.Fatal("tension after separation")
					}
				}
			}
		}
	}
}

func TestHammer3Relaxation(t *testing.T) {
	h := hammers3()[3]
	var wire, prev [3]float64
	force := func() float64 {
		_, _, f := h.contact(felt{}, 4e9, math.Inf(1), 0, referenceDepth, &wire, &prev, 1)
		return f[0]
	}
	a := force()
	for range 200 {
		force()
	}
	b := force()
	if !(a > b && b > 0 && h.memory[1] == 0) {
		t.Fatal(a, b, h)
	}
}

package physical

import (
	"math"
	"testing"
)

func TestFeltContact(t *testing.T) {
	const stiffness = 4e9
	d := float64(referenceDepth)
	want := stiffness * d * d * math.Sqrt(d)
	for i, f := range felts() {
		if f.force(stiffness, 0, d) != 0 || math.Abs(f.force(stiffness, d, d)-want) > 1e-12*want {
			t.Fatalf("felt %d failed separation or calibration", i)
		}
		for _, depth := range []float64{1e-8, d / 2, d, 2 * d} {
			load := f.force(stiffness, depth, 0)
			unload := f.force(stiffness, depth, 2*depth)
			rest := f.force(stiffness, depth, depth)
			if i == 0 {
				if load != stiffness*depth*depth*math.Sqrt(depth) || unload != load {
					t.Fatal("baseline changed")
				}
			} else if !(0.5*rest <= unload && unload < rest && rest < load && load <= 1.5*rest) {
				t.Fatalf("felt %d invalid hysteresis", i)
			}
		}
	}
}

// Strike a rigid stop to test separation and rebound in isolation.
func TestFeltRebound(t *testing.T) {
	for i, f := range felts() {
		for _, k := range []float64{1e9, 4e9, 16e9, 64e9} {
			for _, speed := range []float64{.1, 1, 4} {
				v, x, prev := speed, 0., 0.
				for range rate / 10 {
					v -= f.force(k, x, prev) / (.008 * rate)
					prev, x = x, x+v/rate
					if x <= 0 {
						break
					}
				}
				if !(x <= 0 && v < 0 && -v <= 1.01*speed) || (f.loss > 0 && -v >= speed) {
					t.Fatalf("felt %d stiffness %g impact %g rebound %g depth %g", i, k, speed, v, x)
				}
			}
		}
	}
}

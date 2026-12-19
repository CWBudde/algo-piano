//go:build offline

package radiation

import (
	"math"
	"testing"
)

func TestStudyBounds(t *testing.T) {
	x := make([]float64, 16)
	for i := range x {
		x[i] = float64(i) / 15
	}
	y := decode(x).encode()
	for i, a := range x {
		if math.Abs(a-y[i]) > 1e-6 {
			t.Fatalf("parameter %d failed round trip", i)
		}
	}
}

func TestParallelBands(t *testing.T) {
	c := curve{Q: 1.2}
	b := c.start(60)
	for i := range 256 {
		b.ramp(c, i)
		if b.tick(0, .125) != .125 || b.tick(1, -.5) != -.5 {
			t.Fatal("neutral color changed input")
		}
	}
	c.DB[0][0] = 6
	b = c.start(60)
	for i := range rate * 4 {
		b.ramp(c, i)
		x := 0.
		if i == 0 {
			x = 1
		}
		y := b.tick(0, x)
		if b.tick(1, 0) != 0 {
			t.Fatal("stereo crosstalk")
		}
		if i == 0 && y <= 1 {
			t.Fatal("no resonator response")
		}
		if !(math.Abs(y) < 2) || i > rate && math.Abs(y) > 1e-8 {
			t.Fatal("unstable filter")
		}
	}
}

package struck

import (
	"math"
	"testing"
)

func TestSurfaceField(t *testing.T) {
	field := surfaceField()
	p := orbitField{Offset: .35}
	for _, u := range []float64{0, .031, .083, .100, .125, .178, .4, .96, 1.1} {
		ref := surfaceIntegral(u, 1024)
		for _, tip := range []float64{u, -u} {
			x := (tip-grooveEdge)/surfaceGap - p.Offset
			got := field(p, x, 0)
			if !(ref > 0 && math.Abs(got/ref-1) < .00005) {
				t.Errorf("tip %g: %g vs %g", tip, got, ref)
			}
		}
	}
}

// Integrate the projected circular face directly in Cartesian strips,
// independently checking the analytic chord and angular substitution.
func TestSurfaceChord(t *testing.T) {
	const dx = .25 / 1000
	for _, tip := range []float64{0, .1, .2} {
		var sum float64
		for i := 0; i < 1000; i++ {
			x := (float64(i) - 499.5) * dx
			b := math.Sqrt(.125*.125 - x*x)
			z := .060 + math.Min(.120, math.Max(0, (.100-math.Abs(x))/math.Tan(math.Pi/6)))
			for j := 0; j < 400; j++ {
				y := b * (float64(j) + .5) / 400
				a := (x-tip)*(x-tip) + y*y + z*z
				sum += 2 * dx * b / 400 * z / (a * math.Sqrt(a))
			}
		}
		if v := surfaceIntegral(tip, 128); math.Abs(v/sum-1) > .0001 {
			t.Errorf("%g: %g vs %g", tip, v, sum)
		}
	}
}

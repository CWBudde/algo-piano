package coupling

import (
	"math"
	"testing"
)

func TestSurfaceMatching(t *testing.T) {
	for power := 6; power <= 8; power++ {
		for _, rounded := range []bool{false, true} {
			d := .00025
			c := contact{springTerm: springTerm{power, 4e9}, h: 1. / 96000, count: 1, rateLoss: .5}
			c.configure(Surface{Depth: d, Rounded: rounded})
			f := func(x float64) float64 { return c.elastic(x, x) }
			step := d * 1e-6
			if math.Abs((f(d+step)-f(d))/(f(d)-f(d-step))-1) > 1e-5 || math.Abs(f(d)/c.surface.mean(d, d)-1) > 1e-12 {
				t.Fatal("mismatched tangent")
			}
			for _, a := range []float64{-d, 0, d * .1, d, d * 2} {
				for _, b := range []float64{-d, 0, d * .1, d * (1 - 1e-12), d, d * (1 + 1e-12), d * 2} {
					mean := c.elastic(a, b)
					if !(mean >= 0 && math.Abs((b-a)*mean-(c.potential(b)-c.potential(a))) < 1e-12) {
						t.Fatal(a, b, mean)
					}
				}
			}
			for _, s := range []Surface{{Depth: d, Rounded: rounded, RateSpeed: .015}, {Depth: d, Rounded: rounded, Relax: 248e-6}} {
				c.configure(s)
				for _, depth := range []float64{-1e-5, 0, 1e-5, d, 1.5 * d} {
					c.depth[0] = depth
					prev := 0.
					for i := -600; i <= 600; i++ {
						v := float64(i) / 100
						force, loss := c.load(0, v)
						if !(force >= prev && loss >= 0) {
							t.Fatal("passivity", s, v, force, loss)
						}
						prev = force
					}
				}
			}
		}
	}
}

// During release a wire can do work on the hammer for part of a step
// even when its final depth is negative. Strong rate dependence near
// zero speed on the third wire also makes undamped Newton cycle here.
func TestSurfaceSeparation(t *testing.T) {
	c := contact{count: 3, springTerm: springTerm{6, 4.498237233647373e7}, h: 1. / 96000, rateSpeed: .015, rateLoss: .25,
		depth:    [3]float64{3.3815000676705656e-6, .00011299169573934182, .0001885331990459039},
		mobility: [3][3]float64{{.10194943585481223, .0016085810507383122, .0016085810479495215}, {.0016085810507383122, .10192003343105227, .0016085810468565774}, {.0016085810479495215, .0016085810468565774, .10184539447486368}}}
	free := [3]float64{-.19438443058094887, .018527842939100647, .5107783352464569}
	f, loss := c.solve(free)
	if !(loss > 0 && f[0] > 0) {
		t.Fatal(f, loss)
	}
	for i := range f {
		v := free[i]
		for j := range f {
			v -= c.mobility[i][j] * f[j]
		}
		w, _ := c.load(i, v)
		if math.Abs(w-f[i]) > 1e-9 || i == 0 && c.depth[i]+2*c.h*v >= 0 {
			t.Fatal(i, v, w, f)
		}
	}
}

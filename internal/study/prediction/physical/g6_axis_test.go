package physical

import (
	"math"
	"slices"
	"testing"
)

func TestAxisJunctionPassive(t *testing.T) {
	for _, wave := range []bool{false, true} {
		dim := 1
		if !wave {
			dim = 9
		}
		for _, r := range []float64{0, .45, 2, 6, 1e9} {
			f := polarization{exchange: r}.fraction(wave, 1579, dim)
			// Eigenvalue for the antisymmetric endpoint projection. The common
			// projection and all orthogonal coordinates have eigenvalue one.
			if d := 1 - 2*float64(dim)*f; !(0 <= d && d <= 1) || (r > 0 && d == 1) {
				t.Fatal(wave, r, d)
			}
		}
	}
}

func TestAxisTransfer(t *testing.T) {
	g := group{s: stringFit{1579, .004, 1, .04, 4e9, .115}, count: 3, cents: 1.65}
	for _, wave := range []bool{false, true} {
		// Prescribed impulse removes hammer feedback. Equal axes with equal
		// radiation must sum to the original output at every step.
		primary := g.ports(wave, 0, 0)
		g.axis = polarization{exchange: 6, lossScale: 1, radiation: 1}
		both := g.polarizedStep(g.ports(wave, 0, 0), wave, 0, 0)
		g.axis.radiation = 0
		one := g.polarizedStep(g.ports(wave, 0, 0), wave, 0, 0)
		var wire [3]float64
		force := [3]float64{100}
		var peak, transfer, err float64
		for range rate {
			x := primary.step(force, &wire)
			y := both(force, &wire)
			z := one(force, &wire)
			peak = max(peak, math.Abs(x))
			transfer = max(transfer, math.Abs(y-z))
			err = max(err, math.Abs(y-x))
			force[0] = 0
		}
		if !(peak > 0 && transfer > peak*.01 && err < peak*1e-10) {
			t.Fatal(wave, peak, transfer, err)
		}
	}
}

func TestAxisRadiationIndependentOfHammer(t *testing.T) {
	for _, wave := range []bool{false, true} {
		g := group{s: stringFit{1579, .004, 1, .04, 4e9, .115}, count: 3, cents: 1.65}
		x := g.coupled(32, 4096, wave, 0, hammer3{})
		g.axis = polarization{lossScale: .35, cents: -2, radiation: 1}
		if !slices.Equal(x, g.coupled(32, 4096, wave, 0, hammer3{})) {
			t.Fatal("disabled exchange changed control")
		}
		g.axis.exchange = 6
		a, b := make([]float64, 4096), make([]float64, 4096)
		y := g.coupledTrace(32, len(a), wave, 0, hammer3{}, a)
		g.axis.radiation = 0
		z := g.coupledTrace(32, len(b), wave, 0, hammer3{}, b)
		if !slices.Equal(a, b) || slices.Equal(y, z) || slices.Equal(z, x) {
			t.Fatal("radiation or feedback", wave)
		}
	}
}

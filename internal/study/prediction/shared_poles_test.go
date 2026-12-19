package main

import (
	"math"
	"math/cmplx"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestSharedPoles(t *testing.T) {
	const hz = 1568.
	truth := poleSet{{7.35, 1.3}, {10.12, 3.8}, {12.08, 6.6}}
	// Generate real samples independently of the demodulator and the
	// reconstruction code, with different phases, levels and a harmonic.
	take := func(c residues) []float64 {
		x := make([]float64, frames)
		for i := range x {
			s := float64(i) / frames
			for j, p := range truth {
				x[i] += cmplx.Abs(c[j]) * math.Exp(-s*p.loss) * math.Cos(2*math.Pi*(hz+p.offset)*s+cmplx.Phase(c[j]))
			}
			x[i] += .02 * math.Cos(4*math.Pi*hz*s)
		}
		return x
	}
	a := take(residues{1, .6i, -.7})
	b := kit.Scaled(take(residues{.5i, -1, .8 + .5i}), .005)
	p, e := sharedPoles([][]complex128{baseband(a, hz), baseband(b, hz)})
	for i, s := range truth {
		if !(math.Abs(p[i].offset-s.offset) < .005 && math.Abs(p[i].loss-s.loss) < .025 && e < .002) {
			t.Fatalf("pole %d: %v, training error %g", i, p, e)
		}
	}
	x := take(residues{-.6i, .4 - .7i, 1})
	pred, prefix := p.forecast(hz, x[:poleCut:poleCut])
	err, floor := p.audit(hz, x, pred)
	if !(prefix < .001 && err < .01 && floor <= err) {
		t.Fatalf("prefix %g future %g floor %g", prefix, err, floor)
	}
	// Changing the tail must have no influence on the estimated initial state.
	for i := poleCut; i < len(x); i++ {
		x[i] *= -1
	}
	y, _ := p.forecast(hz, x[:poleCut])
	err, floor = p.audit(hz, x, y)
	if !(kit.Norm(kit.Sub(y, pred)) == 0 && err > 1.99 && floor < .01) {
		t.Fatalf("prefix contamination or incorrect projection %g %g", err, floor)
	}
}

func TestSharedPolesSingular(t *testing.T) {
	if _, e := (poleSet{}).project([][]complex128{{1, 2, 3}}); !math.IsInf(e, 1) {
		t.Fatal(e)
	}
}

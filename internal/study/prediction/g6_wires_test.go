package main

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestWirePhaseBound(t *testing.T) {
	// Norm of the first row [1,i,0] is sqrt(2), but for real weights
	// the contributions are in quadrature and cannot reinforce.
	a := wireBand{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}
	b := wireBand{{1, 0, 0}, {1i, 0, 0}, {0, 0, .5}}
	for _, gains := range []bool{false, true} {
		rise, mix := maxRise(a, b, gains)
		want := 0.
		if gains {
			want = kit.DB10(2)
		}
		if math.Abs(rise-want) > 1e-10 || math.Abs(b.level(mix)-a.level(mix)-rise) > 1e-10 {
			t.Fatal(rise, want, mix)
		}
	}
}

func TestWireSharedContrast(t *testing.T) {
	rng := rand.New(rand.NewPCG(1234, 17))
	band := func() wireBand {
		var b wireBand
		for j := range b {
			for range 8 {
				b[j] = append(b[j], complex(rng.NormFloat64(), rng.NormFloat64()))
			}
		}
		return b
	}
	a, b, c, d := band(), band(), band(), band()
	bound := func() float64 {
		up, _ := maxRise(d, b, true)
		down, _ := maxRise(a, c, true)
		return up + down
	}
	limit := bound()
	for range 5000 {
		var w wireMix
		for j := range w {
			w[j] = complex(rng.NormFloat64(), rng.NormFloat64())
		}
		if b.level(w)-a.level(w)-(d.level(w)-c.level(w)) > limit+1e-8 {
			t.Fatal("exceeded contrast bound")
		}
	}
	for j := range c {
		for i := range c[j] {
			c[j][i] *= .023i
			d[j][i] *= .023i
		}
	}
	if math.Abs(limit-bound()) > 1e-9 {
		t.Fatal("contrast depends on recording gain")
	}
}

func TestWireEnvelopeMix(t *testing.T) {
	// Recover a time-invariant mapping under unrelated input gains.
	rng := rand.New(rand.NewPCG(17, 19))
	want := wireMix{1, -.4i, .6 + .3i}
	take := func(gain float64) []wireFrame {
		frames := make([]wireFrame, 20)
		for i := range frames {
			f := &frames[i]
			for j := range f.band {
				for range 5 {
					f.band[j] = append(f.band[j], complex(rng.NormFloat64(), rng.NormFloat64()))
				}
			}
			f.ref = f.band.level(want) + gain
		}
		return frames
	}
	fit := envelopeMix(take(42), take(-19))
	if e := fit.mse(take(3)); !(e < 1e-6) {
		t.Fatalf("failed to transfer fixed gain and phase, mse=%g", e)
	}
}

func TestWireRiseSeparation(t *testing.T) {
	// Same three orthogonal spectra at both times give zero change
	// for every nonzero mix. Make each take have a different gain.
	var takes [3][]wireFrame
	for l, gain := range []complex128{.1i, 1, 1 + 3i} {
		take := make([]wireFrame, 10)
		for _, i := range []int{6, 9} {
			take[i].band = wireBand{{gain, 0, 0}, {0, gain, 0}, {0, 0, gain}}
		}
		takes[l] = take
	}
	if v := riseSeparation(takes, 2); !(v < 0) {
		t.Fatalf("excluded exact solution %g", v)
	}
	for l, db := range []float64{5, 5, -5} {
		takes[l][9].ref = db
	}
	// All three forms are multiples of identity, each normalized
	// by its six-dimensional trace with the same 3 dB margin.
	r := math.Pow(10, .3)
	want := .5 * (r - 1) / (r + 1)
	if got := riseSeparation(takes, 2); math.Abs(got-want) > 1e-12 {
		t.Fatalf("got %g want %g", got, want)
	}
}

func TestWireRiseFeasibleComplex(t *testing.T) {
	rng := rand.New(rand.NewPCG(16, 123))
	w := wireMix{.5 + .2i, 1 - 2i, -.1i}
	var takes [3][]wireFrame
	for l := range takes {
		take := make([]wireFrame, 10)
		for _, i := range []int{6, 9} {
			for j := range take[i].band {
				for range 8 {
					take[i].band[j] = append(take[i].band[j], complex(rng.NormFloat64(), rng.NormFloat64()))
				}
			}
			take[i].ref = take[i].band.level(w)
		}
		takes[l] = take
	}
	if v := riseSeparation(takes, 2); !(v < 0) {
		t.Fatalf("excluded feasible complex weights %g", v)
	}
}

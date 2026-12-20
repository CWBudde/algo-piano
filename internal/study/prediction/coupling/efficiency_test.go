package coupling

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

// Same synthetic panel for the direct and reduced solves. Signed
// position-dependent shapes and inharmonic unisons stress the projection.
type denseRig struct {
	keys   []physical.CampaignKey
	source int
	modes  []Mode
	shape  [][]float64
}

func makeDenseRig(n, groups int) denseRig {
	var r denseRig
	for j := range n {
		x := float64(j) / float64(n)
		r.modes = append(r.modes, Mode{80 * math.Pow(99, x), .3 + 4*x, 15 + 110*x})
	}
	panel := developmentPanel
	if groups == 1 {
		panel = []int{60}
	}
	for i, key := range panel {
		if key == 60 {
			r.source = i
		}
		k := physical.CampaignKey{Key: key, Count: wireCount(key), Hz: 440 * math.Exp2(float64(key-69)/12), B: .0004, Base: 1, Cents: 1.75, Skew: .3, Position: .12, Hammer: 4, GapLeft: .00005, GapRight: -.00003, RateLoss: .4, Stiffness: 12e9, Strength: 4, Corner: 800, CouplingTilt: .35}
		r.keys = append(r.keys, k)
		shape := make([]float64, n)
		x := .1 + .8*float64(key-25)/76
		for j := range shape {
			shape[j] = math.Sin(math.Pi * x * float64(j+1))
		}
		r.shape = append(r.shape, shape)
	}
	return r
}

func (r denseRig) render(fast bool) ([][]float64, []float64, []float64, Audit) {
	return runStrike(r.keys, r.source, 80, r.modes, r.shape, 120, renderOptions{loaded: true, direct: !fast})
}

func TestReducedStrike(t *testing.T) {
	if testing.Short() {
		t.Skip("full one-second strike parity")
	}
	for _, groups := range []int{1, 24} {
		r := makeDenseRig(96, groups)
		b, f, y, a := r.render(true)
		bb, ff, yy, aa := r.render(false)
		if !(a.MaxResidual < 1e-10 && aa.MaxResidual < 1e-10 && math.Abs(a.Work-aa.Work) < 1e-12 && math.Abs(a.Lost-aa.Lost) < 1e-12) {
			t.Fatal(a, aa)
		}
		compare := func(x, y []float64) float64 {
			var diff, peak float64
			for i, z := range x {
				diff = max(diff, math.Abs(z-y[i]))
				peak = max(peak, math.Abs(y[i]))
			}
			if !(diff < peak*1e-9) {
				t.Fatal(groups, diff, peak)
			}
			return diff / peak
		}
		var err float64
		for j, x := range b {
			err = max(err, compare(x, bb[j]))
		}
		t.Logf("%d keys, peak normalized velocity error %.3g force %.3g reaction %.3g audit residual %.3g", groups, err, compare(f, ff), compare(y, yy), a.MaxResidual)
	}
}

func TestReducedStep(t *testing.T) {
	for _, groups := range []int{1, 24} {
		for _, n := range []int{40, 128} {
			r := makeDenseRig(n, groups)
			a, _, _ := newPanel(r.keys, r.source, r.modes, r.shape, 0, true, nil)
			b, _, _ := newPanel(r.keys, r.source, r.modes, r.shape, 0, false, nil)
			if len(a.ports) != groups || len(b.ports) != 0 {
				t.Fatal("wrong solver")
			}
			force := make([]float64, len(a.wires))
			v, w := make([]float64, len(force)), make([]float64, len(force))
			rng := rand.New(rand.NewPCG(123, 456))
			var work, gain, prev, peak float64
			for i := range 2048 {
				if i < 128 {
					for j := range force {
						force[j] = rng.NormFloat64()
					}
				} else {
					clear(force)
				}
				a.Step(force, v)
				b.Step(force, w)
				for j, x := range v {
					peak = max(peak, math.Abs(x-w[j]))
					work += force[j] * x / 48000
				}
				stored, lost := a.Energy()
				if !(math.Abs(stored+lost-work) < 1e-10 && lost >= 0) {
					t.Fatal("energy imbalance", stored+lost-work)
				}
				if i >= 128 {
					gain = max(gain, stored-prev)
				}
				prev = stored
			}
			if !(gain < 1e-13 && peak < 1e-10) {
				t.Fatal(n, groups, gain, peak)
			}
		}
	}
}

func BenchmarkDenseStrike(b *testing.B) {
	for _, groups := range []int{1, 24} {
		for _, n := range []int{40, 96, 128} {
			r := makeDenseRig(n, groups)
			for _, fast := range []bool{false, true} {
				b.Run(fmt.Sprintf("%dkeys/%dmodes/reduced=%t", groups, n, fast), func(b *testing.B) {
					for b.Loop() {
						r.render(fast)
					}
				})
			}
		}
	}
}

func TestStrikeSupport(t *testing.T) {
	for _, n := range []int{0, 8, 96} {
		r := makeDenseRig(n, 1)
		_, f, y, a := StrikeLoaded(r.keys, r.source, 80, r.modes, r.shape, 120)
		ff, yy, aa := StrikeSupport(r.keys, r.source, 80, r.modes, r.shape, 120)
		if !slices.Equal(f, ff) || !slices.Equal(y, yy) || a != aa {
			t.Fatal(n, "support-only render changed mechanics")
		}
	}
}

func BenchmarkStrikeSupport(b *testing.B) {
	for _, groups := range []int{1, 24} {
		for _, n := range []int{40, 96, 128} {
			r := makeDenseRig(n, groups)
			b.Run(fmt.Sprintf("%dkeys/%dmodes", groups, n), func(b *testing.B) {
				for b.Loop() {
					StrikeSupport(r.keys, r.source, 80, r.modes, r.shape, 120)
				}
			})
		}
	}
}

// Dependent shapes, including inverted polarity, need no regularization.
// Interchange two dissimilar wires and compare their impulse responses.
func TestEndpointReciprocity(t *testing.T) {
	r := makeDenseRig(64, 1)
	wires, _ := testRig(1)
	for i := range wires {
		wires[i].Shape = slices.Clone(r.shape[0])
	}
	for j := range wires[1].Shape {
		wires[1].Shape[j] *= -1
	}
	a, b := New(48000, wires, r.modes), New(48000, wires, r.modes)
	if len(a.ports) != 2 {
		t.Fatal("expected endpoint factorization")
	}
	var v, w [2]float64
	var peak, err float64
	f := 1.
	for range 4096 {
		a.Step([]float64{f, 0}, v[:])
		b.Step([]float64{0, f}, w[:])
		f = 0
		peak = max(peak, math.Abs(v[1]))
		err = max(err, math.Abs(v[1]-w[0]))
	}
	t.Log("peak", peak, "error", err)
	if !(peak > 0 && err < 1e-10*peak) {
		t.Fatal("non-reciprocal reduced solve")
	}
}

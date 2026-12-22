package coupling

import (
	"math"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

func TestStrike(t *testing.T) {
	keys := []physical.CampaignKey{
		{Key: 84, Count: 3, Hz: 1048, Cents: .6, B: .0004, Base: 2, Position: .14, Stiffness: 12e9},
		{Key: 60, Count: 3, Hz: 262, Cents: 1, B: .0003, Base: 1, Position: .12, Stiffness: 16e9, Hammer: 4, RateLoss: .5, GapLeft: -.00011, GapRight: .00014, Skew: .2},
	}
	shape := [][]float64{{-.6, .5}, {.7, .3}}
	modes := Pilot(2.56)[:2]
	for half := -2; half <= 4; half++ {
		keys[1].HalfSteps = half
		b, f, r, a := Strike(keys, 1, 127, modes, shape, 0)
		t.Log("strike", half, a)
		if !(a.MaxResidual < 1e-10 && a.Input > 0 && a.Rebound > 0 && a.FeltLoss > 0 && a.Work > 0 && a.Stored > 0 && a.Lost > 0 && a.FeltStored == 0) {
			t.Fatal("strike ledger")
		}
		if !(math.Abs(a.Input-a.Rebound-a.FeltLoss-a.Stored-a.Lost) < 1e-10) {
			t.Fatal("energy residual")
		}
		if len(b) != 2 || len(b[0]) != 48000 || len(f) != 48000 || len(r) != 48000 {
			t.Fatal("strike dimensions")
		}
		var peakForce, peakReaction, peakBody float64
		for i, x := range f {
			if !(x >= 0) || i > 9600 && x != 0 {
				t.Fatal("incorrect contact")
			}
			peakForce = max(peakForce, x)
			peakReaction = max(peakReaction, math.Abs(r[i]))
			peakBody = max(peakBody, math.Abs(b[0][i]))
		}
		if !(peakForce > 1 && peakReaction > 1 && peakBody > 1e-6) {
			t.Fatal("missing signals")
		}
	}
}

func TestReaction(t *testing.T) {
	w := Wire{Mass: .003, Position: .12, Shape: []float64{.5}, Partials: []Partial{{100, 0}, {200, 0}}}
	s := New(48000, []Wire{w}, []Mode{{300, .5, 1}})
	s.body[0].x = .0006
	s.wires[0].modes[0].x = .0002
	s.wires[0].modes[1].x = -.00015
	want := 120 * (.0005*math.Pi - .0003)
	if got := s.Reaction(0); !(math.Abs(got-want) < 1e-15) {
		t.Fatal(got, want)
	}
}

func TestReconstruction(t *testing.T) {
	k := physical.CampaignKey{Key: 84, Count: 3, Hz: 1048, B: .0004, Base: 2, Position: .14, Stiffness: 12e9}
	keys := []physical.CampaignKey{k}
	shape := [][]float64{{.8}}
	modes := Pilot(2.56)[:1]
	b, force, _, _ := Strike(keys, 0, 80, modes, shape, 0)
	ir := Impulse(keys, 0, modes, shape, 0)
	for i := range 2048 {
		var y float64
		for j, x := range force[:i+1] {
			y += x * ir[0][i-j]
		}
		if !(math.Abs(y-b[0][i]) < 1e-11) {
			t.Fatalf("incorrect reconstructed motion sample %d", i)
		}
	}
}

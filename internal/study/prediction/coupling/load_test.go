package coupling

import (
	"math"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

func TestLoad(t *testing.T) {
	for _, strength := range []float64{0, 6, 1e6} {
		wires, board := testRig(1.2)
		wires[1].Mass = wires[0].Mass
		s := New(48000, wires, board)
		k := physical.CampaignKey{Strength: strength, Corner: 800, CouplingTilt: .3}
		s.connectLoad(k, 0, 2)
		var work, peakError, peakGain, prev float64
		f, v := []float64{1, -7}, make([]float64, 2)
		for i := range 48000 {
			s.Step(f, v)
			work += (f[0]*v[0] + f[1]*v[1]) / 48000
			stored, lost := s.Energy()
			if i > 0 {
				peakGain = max(peakGain, stored-prev)
			}
			prev = stored
			peakError = max(peakError, math.Abs(stored+lost-work))
			clear(f)
		}
		if !(work > 0 && peakError < 1e-13 && peakGain < 1e-13) {
			t.Fatal(strength, work, peakError, peakGain)
		}
	}
}

func TestRigidLoad(t *testing.T) {
	w := Wire{Mass: .012, Position: .12, Partials: []Partial{{220, 0}, {440, 0}}}
	s := New(48000, []Wire{w}, nil)
	s.connectLoad(physical.CampaignKey{Strength: 8}, 0, 1)
	z := s.wires[0]
	z.modes[0].v = .4
	z.modes[1].v = -.25
	a := math.Exp(-2 * math.Pi * 1200 / 48000)
	b := math.Sqrt(1 - a*a)
	var memory float64
	for range 500 {
		v, w := z.modes[0].v, z.modes[1].v
		delta := 1.5 * 8 / 48000 * ((a-1)*(v-w) - b*memory)
		memory = b*(v-w) + a*memory
		s.applyLoads()
		if !(math.Abs(z.modes[0].v-v-delta) < 1e-15 && math.Abs(z.modes[1].v-w+delta) < 1e-15) {
			t.Fatal("rigid support diverged")
		}
	}
}

func TestStrikeLoaded(t *testing.T) {
	keys := []physical.CampaignKey{{Key: 84, Count: 3, Hz: 1048, Cents: .6, B: .0004, Base: 2, Position: .14, Stiffness: 12e9, RateLoss: .5, GapLeft: .0001}}
	shape := [][]float64{{.4, .5}}
	modes := Pilot(2.56)[:2]
	b, f, r, a := Strike(keys, 0, 127, modes, shape, 0)
	b0, f0, r0, a0 := StrikeLoaded(keys, 0, 127, modes, shape, 0)
	if a != a0 || !slices.Equal(b[0], b0[0]) || !slices.Equal(f, f0) || !slices.Equal(r, r0) {
		t.Fatal("zero-strength load changed strike")
	}
	keys[0].Strength = 4
	keys[0].CouplingTilt = .25
	b1, _, r1, a1 := StrikeLoaded(keys, 0, 127, modes, shape, 0)
	if !(a1.MaxResidual < 1e-10 && a1.Stored < a.Stored && !slices.Equal(b[0], b1[0]) && !slices.Equal(r, r1)) {
		t.Fatal(a, a1)
	}
}

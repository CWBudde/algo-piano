package coupling

import (
	"math"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

func secondPanel() (keys []physical.CampaignKey, modes []Mode, shape [][]float64, mass []float64) {
	for i := range 40 {
		modes = append(modes, Mode{60 * math.Pow(1.13, float64(i)), .4 + .1*float64(i%3), 8 + float64(i)})
	}
	for i, n := range []int{40, 60, 98} {
		k := physical.CampaignKey{Key: n, Count: wireCount(n), Hz: 440 * math.Exp2(float64(n-69)/12), Cents: 4, Skew: .5, B: .0004, Base: 1, Slope: .1, Position: .13, Stiffness: 5e9, Mass: .005, RateLoss: .4, Strength: 1, Corner: 700, CouplingTilt: -.4}
		x := make([]float64, len(modes))
		for j := range x {
			x[j] = math.Sin(float64((i+2)*(j+1)) * .7)
		}
		keys, shape, mass = append(keys, k), append(shape, x), append(mass, ScaleMass(n))
	}
	return
}

func apart(a, b []float64) float64 {
	var diff, norm float64
	for i, x := range a {
		diff, norm = diff+(x-b[i])*(x-b[i]), norm+x*x
	}
	return math.Sqrt(diff / norm)
}

// Two directions with the same tuning and losses are one wire that moves
// along the bridge. If the hammer pushes along the same line, nothing else
// can happen. This holds for every angle.
func TestSecondRotation(t *testing.T) {
	keys, modes, shape, mass := secondPanel()
	s := NewSupport(keys, 2, modes, shape, 120, mass)
	wire := WireLoss{.6, 1.4, 1.1}
	want := s.NewKernel(keys[2], wire)
	for _, d := range []Second{{}, {Decay: 1}, {Decay: 1, Bridge: .6, Strike: .6}} {
		got := s.NewSecondKernel(keys[2], wire, d)
		for j := range want.Reaction {
			if e := apart(want.Reaction[j], got.Reaction[j]); !(e < 1e-9) {
				t.Fatal(d, j, e)
			}
			for i, v := range want.velocity[j] {
				for l, x := range v {
					if math.Abs(x-got.velocity[j][i][l]) > 1e-9*math.Abs(want.velocity[j][0][j]) {
						t.Fatal("velocity", d, j, i, l)
					}
				}
			}
		}
	}
	// A push across the bridge line cannot reach the bridge.
	got := s.NewSecondKernel(keys[2], wire, Second{Decay: 1, Bridge: math.Pi / 4, Strike: -math.Pi / 4})
	for j, r := range got.Reaction {
		var peak, all float64
		for i, x := range r {
			peak, all = max(peak, math.Abs(x)), max(all, math.Abs(want.Reaction[j][i]))
		}
		if peak > 1e-9*all {
			t.Fatal("across", j, peak, all)
		}
	}
}

// The complete system solves the same strike as the kernel and loses no
// energy, for wires that are tuned and struck apart.
func TestSecondStrike(t *testing.T) {
	keys, modes, shape, mass := secondPanel()
	s := NewSupport(keys, 2, modes, shape, 120, mass)
	wire := WireLoss{.6, 1.4, 1.1}
	surface := Surface{Depth: .0001, RateSpeed: .2}
	surface.Face = [3]float64{1.1, .95, .95}
	keys[2].GapLeft = .00005
	for _, d := range []Second{{Cents: 3, Tilt: 1, Decay: .5, Bridge: .4, Strike: -.2}, {Cents: -9, Decay: 4, Bridge: .7, Strike: .7}} {
		k := s.NewSecondKernel(keys[2], wire, d)
		for _, speed := range []float64{.6, 5} {
			f := k.Forces(keys[2], surface, speed, 9.81, .002)
			h, r, a := d.Impact(wire, surface, keys, 2, speed, 9.81, .002, modes, shape, 120, mass)
			if !(a.MaxResidual < 1e-12 && a.Work > 0 && a.FeltLoss >= 0 && a.FeltStored == 0) || len(f) != 3 {
				t.Fatal(d, speed, a)
			}
			if work := k.InputWork(f); math.Abs(work-a.Work) > 1e-9*a.Work {
				t.Fatal("work", work, a.Work)
			}
			total, y := make([]float64, len(h)), make([]float64, len(r))
			for j, x := range f {
				for i, v := range x {
					total[i] += v
					for l, g := range k.Reaction[j][:len(y)-i] {
						y[i+l] += v * g
					}
				}
			}
			if e, q := apart(h, total), apart(r, y); !(e < 1e-9 && q < 1e-9) {
				t.Fatal(d, speed, e, q)
			}
		}
	}
	// One direction gives the strike of the existing solver.
	h, r, _ := Second{Decay: 1}.Impact(wire, surface, keys, 2, 2, 9.81, .002, modes, shape, 120, mass)
	g, q, _ := wire.Impact(surface, keys, 2, 2, 9.81, .002, modes, shape, 120, mass, false)
	if e, z := apart(g, h), apart(q, r); !(e < 1e-9 && z < 1e-9) {
		t.Fatal(e, z)
	}
}

// Dividing spectra gives the responses of the solution in time.
func TestFastSupport(t *testing.T) {
	keys, modes, shape, mass := secondPanel()
	for source, key := range keys {
		s := NewSupport(keys, source, modes, shape, 120, mass)
		fast := NewFastSupport(s)
		k := key
		k.Cents, k.Skew, k.Slope, k.Strength, k.Corner, k.CouplingTilt = 2.1, -.5, .6, 1.7, 2500, .8
		wire := WireLoss{.2, 5, 1.1}
		for _, d := range []Second{{}, {Cents: 3, Tilt: 1, Decay: .2, Bridge: .4, Strike: -.2}, {Cents: -9, Decay: 4, Bridge: .7, Strike: .7}} {
			want, got := s.NewSecondKernel(k, wire, d), fast.NewKernel(k, wire, d, nil)
			if got.h != want.h || got.key != want.key || len(got.Reaction) != len(want.Reaction) {
				t.Fatal("kernel layout")
			}
			for j := range want.Reaction {
				if e := apart(want.Reaction[j], got.Reaction[j]); !(e < 1e-9) {
					t.Fatal(k.Key, d, j, e)
				}
				tail := len(want.Reaction[j]) * 3 / 4
				if e := apart(want.Reaction[j][tail:], got.Reaction[j][tail:]); !(e < 1e-6) {
					t.Fatal("tail", k.Key, d, j, e)
				}
				for i, v := range want.velocity[j] {
					for l, x := range v {
						if math.Abs(x-got.velocity[j][i][l]) > 1e-12*math.Abs(want.velocity[j][0][j]) {
							t.Fatal("velocity", k.Key, d, j, i, l)
						}
					}
				}
			}
		}
	}
}

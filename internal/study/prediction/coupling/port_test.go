package coupling

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

// Use unequal masses, signed participation and independent inputs. The
// bare body's entire energy change must be supplied at its endpoints.
func TestEndpointWork(t *testing.T) {
	for _, n := range []int{8, 80} {
		for _, loaded := range []bool{false, true} {
			r := makeDenseRig(n, 24)
			keys := r.keys[10:13]
			s, _, _ := newPanel(keys, 1, r.modes, r.shape[10:13], 120, true, nil)
			if loaded {
				for j, k := range keys {
					s.connectLoad(k, 3*j, 3)
				}
			}
			f, v := make([]float64, len(s.wires)), make([]float64, len(s.wires))
			rng := rand.New(rand.NewPCG(123, 456))
			var work, peak, err float64
			for i := range 8192 {
				if i < 256 {
					for j := range f {
						f[j] = 10 * rng.NormFloat64()
					}
				} else {
					clear(f)
				}
				s.Step(f, v)
				for j := range f {
					var mid float64
					for m, p := range s.wires[j].shape {
						mid += p * (s.body[m].v - s.body[m].dv)
					}
					work += mid * s.portForce(j, f[j]) / 48000
				}
				energy := s.bodyLost
				for j := range s.body {
					energy += s.body[j].energy()
				}
				peak = max(peak, energy)
				err = max(err, math.Abs(work-energy))
			}
			t.Logf("modes %d loaded %v maximum body energy %.4g J residual %.4g J", n, loaded, peak, err)
			if !(peak > 1e-6 && err < peak*1e-10) {
				t.Fatal("port force mismatch")
			}
		}
	}
}

// The low-frequency fixed-end limit has positive reaction for the first
// sine mode. For the discrete step the momentum correction is exact.
func TestRigidPortForce(t *testing.T) {
	w := Wire{Mass: .012, Position: .12, Partials: []Partial{{220, 0}}}
	s := New(48000, []Wire{w}, nil)
	s.wires[0].modes[0].x = .0001
	s.Step([]float64{0}, make([]float64, 1))
	x := math.Pi * 220 / 48000
	want := w.Mass / math.Pi * math.Pow(96000*math.Sin(x), 2) * .0001
	if got := s.portForce(0, 0); !(math.Abs(got-want) < 1e-13) {
		t.Fatal(got, want)
	}
}

func TestStrikePort(t *testing.T) {
	for _, n := range []int{0, 80} {
		r := makeDenseRig(n, 1)
		for _, mass := range [][]float64{nil, {ScaleMass(60)}} {
			h, y, a := StrikeSupport(r.keys, 0, 80, r.modes, r.shape, 0)
			if mass != nil {
				h, y, a = StrikeMass(r.keys, 0, 80, r.modes, r.shape, 0, mass)
			}
			f, p, b := StrikePort(r.keys, 0, 80, r.modes, r.shape, 0, mass)
			if !slices.Equal(h, f) || a != b || slices.Equal(p, y) || !(slices.Max(p) > 0) {
				t.Fatal("port observation changed mechanics", a, b)
			}
		}
	}
}

package coupling

import (
	"math"
	"math/rand/v2"
	"testing"
)

func testRig(loss float64) ([]Wire, []Mode) {
	wires := []Wire{
		{Mass: .012, Position: .12, Width: .008, Shape: []float64{1, .4, .7}, Partials: []Partial{{220, loss}, {441, 2 * loss}, {664, 3 * loss}}},
		{Mass: .006, Position: .15, Width: .024, Shape: []float64{.95, -.5, .4}, Partials: []Partial{{441, loss}, {886, 3 * loss}}},
	}
	board := []Mode{{310, .85, loss * 12}, {443, 1.3, loss * 18}, {1510, .52, loss * 26}}
	return wires, board
}

func TestEnergy(t *testing.T) {
	for _, loss := range []float64{0, 1.2} {
		for _, fs := range []float64{48000, 96000, 192000} {
			wires, board := testRig(loss)
			s := New(fs, wires, board)
			var f, v [2]float64
			rng := rand.New(rand.NewPCG(123, 456))
			var work, peakGain, maxError, prev float64
			for i := range int(fs / 2) {
				for j := range f {
					f[j] = 0
					if i < int(fs/20) {
						f[j] = 10 * rng.NormFloat64()
					}
				}
				s.Step(f[:], v[:])
				work += (f[0]*v[0] + f[1]*v[1]) / fs
				stored, lost := s.Energy()
				if !(stored >= 0 && lost >= 0) {
					t.Fatal(stored, lost)
				}
				if i >= int(fs/20) {
					peakGain = max(peakGain, stored-prev)
				}
				prev = stored
				maxError = max(maxError, math.Abs(stored+lost-work))
			}
			stored, lost := s.Energy()
			t.Logf("loss=%g rate=%g work=%.7g stored=%.7g lost=%.7g closure=%.4g gain=%.4g", loss, fs, work, stored, lost, maxError, peakGain)
			if !(work > 0 && maxError < 1e-10 && peakGain < 1e-13) {
				t.Fatal("energy imbalance")
			}
			if loss == 0 && lost != 0 || loss > 0 && lost < .5*work {
				t.Fatal("unexpected decay")
			}
		}
	}
}

func TestReciprocity(t *testing.T) {
	wires, board := testRig(1)
	a, b := New(48000, wires, board), New(48000, wires, board)
	var va, vb [2]float64
	var peak, mismatch float64
	f := 1.
	for range 48000 {
		a.Step([]float64{f, 0}, va[:])
		b.Step([]float64{0, f}, vb[:])
		peak = max(peak, math.Abs(va[1]))
		mismatch = max(mismatch, math.Abs(va[1]-vb[0]))
		f = 0
	}
	t.Logf("peak %g m/s, maximum reciprocal error %g m/s", peak, mismatch)
	if !(peak > 1e-5 && mismatch < 1e-11*peak) {
		t.Fatal("nonreciprocal")
	}
}

func TestSympathetic(t *testing.T) {
	measure := func(mute, disconnect, detune bool) float64 {
		wires, board := testRig(1)
		if mute {
			wires[1].Partials[0].Loss = 120
		}
		if disconnect {
			wires[1].Shape = []float64{0, 0, 0}
		}
		if detune {
			wires[1].Partials[0].Hz = 461
		}
		s := New(48000, wires, board)
		var v [2]float64
		for i := range 24000 {
			f := 0.
			if i < 96 {
				f = 20 * math.Sin(math.Pi*float64(i)/96)
			}
			s.Step([]float64{f, 0}, v[:])
		}
		stored, _ := s.WireEnergy(1)
		return stored
	}
	normal, mute, off, detune := measure(false, false, false), measure(true, false, false), measure(false, true, false), measure(false, false, true)
	t.Logf("0.5 s receiver energy J: free %g muted %g disconnected %g detuned %g", normal, mute, off, detune)
	if !(normal > 1e-6 && normal > 10*mute && normal > 10*detune && off == 0) {
		t.Fatal("unexpected transfer")
	}
}

// With a rigid bridge the mode has the exact target frequency despite
// implicit integration. Check both drive and readout at the strike patch.
func TestRigidBridge(t *testing.T) {
	const rate = 48000
	w := Wire{Mass: .003, Position: .25, Width: .02, Partials: []Partial{{6000, 0}}}
	s := New(rate, []Wire{w}, nil)
	v := make([]float64, 1)
	patch := math.Sin(math.Pi*w.Position) * math.Sin(.01*math.Pi) / (.01 * math.Pi)
	first := patch * patch * math.Pow(math.Cos(math.Pi/8), 2) / (w.Mass * rate)
	for i := range 8001 {
		f := 0.
		if i == 0 {
			f = 1
		}
		s.Step([]float64{f}, v)
		want := 2 * first * math.Cos(float64(i%8)*math.Pi/4)
		if i == 0 {
			want = first
		}
		if !(math.Abs(v[0]-want) < 1e-13) {
			t.Fatalf("step %d got %g want %g", i, v[0], want)
		}
	}
}

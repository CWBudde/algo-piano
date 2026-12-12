//go:build offline

package piano

import (
	"math"
	"testing"
)

func TestBoardScatteringPassivity(t *testing.T) {
	for _, r := range []float64{1, .999} {
		b := BridgeProbe{modes: []boardMode{{pole: complex(0, r), coupling: .2}, {pole: complex(.6*r, .8*r), coupling: .13}}}
		energy := func() float64 {
			var e float64
			for _, m := range b.modes {
				e += real(m.state)*real(m.state) + imag(m.state)*imag(m.state)
			}
			return e
		}
		for j := 0; j < 10000; j++ {
			u := math.Sin(float64(j) * .7)
			before := u*u + energy()
			v := b.scatter(u)
			change := v*v + energy() - before
			if change > 1e-12 || r == 1 && math.Abs(change) > 1e-12 {
				t.Fatalf("step %d energy change %g", j, change)
			}
		}
	}
}

func TestOfflineBridgePedalTail(t *testing.T) {
	if testing.Short() {
		t.Skip("long pedal decay")
	}
	for _, sr := range []int{44100, 48000} {
		for _, note := range []int{36, 60, 81} {
			p := NewDefaultParams()
			p.ResonanceEnabled = false
			p.CouplingEnabled = false
			a := NewPiano(sr, 16, p)
			a.SetSustainPedal(true)
			a.NoteOn(note, 118)
			a.KeyDown(note + 4)
			a.KeyDown(note + 20)
			b := a.ObserveBridge([3]int{note, note + 4, note + 20}, .032)
			var start, last float64
			for sec := 0; sec < 60; sec++ {
				if sec == 1 {
					for _, n := range []int{note, note + 4, note + 20} {
						a.NoteOff(n)
					}
				}
				b.Energy = [3]float64{}
				for left := sr; left > 0; left -= 128 {
					a.Process(min(128, left))
				}
				last = 0
				for _, e := range b.Energy {
					last += e
				}
				if sec == 0 {
					if b.Energy[1] <= 0 || b.Energy[2] <= 0 {
						t.Fatal("missing transfer")
					}
					start = last
				}
				if !(last >= 0 && last <= start*1.1) {
					t.Fatalf("%d Hz note %d second %d energy %g start %g", sr, note, sec, last, start)
				}
			}
			t.Logf("%d Hz MIDI %d final/first %g", sr, note, last/start)
			if !(start > 0 && last < start*.01) {
				t.Fatal("missing transfer or decay")
			}
		}
	}
}

func TestBridgeTransverseExchange(t *testing.T) {
	a := NewPiano(48000, 16, NewDefaultParams())
	a.NoteOn(60, 108)
	a.KeyDown(64)
	a.KeyDown(80)
	b := a.ObserveBridge([3]int{60, 64, 80}, .004)
	b.SetAxisLoss(1, 12)
	if len(b.axes) != len(a.ringing.bank.Group(60).strings) {
		t.Fatal("expected one pair per struck string")
	}
	for range 64 {
		a.Process(128)
	}
	for _, pair := range b.axes {
		if pair.transverse.baseReflection >= pair.main.baseReflection {
			t.Fatal("axis losses are not independent")
		}
		var power float64
		for _, s := range pair.transverse.delayLine {
			power += float64(s) * float64(s)
		}
		if !(power > 0 && power < math.Inf(1)) {
			t.Fatal("missing finite transverse energy")
		}
	}
}

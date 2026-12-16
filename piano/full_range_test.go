//go:build !js && !wasip1

package piano

import (
	"math"
	"testing"

	"github.com/cwbudde/algo-piano/dynamics"
	"github.com/cwbudde/algo-piano/internal/physicalfit"
)

// Use the same dry calibration as the offline A0–C8 verification renders.
func fullRangePiano(t testing.TB, model StringModel, sound string, rate int) *Piano {
	t.Helper()
	p := NewDefaultParams()
	p.StringModel = model
	p.MinNote, p.MaxNote = 21, 108
	p.UnisonCrossfeed, p.BridgeCoupling = .0001, .004
	if model == StringModelModal {
		p.UnisonCrossfeed, p.BridgeCoupling = .000002, .000002
	}
	p.ModalGainExponent = .5
	p.ResonanceGain = .00003
	p.ResonanceEnabled = true
	p.RoomWetMix = 0
	for n := p.MinNote; n <= p.MaxNote; n++ {
		p.PerNote[n] = &NoteParams{StrikePosition: .119}
	}
	inst, err := NewFittedPianoWithSound(rate, 16, p, physicalfit.Modes, sound)
	if err != nil {
		t.Fatal(err)
	}
	return inst
}

func TestFullRangeCalibration(t *testing.T) {
	for _, model := range []StringModel{StringModelDWG, StringModelModal} {
		for _, sound := range []string{"steinway", "salamander"} {
			for _, rate := range []int{44100, 48000} {
				for _, note := range []int{21, 108} {
					p := fullRangePiano(t, model, sound, rate)
					if err := p.SetDynamics(dynamics.Settings{Mode: "normalized"}); err != nil {
						t.Fatal(err)
					}
					p.NoteOn(note, 80)
					var power, peak float64
					var buf [256]float32
					for i := 0; i < rate/5; {
						n := min(len(buf)/2, rate/5-i)
						if i == 0 {
							n = 1
						}
						p.ProcessInto(buf[:2*n])
						for j := range n {
							x := float64(buf[2*j])
							power += x * x
							peak = math.Max(peak, math.Abs(x))
						}
						i += n
					}
					delta := 20 * math.Log10(math.Sqrt(power/float64(rate/5))/(.55*3000/32768))
					if !(peak > 0 && peak < 1 && math.Abs(delta) < .25) {
						t.Errorf("%s %s %d Hz key %d: peak %g, RMS error %g dB", model, sound, rate, note, peak, delta)
					}
				}
			}
		}
	}
}

func TestFittedProcessIntoAllocations(t *testing.T) {
	for _, model := range []StringModel{StringModelDWG, StringModelModal} {
		p := fullRangePiano(t, model, "steinway", 48000)
		var buf [256]float32
		p.ProcessInto(buf[:])
		p.NoteOn(60, 80)
		for range 8 {
			p.ProcessInto(buf[:])
		}
		if allocs := testing.AllocsPerRun(20, func() { p.ProcessInto(buf[:]) }); allocs != 0 {
			t.Errorf("%s allocated %g times per sustained block", model, allocs)
		}
	}
}

func TestFittedReset(t *testing.T) {
	for _, model := range []StringModel{StringModelDWG, StringModelModal} {
		p := fullRangePiano(t, model, "steinway", 48000)
		p.SetIRMix(1, 1, .4, 1)
		p.SetRoomIR([]float32{1, 0, .2}, []float32{.5, 0, .1})
		strike := func() []float32 {
			p.SetSustainPedal(true)
			p.NoteOn(60, 80)
			return p.Process(4096)
		}
		first := strike()
		p.NoteOn(60, 120)
		p.Process(35)
		p.NoteOff(60)
		p.NoteOn(62, 100)
		p.Reset()
		for _, x := range p.Process(128) {
			if x != 0 {
				t.Fatalf("%s residual %g", model, x)
			}
		}
		second := strike()
		for i, x := range first {
			if d := math.Abs(float64(second[i] - x)); !(d < 1e-6) {
				t.Fatalf("%s changed by %g after reset at %d", model, d, i)
			}
		}
		if allocs := testing.AllocsPerRun(10, p.Reset); allocs != 0 {
			t.Errorf("%s reset allocations: %g", model, allocs)
		}
	}
}

// BenchmarkFittedModalSustain matches the plugin's two 128-frame chunks at
// 48 kHz. A 256-frame callback has a 5.33 ms deadline.
func BenchmarkFittedModalSustain(b *testing.B) {
	p := fullRangePiano(b, StringModelModal, "steinway", 48000)
	p.SetSustainPedal(true)
	var buf [256]float32
	for _, n := range []int{48, 55, 60, 64, 67, 72} {
		p.NoteOn(n, 92)
	}
	for range 24 {
		p.ProcessInto(buf[:])
	}
	for _, n := range []int{48, 55, 60, 64, 67, 72} {
		p.NoteOff(n)
	}
	if groups := len(p.ringing.bank.activeNotes); groups != 88 {
		b.Fatalf("only %d groups enrolled", groups)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p.SetSustainPedal(true)
		p.ProcessInto(buf[:])
		p.ProcessInto(buf[:])
	}
}

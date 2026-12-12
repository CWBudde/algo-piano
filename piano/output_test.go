package piano

import (
	"math"
	"testing"
)

func TestMechanicalNoise(t *testing.T) {
	for name, event := range map[string]func(*Piano){
		"key release": func(p *Piano) { p.KeyDown(60); p.NoteOff(60) },
		"sustain":     func(p *Piano) { p.SetSustainPedalAmount(0.5) },
		"soft":        func(p *Piano) { p.SetSoftPedal(true) },
	} {
		t.Run(name, func(t *testing.T) {
			params := NewDefaultParams()
			quiet := NewPiano(48000, 16, params)
			event(quiet)
			if peakAbs(quiet.Process(128)) != 0 {
				t.Fatal("mechanical noise must default to off")
			}
			if name == "key release" {
				params.KeyOffNoiseLevel = 0.1
			} else {
				params.PedalNoiseLevel = 0.1
			}
			p := NewPiano(48000, 16, params)
			event(p)
			a := p.Process(4096)
			if peakAbs(a[:256]) == 0 || peakAbs(a[7000:]) > 1e-7 {
				t.Fatal("expected a short audible burst followed by silence")
			}
			if p.ringing.bank.prevMix != 0 {
				t.Fatal("mechanical sound entered the bridge")
			}
			p.NoteOff(60)
			p.SetSustainPedalAmount(p.sustainAmount)
			p.SetSoftPedal(p.softPedal)
			if peakAbs(p.Process(128)) > 1e-7 {
				t.Fatal("repeated state fired another burst")
			}
			q := NewPiano(48000, 16, params)
			event(q)
			var b []float32
			for range 32 {
				b = append(b, q.Process(128)...)
			}
			if maxAbsDiff(a, b) != 0 {
				t.Fatal("noise depends on block length or random external state")
			}
		})
	}
}

func TestOutputLimiter(t *testing.T) {
	params := NewDefaultParams()
	params.OutputGain = 10
	params.RoomWetMix = 1
	render := func() []float32 {
		p := NewPiano(48000, 16, params)
		p.SetRoomIR([]float32{0.3}, []float32{-2})
		p.NoteOn(60, 120)
		return p.Process(4096)
	}
	dry := render()
	const ceiling = 0.05
	params.Limiter = LimiterParams{Enabled: true, Ceiling: ceiling}
	got := render()
	var clipped [2]bool
	for i, x := range dry {
		if math.Abs(float64(x)) > ceiling {
			clipped[i%2] = true
		}
		if want := clampf(x, -ceiling, ceiling); got[i] != want {
			t.Fatalf("sample %d: want %g, got %g", i, want, got[i])
		}
	}
	if !clipped[0] || !clipped[1] {
		t.Fatal("test signal did not exercise both channels")
	}
}

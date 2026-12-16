package main

import (
	"math"
	"testing"
)

func TestPhysicalTone(t *testing.T) {
	for _, db := range []float64{-12, -6, 0, 6, 12} {
		tone := newPhysicalTone(48000)
		tone.setBrightness(db)
		// 24 samples per cycle at the 2 kHz midpoint.
		var samples [4800]float32
		for i := range len(samples) / 2 {
			samples[2*i] = float32(math.Sin(2 * math.Pi * float64(i) / 24))
		}
		dry := samples
		tone.process(samples[:])
		if db == 0 && dry != samples {
			t.Fatal("neutral settings changed the signal")
		}
		var energy float64
		for i := 2400; i < len(samples); i += 2 {
			if samples[i+1] != 0 {
				t.Fatal("leak into right channel")
			}
			energy += float64(samples[i] * samples[i])
		}
		if got := 10 * math.Log10(energy/600); math.Abs(got-db/2) > .001 {
			t.Fatalf("midpoint gain %g dB, want %g", got, db/2)
		}
	}
	tone := newPhysicalTone(48000)
	frame := []float32{1, 1}
	tone.process(frame)
	tone.setGain(.5)
	tone.process(frame)
	if frame[0] <= .5 || frame[0] >= 1 {
		t.Fatal("gain change did not ramp")
	}
	tone.process(make([]float32, 478*2))
	frame[0], frame[1] = 1, 1
	tone.process(frame)
	if frame[0] != .5 || frame[1] != .5 {
		t.Fatal("gain ramp did not finish in 10 ms")
	}
}

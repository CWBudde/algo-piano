package preset

import (
	"math"
	"testing"

	"github.com/cwbudde/algo-piano/internal/fitcommon"
	"github.com/cwbudde/algo-piano/irsynth"
	"github.com/cwbudde/algo-piano/piano"
)

func TestDefaultBodyIR(t *testing.T) {
	p, err := LoadJSON("../assets/presets/default.json")
	if err != nil {
		t.Fatal(err)
	}
	cfg := irsynth.DefaultBodyConfig()
	cfg.SampleRate = 48000
	cfg.DirectLevel = 40
	cfg.NormalizePeak = 0.81
	want, err := irsynth.GenerateBody(cfg)
	if err != nil {
		t.Fatal(err)
	}
	got, rate, err := fitcommon.ReadWAVMono(p.BodyIRWavPath)
	if err != nil {
		t.Fatal(err)
	}
	if rate != cfg.SampleRate || len(got) != len(want) {
		t.Fatalf("body IR has %d frames at %d Hz, want %d at %d Hz", len(got), rate, len(want), cfg.SampleRate)
	}
	for i, v := range got {
		if math.Abs(v-float64(want[i])) > 2.0/(1<<23) {
			t.Fatalf("body response differs from the audited 24-bit PCM at frame %d", i)
		}
	}
	// A missing room file would silently leave a passthrough convolver.
	if err := piano.NewSoundboardConvolver(rate).SetIRFromWAV(p.RoomIRWavPath); err != nil {
		t.Fatal(err)
	}
	if p.BodyDryMix != 0.582608 || p.BodyIRGain != 1 || p.RoomWetMix != 1.4006505 || p.RoomGain != 2.0094266 {
		t.Fatal("default body and room mix changed")
	}
}

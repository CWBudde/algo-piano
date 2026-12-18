package measured

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"testing"

	"github.com/cwbudde/algo-piano/internal/hybrid"
)

func TestMarkIIHybrid(t *testing.T) {
	data, err := os.ReadFile("../hybrid/rhodes-mk2.bank")
	if err != nil {
		t.Fatal(err)
	}
	if len(data) < 8 || string(data[:4]) != "HYB1" {
		t.Fatal("missing paired Hybrid bank")
	}
	split := 8 + int(binary.LittleEndian.Uint32(data[4:8]))
	bank, err := hybrid.DecodeSingleSustain(bytes.NewReader(data[8:split]), bytes.NewReader(data[split:]), 28, 100)
	if err != nil {
		t.Fatal(err)
	}
	live := NewMarkIIHybrid(bank, 48000)
	out := make([]float32, 19200)
	render := func() float64 {
		live.Render(out)
		var power float64
		for _, v := range out {
			power += float64(v) * float64(v)
		}
		return math.Sqrt(power / float64(len(out)))
	}
	for key := 28; key <= 100; key++ {
		live.Reset()
		live.NoteOn(key, 127)
		if rms := render(); !(math.Abs(rms-.08) < .001) {
			t.Fatalf("key %d RMS %g", key, rms)
		}
	}
	live.Reset()
	live.NoteOn(60, 64)
	if rms := render(); !(math.Abs(rms-.08*math.Pow(64./127, 1.5)) < .001) {
		t.Fatalf("velocity RMS %g", rms)
	}
	live.Sustain(1)
	live.NoteOff(60)
	if !(render() > .001) {
		t.Fatal("pedal failed to hold")
	}
	live.Sustain(0)
	render()
	render()
	if !(render() < 1e-5) {
		t.Fatal("pedal failed to release")
	}
}

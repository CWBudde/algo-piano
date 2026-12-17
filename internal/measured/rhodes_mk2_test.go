package measured

import (
	"math"
	"os"
	"testing"
)

func TestRhodesMkII(t *testing.T) {
	data, err := os.ReadFile("rhodes-mk2.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	b, err := DecodeBank(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Zones) != 73 || len(b.Velocities) != 1 || b.Credit == "" {
		t.Fatal("expected a credited single-layer Stage 73 bank")
	}
	l := NewLive(b, 48000)
	out := make([]float32, 2*9600)
	for i, z := range b.Zones {
		if z.Root != i+28 || z.High != z.Root {
			t.Fatalf("missing key %d", i+28)
		}
		l.Reset()
		l.NoteOn(z.Root, 127)
		l.Render(out)
		var power float64
		for _, x := range out {
			power += float64(x) * float64(x)
		}
		if rms := math.Sqrt(power / float64(len(out))); !(rms > .04 && rms < .16) {
			t.Errorf("key %d RMS %g", z.Root, rms)
		}
	}
}

package compact

import (
	"math"
	"os"
	"testing"
)

func TestWurlitzerCompact(t *testing.T) {
	data, err := os.ReadFile("wurlitzer.bin.gz")
	if err != nil {
		t.Fatal(err)
	}
	b, err := decodeWebBank("wurlitzer", data)
	if err != nil {
		t.Fatal(err)
	}
	e := New(48000)
	e.useBank("wurlitzer", b[:])
	if e.partials != 24 {
		t.Fatalf("got %d partials", e.partials)
	}
	e.NoteOn(60, 127)
	out := make([]float32, 2*9600)
	e.Render(out)
	var energy float64
	for _, x := range out {
		energy += float64(x) * float64(x)
	}
	rms := math.Sqrt(energy / float64(len(out)))
	if !(rms > .06 && rms < .13) {
		t.Fatalf("full velocity RMS %g, expected near 3000/32768", rms)
	}
}

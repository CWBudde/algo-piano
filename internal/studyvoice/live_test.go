package studyvoice

import (
	"math"
	"testing"
)

func testBank(sound string) *Bank {
	data := make([]float32, 12000)
	for i := range data {
		data[i] = 1
	}
	b := &Bank{Sound: sound, Strikes: []Strike{{60, 80, data}}}
	b.Actions[60] = []float32{.5, .5, 0}
	return b
}

func TestPluckAndRelease(t *testing.T) {
	for _, rate := range []int{44100, 48000, 96000} {
		for _, v := range []int{1, 80, 127} {
			l := testBank("harpsi-french").NewLive(rate)
			l.Sustain(1)
			l.NoteOn(60, v)
			out := make([]float32, rate)
			l.Render(out)
			if math.Abs(float64(out[0])-.045) > 1e-6 || out[len(out)-1] != 0 {
				t.Fatal(rate, v, out[0])
			}
			l.NoteOff(60)
			l.Render(out)
			if math.Abs(float64(out[0])-.0225) > 1e-6 {
				t.Fatal("missing key-off after long hold", rate, v, out[0])
			}
			l.NoteOff(60)
			l.Render(out)
			if out[0] != 0 {
				t.Fatal("duplicate key-off")
			}
		}
	}
}

func TestLayerAndDamper(t *testing.T) {
	b := testBank("cp80")
	b.Actions[60] = nil
	opposite := make([]float32, 12000)
	for i := range opposite {
		opposite[i] = -2
	}
	b.Strikes = append(b.Strikes, Strike{60, 120, opposite})
	l := b.NewLive(48000)
	l.NoteOn(60, 100)
	l.Sustain(1)
	l.NoteOff(60)
	out := make([]float32, 9600)
	l.Render(out)
	want := .08 * math.Pow(100./127, 1.05)
	if math.Abs(float64(out[9599])-want) > 1e-6 {
		t.Fatal("velocity or phase alignment", out[9599], want)
	}
	l.Sustain(0)
	l.Render(out)
	if out[9599] > .005 || out[9599] <= 0 {
		t.Fatal("expected damping", out[9599])
	}
}

package compact

import (
	"math"
	"testing"
)

func TestSteinwayLevels(t *testing.T) {
	e := New(48000)
	e.UseSteinway(true)
	buf := make([]float32, 19200)
	for note := MinNote; note <= MaxNote; note++ {
		for i, v := range e.bank[note-MinNote] {
			if v.Note != note || v.Rate != 48000 || len(v.Modes) != count || len(v.Noise[0]) != 128 || v.Seed != 1 || v.Samples != 288000 {
				t.Fatalf("invalid voice %d layer %d", note, i)
			}
		}
		for vel := 1; vel <= 127; vel++ {
			e.Reset()
			e.NoteOn(note, vel)
			e.Render(buf)
			var sum float64
			for _, x := range buf {
				sum += float64(x) * float64(x)
			}
			got := math.Sqrt(sum / float64(len(buf)))
			level := .26 * float64(vel) / 32
			if vel > 32 {
				level = .26 + .29*float64(vel-32)/48
			}
			if vel > 80 {
				level = .55 + .45*float64(vel-80)/47
			}
			want := level * 3000 / 32768
			if !(math.Abs(got-want) < 1e-6) {
				t.Fatalf("note %d velocity %d RMS %g want %g", note, vel, got, want)
			}
		}
	}
}

func TestSteinwaySwitch(t *testing.T) {
	e := New(44100)
	strike := func() (buf [2048]float32) { e.NoteOn(83, 96); e.Render(buf[:]); return }
	original := strike()
	e.UseSteinway(true)
	var buf [2048]float32
	e.Render(buf[:])
	if buf != [2048]float32{} {
		t.Fatal("C4 leaked into Steinway")
	}
	a := strike()
	if a == original || a != strike() {
		t.Fatal("unexpected Steinway retrigger")
	}
	e.Set("seed", 2)
	if a == strike() {
		t.Fatal("unchanged noise")
	}
	e.Set("seed", 1)
	e.UseSteinway(false)
	if original != strike() {
		t.Fatal("Compact changed")
	}
}

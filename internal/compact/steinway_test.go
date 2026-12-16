package compact

import (
	"math"
	"testing"

	"github.com/cwbudde/algo-piano/dynamics"
)

func TestBankLevels(t *testing.T) {
	for _, name := range []string{"steinway", "salamander", "rhodes"} {
		t.Run(name, func(t *testing.T) { checkLevels(t, name) })
	}
}
func checkLevels(t *testing.T, name string) {
	t.Helper()
	e := New(48000)
	if !e.Select(name) {
		t.Fatal(name)
	}
	if err := e.SetDynamics(dynamics.Settings{Mode: "normalized"}); err != nil {
		t.Fatal(err)
	}
	buf := make([]float32, 19200)
	for note := MinNote; note <= MaxNote; note++ {
		anchor, samples := note, 288000
		if name == "rhodes" {
			for _, zone := range [][2]int{{50, 52}, {55, 57}, {59, 60}, {62, 63}, {65, 68}, {71, 73}, {76, 78}, {81, 83}} {
				if note <= zone[1] {
					anchor = zone[0]
					break
				}
			}
		}
		if name == "salamander" {
			anchor = (note + 1) / 3 * 3
			if anchor == 84 {
				samples = 192000
			}
		}
		for i, v := range e.bank[note-MinNote] {
			if v.Note != anchor || v.Rate != 48000 || len(v.Modes) != count || !validBands(name, len(v.Noise[0])) || v.Seed != 1 || v.Samples != samples {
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
	e.Select("steinway")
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
	e.Select("salamander")
	e.Render(buf[:])
	if buf != [2048]float32{} || a == strike() {
		t.Fatal("failed to switch fitted banks")
	}
	e.Select("compact")
	if original != strike() {
		t.Fatal("Compact changed")
	}
}

func validBands(name string, n int) bool {
	if name == "rhodes" {
		return n == 32
	}
	return n == 32 || n == 64 || n == 128
}

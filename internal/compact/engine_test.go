package compact

import (
	"math"
	"testing"
)

func TestRange(t *testing.T) {
	for _, rate := range []int{44100, 48000, 96000} {
		e := New(rate)
		if len(e.v.Modes) != count || e.v.Note != MinNote {
			t.Fatal("unexpected fitted voice")
		}
		for note := MinNote; note <= MaxNote; note++ {
			e.Reset()
			e.NoteOn(note, 127)
			e.Set("noise", 0)
			e.Set("partials", 1)
			buf := make([]float32, rate)
			e.Render(buf)
			crosses := 0
			for i := rate / 5; i < len(buf)-2; i += 2 {
				if buf[i] != buf[i+1] {
					t.Fatal("different channels or non-finite output")
				}
				if buf[i] <= 0 && buf[i+2] > 0 {
					crosses++
				}
			}
			hz := float64(crosses) / .4
			want := 440 * math.Exp2(float64(note-69)/12)
			if math.Abs(hz-want) > want*.02 {
				t.Fatalf("rate %d note %d: %f want %f", rate, note, hz, want)
			}
		}
	}
}

func TestControls(t *testing.T) {
	e := New(48000)
	var block [256]float32
	for _, n := range []int{MinNote - 1, MaxNote + 1} {
		e.NoteOn(n, 127)
	}
	e.NoteOn(60, 0)
	e.Render(block[:])
	if block != [256]float32{} {
		t.Fatal("unexpected strike")
	}
	if e.Set("partials", math.NaN()) || e.Set("partial0", 1) || e.Set("partial13", 1) || e.Set("unknown", 1) {
		t.Fatal("accepted invalid control")
	}
	for _, p := range []string{"brightness", "partials", "tuning", "release", "decay", "noise", "onset", "partial1", "partial12"} {
		if !e.Set(p, 1) {
			t.Fatal(p)
		}
	}
	e.NoteOn(62, 90)
	e.Render(block[:])
	e.Set("noise", 0)
	e.Set("partial1", 0)
	e.Render(block[:])
	e.Render(block[:])
	if block != [256]float32{} {
		t.Fatal("live partial mute")
	}
	e.Set("partial1", 1)
	e.Render(block[:])
	if block == [256]float32{} {
		t.Fatal("live partial unmute")
	}
	e.NoteOff(62)
	for range 100 {
		e.Render(block[:])
	}
	if block != [256]float32{} {
		t.Fatal("note stuck")
	}
}

func TestRenderAllocations(t *testing.T) {
	e := New(48000)
	var buf [256]float32
	if n := testing.AllocsPerRun(30, func() {
		for note := MinNote; note <= MaxNote; note++ {
			e.NoteOn(note, 100)
		}
		e.Render(buf[:])
	}); n != 0 {
		t.Fatalf("%v allocations", n)
	}
}

func TestNoiseSeed(t *testing.T) {
	e := New(44100)
	strike := func(seed float64) [256]float32 {
		if !e.Set("seed", seed) {
			t.Fatal(seed)
		}
		e.NoteOn(60, 127)
		var buf [256]float32
		e.Render(buf[:])
		return buf
	}
	base := strike(1)
	if strike(2) == base || strike(1) != base {
		t.Fatal("seed did not change and restore noise")
	}
}

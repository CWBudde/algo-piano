package performance

import (
	"math"
	"os"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/lab/fit/modal"
)

func TestPreludeScore(t *testing.T) {
	f, err := os.Open("../../../scripts/kawai-dwg/listen/prelude.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	seq, err := score(f)
	if err != nil {
		t.Fatal(err)
	}
	notes := seq.notes
	keys := map[int]bool{}
	for _, n := range notes {
		keys[n.key] = true
	}
	if len(notes) != 302 || len(keys) != 43 || notes[0] != (note{4800, 33, 108, 56880}) || notes[len(notes)-1].end != 1790400 {
		t.Fatalf("unexpected performance: %d attacks on %d keys", len(notes), len(keys))
	}
}

func TestPedalRestrike(t *testing.T) {
	seq, err := score(strings.NewReader("0 -1 127\n1 60 80\n2 60 0\n3 60 90\n4 -1 0\n5 60 0"))
	if err != nil || len(seq.notes) != 2 || seq.notes[0].end != 4 || seq.notes[1].end != 5 {
		t.Fatalf("%v: %v", seq, err)
	}
	for _, s := range []string{"1 60 80", "1 60 0", "1 60 80\n0 60 0", "1 60 80\n2 60 0\n3 60"} {
		if _, err := score(strings.NewReader(s)); err == nil {
			t.Errorf("accepted incomplete score %q", s)
		}
	}
}

func TestTwoLayerInstrument(t *testing.T) {
	z := Zone{Root: 60, High: 84, Release: .2, Poles: []modal.Pole{{Hz: 1000, Rate: 1, X: []float64{1, 4}, Y: []float64{0, 0}}}}
	b := Bank{Velocities: []float64{20, 100}, Zones: []Zone{z}}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		v          int
		bark, want float64
	}{{1, 0, 1}, {60, 0, 2.5}, {60, 1, 2}, {127, 1, 4}} {
		b.Bark = tt.bark
		p := b.excite(z, 72, float64(tt.v))[0]
		if p.Hz != 2000 || math.Abs(p.X[0]-tt.want) > 1e-10 {
			t.Errorf("unexpected pole %+v", p)
		}
	}
	b.Velocities = []float64{20}
	if b.Validate() == nil {
		t.Fatal("accepted inconsistent layer count")
	}
}

func TestBundledBank(t *testing.T) {
	for _, name := range []string{"rhodes", "glockenspiel", "vibraphone-hard", "vibraphone-soft"} {
		data, err := os.ReadFile("../../../scripts/struck-study/" + name + ".json.gz")
		if err != nil {
			t.Fatal(err)
		}
		inst, err := New(name, "measured", data)
		if err != nil {
			t.Fatal(err)
		}
		checkNote(t, inst)
		raw, err := inst.bank.RenderStrike(55, 103.5, 1024)
		if err != nil || len(raw) != 1024 {
			t.Fatalf("invalid strike %v", err)
		}
		if _, err := DecodeBank(data[:len(data)-1]); err == nil {
			t.Fatal("truncated bank accepted")
		}
	}
}

func TestFittedPianos(t *testing.T) {
	for _, model := range []string{"modal", "dwg", "compact"} {
		t.Run(model, func(t *testing.T) {
			inst, err := New("steinway", model, nil)
			if err != nil {
				t.Fatal(err)
			}
			checkNote(t, inst)
		})
	}
}

func checkNote(t *testing.T, inst *Instrument) {
	t.Helper()
	audio, err := inst.Note(60, 80, .2)
	if err != nil || len(audio) != 2*sr/5 {
		t.Fatalf("invalid note %v", err)
	}
	var energy float64
	for _, s := range audio {
		energy += float64(s * s)
	}
	if !(energy > 0) || math.IsInf(energy, 0) {
		t.Fatalf("bad energy %g", energy)
	}
	if _, err := inst.Note(12, 80, .2); err == nil {
		t.Fatal("accepted out-of-range note")
	}
}

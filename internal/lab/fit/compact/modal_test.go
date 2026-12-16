package compact

import (
	"encoding/json"
	"math"
	"math/cmplx"
	"os"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/compact"
	"github.com/cwbudde/algo-piano/internal/modalnoise"
)

func tone() []float64 {
	x := make([]float64, 48001)
	for i := range x {
		t := float64(i) / 48000
		x[i] = attack(t, .025) * math.Exp(-t) * math.Cos(2*math.Pi*262*t)
	}
	return x
}

func TestVoice(t *testing.T) {
	for _, compressed := range []bool{false, true} {
		v := fitVoice(tone(), 48000, 60, 2, 128, 16, 0)
		if compressed {
			v.compress(2, .025, .45)
			if len(v.Modes) != 0 || len(v.Poles) != 4 || math.Abs(v.Poles[0].Hz-262) > .1 {
				t.Fatal(v.Poles)
			}
			v.prune(2, .65)
			if len(v.Poles) != 2 {
				t.Fatal("pruning")
			}
		}
		v.Seed = 7
		v.Gain = .75
		data, e := json.Marshal(v)
		if e != nil {
			t.Fatal(e)
		}
		var loaded voice
		if e = json.Unmarshal(data, &loaded); e != nil || !loaded.valid() {
			t.Fatal("invalid replay", e)
		}
		y := loaded.render(60, loaded.Gain, loaded.Seed)
		if !slices.Equal(y, v.render(60, v.Gain, v.Seed)) {
			t.Fatal("non-reproducible")
		}
		if slices.Equal(y, v.render(60, v.Gain, v.Seed+1)) {
			t.Fatal("seed ignored")
		}
		if slices.Equal(y, v.render(72, v.Gain, v.Seed)) {
			t.Fatal("pitch ignored")
		}
		loaded.Noise[1] = nil
		if loaded.valid() {
			t.Fatal("invalid noise frame")
		}
		v.Hop = 0
		if v.valid() {
			t.Fatal("invalid hop")
		}
	}
}

func TestRing(t *testing.T) {
	v := voice{Rate: 44100, Rise: .02, Poles: []pole{{Hz: 262, Loss: .35, Release: 6, Real: .8, Imag: .6}}}
	y := make([]float64, v.Rate*5)
	v.ring(y, 2)
	for i, s := range y {
		sec := float64(i) / float64(v.Rate)
		want := attack(sec, v.Rise) * real(complex(.8, .6)*cmplx.Rect(math.Exp(-.35*sec-6*max(0, sec-3.5)), 2*math.Pi*524*sec))
		if !(math.Abs(s-want) < 1e-8) {
			t.Fatalf("frame %d got %g want %g", i, s, want)
		}
	}
}

func BenchmarkRing(b *testing.B) {
	v := voice{Rate: 44100, Rise: .03}
	for i := range 48 {
		v.Poles = append(v.Poles, pole{Hz: 262 * float64(i+1), Loss: .6, Release: 3, Real: .5, Imag: .1})
	}
	y := make([]float64, 6*v.Rate)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		clear(y)
		v.ring(y, 1)
	}
}

func TestSparse(t *testing.T) {
	v := fitVoice(tone(), 48000, 60, 4, 128, 16, 0)
	v.sparse(96, .45)
	if !v.valid() {
		t.Fatal("sparse validation")
	}
	count := 0
	for _, m := range v.Modes {
		count += len(m.Controls)
	}
	if count != 96 {
		t.Fatal(count)
	}
	var err float64
	y := v.render(60, 0, 1)
	for i, x := range tone() {
		d := x - y[i]
		err += d * d
	}
	if !(err/float64(len(y)) < .001) {
		t.Fatal(err)
	}
	v.Modes[0].Index[1] = 0
	if v.valid() {
		t.Fatal("duplicate knot")
	}
}

func TestNeutralCorrection(t *testing.T) {
	v := fitVoice(tone(), 48000, 60, 2, 128, 16, 0)
	v.compress(1, .025, .45)
	var c correction
	for i := range c {
		c[i] = .5
	}
	if !slices.Equal(v.render(60, 1, 1), c.apply(v).render(60, 1, 1)) {
		t.Fatal("neutral correction changed audio")
	}
	orig := v.Noise[1][0]
	c[3] = 1
	adj := c.apply(v)
	if adj.Noise[1][0] == orig || v.Noise[1][0] != orig {
		t.Fatal("aliased controls")
	}
}

func BenchmarkRender(b *testing.B) {
	path := os.Getenv("PIANO_STUDY_VOICE")
	if path == "" {
		b.Skip("set PIANO_STUDY_VOICE to an exported voice")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		b.Fatal(err)
	}
	var v voice
	if err = json.Unmarshal(data, &v); err != nil || !v.valid() {
		b.Fatal("bad voice", err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		v.render(v.Note, v.Gain, v.Seed)
	}
}

func TestShapeOnset(t *testing.T) {
	v := voice{Rate: 48000, Knots: []int{0, 6, 12}}
	for range v.Knots {
		row := make([]float32, 12)
		for i := range row {
			row[i] = 1
		}
		v.Noise = append(v.Noise, row)
	}
	v.shapeOnset(.05)
	if v.Noise[0][0] != .05 || v.Noise[0][1] != 1 || v.Noise[1][0] <= .05 || v.Noise[1][0] >= 1 || v.Noise[2][0] != 1 {
		t.Fatal(v.Noise)
	}
}

func TestUnevenBands(t *testing.T) {
	for bands := 1; bands <= 256; bands++ {
		for b := range bands {
			for k := b * (noiseN / 2) / bands; k < (b+1)*(noiseN/2)/bands; k++ {
				if modalnoise.BandForBin(k, bands) != b {
					t.Fatal(bands, b, k)
				}
			}
		}
	}
}

// Compare the entire streaming performance to the offline voice, allowing
// for the short fade that prevents a discontinuity at the end of playback.
func TestWebCompactParity(t *testing.T) {
	data, err := os.ReadFile("../../../compact/c4.json")
	if err != nil {
		t.Fatal(err)
	}
	var v voice
	if err = json.Unmarshal(data, &v); err != nil || !v.valid() {
		t.Fatal("invalid voice", err)
	}
	e := compact.New(v.Rate)
	for _, note := range []int{60, 71, 83} {
		want := v.render(note, v.Gain, v.Seed)
		e.Reset()
		e.NoteOn(note, 127)
		var buf [256]float32
		for pos := 0; pos < len(want); pos += 128 {
			e.Render(buf[:])
			for i := 0; i < 128 && pos+i < len(want)-v.Rate/100; i++ {
				if math.Abs(float64(buf[i*2])-want[pos+i]) > 1e-6 {
					t.Fatalf("note %d sample %d differs", note, pos+i)
				}
			}
		}
		e.Render(buf[:])
		if buf != [256]float32{} {
			t.Fatal("voice did not end")
		}
	}
}

func TestModeCeilingBeforePointAllocation(t *testing.T) {
	// Both upper tones lie in the same harmonic search window. The louder
	// one is above the cutoff, so the search must find the quieter one.
	x := tone()
	for i := range x {
		t := float64(i) / 48000
		x[i] = math.Cos(2*math.Pi*4186*t) + .1*math.Cos(2*math.Pi*15800*t) + .5*math.Cos(2*math.Pi*17000*t)
	}
	if full := peaks(x, 48000, 108, 12, 0); len(full) != 5 || math.Abs(full[3]-17000) > 2 {
		t.Fatal(full)
	}
	v := fitVoice(x, 48000, 108, 12, 128, 0, 16000)
	if len(v.Modes) != 4 || math.Abs(v.Modes[3].Hz-15800) > 2 {
		t.Fatal("expected the in-band peak in the fourth harmonic window")
	}
	v.sparse(1024, .55)
	points := 0
	for _, m := range v.Modes {
		points += len(m.Index)
	}
	if points != 1024 {
		t.Fatalf("allocated %d points", points)
	}
}

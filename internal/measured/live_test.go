package measured

import (
	"math"
	"math/cmplx"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/scripts"
)

func TestLiveRhodes(t *testing.T) {
	b, err := DecodeBank(scripts.Rhodes)
	if err != nil {
		t.Fatal(err)
	}
	l := NewLive(b, sr)
	var worst float64
	for key := 48; key <= 83; key++ {
		for _, v := range []int{24, 60, 84, 104, 120} {
			l = NewLive(b, sr)
			l.NoteOn(key, v)
			out := make([]float32, 2*sr/5)
			l.Render(out)
			var power float64
			for i := 0; i < len(out); i += 2 {
				power += float64(out[i]) * float64(out[i])
			}
			level := math.Sqrt(power / (sr / 5))
			delta := math.Abs(20 * math.Log10(level/(.08*math.Pow(float64(v)/127, 1.5))))
			worst = max(worst, delta)
		}
	}
	t.Log("maximum first-200-ms level error in dB", worst)
	if !(worst < .5) {
		t.Fatal("live normalization differs from PianoLab")
	}
	// Sample-by-sample comparison catches differences in bark, tuning, and rise.
	l = NewLive(b, sr)
	l.NoteOn(55, 104)
	ref, err := b.RenderStrike(55, 104, 4800)
	if err != nil {
		t.Fatal(err)
	}
	audio := make([]float32, 2*len(ref))
	l.Render(audio)
	for i, x := range ref {
		if math.Abs(float64(audio[2*i])-x*l.voices[0].gain) > 1e-6 || audio[2*i] != audio[2*i+1] {
			t.Fatalf("frame %d differs", i)
		}
	}
	if n := testing.AllocsPerRun(30, func() { l.NoteOn(55, 90); l.Render(audio[:256]); l.NoteOff(55) }); n != 0 {
		t.Errorf("%v allocations per strike and block", n)
	}
}

func TestRhodesControls(t *testing.T) {
	b, err := DecodeBank(scripts.Rhodes)
	if err != nil {
		t.Fatal(err)
	}
	render := func(l *Live) []float32 {
		out := make([]float32, 2*16000)
		l.NoteOn(55, 104)
		l.Render(out[:19200])
		l.NoteOff(55)
		l.Render(out[19200:])
		return out
	}
	base := render(NewLive(b, sr))
	for _, raw := range []string{
		`{"tine_attack":2}`, `{"tine_decay":2}`, `{"tine_release":2}`, `{"bark_db":6}`,
		`{"bark_curve":0}`, `{"tine_treble_loss":2}`, `{"modal_modes":48}`,
	} {
		l, err := NewRhodes(b, sr, raw)
		if err != nil {
			t.Fatal(err)
		}
		var diff float64
		for i, x := range render(l) {
			diff += math.Abs(float64(x - base[i]))
		}
		if !(diff > 0) {
			t.Errorf("no valid change for %s", raw)
		}
	}
	l, err := NewRhodes(b, sr, "{}")
	if err != nil || !slices.Equal(base, render(l)) {
		t.Fatal("default modal sound changed", err)
	}
	if _, err := NewRhodes(b, sr, `{"modal_modes":-1}`); err == nil {
		t.Fatal("accepted negative mode count")
	}
}

func TestOscillatorMatchesComplexRotation(t *testing.T) {
	for _, hz := range []float64{27.5, 440, 6123.5, 19000} {
		c := complex(.31, -.27)
		w := cmplx.Rect(math.Exp(-.3/48000), 2*math.Pi*hz/48000)
		o := newOscillator(c, w)
		for block := range 1600 {
			var mix [128]float64
			samples := mix[:128-block%2]
			o.add(samples)
			for _, x := range samples {
				if math.Abs(x-real(c)) > 1e-8 {
					t.Fatalf("%g Hz block %d: %g, want %g", hz, block, x, real(c))
				}
				c *= w
			}
		}
	}
}

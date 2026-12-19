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

// A ramp makes the second output frame reveal the release playback rate.
func TestNativeReleaseFollowsKey(t *testing.T) {
	for _, sound := range []string{"harpsi-french", "pianet"} {
		b := &Bank{Sound: sound}
		for root := 48; root <= 83; root++ {
			b.Actions[root] = make([]float32, 16)
			for i := range b.Actions[root] {
				b.Actions[root][i] = float32(root + i)
			}
		}
		for _, rate := range []int{44100, 48000, 96000} {
			l := b.NewNative(rate)
			for key := 21; key <= 108; key++ {
				l.Reset()
				l.Hold(key, 1)
				l.NoteOff(key)
				var out [4]float32
				l.Render(out[:])
				root := max(48, min(key, 83))
				want := float64(root) + 48000/float64(rate)*math.Exp2(float64(key-root)/12)
				if out[0] != float32(root) || math.Abs(float64(out[2])-want) > 1e-5 {
					t.Fatalf("%s at %d Hz, key %d: release frames %g, %g, want %d, %g", sound, rate, key, out[0], out[2], root, want)
				}
			}
		}
	}
}

func TestHarpsichordBassRelease(t *testing.T) {
	// A sustained action isolates the fade from the sample's own decay.
	data := make([]float32, 96000)
	for i := range data {
		data[i] = 1
	}
	for _, rate := range []int{44100, 48000, 96000} {
		for _, tc := range []struct {
			sound            string
			minTail, maxTail float32
		}{
			{"harpsi-italian-stop1", .012, .014},
			{"harpsi-english-normal", .00027, .00029},
			{"harpsi-english-lute", .0014, .0015},
			{"harpsi-french", 1, 1},
		} {
			sound := tc.sound
			b := &Bank{Sound: sound}
			b.Actions[48] = data
			l := b.NewNative(rate)
			out := make([]float32, 2*(rate+1))
			last := float32(0)
			for key := 21; key <= 48; key++ {
				l.Reset()
				l.Hold(key, 1)
				l.NoteOff(key)
				l.Render(out)
				tail := out[2*rate]
				if out[0] != 1 || tail < last || (key == 48 || sound == "harpsi-french") && tail != 1 {
					t.Fatalf("%s %d Hz key %d: onset %g, one-second tail %g", sound, rate, key, out[0], tail)
				}
				if key == 21 && !(tail >= tc.minTail && tail <= tc.maxTail) {
					t.Fatalf("%s A0 release at %g after one second at %d Hz", sound, tail, rate)
				}
				last = tail
			}
		}
	}
}

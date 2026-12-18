package measured

import (
	"math"
	"math/cmplx"
	"os"
	"testing"
)

func TestWurlitzerLayers(t *testing.T) {
	data, err := os.ReadFile("wurlitzer.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	b, err := DecodeWurlitzer(data)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := DecodeWurlitzer(data[:len(data)-1]); err == nil {
		t.Fatal("accepted truncated bank")
	}
	// E4 has a recorded ff, but uses the adjacent F#4 for mp.
	if b.layers[3][64].Root != 64 || b.layers[1][64].Root != 66 {
		t.Fatal("incorrect velocity-dependent pitch map")
	}
	l := b.NewLive(48000)
	out := make([]float32, 2*9600)
	for _, key := range []int{48, 60, 64, 83} {
		for _, v := range []int{1, 19, 40, 52, 78, 96, 109, 127} {
			l.Reset()
			l.NoteOn(key, v)
			l.Render(out)
			var energy float64
			for _, x := range out {
				energy += float64(x) * float64(x)
			}
			rms := math.Sqrt(energy / float64(len(out)))
			want := .08 * math.Pow(float64(v)/127, 1.05)
			if !(rms > .5*want && rms < 2*want) {
				t.Fatalf("key %d velocity %d: RMS %g, expected near %g", key, v, rms, want)
			}
		}
	}
}

func TestWurlitzerLiveWork(t *testing.T) {
	data, err := os.ReadFile("wurlitzer.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	b, err := DecodeWurlitzer(data)
	if err != nil {
		t.Fatal(err)
	}
	l := b.NewLive(48000)
	l.NoteOn(61, 90)
	if got := len(l.voices[0].modes); got != len(b.layers[2][61].Poles) {
		t.Fatalf("joint layers ran %d modes", got)
	}
	l.NoteOn(64, 90)
	if got := len(l.voices[1].modes); got != len(b.layers[2][64].Poles)+len(b.layers[3][64].Poles) {
		t.Fatalf("separate roots ran %d modes", got)
	}
	out := make([]float32, 256)
	if n := testing.AllocsPerRun(30, func() { l.NoteOn(64, 90); l.Render(out); l.NoteOff(64) }); n != 0 {
		t.Fatalf("%v allocations per strike and block", n)
	}
}

// Compare both same-root and cross-root blends to independent complex
// rotations, including the original signed attack-level matching.
func TestWurlitzerBlendReference(t *testing.T) {
	data, err := os.ReadFile("wurlitzer.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	b, err := DecodeWurlitzer(data)
	if err != nil {
		t.Fatal(err)
	}
	for _, rate := range []int{44100, 48000} {
		l := b.NewLive(rate)
		for _, key := range []int{61, 64} {
			const frames = 4096
			var attack [2][800]float64
			var signal [2][frames]float64
			var power [2]float64
			for i := range attack {
				z := b.layers[i+2][key]
				ratio := math.Exp2(float64(key-z.Root) / 12)
				for _, p := range z.Poles {
					for _, r := range []int{4000, rate} {
						dst := signal[i][:]
						if r == 4000 {
							dst = attack[i][:]
						}
						w := cmplx.Rect(math.Exp(-p.Rate*ratio/float64(r)), 2*math.Pi*p.Hz*ratio/float64(r))
						c := complex(p.X[0], p.Y[0])
						for j := range dst {
							dst[j] += real(c)
							c *= w
						}
					}
				}
				for j := range attack[i] {
					if j < 64 {
						attack[i][j] *= rise(float64(j+1) / 64)
					}
					power[i] += attack[i][j] * attack[i][j]
				}
			}
			var dot float64
			for j, x := range attack[0] {
				dot += x * attack[1][j]
			}
			const blend = (90. - 78) / (109 - 78)
			a := (1 - blend) / math.Sqrt(power[0])
			h := math.Copysign(blend/math.Sqrt(power[1]), dot)
			level := .08 * math.Pow(90./127, 1.05) * math.Sqrt(800/((1-blend)*(1-blend)+blend*blend+2*a*h*dot))
			l.Reset()
			l.NoteOn(key, 90)
			out := make([]float32, 2*frames)
			l.Render(out)
			for j := range frames {
				want := level * (a*signal[0][j] + h*signal[1][j])
				if x := float64(j+1) / (.016 * float64(rate)); x < 1 {
					want *= rise(x)
				}
				if math.Abs(float64(out[2*j])-want) > 1e-6 {
					t.Fatalf("rate %d key %d frame %d: got %g want %g", rate, key, j, out[2*j], want)
				}
			}
		}
	}
}

func TestWurlitzerAlternateRateCache(t *testing.T) {
	data, err := os.ReadFile("wurlitzer.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	b, err := DecodeWurlitzer(data)
	if err != nil {
		t.Fatal(err)
	}
	first := b.NewLive(44100)
	first.NoteOn(64, 90)
	var want, got, silence [256]float32
	first.Render(want[:])
	second := b.NewLive(44100)
	if first == second || first.wurli != second.wurli {
		t.Fatal("warm selection must reuse the prepared table, not the live voice")
	}
	second.Render(got[:])
	if got != silence {
		t.Fatal("fresh voice inherited a sounding note")
	}
	if b.NewLive(48000).wurli != b.at48k {
		t.Fatal("48 kHz must always use the precomputed table")
	}
	if b.NewLive(96000).wurli == first.wurli {
		t.Fatal("96 kHz used the 44.1 kHz table")
	}
	second.NoteOn(64, 90)
	second.Render(got[:])
	if got != want {
		t.Fatal("replacing the cache changed an existing voice's output")
	}
	if b.NewLive(44100).wurli == first.wurli {
		t.Fatal("expected only the latest alternate rate to remain cached")
	}
}

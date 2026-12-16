package compact

import (
	"math"
	"testing"

	"github.com/cwbudde/algo-piano/dynamics"
	web "github.com/cwbudde/algo-piano/internal/compact"
)

func TestFullKeyboard(t *testing.T) {
	for _, name := range []string{"steinway", "salamander", "kawai-grand", "meta-upright", "yamaha-c3"} {
		t.Run(name, func(t *testing.T) {
			for _, rate := range []int{44100, 48000} {
				e, err := New(rate, name)
				if err != nil {
					t.Fatal(err)
				}
				if err := e.SetDynamics(dynamics.Settings{Mode: "normalized"}); err != nil {
					t.Fatal(err)
				}
				buf := make([]float32, 2*(rate/5))
				for n := 21; n <= 108; n++ {
					for _, vel := range []int{32, 57, 80, 104, 127} {
						e.Reset()
						e.NoteOn(n, vel)
						e.Render(buf)
						var power float64
						for _, f := range buf {
							power += float64(f) * float64(f)
						}
						rms := math.Sqrt(power / float64(len(buf)))
						if !(rms > 0 && rms < 1) {
							t.Fatalf("rate %d note %d velocity %d RMS %g", rate, n, vel, rms)
						}
						if rate == 48000 {
							level := .26 + .29*float64(vel-32)/48
							if vel > 80 {
								level = .55 + .45*float64(vel-80)/47
							}
							target := level * 3000 / 32768
							tolerance := 1e-6
							if name == "meta-upright" && n < 88 {
								// Only MIDI 88–108 were recalibrated after the noise roll-off.
								// Allow up to 0.02 dB on the earlier calibration.
								tolerance = target * (1 - math.Pow(10, -.02/20))
							}
							if math.Abs(rms-target) > tolerance {
								t.Fatalf("note %d velocity %d RMS %g", n, vel, rms)
							}
						}
					}
				}
			}
		})
	}
}

func TestWebMatchesFullRange(t *testing.T) {
	for name := range banks {
		e := web.New(48000)
		if !e.Select(name) {
			t.Fatal(name)
		}
		full, err := New(48000, name)
		if err != nil {
			t.Fatal(err)
		}
		for n := web.MinNote; n <= web.MaxNote; n++ {
			for _, vel := range []int{32, 80, 127} {
				var a, b [4096]float32
				e.Reset()
				full.Reset()
				e.NoteOn(n, vel)
				full.NoteOn(n, vel)
				e.Render(a[:])
				full.Render(b[:])
				if a != b {
					t.Fatalf("%s note %d velocity %d has a different web attack", name, n, vel)
				}
			}
		}
	}
}

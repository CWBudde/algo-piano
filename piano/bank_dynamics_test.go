//go:build !js && !wasip1

package piano

import (
	"math"
	"testing"

	"github.com/cwbudde/algo-piano/dynamics"
	"github.com/cwbudde/algo-piano/internal/physicalfit"
)

func TestBassOrderCoverage(t *testing.T) {
	for _, sound := range []string{"steinway", "salamander", "kawai-grand", "meta-upright", "yamaha-c3"} {
		b, err := physicalfit.Bank("dwg", sound, 144, true)
		if err != nil {
			t.Fatal(err)
		}
		for n := 21; n <= 108; n++ {
			v := b[n]
			want := 0
			if n < 48 {
				want = 12
				// The listening-selected Kawai fit uses 48 orders on these keys.
				if sound == "kawai-grand" && (n <= 31 || (n >= 38 && n <= 40) || n == 43 || n == 46) {
					want = 36
				}
			}
			if len(v.ExtraHz) != want {
				t.Fatalf("%s key %d: extra orders %d, want %d", sound, n, len(v.ExtraHz), want)
			}
			for _, f := range v.ExtraForce {
				if len(f) != 6*want {
					t.Fatalf("%s key %d: wrong force length %d", sound, n, len(f))
				}
			}
			for i := 1; i <= 127; i++ {
				if !(v.Adjust[i] > 0 && v.Adjust44[i] > 0) {
					t.Fatalf("%s key %d: missing adjustment at %d", sound, n, i)
				}
			}
		}
	}
}

func TestMetaStrikeDynamics(t *testing.T) {
	// First 200 ms RMS from the recording-based curve, including an unseen velocity.
	for _, model := range []StringModel{StringModelDWG, StringModelModal} {
		for _, rate := range []int{44100, 48000} {
			p := fullRangePiano(t, model, "meta-upright", rate)
			if err := p.SetDynamics(dynamics.Settings{Mode: "measured"}); err != nil {
				t.Fatal(err)
			}
			for _, c := range []struct {
				n, v int
				rms  float64
			}{
				{21, 32, .01874147}, {47, 127, .08266233}, {48, 56, .02730899}, {60, 56, .01354606}, {60, 80, .02703864}, {83, 56, .00607042}, {108, 127, .01099252},
			} {
				p.Reset()
				p.NoteOn(c.n, c.v)
				var power float64
				var buf [256]float32
				for i := 0; i < rate/5; i += 128 {
					frames := min(128, rate/5-i)
					p.ProcessInto(buf[:2*frames])
					for j := range frames {
						x := float64(buf[2*j])
						power += x * x
					}
				}
				delta := 20 * math.Log10(math.Sqrt(power/float64(rate/5))/c.rms)
				if !(math.Abs(delta) < .05) {
					t.Errorf("%s %d Hz key %d velocity %d: %.5f dB", model, rate, c.n, c.v, delta)
				}
			}
			web, err := physicalfit.Bank(string(model), "meta-upright", 144, false)
			if err != nil {
				t.Fatal(err)
			}
			for n := 48; n <= 83; n++ {
				if web[n].Adjust != p.params.fit[n].Adjust || web[n].Adjust44 != p.params.fit[n].Adjust44 {
					t.Fatalf("web level mismatch %s key %d", model, n)
				}
			}
		}
	}
}

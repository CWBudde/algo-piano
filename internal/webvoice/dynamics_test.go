package webvoice

import (
	"math"
	"testing"

	"github.com/cwbudde/algo-piano/dynamics"
	"github.com/cwbudde/algo-piano/internal/compact"
)

func TestStrikeResponse(t *testing.T) {
	for _, model := range []string{"modal", "dwg", "compact"} {
		for _, sound := range []string{"steinway", "meta-upright", "salamander", "yamaha-c3", "kawai-grand"} {
			var voice interface {
				NoteOn(int, int)
				Reset()
				SetDynamics(dynamics.Settings) error
				DynamicsDB(int, int) float64
			}
			var render func([]float32)
			if model == "compact" {
				e := compact.New(48000)
				if !e.Select(sound) {
					t.Fatal(sound)
				}
				voice, render = e, e.Render
			} else {
				e, err := New(48000, model, sound, "{}")
				if err != nil {
					t.Fatal(err)
				}
				voice, render = e, e.ProcessInto
			}
			modes := []string{"original", "measured", "normalized", "custom", "balanced"}
			for _, mode := range modes {
				s := dynamics.Defaults()
				s.Mode = mode
				s.Timbre = 1.5
				if err := voice.SetDynamics(s); err != nil {
					t.Fatal(err)
				}
				voice.Reset()
				voice.NoteOn(60, 56)
				var power float64
				var buf [256]float32
				for range 75 {
					render(buf[:])
					for _, x := range buf {
						power += float64(x) * float64(x)
					}
				}
				level := 20 * math.Log10(math.Sqrt(power/19200)/(3000./32768))
				if want := voice.DynamicsDB(60, 56); !(math.Abs(level-want) < .05) {
					t.Fatalf("%s %s %s got %.3f dB want %.3f", sound, model, mode, level, want)
				}
			}
		}
	}
}

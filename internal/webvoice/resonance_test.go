package webvoice

import (
	"math"
	"testing"
)

// Subtract both solo renders, including the decaying C3 itself. Measuring
// the chord alone would let the original hammer strike pass this test.
func TestHeldOctaveTransfer(t *testing.T) {
	const rate = 48000
	for _, model := range []string{"dwg", "modal"} {
		t.Run(model, func(t *testing.T) {
			p, err := New(rate, model, "steinway", "{}")
			if err != nil {
				t.Fatal(err)
			}
			render := func(n int) []float64 {
				out := make([]float64, n)
				for i := 0; i < n; i += 128 {
					k := min(128, n-i)
					y := p.Process(k)
					for j := range k {
						out[i+j] = float64(y[2*j])
					}
				}
				return out
			}
			const (
				free = iota
				silentHold
				struckHold
			)
			take := func(held, source int) []float64 {
				p.Reset()
				switch held {
				case silentHold:
					p.KeyDown(48)
				case struckHold:
					p.NoteOn(48, 96)
				}
				render(rate)
				if source != 0 {
					p.NoteOn(source, 96)
				}
				render(rate / 10)
				if source != 0 {
					p.NoteOff(source)
				}
				render(rate / 2)
				y := render(rate)
				if held != 0 {
					p.NoteOff(48)
				}
				render(rate / 2)
				return append(y, render(rate/4)...)
			}
			difference := func(held, source int) []float64 {
				y := take(held, source)
				solo := take(free, source)
				base := take(held, 0)
				for i := range y {
					y[i] -= base[i] + solo[i]
				}
				return y
			}
			rms := func(y []float64) float64 {
				var power float64
				for _, x := range y {
					power += x * x
				}
				return math.Sqrt(power / float64(len(y)))
			}
			silent := difference(silentHold, 60)
			struck := difference(struckHold, 60)
			adjacent := difference(silentHold, 61)
			a, b, c := rms(silent[:rate]), rms(struck[:rate]), rms(adjacent[:rate])
			t.Logf("silent %g, struck %g, adjacent %g", a, b, c)
			if !(a > 1e-4 && a < .005 && math.Abs(20*math.Log10(a/b)) < 1 && a > 3*c) {
				t.Fatal("weak, excessive, history-dependent or unselective sympathetic response")
			}
			// The octave must actually ring near C3's second partial.
			var re, im float64
			for i, x := range struck[:rate] {
				s, c := math.Sincos(2 * math.Pi * 262 * float64(i) / rate)
				re += x * c
				im += x * s
			}
			if !(math.Hypot(re, im)/rate > .25*b && rms(struck[rate:]) < .01*b && rms(silent[rate:]) < .01*a) {
				t.Fatal("wrong partial or damper failed to stop the return")
			}
		})
	}
}

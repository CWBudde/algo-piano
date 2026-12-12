//go:build offline

package piano

import (
	"math"
	"slices"
	"testing"
)

func TestContactObservationUnchanged(t *testing.T) {
	params := NewDefaultParams()
	params.AttackNoiseLevel = 0.1
	params.AttackNoiseDurationMs = 5
	a, b := NewPiano(48000, 16, params), NewPiano(48000, 16, params)
	if _, err := b.StudyContact(3); err == nil {
		t.Fatal("accepted unsupported subdivision")
	}
	stats, err := b.StudyContact(0)
	if err != nil {
		t.Fatal(err)
	}
	a.NoteOn(60, 118)
	b.NoteOn(60, 118)
	if !slices.Equal(a.Process(2048), b.Process(2048)) {
		t.Fatal("observing the production integrator changed the waveform")
	}
	if stats.DurationMS <= 0 || stats.Impulse <= 0 {
		t.Fatal("no contact measured")
	}
}

func TestContactImpulseAndFeedback(t *testing.T) {
	const rate = 48000
	run := func(incoming float32) float64 {
		p := NewPiano(rate, 16, NewDefaultParams())
		stats, err := p.StudyContact(4)
		if err != nil {
			t.Fatal(err)
		}
		p.NoteOn(60, 118)
		h := p.hammerExciter
		ev := h.active[60][0]
		b := p.ringing.bank
		for _, s := range b.Group(60).strings {
			s.delayLine[s.injectionOffset(ev.strikePos)] = incoming
		}
		var integrated float64
		for ev.hammer.InContact() {
			f := h.contactStep(b, ev)
			integrated += float64(f) / rate
			for _, s := range b.Group(60).strings {
				s.Process()
			}
		}
		if stats.Impulse <= 0 || math.Abs(integrated-stats.Impulse) > stats.Impulse*1e-6 {
			t.Fatalf("impulse %g vs %g", integrated, stats.Impulse)
		}
		return integrated
	}
	if run(1) >= run(0) {
		t.Fatal("incoming string motion should reduce indentation")
	}
}

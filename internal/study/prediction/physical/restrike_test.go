package physical

import (
	"math"
	"slices"
	"testing"
)

func TestRestrikeContinuity(t *testing.T) {
	board := board3{low: 240, high: 10000, decay: .5, weights: [8]float64{3, 0, 3, 1.5}}
	m := keyMechanics{
		group:    group{s: stringFit{260, .0003, 1, .04, 4e9, .115}, count: 3, cents: 1.65, law: felt{loss: .25}},
		strength: 2,
	}
	const delay = rate / 8
	for _, wave := range []bool{false, true} {
		for _, h := range hammers3() {
			m.hammer = h
			solo, ref := m.repeat(board, wave, 0, 32, approach)
			isolated := m.feedbackStrike(32, wave, contactCase{name: "native"})
			want := board.apply(isolated.Signal[:after])
			if !slices.Equal(solo[approach:], want) || ref.impulse != isolated.Impulse || ref.peak != isolated.Peak || ref.episodes != isolated.Episodes {
				t.Fatal("silent lead-in changed single strike", wave, h)
			}
			tail := board.apply(m.coupled(127, delay+after, wave, m.strength, h))
			pair, e := m.repeat(board, wave, 127, 32, delay)
			if !slices.Equal(pair[:e.onset], tail[:e.onset]) {
				t.Fatal("changed the ringing note before contact", wave, h)
			}
			p := RestrikeProbe{Delay: delay}
			p.measure(pair, tail, solo, e, ref)
			if !(p.Aligned > 1e-4 && p.Difference > 1e-4 && math.Abs(p.Impulse-p.SoloImpulse) > 1e-8) {
				t.Fatal("missing response to the ringing strings", p)
			}
		}
	}
}

func TestRestrikeMeasurement(t *testing.T) {
	// An independent overlay has zero difference even with a strong tail.
	// Moving just the attack must leave zero difference after alignment.
	const delay = 2 * approach
	tail := make([]float64, delay+after)
	for i := range tail {
		tail[i] = 2
	}
	solo := make([]float64, approach+after)
	solo[approach] = 1
	for _, shift := range []int{0, -12, 32} {
		pair := slices.Clone(tail)
		pair[delay+shift]++
		p := RestrikeProbe{Delay: delay}
		p.measure(pair, tail, solo, contactEvent{onset: delay + shift}, contactEvent{onset: approach})
		if p.Shift != shift || p.MixDB != 0 || p.AddedDB != 0 || p.Aligned != 0 || (shift == 0) != (p.Difference == 0) {
			t.Fatal(p)
		}
	}
}

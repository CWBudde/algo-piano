package physical

import (
	"slices"
	"testing"
)

func TestBassTrace(t *testing.T) {
	k := fittedKey{selected: selected{group: group{s: stringFit{hz: 77, loss: 1, stiffness: 4e9, position: .09}, count: 2, cents: .85}, strength: .25}, hammer: 4}
	b := board3{low: 160, high: 1200}
	for _, wave := range []bool{false, true} {
		tr := k.trace(56, wave, b)
		original := b.apply(k.coupled(56, rate, wave, k.strength, hammers3()[k.hammer]))
		if !slices.Equal(original, tr.Wet) || tr.Contacts < 1 || tr.PeakN <= 0 || tr.ContactMS <= 0 {
			t.Fatalf("invalid trace wave=%v", wave)
		}
	}
}

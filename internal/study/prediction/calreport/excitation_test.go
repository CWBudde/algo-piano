package calreport

import (
	"strconv"
	"testing"
)

// Two factors share an interaction equally. All other factors must
// have zero attribution even though they alter the order of entry.
func TestExcitationEffects(t *testing.T) {
	changes := make([]samples, 256)
	for m := range changes {
		x, y := float64(m&1), float64((m>>7)&1)
		changes[m] = samples{x, 3*y + 4*x*y, 3*y + 4*x*y - x}
	}
	table := excitationEffects(changes)
	for j, r := range table[1:] {
		got, err := strconv.ParseFloat(r[4], 64)
		want := [8]float64{0: 1, 7: 5}
		if err != nil || !equal(got, want[j]) {
			t.Fatal("interaction attribution", r)
		}
	}
}

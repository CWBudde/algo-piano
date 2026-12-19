package physical

import "testing"

// Splitting the effective group into two exactly tuned wires must not
// change either prediction. This distinguishes tuning from wire count.
func TestBB4MatchedWires(t *testing.T) {
	for mask := 0; mask < bbCases; mask += 2 {
		single := bb4Mechanics(mask)
		pair := bb4Mechanics(mask | bbUnison)
		pair.cents = 0
		for _, wave := range []bool{false, true} {
			render := func(m keyMechanics) []float64 {
				return contactBoards[127].apply(m.coupled(127, rate, wave, m.strength, m.hammer))
			}
			checkContactSamples(t, render(single), render(pair), "matched wires")
		}
	}
}

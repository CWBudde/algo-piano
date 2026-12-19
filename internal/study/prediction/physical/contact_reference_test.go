package physical

import (
	"slices"
	"testing"
)

// The frozen audit scores instrumented strikes. The refit scores the
// ordinary predictions returned after training. Compare their complete
// waveforms, including radiation, with the same mechanics in each path.
func TestContactAuditPrediction(t *testing.T) {
	for _, held := range []int{32, 80, 127} {
		var keys []fittedKey
		for _, r := range contactPanel {
			if r.held != held {
				continue
			}
			m := r.mechanics()
			k := selected{TrainingKey: TrainingKey{Key: r.key}, group: m.group, strength: m.strength}
			keys = append(keys, fittedKey{selected: k, hammer: slices.Index(hammers3(), m.hammer)})
		}
		pred := predictPanel(keys, contactBoards[held], held, ribBoard{})
		n := 0
		ContactAudit(held, nil, nil, func(p ContactProbe) {
			i, j := n/2, n%2
			if p.Key != keys[i].Key || p.Velocity != held || p.Solver != [2]string{"modal", "dwg"}[j] ||
				len(p.Signal) != rate || !slices.Equal(p.Signal, pred[i].Audio[j]) {
				t.Fatalf("mismatched prediction for MIDI %d velocity %d %s", p.Key, held, p.Solver)
			}
			n++
		})
		if n != 12 {
			t.Fatalf("velocity %d produced %d predictions, want 12", held, n)
		}
	}
}

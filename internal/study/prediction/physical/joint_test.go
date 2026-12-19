package physical

import (
	"math"
	"testing"
)

func TestNeighborTargetExcluded(t *testing.T) {
	if _, err := anchors([]TrainingKey{{Key: 61, Vel: []int{32, 80, 127}}}, 80); err == nil {
		t.Fatal("neighbor leaked target")
	}
}

func TestContrast(t *testing.T) {
	a := group{s: stringFit{hz: 260, loss: 2, stiffness: 4e9, position: .115}}
	b := a
	b.s.hz = 275
	if contrast(a, b) != 0 {
		t.Fatal("pitch alone penalized")
	}
	b.s.loss = 4
	b.s.stiffness = 16e9
	b.s.position = .14
	if math.Abs(contrast(a, b)-3) > 1e-10 || math.Abs(contrast(b, a)-3) > 1e-10 {
		t.Fatal("unexpected penalty")
	}
}

// With equal spectral costs the unpenalized fit must stay fixed. A
// neighbor prior should move both damping and excitation toward the anchor.
func TestRefineNeighbor(t *testing.T) {
	g := group{count: 1, s: stringFit{hz: 880, loss: 2, stiffness: 4e9, position: .115}}
	k := fittedKey{selected: selected{group: g, TrainingKey: TrainingKey{Vel: []int{56}, Loss: func(int, []float64) (float64, float64) { return .1, 0 }}}}
	anchor := g
	anchor.s.loss = 3
	anchor.s.stiffness = 16e9
	anchor.s.position = .14
	for _, lambda := range []float64{0, .005} {
		got := refine(k, board3{}, []group{anchor}, lambda, 1)
		if lambda == 0 && got.group != g || lambda > 0 && contrast(got.group, anchor) > 1e-10 {
			t.Fatalf("penalty %g got %+v", lambda, got.group)
		}
	}
}

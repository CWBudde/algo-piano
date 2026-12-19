package physical

import (
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestSharedHammer(t *testing.T) {
	s := stringFit{260, .0003, 1, .04, 4e9, .115}
	for _, wave := range []bool{false, true} {
		original := s.render(80, rate, wave)
		for _, n := range []int{2, 3} {
			g := group{s: s, count: n}
			equal := g.render(80, rate, wave)
			if kit.Norm(kit.Sub(equal, original))/kit.Norm(original) > 1e-8 {
				t.Fatal("unisons changed effective mass or stiffness", n, wave)
			}
			g.cents = 1.65
			detuned := g.render(80, rate, wave)
			if !kit.Finite(detuned) || kit.Norm(kit.Sub(detuned, original)) < .01*kit.Norm(original) {
				t.Fatal("missing detune", n, wave)
			}
		}
	}
}

// No score differences in training means all three stages must retain the
// preceding parameters, regardless of which target is requested.
func TestNestedControl(t *testing.T) {
	s := stringFit{1300, .001, 2, .04, 4e9, .115}
	v := []int{32, 56, 127}
	var train [][]float64
	for _, vel := range v {
		train = append(train, s.render(vel, 2*rate, false))
	}
	out, err := Stages(88, v, train, 80, func(i int, x []float64) (float64, float64) {
		if i < 0 || i >= 3 || len(x) != rate || !kit.Finite(x) {
			t.Fatal("invalid training signal")
		}
		return 1, 1
	})
	if err != nil || len(out) != 4 {
		t.Fatal(err)
	}
	for _, a := range out {
		if a.Strings != 1 || a.Cents != 0 || a.Body != 0 || a.Felt != 0 || kit.Norm(kit.Sub(a.Modal, out[0].Modal)) != 0 || kit.Norm(kit.Sub(a.DWG, out[0].DWG)) != 0 {
			t.Fatal("tie changed prediction", a.Name)
		}
	}
}

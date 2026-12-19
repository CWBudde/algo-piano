package struck

import (
	"math"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestPhaseTracking(t *testing.T) {
	ref, model := make([]float64, 2*sr), make([]float64, 2*sr)
	for i := range ref {
		sec := float64(i) / sr
		f := func(phase float64) float64 { return math.Sin(phase) + .4*math.Cos(2*phase+.3) }
		ref[i] = f(turn*(220.6*sec+.1*sec*sec) + .73)
		model[i] = f(turn * 220 * sec)
	}
	w := slices.Clone(kit.Hann(2 * phaseHalf))
	r, m := phaseBands(ref, 220.6), phaseBands(model, 220)
	if !slices.Equal(w, kit.Hann(2*phaseHalf)) {
		t.Fatal("modified shared window")
	}
	for i := 20; i < 170; i++ {
		if f := r.hzAt(i); math.IsNaN(f) || math.Abs(f-220.6-.2*phaseTime(i)) > .001 {
			t.Fatal(i, f)
		}
		_, d := r.drift(2, i)
		if math.Abs(d) > .001 {
			t.Fatal(i, d)
		}
	}
	a, b := phaseAlign(model, r, m)
	if !slices.Equal(model[:opening], a[:opening]) {
		t.Fatal("attack changed")
	}
	err := func(x []float64) float64 { return kit.RMS(kit.Sub(ref, x)[sr/2 : sr+sr/2]) }
	if err(a) > .002 || err(b) < .3 {
		t.Fatal(err(a), err(b))
	}
	same, _ := phaseAlign(model, m, m)
	if err := kit.Peak(kit.Sub(same, model)); err > 1e-10 {
		t.Fatal(err)
	}
}

func TestPhaseMissing(t *testing.T) {
	x := make([]float64, sr)
	for i := range x {
		x[i] = math.Cos(turn * 440 * float64(i) / sr)
	}
	p := phaseBands(x, 220)
	if !math.IsNaN(p.hzAt(40)) {
		t.Fatal("tracked missing H1")
	}
	a, b := phaseAlign(x, p, p)
	if !slices.Equal(a, x) || !slices.Equal(b, x) {
		t.Fatal("modified weak fundamental")
	}
}

func TestPhaseFitExcludesKey(t *testing.T) {
	rows := []phaseObservation{{key: 29, glide: 100, energy: 1}, {key: 29, glide: 40, energy: 4}, {key: 40, glide: 3, energy: 2}}
	if phaseFit(rows, 29) != 1.5 {
		t.Fatal("held key leakage")
	}
}

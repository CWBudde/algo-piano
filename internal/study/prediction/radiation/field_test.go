package radiation

import (
	"math"
	"slices"
	"testing"
)

func TestField(t *testing.T) {
	xs := []Strike{example(.2), example(.7)}
	strike := func(i int) Strike { return xs[i] }
	shapes := []Shape{{.3, .7}, {0, 0, .8, .2}}
	weights := [][]float64{shapes[0][:], shapes[1][:]}
	initial := make([]float64, 8)
	got := FitField(weights, strike, initial, 3, .00002, 15)
	for i, want := range FitSpatial(shapes, strike, 2, 3, .00002, 15) {
		if !slices.Equal(want, FieldMix(weights[i], got)) {
			t.Fatal("did not reproduce 4-node control")
		}
	}
	if !slices.Equal(initial, make([]float64, 8)) {
		t.Fatal("modified input")
	}
	// Different number of support nodes and nonzero initial gains.
	a := [][]float64{{.4, .6, 0}, {0, .8, .2}}
	p := prepare(xs, 2)
	w := []float64{.1, .2, -.25, .13, .31, .4}
	g := make([]float64, len(w))
	objective := func(w []float64) float64 {
		return p.field(a, w, make([]float64, len(w)), .01)
	}
	p.field(a, w, g, .01)
	for i, v := range w {
		const h = 1e-6
		w[i] = v + h
		hi := objective(w)
		w[i] = v - h
		lo := objective(w)
		w[i] = v
		if math.Abs(g[i]-(hi-lo)/(2*h)) > 2e-6 {
			t.Fatal("field derivative", i)
		}
	}
	if z := FitField(a, strike, w, 3, .01, 20); objective(z) >= objective(w) {
		t.Fatal("no progress")
	}
}

func TestSmooth(t *testing.T) {
	w := []float64{1, 1, 1, 1, -1, -1, -1, -1}
	g := make([]float64, len(w))
	if differencePenalty(w, g, 2, 2, .1) != 0 {
		t.Fatal("coupled unrelated bridge segments")
	}
	w[1] = .5
	if got := differencePenalty(w, g, 2, 2, .1); got != .0125 || g[1] != -.05 || g[3] != .05 {
		t.Fatal(got, g)
	}
}

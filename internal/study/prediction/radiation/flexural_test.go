package radiation

import (
	"math"
	"slices"
	"testing"
)

func TestFlexural(t *testing.T) {
	grid := []float64{0, 100, 0, 100, 200}
	f := []float64{100, 1600}
	op := newBlur(grid, 2, f, 100)
	data := []float64{3, 3, 0, 0, 0, 0, 0, 0, 0, 0}
	y := op.apply(data, false)
	if !(y[0] < y[1] && y[2] > y[3] && math.Abs(y[0]+y[2]-3) < 1e-12 && y[4] == 0) {
		t.Fatal(y)
	}
	for i := range data {
		data[i] = 1
	}
	for _, v := range op.apply(data, false) {
		if math.Abs(v-1) > 1e-12 {
			t.Fatal("constant moved")
		}
	}
}

func TestFlexuralGradient(t *testing.T) {
	grid := []float64{0, 100, 0, 170, 340}
	f := []float64{110, 1230}
	op := newBlur(grid, 2, f, 140)
	shapes := [][]float64{{.4, .6, 0, 0, 0}, {0, 0, 0, .8, .2}}
	strike := func(i int) Strike { return example(float64(i) / 10) }
	p := prepare([]Strike{strike(0), strike(1)}, len(f))
	w := []float64{.1, .2, -.25, .13, .31, .4, -.14, .6, .05, .01}
	g := make([]float64, len(w))
	objective := func() float64 { return op.objective(p, shapes, w, make([]float64, len(w)), .01) }
	op.objective(p, shapes, w, g, .01)
	for i, v := range w {
		const h = 1e-6
		w[i] = v + h
		a := objective()
		w[i] = v - h
		b := objective()
		w[i] = v
		if math.Abs(g[i]-(a-b)/(2*h)) > 2e-6 {
			t.Fatal("wrong derivative", i)
		}
	}
	want := FitField(shapes, strike, make([]float64, len(w)), 3, .00002, 9)
	got := FitFlexural(shapes, strike, grid, 2, f, 0, 3, .00002, 9)
	if !slices.EqualFunc(got, want, func(a, b float64) bool { return math.Abs(a-b) < 1e-12 }) {
		t.Fatal("failed to reproduce unfiltered fit")
	}
}

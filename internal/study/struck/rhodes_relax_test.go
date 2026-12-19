package struck

import (
	"math"
	"testing"
)

func TestRelaxation(t *testing.T) {
	for _, r := range []float64{.25, .7, 1} {
		law := relaxTip{ratio: r, tau: .001}
		state := relaxState{previous: 1}
		for i := range 101 {
			got := state.step(law, impactReference, 1e-5)
			want := r + (1-r)*math.Exp(-float64(i+1)/100)
			if math.Abs(got-want) > 1e-10 {
				t.Fatal(i, got, want)
			}
		}
		if state.step(law, 0, 1e-5) != 0 {
			t.Fatal("tension")
		}
	}
}

func TestRelaxGradient(t *testing.T) {
	tip := impactContact{Law: impactLaw{Width: .06}}
	for i := 0; i <= impactSteps; i++ {
		x := float64(i) / impactSteps
		tip.Shapes = append(tip.Shapes, []float64{.3 - .1*x*x, .8 - x*x*x*x})
	}
	m := []forkCoordinate{{q: 3e-5}, {q: -2e-5}}
	for _, h := range []float64{1e-5, .00023, .0005, .006} {
		_, g := tip.gradient(m, h)
		want := []float64{g, -g * m[0].shape, -g * m[1].shape}
		for j, w := range want {
			eval := func(delta float64) float64 {
				a := append([]forkCoordinate(nil), m...)
				y := h
				if j == 0 {
					y += delta
				} else {
					a[j-1].q += delta
				}
				d, _ := tip.gradient(a, y)
				return d
			}
			got := (eval(1e-9) - eval(-1e-9)) / 2e-9
			if math.Abs(got-w) > 1e-7 {
				t.Fatal(h, j, got, w)
			}
		}
	}
}

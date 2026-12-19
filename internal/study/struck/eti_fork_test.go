package struck

import (
	"math"
	"math/cmplx"
	"testing"
)

// Compare the harmonic search shortcut with independent numerical
// quadrature of the flux, including the derivative's order factor.
func TestForkFlux(t *testing.T) {
	for _, a := range []float64{.02, 1, 7, 24} {
		for _, o := range []float64{.05, .5, 1.9} {
			s := forkSpectrumAt(a, o)
			for j := range s {
				var coeff complex128
				const n = 4096
				for i := range n {
					phase := 2 * math.Pi * float64(i) / n
					u := o + a*math.Cos(phase)
					coeff += cmplx.Rect(1/(1+u*u), float64(j+1)*phase)
				}
				want := cmplx.Abs(coeff) * float64(j+1) / n
				if math.Abs(want-s[j]) > 1e-10 {
					t.Fatalf("excursion %g offset %g order %d: %g vs %g", a, o, j+1, s[j], want)
				}
			}
		}
	}
}

func TestForkScan(t *testing.T) {
	x := make([]float64, sr/5)
	for i := range x {
		phase := 2 * math.Pi * (float64(i) - float64(len(x)/2)) / sr
		x[i] = math.Sqrt2 * (math.Cos(44*phase) + .1*math.Cos(292.4*phase+.3))
	}
	f, lines := forkScan(x, 44)
	if math.Abs(f-44) > .05 || len(lines) != 2 || math.Abs(lines[1].Hz-292.4) > .05 || math.Abs(lines[1].DB+20) > .05 || math.Abs(lines[1].Phase-.3) > .02 {
		t.Fatalf("F0 %g lines %+v", f, lines)
	}
}

func TestForkHeldOutIsolation(t *testing.T) {
	var frames []forkFrame
	for i, r := range etiTrain[2] {
		frames = append(frames, forkFrame{Rank: r, LengthMS: 200, F0: 44, Lines: []forkLine{{Hz: 292, DB: -20}}})
		for _, start := range []int{200, 600, 1200, 2000, 3000, 4000} {
			frames = append(frames, forkFrame{Rank: r, StartMS: start, LengthMS: 400, F0: 44, Lines: []forkLine{{Hz: 44, DB: -2}, {Hz: 88, DB: float64(i) - 12}}})
		}
	}
	m := forkFit(append(frames, forkFrame{Rank: 8, F0: 44, LengthMS: 200, Lines: []forkLine{{Hz: 299}}}))
	if len(m.Modes) != 1 || m.Modes[0] != 292 {
		t.Fatal(m.Modes)
	}
	for i, a := range m.Anchors {
		if a.Speed <= 0 || i > 0 && a.Speed < m.Anchors[i-1].Speed {
			t.Fatal(m.Anchors)
		}
	}
}

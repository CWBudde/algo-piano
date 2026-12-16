package struck

import (
	"math"
	"math/cmplx"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestStrikeInterpolatesBetweenLayers(t *testing.T) {
	poles := []pole{
		{hz: 200, X: []float64{1, 0, 4}, Y: []float64{0, 2, 0}},
		{hz: 2000, X: []float64{.1, 1, 10}, Y: []float64{0, 0, 0}},
	}
	for i, v := range []float64{24, 84, 119.5} {
		for k, z := range strikeAt(poles, v, 1, 0) {
			if want := complex(poles[k].X[i], poles[k].Y[i]); cmplx.Abs(z-want) > 1e-12 {
				t.Errorf("velocity %v mode %d: %v, want %v", v, k, z, want)
			}
		}
	}
	// Magnitude 1.5 at half the angle from 0 to 90 degrees.
	if z := strikeAt(poles, 54, 0, 0)[0]; cmplx.Abs(z-cmplx.Rect(1.5, math.Pi/4)) > 1e-12 {
		t.Errorf("midpoint %v", z)
	}
	// The bark curve grows in dB, and only for upper partials.
	z := strikeAt(poles, 54, 1, 0)
	if math.Abs(cmplx.Abs(z[0])-1.5) > 1e-12 || math.Abs(cmplx.Abs(z[1])-math.Sqrt(.1)) > 1e-12 {
		t.Errorf("bark curve %v", z)
	}
	if z := strikeAt(poles, 119.5, 0, 20); cmplx.Abs(z[0]-4) > 1e-12 || cmplx.Abs(z[1]-100) > 1e-10 {
		t.Errorf("bark gain %v", z)
	}
}

func TestDeviationsIgnoreLevel(t *testing.T) {
	x := make([]float64, 7*sr)
	for i := range x {
		x[i] = math.Sin(2*math.Pi*440*float64(i)/sr) * math.Exp(-float64(i)/sr)
	}
	e := deviations(x, kit.Scaled(x, 3))
	for i, v := range e {
		if math.Abs(v.(float64)) > 1e-9 {
			t.Errorf("deviation %d is %v", i, v)
		}
	}
	// No tail without recorded audio.
	if e := deviations(x[:4*sr], x[:4*sr]); e[3] != "" {
		t.Errorf("late level %v of a short recording", e[3])
	}
}

func TestTrim(t *testing.T) {
	x := make([]float64, 1000)
	x[500], x[501] = .01, -1
	if y, start := trim(x); start != 453 || len(y) != 547 {
		t.Errorf("starts at %d with %d samples", start, len(y))
	}
}

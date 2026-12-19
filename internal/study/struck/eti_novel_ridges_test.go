package struck

import (
	"math"
	"math/cmplx"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestETIRidgeContinuity(t *testing.T) {
	// Equal phases give unity gain even where adjacent lobes meet.
	const half = sr / 25
	knots := []etiRidgeKnot{{center: half, half: half, hz: 879.35, gain: .3 + .5i}, {center: 2 * half, half: half, hz: 879.35, gain: .3 + .5i}}
	out := make([]float64, 4*half)
	p, u := etiRidgeAdd(out, knots)
	if p != 10 || u != 4*half {
		t.Fatalf("cost %d %d", p, u)
	}
	for i := half; i <= 2*half; i++ {
		expected := real(knots[0].gain * cmplx.Rect(1, 2*math.Pi*knots[0].hz*float64(i)/sr))
		if !(math.Abs(out[i]-expected) < 1e-10) {
			t.Fatalf("phase break at sample %d got %g want %g", i, out[i], expected)
		}
	}
	if out[0] != 0 || kit.Peak(out[3*half:]) != 0 {
		t.Fatal("outside support")
	}
}

func TestETINovelRidges(t *testing.T) {
	const n = 6 * sr
	modes := []gapMode{{hz: 43.2, z: 1, rate: .5}, {hz: 172.6, z: .4i, rate: 1.6}}
	base := gapRender(modes, n, false)
	exact, p, u := etiNovelRidges(base, 29, modes)
	if !slices.Equal(exact, base) || p != 4*len(modes) || u != n*len(modes) {
		t.Fatalf("nonempty corrections to exact fit %d %d", p, u)
	}
	x := slices.Clone(base)
	for i := range x {
		sec := float64(i) / sr
		if sec < .08 {
			x[i] += .3 * math.Sin(2*math.Pi*3464.8*sec) * math.Exp(-70*sec)
		}
		if sec >= 1.5 && sec < 2.6 {
			v := sec - 1.5
			env := .04 * math.Pow(math.Sin(math.Pi*v/1.1), 2)
			x[i] += env * (math.Cos(2*math.Pi*(716.4+3*v)*v) + .55*math.Sin(2*math.Pi*1397.5*v))
		}
	}
	original := slices.Clone(x)
	out, p, u := etiNovelRidges(x, 29, modes)
	if !slices.Equal(x, original) || !kit.Finite(out) {
		t.Fatal("changed input or invalid render")
	}
	if !slices.Equal(out[3*sr:], base[3*sr:]) {
		t.Fatal("continued oscillators into silent tail")
	}
	if !(p > 8 && p < 6000 && u > 2*n && u < 20*n) {
		t.Fatalf("unexpected sparse cost %d %d", p, u)
	}
	for _, span := range [][2]int{{0, sr / 10}, {sr, 3 * sr}} {
		l, h := span[0], span[1]
		ratio := kit.RMS(kit.Sub(out[l:h], x[l:h])) / kit.RMS(kit.Sub(base[l:h], x[l:h]))
		t.Logf("span %v, residual change %.2f dB; params %d updates %d", span, kit.DB20(ratio), p, u)
		if !(ratio < .15) {
			t.Errorf("weak correction %g", ratio)
		}
	}
}

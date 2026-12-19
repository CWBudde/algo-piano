package struck

import (
	"math"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestETIPTine(t *testing.T) {
	const f = 110.
	modes := []gapMode{{hz: f, z: 1}, {hz: 2 * f, z: 3}, {hz: f, z: 2i, rate: 50}}
	q, v, order, count := etiPTine(modes, f, sr)
	if count != 1 || order != 18 {
		t.Fatalf("unexpected pickup order %d, tine count %d", order, count)
	}
	for i := range q {
		phase := 2 * math.Pi * f * float64(i) / sr
		if math.Abs(q[i]-math.Sin(phase)) > 1e-10 || math.Abs(v[i]-math.Cos(phase)) > 1e-10 {
			t.Fatalf("wrong displacement or velocity at %d", i)
		}
	}
	_, _, order, _ = etiPTine([]gapMode{{hz: 3001, z: 1}}, 3001, 200)
	if order != 3 {
		t.Fatalf("unsafe order at 3001 Hz: %d", order)
	}
}

func TestETIPVoltage(t *testing.T) {
	// With q = sin(t) and v = cos(t), the differentiated flux
	// polynomials produce cos(t), sin(2t) and -cos(3t).
	b := make([]float64, 6)
	for i := range 100 {
		p := float64(i) / 10
		etiPVoltage(b, math.Sin(p), math.Cos(p), 1)
		for j, want := range []float64{math.Cos(p), math.Sin(2 * p), -math.Cos(3 * p)} {
			if math.Abs(b[j]-want) > 1e-12 || math.Abs(b[j+3]-want) > 1e-12 {
				t.Fatalf("order %d at phase %g got %g and %g want %g", j+1, p, b[j], b[j+3], want)
			}
		}
	}
}

func TestETINovelPickup(t *testing.T) {
	const n = 6 * sr
	f := kit.PitchHz(29)
	// No second or third harmonic poles. The D tracker starts above
	// 300 Hz, so only the pickup can reconstruct these components.
	modes := []gapMode{{hz: f, z: 1, rate: .35}, {hz: 610, z: .05i, rate: 1}}
	original := slices.Clone(modes)
	x := gapRender(modes, n, false)
	rise := gapRender([]gapMode{{z: 1}}, 768, false)
	for i := range x {
		tm := float64(i) / sr
		p := 2 * math.Pi * f * tm
		r := math.Exp(-.35 * tm)
		q := r * (math.Sin(p) - .35/(2*math.Pi*f)*math.Cos(p)) / (1 + math.Pow(.35/(2*math.Pi*f), 2))
		w := 1.
		if i < len(rise) {
			w = rise[i]
		}
		x[i] += w * r * math.Cos(p) * (.8*q - .5*q*q)
	}
	target := slices.Clone(x)
	out, params, updates := etiNovelPickup(x, 29, modes)
	if !kit.Finite(out) || !slices.Equal(x, target) || !slices.Equal(modes, original) {
		t.Fatal("invalid render or mutated input")
	}
	if params < 4*len(modes)+3+36 || updates < n*(len(modes)+1) {
		t.Fatalf("incomplete cost %d/%d", params, updates)
	}
	if rel := kit.Norm(kit.Sub(out, x)) / kit.Norm(x); rel > .002 {
		t.Fatalf("pickup relative residual %g", rel)
	}
}

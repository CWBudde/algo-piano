package coupling

import (
	"math"
	"slices"
	"testing"
)

func TestScaleMass(t *testing.T) {
	for _, key := range []int{25, 28, 31, 33, 39, 40} {
		hz := 440 * math.Exp2(float64(key-69)/12)
		if ScaleMass(key) != .012*math.Pow(260/hz, .65) {
			t.Fatal("wound key", key)
		}
	}
	// Chart anchors and independently converted gauge diameters.
	for _, point := range []struct {
		key          int
		pixels, inch float64
	}{
		{41, 281, .045}, {45, 256, .043}, {50, 212, .041}, {60, 125, .039},
		{72, 63, .038}, {81, 41, .036}, {93, 22, .034}, {98, 17, .033}, {101, 14, .032}, {108, 9, .031},
	} {
		diameter := point.inch * .0254
		length := point.pixels * .00524
		want := 3 * 7850 * math.Pi * diameter * diameter * length / 4
		if got := ScaleMass(point.key); !(math.Abs(got-want) < 1e-14) {
			t.Fatal(point.key, got, want)
		}
	}
}

func TestStrikeMass(t *testing.T) {
	for _, n := range []int{0, 80} {
		r := makeDenseRig(n, 1)
		keys := append(r.keys, makeDenseRig(n, 24).keys[18])
		shape := append(r.shape, makeDenseRig(n, 24).shape[18])
		mass := make([]float64, len(keys))
		for j, k := range keys {
			mass[j] = .012 * math.Pow(260/k.Hz, .65)
		}
		f, y, a := StrikeSupport(keys, 0, 80, r.modes, shape, 120)
		ff, yy, aa := StrikeMass(keys, 0, 80, r.modes, shape, 120, mass)
		if !slices.Equal(f, ff) || !slices.Equal(y, yy) || a != aa {
			t.Fatal(n, "matching masses did not replay")
		}
		mass[1] = ScaleMass(keys[1].Key)
		_, other, _ := StrikeMass(keys, 0, 80, r.modes, shape, 120, mass)
		if slices.Equal(y, other) != (n == 0) {
			t.Fatal("wrong receiver mass")
		}
		mass[0] = ScaleMass(keys[0].Key)
		f2, y2, a2 := StrikeMass(keys, 0, 80, r.modes, shape, 120, mass)
		if slices.Equal(f, f2) || slices.Equal(y, y2) || !(a2.MaxResidual < 1e-10 && a2.Work > 0) {
			t.Fatal("scale masses", a, a2)
		}
	}
}

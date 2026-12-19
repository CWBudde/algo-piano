package struck

import (
	"math"
	"testing"
)

func TestHarpWiring(t *testing.T) {
	f := orbitField{Gap: 1, Offset: .3}
	x := []float64{0, .1, .4, .3, -1, -.2}
	dry := make([]float64, len(x))
	f.pickup(dry, x, x, 1, 4)
	key := 28
	for group := range 24 {
		count := 3
		if group == 0 {
			count = 4
		}
		for range count {
			field := f.wired73(key)
			got := append([]float64(nil), x...)
			field.pickup(got, got, got, 1, 4)
			for i, y := range dry {
				if group%2 == 0 {
					y = -y
				}
				if got[i] != y {
					t.Fatalf("key %d sample %d got %g want %g", key, i, got[i], y)
				}
			}
			if field.wired73(key) != field || math.Abs(field.flux(.3, 0)-f.flux(.3, 0)) > 0 {
				t.Fatal(key)
			}
			key++
		}
	}
	if key != 101 {
		t.Fatal(key)
	}
}

func TestHarpGlide(t *testing.T) {
	for _, tc := range []struct {
		two, four float64
		ok        bool
	}{{1.1, 1.3, true}, {1, 3, false}, {math.NaN(), 3, false}, {-8, -8, true}} {
		a := [2]float64{55, 55}
		b := [2]float64{55 * math.Exp2(tc.two/1200), 55 * math.Exp2(tc.four/1200)}
		v := harpGlide(a, b)
		if math.IsNaN(v) == tc.ok || tc.ok && math.Abs(v-(tc.two+tc.four)/2) > 1e-8 {
			t.Fatal(tc, v)
		}
	}
}

func TestHarpBand(t *testing.T) {
	for _, tc := range []struct {
		f             float64
		near, between bool
	}{{3000, true, false}, {3050, false, true}, {900, false, false}} {
		x := make([]float64, sr*11/10)
		for i := range x {
			x[i] = math.Sin(turn * tc.f * float64(i) / sr)
		}
		p := harpBand(x, etiPowerWindow(8192, 8192), func(float64) float64 { return 100 })
		if (p.near > .4) != tc.near || (p.between > .4) != tc.between || p.near+p.between > p.total+1e-10 {
			t.Fatal(tc, p)
		}
	}
}

func TestHarpAlignment(t *testing.T) {
	a, b := make([]float64, 2*sr), make([]float64, 2*sr)
	for i := range a {
		t := float64(i) / sr
		f := func(p float64) float64 { return math.Sin(2*p) + .5*math.Sin(3*p) + .7*math.Sin(4*p) }
		a[i] = f(turn*55.25*t + .4)
		b[i] = f(turn * 55 * t)
	}
	ref, m := phaseBands(a, 55.25), phaseBands(b, 55)
	rot := harpRotations(ref, m)
	y, _ := phaseRotate(b, ref, m, rot)
	for i := range a {
		if i < opening && y[i] != b[i] {
			t.Fatal("opening changed")
		}
		if i > sr/3 && i < 3*sr/2 && math.Abs(y[i]-a[i]) > .04 {
			t.Fatalf("shared phase error at %d: %g", i, y[i]-a[i])
		}
	}
	for i := range rot {
		if rot[i] != 0 && math.Abs(harpPitchAt(ref, i, 33)-55.25) > .02 {
			t.Fatal("pitch error", i)
		}
	}
}

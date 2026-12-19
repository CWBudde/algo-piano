package struck

import (
	"math"
	"math/cmplx"
	"slices"
	"testing"
)

func TestETILag(t *testing.T) {
	x := make([]float64, 100)
	y := make([]float64, len(x))
	x[50], y[57] = 1, 3
	if etiLag(x, y, 10) != 7 || etiLag(y, x, 10) != -7 || etiLag(x, y, 5) != 0 {
		t.Fatal("wrong lag sign, gain dependence or search bounds")
	}
}

func TestETIAlignment(t *testing.T) {
	lo := []gapMode{{hz: 60, harmonic: 1, z: 1}, {hz: 60.5, harmonic: 1, z: .2i}, {hz: 120, harmonic: 2, z: -.15}}
	hi := slices.Clone(lo)
	const delay = 48.0 / sr
	for i, m := range hi {
		hi[i].z *= cmplx.Rect(2, -2*math.Pi*m.hz*delay)
	}
	a := etiAlign(lo, hi, 60)
	if math.Abs(a.delay-delay) > 1.0/sr {
		t.Fatalf("estimated delay %g", a.delay)
	}
	for _, groups := range []bool{false, true} {
		if !slices.Equal(a.blend(0, groups), lo) || !slices.Equal(a.blend(1, groups), hi) {
			t.Fatal("changed endpoint")
		}
		for i, m := range a.blend(.5, groups) {
			want := lo[i].z * cmplx.Rect(1.5, -math.Pi*m.hz*delay)
			if !(cmplx.Abs(m.z-want) < .002) {
				t.Errorf("mode %d got %v want %v", i, m.z, want)
			}
		}
	}
}

func TestETIHarmonicAlignment(t *testing.T) {
	lo := []gapMode{{hz: 60, harmonic: 1, z: 1}, {hz: 60.4, harmonic: 1, z: .1i}, {hz: 120, harmonic: 2, z: .2}}
	hi := slices.Clone(lo)
	hi[2].z = -hi[2].z
	a := etiAlign(lo, hi, 60)
	for i, m := range a.blend(.5, true) {
		if !(math.Abs(cmplx.Abs(m.z)-cmplx.Abs(lo[i].z)) < 1e-5) {
			t.Errorf("mode %d lost amplitude %v", i, m)
		}
	}
	if hi[2].z != -.2 || lo[2].z != .2 {
		t.Fatal("changed source")
	}
}

func TestETIFundamentalDrift(t *testing.T) {
	// Half a hertz of relative detuning gives 180 degrees after a second.
	lo := []gapMode{{hz: 60, harmonic: 1, z: 1}, {hz: 60.5, harmonic: 1}}
	hi := slices.Clone(lo)
	hi[0].z, hi[1].z = 0, 1
	a := etiAlign(lo, hi, 60)
	for i, want := range []float64{0, 180, 0} {
		if got := a.fundamentalDrift(60, float64(i)); !(math.Abs(got-want) < 1e-8) {
			t.Errorf("after %d s got %g want %g", i, got, want)
		}
	}
}

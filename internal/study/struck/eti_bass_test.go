package struck

import (
	"math"
	"math/cmplx"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestETIProject(t *testing.T) {
	modes := []gapMode{
		{hz: 51, rate: .2, z: complex(.4, -.9)},
		{hz: 51.4, rate: .5, z: complex(.5, .2)},
		{hz: 230, rate: 8, z: complex(-.3, .7)},
		{hz: 834, rate: 0, z: complex(.1, .5)},
	}
	x := gapRender(modes, 2*sr, false)
	level := kit.RMS(x[:opening])
	basis := slices.Clone(modes)
	for i := range basis {
		basis[i].z = 0
	}
	got := etiProject(etiGram(basis, len(x)), basis, x)
	for i, m := range got {
		if m.hz != modes[i].hz || m.rate != modes[i].rate || basis[i].z != 0 || !(cmplx.Abs(m.z*complex(level, 0)-modes[i].z) < 1e-5) {
			t.Errorf("mode %d got %+v want %+v scaled by %g", i, m, modes[i], 1/level)
		}
	}
}

func TestETIBlend(t *testing.T) {
	a, b := []gapMode{{z: -1 + 1i}}, []gapMode{{z: -1 - 1i}}
	for _, tc := range []struct {
		polar bool
		want  float64
	}{{true, -math.Sqrt2}, {false, -1}} {
		got := etiBlend(a, b, .5, tc.polar)
		if !(cmplx.Abs(got[0].z-complex(tc.want, 0)) < 1e-12) || a[0].z != -1+1i || b[0].z != -1-1i {
			t.Errorf("polar %t got %v", tc.polar, got)
		}
	}
}

func TestETICombine(t *testing.T) {
	mag, phase := []gapMode{{z: 3 + 4i}}, []gapMode{{z: -2i}}
	got := etiCombine(mag, phase)
	if !(cmplx.Abs(got[0].z+5i) < 1e-12) || mag[0].z != 3+4i || phase[0].z != -2i {
		t.Errorf("unexpected magnitude or phase %v", got)
	}
}

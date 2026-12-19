package struck

import (
	"math"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestETIDynamicAttack(t *testing.T) {
	modes := []gapMode{{hz: 80, rate: .1, z: 1}, {hz: 321, rate: 3, z: 1i}}
	base := gapRender(modes, sr/10, false)
	before := slices.Clone(base)
	x := slices.Clone(base)
	rise := gapRender([]gapMode{{z: 1}}, 768, false)
	for i, w := range rise {
		sec := float64(i) / sr
		fade := .5 - .5*math.Cos(math.Pi*min(1, float64(i)/12))
		x[i] += (1 - w) * fade * (.7*math.Exp(-.1*sec)*math.Cos(2*math.Pi*80*sec) +
			.2*math.Exp(-3*sec)*math.Sin(2*math.Pi*321*sec))
	}
	target := slices.Clone(x)
	got, params, ops := etiDynamicAttack(x, base, modes)
	if params != 4 || ops != 2*768 {
		t.Fatalf("unexpected model cost %d parameters %d updates", params, ops)
	}
	if !slices.Equal(base, before) || !slices.Equal(target, x) || !slices.Equal(got[768:], base[768:]) {
		t.Fatal("modified source or sustain")
	}
	for i := range x {
		if !(math.Abs(x[i]-got[i]) < 1e-10) {
			t.Fatalf("sample %d got %g want %g", i, got[i], x[i])
		}
	}
	same, params, ops := etiDynamicAttack(base, base, modes)
	if !slices.Equal(same, base) || ops != 0 || params != 0 {
		t.Fatal("corrected an exact match")
	}
}

func TestETIDynamicAttackResidual(t *testing.T) {
	// A repeated pole and a silent pole must not create extra degrees of freedom.
	m := gapMode{hz: 120, rate: .5, z: 1}
	x := make([]float64, sr/10)
	for i := range 384 {
		x[i] = math.Cos(2 * math.Pi * 120 * float64(i) / sr)
	}
	got, params, ops := etiDynamicAttack(x, make([]float64, len(x)), []gapMode{m, m, {hz: 520}})
	if params != 2 || ops != 768 || got[0] != 0 || got[767] != 0 {
		t.Fatalf("cost %d/%d endpoints %g %g", params, ops, got[0], got[767])
	}
	for i := range got {
		got[i] -= x[i]
	}
	if !(kit.Norm(got[:384]) < kit.Norm(x[:384])) {
		t.Fatal("no early improvement")
	}
}

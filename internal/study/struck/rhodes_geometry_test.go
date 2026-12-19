package struck

import (
	"math"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestGeometryModes(t *testing.T) {
	for k, d := range bassDimensions {
		var coarse [2][]float64
		for _, n := range []int{48, 96} {
			b := d.basis(n, .27)
			for i, modes := range [][]geometryMode{b.Vertical, b.Lateral} {
				var hz []float64
				for _, m := range modes {
					if m.Order >= 0 {
						hz = append(hz, m.Hz)
					}
					if m.TineFraction < 0 || m.TineFraction > 1.01 || math.IsNaN(m.Hz) {
						t.Fatal(m.Hz, m.TineFraction)
					}
				}
				if len(hz) < 3 {
					t.Fatal(k, n, i, hz)
				}
				if n == 48 {
					coarse[i] = hz
					continue
				}
				for j := range 3 {
					if math.Abs(hz[j]/coarse[i][j]-1) > .003 {
						t.Fatalf("key %d axis %d mode %d failed mesh convergence", k, i, j)
					}
				}
			}
		}
	}
}

func TestGeometryRender(t *testing.T) {
	m := impactFixture()
	m.Models = map[string]impactLaw{"both": {1, 1.5, .1}}
	b := bassDimensions[29].basis(48, .27)
	for _, angle := range []float64{0, 1.5} {
		v := b.contact(angle, .27)
		y, s := v.render(m, 8, sr)
		if s.DurationMS <= 0 || kit.Peak(y) == 0 || !kit.Finite(y) {
			t.Fatal(s)
		}
	}
}

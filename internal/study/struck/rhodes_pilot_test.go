package struck

import (
	"math"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestPilotGain(t *testing.T) {
	x := make([]float64, pilotLength)
	for i := range x {
		x[i] = math.Cos(440 * 2 * math.Pi * float64(i) / sr)
	}
	analyze := pilotAnalyzer()
	a, b := analyze(x), analyze(kit.Scaled(x, .031))
	if e := pilotMetric(a, b).Error; !(e < 1e-8) {
		t.Fatal(e)
	}
}

func TestPilotRegisters(t *testing.T) {
	for _, k := range []int{28, 52, 53, 80, 81, 100} {
		for _, bound := range []float64{-1, 0, 1} {
			x := make([]float64, 11)
			for i := range x {
				x[i] = bound
			}
			v, m, q := pilotVoice(k, pilotParameters(x), 12)
			for _, rank := range []int{1, 42} {
				y, s := v.renderMount(m, rank, opening, q, nil)
				if s.DurationMS <= 0 || kit.Peak(y) == 0 || !kit.Finite(y) {
					t.Fatal(k, bound, rank, s)
				}
			}
		}
	}
}

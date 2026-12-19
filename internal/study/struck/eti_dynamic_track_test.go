package struck

import (
	"math"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestETIDynamicTrack(t *testing.T) {
	// Drifting, non-exponential residuals well away from a harmonic grid.
	// Only the first carrier has a nearby fitted pole.
	const n = 6 * sr
	base := make([]float64, n)
	x := make([]float64, n)
	for i := range x {
		s := float64(i) / sr
		base[i] = math.Cos(2 * math.Pi * 43.2 * s)
		envelope := .01 * math.Exp(-s*(.1+.05*s))
		x[i] = base[i] + envelope*(math.Cos(2*math.Pi*(619.5+.35*s)*s)+.8*math.Sin(2*math.Pi*(1457-.3*s)*s))
	}
	initial := slices.Clone(base)
	out, params, ops := etiDynamicTrack(x, base, []gapMode{{hz: 620}})
	if !slices.Equal(initial, base) || !slices.Equal(out[:opening+1], base[:opening+1]) {
		t.Fatal("changed original base or onset")
	}
	if ops != 2*(n-opening) || params != 2*(2*119+1) {
		t.Fatalf("expected two tracks, got %d parameters and %d updates", params, ops)
	}
	for _, segment := range [][2]int{{sr / 4, 2 * sr}, {2 * sr, 6 * sr}} {
		l, h := segment[0], segment[1]
		ratio := kit.RMS(kit.Sub(x[l:h], out[l:h])) / kit.RMS(kit.Sub(x[l:h], base[l:h]))
		if !(ratio < .08) {
			t.Errorf("residual ratio %.6g over %v", ratio, segment)
		}
	}
}

func TestETIDynamicTrackNoSustainResidual(t *testing.T) {
	x := make([]float64, 6*sr)
	base := make([]float64, len(x))
	x[5] = .5
	out, params, ops := etiDynamicTrack(x, base, nil)
	if !slices.Equal(out, base) || params != 0 || ops != 0 {
		t.Fatal("invented track for silent sustain")
	}
}

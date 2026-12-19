package struck

import (
	"math"
	"testing"
)

func TestRhodesHarmonicPhase(t *testing.T) {
	analyze := rhodesPhaseAnalyzer()
	for _, delta := range []float64{0, .125} {
		for _, gain := range []float64{1, .03} {
			x := make([]float64, 5*sr)
			for i := range x {
				sec := float64(i) / sr
				phi := 2*math.Pi*109.81*sec + .23
				x[i] = gain * math.Exp(-.3*sec) * (math.Cos(phi) + .1*math.Sin(2*phi+2*math.Pi*delta*sec))
			}
			rows := analyze(x, 45, "test", 1)
			if len(rows) != 9 {
				t.Fatal(len(rows))
			}
			for _, r := range rows {
				if r.H != 2 || math.Abs(r.DriftDeg-360*.4*delta) > .01 {
					t.Fatal(r)
				}
			}
		}
	}
	if len(analyze(make([]float64, 5*sr), 28, "silent", 1)) != 0 {
		t.Fatal("detected lines in silence")
	}
}

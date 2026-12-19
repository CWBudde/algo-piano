//go:build offline

package bridge

import (
	"math"
	"testing"
)

func TestPartialDecay(t *testing.T) {
	x := make([]float64, rate*7/2)
	for i := range x {
		sec := float64(i) / rate
		x[i] = math.Sin(2*math.Pi*440*sec) * math.Pow(10, -6*sec/20)
	}
	slope, sd := trend(track(x, 440))
	if math.Abs(slope+6) > 1e-5 || sd > 1e-5 {
		t.Fatalf("slope %g residual %g", slope, sd)
	}
}

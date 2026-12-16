package evaluate

import (
	"math"
	"testing"
)

func TestLevelMatchAndDecay(t *testing.T) {
	x, y := make([]float64, 7*rate), make([]float64, 7*rate)
	for i := range x {
		x[i] = math.Sin(2*math.Pi*220*float64(i)/rate) + .1*math.Sin(2*math.Pi*1100*float64(i)/rate)
		y[i] = x[i] * .125
		if i >= 6*rate {
			y[i] *= .5
		}
	}
	m, err := Compare(x, y)
	if err != nil || m.Spectral > 1e-8 || m.Upper > 1e-8 || m.Attack > 1e-8 || m.Tail == nil || *m.Tail > 1e-8 || m.Late == nil || math.Abs(*m.Late-6.0206) > .0001 {
		t.Fatalf("measurement %+v, %v", m, err)
	}
	if _, err = Compare(x[:100], y); err == nil {
		t.Fatal("short reference accepted")
	}
	clear(y)
	if _, err = Compare(x, y); err == nil {
		t.Fatal("silence accepted")
	}
}

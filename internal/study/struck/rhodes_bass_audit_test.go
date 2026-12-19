package struck

import (
	"math"
	"testing"
)

func TestBassAttribution(t *testing.T) {
	// Split a pair interaction equally. A constant offset cancels.
	var values [16]float64
	for mask := range values {
		values[mask] = 7 + float64(mask&1)
		if mask&6 == 6 {
			values[mask] -= 8
		}
	}
	got := bassAttribution(values)
	for i, want := range []float64{1, -4, -4, 0} {
		if math.Abs(got[i]-want) > 1e-10 {
			t.Fatalf("unexpected contributions %v", got)
		}
	}
}

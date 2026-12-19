package bandwidth

import (
	"math"
	"testing"
)

func TestCapturePreservesLengthAndRejectsAboveRecordingNyquist(t *testing.T) {
	for _, hz := range []float64{262, 23000} {
		x := make([]float64, rate+31)
		for i := range x {
			x[i] = math.Sin(2 * math.Pi * hz * float64(i) / rate)
		}
		y, err := capture(x)
		if err != nil {
			t.Fatal(err)
		}
		if len(y) != len(x) {
			t.Fatalf("capture length %d, want %d", len(y), len(x))
		}
		var power float64
		for _, v := range y[1024:] {
			power += v * v
		}
		rms := math.Sqrt(power / float64(len(y)-1024))
		if hz == 262 && math.Abs(rms-math.Sqrt(0.5)) > 0.01 || hz == 23000 && rms > 0.01 {
			t.Fatalf("%g Hz RMS = %g", hz, rms)
		}
	}
}

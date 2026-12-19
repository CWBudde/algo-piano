package struck

import (
	"math"
	"testing"
)

func TestForkParticipation(t *testing.T) {
	for j := range 16 {
		if math.Abs(forkParticipation(j, 0)) > 1e-10 || math.Abs(forkParticipation(j, 1)-1) > 1e-10 {
			t.Fatalf("invalid mode %d", j)
		}
	}
	if forkParticipation(0, .18) <= 0 || forkParticipation(1, .18) >= 0 {
		t.Fatal("unexpected tip polarity")
	}
}

func TestForkMotion(t *testing.T) {
	modes := []float64{292, 859, 1704, 2799}
	for _, p := range [][3]float64{{1, 1, .18}, {.01, 1, .18}, {1.5, 2, .45}, {.01, .5, .08}, {1, .5, .18}, {1, 2, .18}} {
		y := forkMotion(44, modes, p[0], p[1], p[2], .14)
		peak := 0.
		for _, v := range y {
			peak = math.Max(peak, math.Abs(v))
		}
		if len(y) != 6*sr || y[0] != 0 || !(peak > 0 && peak < 12*p[0]) {
			t.Fatalf("controls %v peak %g", p, peak)
		}
		t.Log(p, peak)
		if p[2] == .18 {
			sustain := 0.
			for _, v := range y[sr : sr+sr/20] {
				sustain = math.Max(sustain, math.Abs(v))
			}
			if sustain < .5*p[0] || sustain > 1.1*p[0] {
				t.Fatalf("sustain %g for %v", sustain, p)
			}
		}
	}
}

func TestForkMotionDecay(t *testing.T) {
	y := forkMotion(50, nil, 1, 1, .18, .14)
	for i := sr; i < 2*sr; i++ {
		if math.Abs(y[i+sr]-math.Exp(-.14)*y[i]) > 1e-7 {
			t.Fatalf("phase or decay mismatch at %d", i)
		}
	}
}

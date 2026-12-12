package analysis

import (
	"math"
	"testing"
)

func TestFitRecording(t *testing.T) {
	const rate = 48000
	const b = 0.00024
	x := make([]float64, 2*rate)
	for i := range x {
		sec := float64(i) / rate
		for k := 1.; k <= 10; k++ {
			x[i] += math.Exp(-sec) * math.Sin(2*math.Pi*440*k*math.Sqrt(1+b*k*k)*sec) / k
		}
	}
	d, err := FitDecay(x, rate, 69)
	if err != nil || math.Abs(d.T60-3*math.Log(10)) > .08 || math.Abs(d.Loss-math.Exp(-1./440)) > 1e-5 {
		t.Fatalf("decay %+v %v", d, err)
	}
	h, err := FitDispersion(x, rate, 69)
	if err != nil || math.Abs(h.Inharmonicity-b/.12) > .00025 {
		t.Fatalf("dispersion %+v %v", h, err)
	}
}

func TestFitUnusableRecording(t *testing.T) {
	for _, x := range [][]float64{nil, make([]float64, 48000), {math.NaN()}} {
		if _, err := FitDecay(x, 48000, 60); err == nil {
			t.Error("accepted invalid decay")
		}
		if _, err := FitDispersion(x, 48000, 60); err == nil {
			t.Error("accepted invalid partials")
		}
	}
	if _, err := FitDispersion(makeDecaySine(48000, 440, 1, 1), 48000, 69); err == nil {
		t.Error("accepted single sine")
	}
}

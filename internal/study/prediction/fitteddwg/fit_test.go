package fitteddwg

import (
	"math"
	"testing"
)

func TestFit(t *testing.T) {
	train := make([][]float64, 3)
	for i := range train {
		y := make([]float64, 2*rate)
		for j := range y {
			x := float64(j) / rate
			y[j] = math.Exp(-1.6*x) * (math.Sin(440*2*math.Pi*x) + .1*float64(i)*math.Sin(881*2*math.Pi*x))
		}
		train[i] = y
	}
	vel := []int{32, 56, 127}
	if _, err := Fit(69, []int{32, 32, 127}, train, 80); err == nil {
		t.Fatal("duplicate velocity accepted")
	}
	n := estimate(69, train)
	if math.Abs(n.Hz[0]-440) > .5 || math.Abs(n.Loops[1][1]-1.6) > .1 {
		t.Fatal(n.Loops)
	}
	out, err := Fit(69, vel, train, 80)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != rate || !(rms(out) > .001 && rms(out) < 1) {
		t.Fatalf("invalid result %d, RMS %g", len(out), rms(out))
	}
	var re, im float64
	for i, x := range out {
		s, c := math.Sincos(2 * math.Pi * 440 * float64(i) / rate)
		re += x * c
		im += x * s
	}
	if math.Hypot(re, im) < .25*rms(out)*rate {
		t.Fatal("missing fundamental")
	}
}

func TestPhase(t *testing.T) {
	a, b := coeff{1}, coeff{-1}
	mid := blend(a, b, .5)
	if math.Abs(math.Abs(mid[1])-1) > 1e-8 {
		t.Fatal(mid)
	}
}

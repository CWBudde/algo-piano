package main

import (
	"math"
	"testing"
)

func TestAttackBrightness(t *testing.T) {
	x := make([]float64, 6144)
	for i := range x {
		phase := 2 * math.Pi * float64(i) / 4096
		x[i] = math.Sin(32*phase) + .5*math.Sin(300*phase)
	}
	if got := attackBrightness(x); math.Abs(got-10*math.Log10(.2)) > 1e-4 {
		t.Fatalf("brightness %g", got)
	}
}

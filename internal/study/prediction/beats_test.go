package main

import (
	"math"
	"testing"
)

func TestMinima(t *testing.T) {
	y := make([]float64, 33)
	for i := range y {
		y[i] = 1
	}
	y[2], y[31] = .1, .01
	ref := minima(y)
	if ref[0].frame != 2 || ref[1].frame != 31 || math.Abs(ref[0].db+20) > 1e-12 || math.Abs(ref[1].db+40) > 1e-12 {
		t.Fatal(ref)
	}
	y[3] = y[2]
	got := minima(y)
	if got != [2]minimum{ref[1], {}} {
		t.Fatal(got)
	}
	if beatPenalty(ref, ref) != 0 || beatPenalty(ref, got) != .2 || beatPenalty(got, ref) != .2 {
		t.Fatal("missing or extra minimum")
	}
	got = ref
	got[0].frame++
	got[1].db += 6
	if math.Abs(beatPenalty(ref, got)-.035) > 1e-12 {
		t.Fatal("time or depth weight")
	}
}

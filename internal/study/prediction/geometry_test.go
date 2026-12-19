package main

import (
	"math"
	"testing"
)

func TestTrebleLoss(t *testing.T) {
	ref, y := make([][]float64, 22), make([][]float64, 22)
	for i := range ref {
		ref[i], y[i] = make([]float64, 128), make([]float64, 128)
		ref[i][100], y[i][100] = 1, 3
		ref[i][36] = 4
	}
	const hz = 100 * 48000.0 / 4096
	attack, beat := trebleLoss(ref, y, hz)
	if !(attack > 0 && beat < 1e-14) {
		t.Fatal(attack, beat)
	}
	y[7][100] = 0
	again, beat := trebleLoss(ref, y, hz)
	if again != attack || math.Abs(beat-1/math.Sqrt(10)) > 1e-14 {
		t.Fatal(again, beat)
	}
}

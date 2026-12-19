package main

import (
	"math"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestStereoPowerPhase(t *testing.T) {
	x := make([]float64, frames)
	for i := range x {
		x[i] = math.Sin(float64(i) * .1)
	}
	ref := globalfit.FrameSpectra(normalized(x))
	for _, gain := range []float64{1, -1, 0} {
		got := stereoPower(x, kit.Scaled(x, gain))
		if d, _, _ := distance(ref, got); !(d < 1e-10) {
			t.Fatalf("gain %g distance %g", gain, d)
		}
	}
}

func TestCompressedFloor(t *testing.T) {
	a, b := [][]float64{make([]float64, 1024)}, [][]float64{make([]float64, 1024)}
	a[0][10], b[0][10] = 1, 1
	if compressed(a, b) != 0 {
		t.Fatal("identical spectra")
	}
	b[0][400] = .0001
	if compressed(a, b) != 0 {
		t.Fatal("below floor")
	}
	b[0][400] = .01
	if !(compressed(a, b) > .01) {
		t.Fatal("weak partial")
	}
}

func TestScaleSplit(t *testing.T) {
	a := kit.Array{Shape: []int{88, 4, 1}, Data: make([]float64, 88*4)}
	for held, v := range grid {
		keys := scaleGrid(a, held, grid, reserved)
		if len(keys) != 84 {
			t.Fatal(len(keys))
		}
		for _, k := range keys {
			if slices.Contains([]int{36, 59, 69, 86}, k.Key) || slices.Contains(k.Vel, v) || len(k.Train) != 3 {
				t.Fatal(k)
			}
		}
	}
}

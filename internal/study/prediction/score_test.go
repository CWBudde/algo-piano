package main

import (
	"math"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestWithholding(t *testing.T) {
	var rows [][]float64
	for _, v := range grid {
		x := make([]float64, 2*frames)
		for i := range x {
			x[i] = math.Pow(float64(v)/127, 1.5) * math.Cos(2*math.Pi*440*float64(i)/frames)
		}
		rows = append(rows, x)
	}
	for i, v := range grid {
		vel, x := split(rows, i)
		if len(vel) != 3 || slices.Contains(vel, v) || !slices.IsSorted(vel) {
			t.Fatal(vel)
		}
		if math.Abs(predictDB(vel, x, v)-db(rows[i])) > 1e-8 {
			t.Fatal(v)
		}
		for j, w := range vel {
			if !slices.Equal(x[j], rows[slices.Index(grid, w)]) || cap(x[j]) >= 2*len(x[j]) {
				t.Fatal("wrong layer or shared backing data")
			}
		}
	}
}
func TestCorrectionAndScoring(t *testing.T) {
	x := make([]float64, frames)
	for i := range x {
		x[i] = math.Sin(.4 * float64(i))
	}
	train := [][]float64{x, x, x}
	gains := correction(train, train)
	y := filter(x, gains)
	if kit.Norm(kit.Sub(x, y))/kit.Norm(x) > 1e-10 {
		t.Fatal("non-unity correction")
	}
	all, attack, tail := score(x, kit.Scaled(y, 3))
	if math.Max(all, math.Max(attack, tail)) > 1e-8 {
		t.Fatal(all, attack, tail)
	}
	clear(y[frames/2:])
	all, attack, tail = score(x, y)
	if attack > 1e-8 || tail < .4 || all < .3 {
		t.Fatal(all, attack, tail)
	}
}

func TestJointNeighbors(t *testing.T) {
	got := neighborKeys()
	slices.Sort(got)
	if !slices.Equal(got, []int{32, 34, 38, 39, 40, 41, 61, 71, 87, 89}) {
		t.Fatalf("neighbors %v", got)
	}
}

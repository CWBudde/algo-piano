package struck

import (
	"math"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestDampingRipple(t *testing.T) {
	y := make([]float64, dampingFrames)
	for i := range y {
		x := .1 * float64(i)
		y[i] = 5 - 10*x + 2*x*x
	}
	if kit.RMS(dampingResidual(y)) > 1e-10 {
		t.Fatal("trend leakage")
	}
	for i := range y {
		y[i] += 2 * math.Cos(2*math.Pi*1.35*.1*float64(i)+.7)
	}
	h, s := dampingRipple(dampingResidual(y))
	if math.Abs(h-1.35) > 1e-8 || math.Abs(s-1) > 1e-8 {
		t.Fatal(h, s)
	}
	if !math.IsNaN(dampingRate([]float64{-20, -40, -46}, -45)) {
		t.Fatal("floor")
	}
}

func TestDampingTracks(t *testing.T) {
	x := make([]float64, 4*sr)
	for i := range x {
		sec := float64(i) / sr
		wave := func(hz, rate float64) float64 { return math.Sin(2*math.Pi*hz*sec) * math.Pow(10, -rate*sec/20) }
		x[i] = wave(220, 3) + .3*wave(440, 6) + .1*wave(753, 5)
	}
	for _, gain := range []float64{1, .05} {
		tracks := dampingTracks(kit.Scaled(x, gain), 57)
		if len(tracks) != 4 || tracks[3].kind != "offgrid" || math.Abs(tracks[3].hz-753) > .2 {
			t.Fatal(tracks)
		}
		for i, want := range []float64{3, 6, 0, 5} {
			if i == 2 {
				continue
			}
			if got := dampingRate(tracks[i].db[:], -45); math.Abs(got-want) > .01 {
				t.Fatal(i, got)
			}
		}
	}
}

func TestDampingContrast(t *testing.T) {
	a := [2][]float64{{1, 2, math.NaN()}, {3, 5, 7}}
	if dampingContrast(a) != 3.5 {
		t.Fatal(a)
	}
	a[0][0] = math.NaN()
	if !math.IsNaN(dampingContrast(a)) {
		t.Fatal(a)
	}
}

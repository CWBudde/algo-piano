package main

import (
	"math"
	"math/cmplx"
	"testing"
)

func TestG6Tone(t *testing.T) {
	x := make([]float64, frames)
	for i := range x {
		x[i] = .02 * math.Cos(2*math.Pi*g6Target*float64(i)/frames-.6)
	}
	s := scanG6(x)
	if s.peakHz != g6Target || cmplx.Abs(s.tone-cmplx.Rect(.02, -.6)) > 1e-10 {
		t.Fatal("wrong peak, gain or phase", s)
	}
	// A nearby line contributes to the target bin but has no local maximum there.
	for i := range x {
		x[i] = math.Cos(2 * math.Pi * (g6Target + 1) * float64(i) / frames)
	}
	if s := scanG6(x); s.peak != 0 || cmplx.Abs(s.tone) < .49 {
		t.Fatal("confused window leakage with a peak", s)
	}
}

func TestG6Exclusion(t *testing.T) {
	for _, first := range []float64{g6Target, 1576.9} {
		x := make([]float64, frames)
		for i := range x {
			sec := float64(i) / frames
			for j, hz := range []float64{first, 1578.4, 1580.2} {
				x[i] += math.Exp(-float64(j+2)*sec) * math.Cos(2*math.Pi*hz*sec+float64(j))
			}
		}
		f := inspectG6(x)
		if !(math.Abs(f.poles[0].offset-first) < .01 && f.rms < .002) {
			t.Fatal(first, f)
		}
		if first == g6Target && !(f.excluded > .1) || first != g6Target && f.excluded != f.rms {
			t.Fatal("unexpected exclusion effect", first, f)
		}
	}
}

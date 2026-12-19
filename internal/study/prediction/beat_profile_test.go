package main

import (
	"math"
	"testing"
)

func TestModulation(t *testing.T) {
	var y [20]float64
	for i := range y {
		x := float64(i) - 9.5
		y[i] = 6 * math.Cos(2*math.Pi*4.75*x*2048/frames+.6)
	}
	a := modulation(y)
	if a.hz != 4.75 || math.Abs(a.depth-6) > .3 || math.Abs(a.phase-.6) > .1 {
		t.Fatal(a)
	}
	for i := range y {
		y[i] += 27 - 1.6*float64(i)
	}
	if b := modulation(y); a.penalty(b) > 1e-12 {
		t.Fatal(a, b)
	}
}

func TestBeatProfilePenalty(t *testing.T) {
	a := beatProfile{3, 5, math.Pi}
	if a.penalty(beatProfile{3, 5, -math.Pi}) != 0 {
		t.Fatal("phase wrap")
	}
	if e := a.penalty(beatProfile{5, 11, 0}); math.Abs(e-.15) > 1e-12 {
		t.Fatal(e)
	}
	if e := a.penalty(beatProfile{1, 0, 0}); math.Abs(e-.05*5/6) > 1e-12 {
		t.Fatal(e)
	}
}

func TestProfileObjectiveLayers(t *testing.T) {
	train := [][]float64{make([]float64, frames), make([]float64, frames)}
	for j, x := range train {
		for i := range x {
			phase := 2 * math.Pi * float64(i) / frames
			x[i] = math.Sin(1579*phase) * (1 + .6*math.Cos(float64(3+3*j)*phase))
		}
	}
	for _, score := range []func(int, []float64) (float64, float64){
		profileObjective(train, 1579, trainingLoss(train)), envelopeObjective(train, 1579, trainingLoss(train)),
	} {
		for i, x := range train {
			if e, _ := score(i, x); e != 0 {
				t.Fatal("self mismatch", e)
			}
			if e, spectral := score(1-i, x); !(e > spectral && spectral > 0) {
				t.Fatal("missing modulation penalty", e, spectral)
			}
		}
	}
}

func TestEnvelopePenalty(t *testing.T) {
	var a, b [20]float64
	a[3], a[8] = -9, -6
	for i, v := range a {
		b[i] = v + 24 - 1.25*float64(i)
	}
	if e := envelopePenalty(detrend(a), detrend(b)); e > 1e-12 {
		t.Fatal("global gain and decay changed score", e)
	}
	b[8], b[9] = b[8]+6, b[9]-6
	if e := envelopePenalty(detrend(a), detrend(b)); e < .02 {
		t.Fatal("missed shifted second dip", e)
	}
	var zero [20]float64
	for i := range b {
		b[i] = 6
	}
	if e := envelopePenalty(zero, b); e != .075 {
		t.Fatal(e)
	}
	b[0] = -90
	if e := envelopePenalty(zero, b); e != .15 {
		t.Fatal("penalty cap", e)
	}
}

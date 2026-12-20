package main

import (
	"math"
	"testing"
)

func TestIdentificationLaw(t *testing.T) {
	law := registerLaw{25, 101, [3]float64{0, 1, 2}, [3]float64{.75, 1, 1.25}, [3]float64{0, .25, .5}}
	seed := calibration{Key: 63, RateLoss: .1, Stiffness: 5e9, Hz: 320, Base: 2, Slope: .1, B: .001}
	c := law.apply(seed)
	if c.Stiffness != 2e9 || c.Exponent != 1 || c.RateLoss != .25 || c.Top != 4 || c.Hz != seed.Hz || c.B != seed.B || c.Base != seed.Base || c.Slope != seed.Slope {
		t.Fatal(c)
	}
	for k := 21; k <= 108; k++ {
		seed.Key = k
		x := law.apply(seed)
		prev := 0.
		for v := 1; v <= 127; v++ {
			s := x.Top * math.Pow(float64(v)/127, x.Exponent)
			if !(s > prev && s <= 4) {
				t.Fatal(k, v, s)
			}
			prev = s
		}
	}
}

func TestIdentificationLeak(t *testing.T) {
	for _, name := range []string{"early", "loss", "joint-register"} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() != "held dynamic in training" {
					t.Fatal("held strike allowed")
				}
			}()
			keys := []calibration{{Held: 80}}
			identifyStage(name, [][]calibration{keys, keys, keys, keys}, [][]trainingPair{{{velocity: 80}}})
		})
	}
}

func TestIdentificationDecay(t *testing.T) {
	if !sustained([4]float64{20, 17, 13, 9}) || sustained([4]float64{20, 17, 0, -1}) || sustained([4]float64{20, 9, -2, -12}) {
		t.Fatal("release screen")
	}
	var s [][]float64
	for j := range 22 {
		row := make([]float64, 1024)
		row[38] = math.Exp(-.05 * float64(j))
		s = append(s, row)
	}
	targets := lossTracks(calibration{Hz: 440}, s)
	for _, x := range s {
		x[38] *= 3
	}
	if len(targets) != 1 || trackError(targets, s) > 1e-10 {
		t.Fatal("gain-dependent decay")
	}
}

func TestIdentificationBass(t *testing.T) {
	tone := func(cents float64) []float64 {
		x := make([]float64, frames)
		for i := range x {
			phase := 2 * math.Pi * 55 * float64(i) / frames
			x[i] = math.Sin(phase)
			for n := 2.; n <= 8; n++ {
				x[i] += math.Sin(n * phase * math.Exp2(cents/1200))
			}
		}
		return x
	}
	a, b := tone(0), tone(5)
	d, mad := upperOffsets(calibration{Key: 33}, a, b)
	if math.Abs(d-5) > .03 || mad > .03 || math.Abs(campaignPitch(a, 33)-campaignPitch(b, 33)) > .03 {
		t.Fatal(d, mad)
	}
}

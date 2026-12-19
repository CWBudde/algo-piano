package main

import (
	"math"
	"math/cmplx"

	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

// Estimate the dominant amplitude modulation, with phase referenced to
// the centre of the analysis window. Remove linear decay in dB first.
type beatProfile struct{ hz, depth, phase float64 }

func fundamentalDB(s [][]float64, hz float64) [20]float64 {
	var envelope [20]float64
	for i, x := range s[2:22] {
		envelope[i] = 20 * math.Log10(max(1e-12, decayBand(x, hz)))
	}
	return envelope
}

func measureBeat(s [][]float64, hz float64) beatProfile {
	return modulation(fundamentalDB(s, hz))
}

func detrend(y [20]float64) [20]float64 {
	var sum, slope, den float64
	for i, x := range y {
		t := float64(i) - 9.5
		sum += x
		slope += t * x
		den += t * t
	}
	for i := range y {
		y[i] -= sum/20 + (float64(i)-9.5)*slope/den
	}
	return y
}

func modulation(y [20]float64) beatProfile {
	y = detrend(y)
	var best beatProfile
	for f := 1.25; f <= 9; f += .25 {
		var z complex128
		for i, x := range y {
			z += cmplx.Rect(x, -2*math.Pi*f*(float64(i)-9.5)*2048/frames)
		}
		if a := cmplx.Abs(z) / 10; a > best.depth {
			best = beatProfile{f, a, cmplx.Phase(z)}
		}
	}
	return best
}

// Cap the three errors and taper rate and phase for weak modulation.
func (a beatProfile) penalty(b beatProfile) float64 {
	w := min(1, min(a.depth, b.depth)/3)
	return .05 * (min(1, math.Abs(a.depth-b.depth)/6) + w*(min(1, math.Abs(a.hz-b.hz)/2)+math.Abs(math.Remainder(a.phase-b.phase, 2*math.Pi))/math.Pi))
}

func profileObjective(train [][]float64, hz float64, spectral physical.Objective) physical.Objective {
	return modulationObjective(train, hz, spectral, modulation, beatProfile.penalty)
}

// Give the entire trajectory the same maximum weight as the three
// descriptors together. Saturate at a 12 dB RMS mismatch.
func envelopePenalty(a, b [20]float64) float64 {
	var power float64
	for i, v := range a {
		d := v - b[i]
		power += d * d
	}
	return .15 * min(1, math.Sqrt(power/float64(len(a)))/12)
}

func envelopeObjective(train [][]float64, hz float64, spectral physical.Objective) physical.Objective {
	return modulationObjective(train, hz, spectral, detrend, envelopePenalty)
}

func modulationObjective[T any](train [][]float64, hz float64, spectral physical.Objective, extract func([20]float64) T, penalty func(T, T) float64) physical.Objective {
	measure := func(x []float64) T {
		return extract(fundamentalDB(decaySpectra(x[:frames]), hz))
	}
	refs := make([]T, len(train))
	for i, x := range train {
		refs[i] = measure(x)
	}
	return func(i int, x []float64) (float64, float64) {
		e, _ := spectral(i, x)
		if math.IsInf(e, 1) {
			return e, e
		}
		return e + penalty(refs[i], measure(x)), e
	}
}

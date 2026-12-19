package main

import (
	"fmt"
	"math"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"gonum.org/v1/gonum/dsp/fourier"
)

var grid = []int{32, 56, 80, 127}

const frames = 48000

// Copy training inputs so even a reslice or in-place solver can't reach the test take.
func split(rows [][]float64, held int) (vel []int, train [][]float64) {
	return splitGrid(rows, held, grid)
}

func splitGrid(rows [][]float64, held int, velocities []int) (vel []int, train [][]float64) {
	for i, v := range velocities {
		if i != held {
			vel = append(vel, v)
			train = append(train, slices.Clone(rows[i]))
		}
	}
	return
}

func db(x []float64) float64 { return kit.DB20(kit.RMS(x[:9600])) }

func predictDB(vel []int, train [][]float64, target int) float64 {
	x := kit.Map(vel, func(v int) float64 { return math.Log(float64(v)) })
	y := kit.Map(train, db)
	mx, my := kit.Mean(x), kit.Mean(y)
	var xy, xx float64
	for i, v := range x {
		xy += (v - mx) * (y[i] - my)
		xx += (v - mx) * (v - mx)
	}
	return my + xy/xx*(math.Log(float64(target))-mx)
}

func normalized(x []float64) []float64 {
	if len(x) < frames || !kit.Finite(x[:frames]) || kit.RMS(x[:9600]) < 1e-14 {
		panic(fmt.Sprintf("invalid strike (%d samples)", len(x)))
	}
	return kit.Scaled(x[:frames], 1/kit.RMS(x[:9600]))
}

func score(ref, y []float64) (overall, attack, sustain float64) {
	a, b := globalfit.FrameSpectra(normalized(ref)), globalfit.FrameSpectra(normalized(y))
	return distance(a, b)
}
func distance(a, b [][]float64) (overall, attack, sustain float64) {
	e := make([]float64, len(a))
	for i := range a {
		e[i] = kit.Norm(kit.Sub(a[i], b[i])) / max(1, kit.Norm(a[i]))
	}
	return kit.Mean(e), kit.Mean(e[:2]), kit.Mean(e[5:])
}

var edges = []float64{250, 500, 1000, 2000, 4000}
var centers = []float64{125, 375, 750, 1500, 3000, 6000}

func powers(x []float64) [6]float64 {
	var p [6]float64
	for i, c := range kit.RFFT(normalized(x), 65536) {
		band, _ := slices.BinarySearch(edges, float64(i)*frames/65536)
		p[band] += real(c)*real(c) + imag(c)*imag(c)
	}
	return p
}

func correction(train, model [][]float64) []float64 {
	gains := make([]float64, len(centers))
	var ratios [6][]float64
	for i, x := range train {
		a, b := powers(x), powers(model[i])
		for j := range a {
			ratios[j] = append(ratios[j], kit.DB10((a[j]+1e-12)/(b[j]+1e-12)))
		}
	}
	for i := range gains {
		gains[i] = kit.Clip(kit.Median(ratios[i]), -6, 6)
	}
	return gains
}

func filter(y, gains []float64) []float64 {
	const n = 131072
	fft := fourier.NewFFT(n)
	x := make([]float64, n)
	copy(x, y)
	spec := fft.Coefficients(nil, x)
	for i, c := range spec {
		hz := float64(i) * frames / n
		gain := kit.FromDB(kit.Interp(hz, centers, gains))
		spec[i] = c * complex(gain/n, 0)
	}
	return fft.Sequence(x, spec)[:frames]
}

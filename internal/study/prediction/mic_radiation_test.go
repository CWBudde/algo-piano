package main

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"gonum.org/v1/gonum/dsp/fourier"
)

// Check the orientation of the off-diagonal Toeplitz blocks against
// explicit complex regression on a correlated input with a known lag.
func TestMicRadiationGram(t *testing.T) {
	rng := rand.New(rand.NewPCG(8, 19))
	a, b := make([]float64, frames), make([]float64, frames)
	for i := range a {
		a[i] = rng.NormFloat64()
	}
	copy(b[5:], a)
	e := micTraining{x: scaleSpectra(micPair{a, b}, true)}
	const n = 96
	f, ridge := micGram([]micTraining{e}, n, 2, fourier.NewFFT(micWindow))
	h := make([]float64, 2*n)
	for i := range h {
		h[i] = rng.NormFloat64()
	}
	var got, want float64
	for i, v := range h {
		for j, w := range h {
			got += v * w * f.At(i, j)
		}
		lag := float64(i%n-micDelay) / (frames * .005)
		want += v * v * ridge * (1 + lag*lag)
	}
	u, w := kit.RFFT(h[:n], micWindow), kit.RFFT(h[n:], micWindow)
	for i, v := range e.x[0] {
		z := v*u[i%micBins] + e.x[1][i]*w[i%micBins]
		want += 2 * (real(z)*real(z) + imag(z)*imag(z))
	}
	if math.Abs(got-want) > 1e-9*want {
		t.Fatalf("normal equations got %g want %g", got, want)
	}
}

func TestMicRadiationTransfer(t *testing.T) {
	rng := rand.New(rand.NewPCG(24, 16))
	source := func() micPair {
		var p micPair
		for c := range p {
			p[c] = make([]float64, frames+micDelay)
			for i := range p[c] {
				p[c][i] = rng.NormFloat64()
			}
		}
		return p
	}
	response := func(p micPair) micSpectrum {
		l, r := make([]float64, frames), make([]float64, frames)
		for i := range l {
			l[i], r[i] = p[0][i], p[0][i]
			if i >= 6 {
				l[i] += .65 * p[1][i-6]
				r[i] -= .65 * p[1][i-6]
			}
		}
		return micFrames(micPair{l, r})
	}
	x, y := source(), source()
	e := micTraining{x: scaleSpectra(x, true), ref: response(x)}
	err := func(inputs int) float64 {
		h, _ := fitMicMatrix([]micTraining{e}, 10, inputs)
		return micError(micFrames(h.predict(y[0], y[1])), response(y))
	}
	if one, two := err(1), err(2); !(one > .4 && two < .5*one) {
		t.Fatalf("one=%g two=%g", one, two)
	}
	// Silence in the second path must return the original one-source solution.
	clear(x[1])
	e.x = scaleSpectra(x, true)
	one, _ := fitMicMatrix([]micTraining{e}, 2, 1)
	two, _ := fitMicMatrix([]micTraining{e}, 2, 2)
	for c := range one[0] {
		if kit.Norm(two[1][c]) != 0 || kit.Norm(kit.Sub(one[0][c], two[0][c])) > 1e-10 {
			t.Fatal("silent input changed fit")
		}
	}
}

package struck

import "math"

// Evaluate the added pickup terms at twice the sample rate. The original
// signal bypasses the filters so zero coefficients reproduce D exactly.
// The odd interpolation phase is a windowed sinc at the half sample.
// Its transpose supplies the matching low-pass before decimation.
func etiPickupTerms(y []float64) ([]float64, []float64) {
	const radius = 16
	var taps [2 * radius]float64
	sum := 0.
	for j := range taps {
		t := float64(j-radius) + .5
		taps[j] = math.Sin(math.Pi*t) / (math.Pi * t) * (.5 + .5*math.Cos(math.Pi*t/radius))
		sum += taps[j]
	}
	for j := range taps {
		taps[j] /= sum
	}
	q, c := make([]float64, len(y)), make([]float64, len(y))
	for i, v := range y {
		q[i], c[i] = .5*v*v, .5*v*v*v
	}
	for i := -radius; i < len(y)+radius; i++ {
		start := i - radius + 1
		lo, hi := max(0, -start), min(len(taps), len(y)-start)
		v := 0.
		for j := lo; j < hi; j++ {
			v += taps[j] * y[start+j]
		}
		for j := lo; j < hi; j++ {
			a := .5 * taps[j] * v * v
			q[start+j] += a
			c[start+j] += a * v
		}
	}
	// Block DC introduced by rectification on the added path.
	for _, term := range [][]float64{q, c} {
		dc := 0.
		alpha := 1 - math.Exp(-2*math.Pi*10/sr)
		for i, v := range term {
			dc += alpha * (v - dc)
			term[i] -= dc
		}
	}
	return q, c
}

// A two-parameter output transfer test, with unit linear gain. It cannot
// identify a physical pickup from a recording that already contains one.
func etiDynamicPickup(x, y []float64) ([]float64, float64, float64) {
	q, c := etiPickupTerms(y)
	var qq, qc, cc, qr, cr float64
	for i, v := range x {
		r := v - y[i]
		qq += q[i] * q[i]
		qc += q[i] * c[i]
		cc += c[i] * c[i]
		qr += q[i] * r
		cr += c[i] * r
	}
	a, b := 0., 0.
	if det := qq*cc - qc*qc; det > 1e-10*qq*cc {
		a, b = (qr*cc-cr*qc)/det, (cr*qq-qr*qc)/det
	}
	z := make([]float64, len(y))
	for i, v := range y {
		z[i] = v + a*q[i] + b*c[i]
	}
	return z, a, b
}

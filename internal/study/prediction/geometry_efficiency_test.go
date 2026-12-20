package main

import (
	"math"
	"math/cmplx"
	"testing"
)

// Integrating the Rayleigh pressure squared over the upper hemisphere
// gives the sinc kernel on source pairs. Use the same normal velocity
// on both sides of the comparison. For complex peak amplitudes both
// the radiated power and the piston reference contain a factor of 1/2.
func geometryEfficiency(p []geometryPoint, v []complex128, area, hz float64) (float64, float64) {
	k := 2 * math.Pi * hz / 343
	var net complex128
	var mag, vv, rad float64
	for i, a := range v {
		net += a
		mag += cmplx.Abs(a)
		vv += geometryEnergy(a)
		rad += geometryEnergy(a)
		for j, b := range v[:i] {
			t := k * p[i].distance(p[j])
			rad += 2 * real(a*cmplx.Conj(b)) * math.Sin(t) / t
		}
	}
	return cmplx.Abs(net) / mag, area * k * k / (2 * math.Pi) * rad / vv
}

func geometryDrive(n, key int, hz float64, modes []geometryMode) (float64, float64) {
	var p []geometryPoint
	var v []complex128
	w := 2 * math.Pi * hz
	drive := make([]complex128, len(modes))
	for i, m := range modes {
		wm := 2 * math.Pi * m.hz
		drive[i] = complex(0, w*m.shape(geometryLanding(key))/m.mass) / complex(wm*wm-w*w, 2*w*m.loss)
	}
	geometrySurface(n, func(q geometryPoint) {
		var y complex128
		for i, m := range modes {
			y += complex(m.shape(q), 0) * drive[i]
		}
		p = append(p, q)
		v = append(v, y)
	})
	return geometryEfficiency(p, v, 1.36*1.65/float64(n*n), hz)
}

func TestGeometryEfficiency(t *testing.T) {
	// Two identical cells with equal and opposite velocities must cancel
	// to first order at low frequency. The exact solution for two points
	// provides the overall scale as well as a check of the cross term.
	for _, sign := range []float64{-1, 1} {
		const hz = 170.
		const area = .01
		k := 2 * math.Pi * hz / 343
		x := .12 * k
		z, r := geometryEfficiency([]geometryPoint{{0, 0}, {.12, 0}}, []complex128{1i, complex(0, sign)}, area, hz)
		want := area * k * k / (2 * math.Pi) * (1 + sign*math.Sin(x)/x)
		if z != (1+sign)/2 || math.Abs(r-want) > 1e-14 {
			t.Fatal(z, r, want)
		}
	}
	for _, measured := range []bool{false, true} {
		modes := geometryModes(measured)
		t.Log("replace selected frequencies", measured, modes[:5])
		for _, hz := range []float64{107, 116, 128, 136, 147, 168, 192} {
			a, b := geometryDrive(24, 61, hz, modes)
			c, d := geometryDrive(48, 61, hz, modes)
			if !(c >= 0 && c <= 1 && d > 0 && math.Abs(c-a) < .02 && math.Abs(d-b) < .02) {
				t.Fatal(a, b, c, d)
			}
			t.Logf("%.0f Hz beta %.4f R %.4f", hz, c, d)
		}
	}
}

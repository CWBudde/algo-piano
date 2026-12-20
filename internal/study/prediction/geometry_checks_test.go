package main

import (
	"math"
	"math/cmplx"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestGeometrySurface(t *testing.T) {
	var count int
	geometrySurface(48, func(geometryPoint) { count++ })
	area := float64(count) * 1.36 * 1.65 / (48 * 48)
	if math.Abs(area-(1.36*1.65-.5*.66*.9)) > .002 {
		t.Fatal(area)
	}
	t.Log("surface area", area, "receivers", geometryMic(31), geometryMic(75), "break", geometryLanding(40).distance(geometryLanding(41)))
	for k := 21; k <= 108; k++ {
		p := geometryLanding(k)
		if !(p.y > 0 && p.y < 1.65 && p.x > 0 && p.x < geometryWidth(p.y)) {
			t.Fatal(k, p)
		}
	}
	for _, g := range geometryTrials() {
		lo, hi := 1., 0.
		for k := 25; k <= 101; k++ {
			w := g.weights(k)
			if math.Abs(kit.Sum(w)-1) > 1e-14 || !(w[0] > 0 && w[0] <= 1) {
				t.Fatal(g, k, w)
			}
			lo, hi = min(w[0], lo), max(w[0], hi)
			if g.name == "patch" {
				other := geometryPatch(geometryLanding(k), 96, 1.5)
				if math.Abs(w[0]-other[0]/(other[0]+other[1])) > 1e-3 {
					t.Fatal("underresolved patch", k)
				}
			}
		}
		t.Log(g, "left weight", lo, hi)
	}
}

func TestGeometryPressure(t *testing.T) {
	for _, measured := range []bool{false, true} {
		modes := geometryModes(measured)
		if len(modes) != 80 {
			t.Fatal("expected 80 modes")
		}
		for i, m := range modes {
			if !(m.mass > 0 && m.loss > 0 && m.hz > 0 && (i == 0 || m.hz > modes[i-1].hz)) {
				t.Fatal("invalid mode", i, m)
			}
			for _, y := range []float64{0, .4, .7, 1., 1.4} {
				if math.Abs(m.shape(geometryPoint{geometryWidth(y), y})) > 1e-13 {
					t.Fatal("nonzero boundary")
				}
			}
		}
		var poles []bridgePole
		for _, hz := range []float64{80, 110, 142, 250, 560, 910, 1210, 1450, 1900, 7600} {
			poles = append(poles, bridgePole{Hz: hz})
		}
		a := geometryField(48, modes, poles, geometryTransition, false)
		b := geometryField(96, modes, poles, geometryTransition, false)
		for j, p := range poles {
			var peak, diff float64
			for k := 25; k <= 101; k++ {
				w := a[k][j]
				if !(w > 0 && w <= 1) || p.Hz >= geometryTransition && w != 1 {
					t.Fatal(k, j, w)
				}
				peak = max(peak, w)
				diff = max(diff, math.Abs(w-b[k][j]))
			}
			t.Log(measured, p.Hz, diff)
			if peak != 1 || diff > .002 {
				t.Fatal("underresolved spatial projection", peak, diff)
			}
		}
	}
}

// An independent order of summation: propagate surface velocity from
// all the modes at each cell, then project its pressure at a receiver.
// A single mode has identical integrated energy in both interference arms.
func TestGeometryIntegration(t *testing.T) {
	modes := geometryModes(false)
	cells := geometryCells(24, modes)
	f := 116.
	w := 2 * math.Pi * f
	key := geometryLanding(61)
	h := geometryPressure(cells, modes, f)
	var byMode, byCell [2]complex128
	coeff := make([]complex128, len(modes))
	for j, m := range modes {
		wm := 2 * math.Pi * m.hz
		coeff[j] = complex(0, w*m.shape(key)/m.mass) / complex(wm*wm-w*w, 2*w*m.loss)
		for i := range byMode {
			byMode[i] += coeff[j] * h[j][i]
		}
	}
	for _, c := range cells {
		var v complex128
		for j, s := range c.shapes {
			v += complex(s, 0) * coeff[j]
		}
		for i, r := range c.distances {
			byCell[i] += v * complex(0, w*c.area/r) * cmplx.Exp(complex(0, -w*r/343))
		}
	}
	for i, z := range byMode {
		if !(cmplx.Abs(z-byCell[i]) < 1e-12*cmplx.Abs(z)) {
			t.Fatal(z, byCell[i])
		}
	}
	poles := []bridgePole{{Hz: 116}, {Hz: 220}}
	a := geometryField(16, modes[:1], poles, 200, false)
	b := geometryField(16, modes[:1], poles, 200, true)
	for k := 25; k <= 101; k++ {
		if math.Abs(a[k][0]-b[k][0]) > 1e-12 || a[k][1] != 1 || b[k][1] != 1 {
			t.Fatal(k)
		}
	}
}

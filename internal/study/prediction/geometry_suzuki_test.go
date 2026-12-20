package main

import (
	"math"
	"testing"
)

// Approximate the outline from Suzuki Fig. 4, with distances from the
// front and horizontal limits measured in metres. The grid in the
// figure gives the scale. The rounded rear corners are polygonal here.
func suzukiLimits(y float64) (float64, float64) {
	v := [][3]float64{{0, 0, 1.39}, {.21, 0, 1.39}, {.31, 0, 1.24}, {.51, 0, 1.03}, {.69, 0, .96}, {.91, 0, .90}, {1.03, 0, .82}, {1.13, .03, .78}, {1.18, .08, .71}, {1.22, .13, .60}, {1.24, .23, .43}}
	for i, q := range v[1:] {
		p := v[i]
		if y >= p[0] && y <= q[0] {
			f := (y - p[0]) / (q[0] - p[0])
			return p[1] + f*(q[1]-p[1]), p[2] + f*(q[2]-p[2])
		}
	}
	panic("outside soundboard")
}

// Use measured nodal counts, frequencies and loss factors, with sine
// lobes and uniform mass per area. The mixed rim mode near 85 Hz is
// represented only by its board component. Test omission separately.
func suzukiVelocity(n int, f float64, includeRim bool) (float64, float64) {
	modes := []struct {
		x, y     int
		hz, loss float64
	}{
		{1, 1, 49.7, .028}, {1, 2, 76.5, .022}, {1, 2, 85.3, .022}, {2, 1, 116.1, .026},
		{1, 3, 135.6, .020}, {2, 2, 161.1, .015}, {2, 3, 195.4, .022},
	}
	var cells []geometryPoint
	for j := range n {
		y := 1.24 * (float64(j) + .5) / float64(n)
		l, r := suzukiLimits(y)
		for i := range n {
			x := 1.39 * (float64(i) + .5) / float64(n)
			if x > l && x < r {
				cells = append(cells, geometryPoint{x, y})
			}
		}
	}
	v := make([]complex128, len(cells))
	for i, m := range modes {
		if !includeRim && i == 2 {
			continue
		}
		shape := func(p geometryPoint) float64 {
			l, r := suzukiLimits(p.y)
			return math.Sin(math.Pi*float64(m.x)*(p.x-l)/(r-l)) * math.Sin(math.Pi*float64(m.y)*p.y/1.24)
		}
		var mass float64
		for _, q := range cells {
			a := shape(q)
			mass += a * a
		}
		gain := complex(0, f*shape(geometryPoint{.62, .51})/mass) / complex(m.hz*m.hz-f*f, m.loss*f*m.hz)
		for i, q := range cells {
			v[i] += complex(shape(q), 0) * gain
		}
	}
	return geometryEfficiency(cells, v, 1.39*1.24/float64(n*n), f)
}

func TestGeometrySuzuki(t *testing.T) {
	for _, rim := range []bool{true, false} {
		t.Log("mixed mode included", rim)
		for _, hz := range []float64{107, 116, 128, 136, 147, 168, 192} {
			a, b := suzukiVelocity(24, hz, rim)
			c, d := suzukiVelocity(48, hz, rim)
			if !(c >= 0 && c <= 1 && d > 0 && math.Abs(c-a) < .02 && math.Abs(d-b) < .02) {
				t.Fatal(a, b, c, d)
			}
			t.Logf("%.0f Hz beta %.4f R %.4f", hz, c, d)
		}
	}
}

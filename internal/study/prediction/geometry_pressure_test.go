package main

import (
	"cmp"
	"math"
	"math/cmplx"
	"slices"
)

const geometryTransition = 1477.

func geometryWidth(y float64) float64 {
	return 1.36 - .66*max(0., y-.75)/.9
}

type geometryMode struct {
	m, n           int
	rank           float64
	hz, loss, mass float64
}

// Use the previous density and loss assumptions. Alternate tracked
// measured frequencies are for a strung and tuned concert grand in Plath,
// Fig. 6.8. The rest are the same approximate spectrum in both cases.
func geometryModes(measured bool) []geometryMode {
	modes := make([]geometryMode, 0, 24*24)
	for i := 1; i <= 24; i++ {
		for j := 1; j <= 24; j++ {
			x, y := float64(i)+.5, float64(j)+.5
			modes = append(modes, geometryMode{m: i, n: j, rank: 1.43*x*x + y*y/1.43})
		}
	}
	slices.SortStableFunc(modes, func(a, b geometryMode) int { return cmp.Compare(a.rank, b.rank) })
	base := mobilityPlates[1].board()
	modes = modes[:len(base.Modes)]
	for i, m := range base.Modes {
		modes[i].hz, modes[i].mass, modes[i].loss = m.Hz, m.Mass, m.Loss
	}
	if measured {
		for index, f := range []float64{76, 106, 149} {
			i := 2 * index
			modes[i].hz = f
			modes[i].loss = 2 * math.Pi * f * .012
		}
	}
	return modes
}

// Stretch lateral coordinates into the taper. In the zero-displacement
// boundary approximation the velocity vanishes around the entire edge.
func (m geometryMode) shape(p geometryPoint) float64 {
	return 2 * math.Sin(float64(m.m)*math.Pi*p.x/geometryWidth(p.y)) * math.Sin(float64(m.n)*math.Pi*p.y/1.65)
}

type geometryCell struct {
	distances [2]float64
	shapes    []float64
	area      float64
}

func geometryCells(n int, modes []geometryMode) []geometryCell {
	var cells []geometryCell
	geometrySurface(n, func(p geometryPoint) {
		c := geometryCell{distances: p.ranges(), area: 1.36 * 1.65 / float64(n*n), shapes: make([]float64, len(modes))}
		for j, m := range modes {
			c.shapes[j] = m.shape(p)
		}
		cells = append(cells, c)
	})
	return cells
}

// Rayleigh integral at both microphones, per unit velocity, omitting
// common density and 1/(2*pi). Positive exponential time convention.
func geometryPressure(cells []geometryCell, modes []geometryMode, hz float64) [][2]complex128 {
	omega := 2 * math.Pi * hz
	out := make([][2]complex128, len(modes))
	for _, c := range cells {
		for i, r := range c.distances {
			z := complex(0, omega*c.area/r) * cmplx.Rect(1, -omega*r/343)
			for j, s := range c.shapes {
				out[j][i] += complex(s, 0) * z
			}
		}
	}
	return out
}

func geometryEnergy(z complex128) float64 { return real(z)*real(z) + imag(z)*imag(z) }

// Propagate modal velocity per unit bridge force. Accumulate pressure
// energy over microphones and nearby frequencies before taking ratios.
func geometryField(n int, modes []geometryMode, poles []bridgePole, limit float64, incoherent bool) map[int][]float64 {
	cells := geometryCells(n, modes)
	gains := map[int][]float64{}
	shapes := map[int][]float64{}
	for k := 25; k <= 101; k++ {
		gains[k] = make([]float64, len(poles))
		for _, m := range modes {
			shapes[k] = append(shapes[k], m.shape(geometryLanding(k)))
		}
	}
	step := math.Log(8200./75) / 80
	for j, p := range poles {
		if p.Hz >= limit {
			for k := 25; k <= 101; k++ {
				gains[k][j] = 1
			}
			continue
		}
		for q := -4; q <= 4; q++ {
			f := p.Hz * math.Exp(step*float64(q)/4)
			h := geometryPressure(cells, modes, f)
			w := 2 * math.Pi * f
			for l, m := range modes {
				wm := 2 * math.Pi * m.hz
				v := complex(0, w/m.mass) / complex(wm*wm-w*w, 2*w*m.loss)
				for i := range h[l] {
					h[l][i] *= v
				}
			}
			for k := 25; k <= 101; k++ {
				if incoherent {
					// Preserve cancellation across cells of each mode but
					// remove interference between different mode responses.
					for l, s := range shapes[k] {
						gains[k][j] += s * s * (geometryEnergy(h[l][0]) + geometryEnergy(h[l][1]))
					}
					continue
				}
				var a, b complex128
				for l, s := range shapes[k] {
					a += complex(s, 0) * h[l][0]
					b += complex(s, 0) * h[l][1]
				}
				gains[k][j] += geometryEnergy(a) + geometryEnergy(b)
			}
		}
		var peak float64
		for k := 25; k <= 101; k++ {
			peak = max(peak, gains[k][j])
		}
		for k := 25; k <= 101; k++ {
			gains[k][j] = math.Sqrt(gains[k][j] / peak)
		}
	}
	return gains
}

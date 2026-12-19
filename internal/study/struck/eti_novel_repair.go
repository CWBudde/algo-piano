package struck

import (
	"cmp"

	"math/cmplx"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// One localized harmonic amplitude, indexed by a packed harmonic and time
// coordinate. Real and imaginary gains preserve phase across boundaries.
const etiRepairHop = sr / 40
const etiRepairFrames = 6*sr/etiRepairHop + 3

type etiRepairKnot struct {
	Index int
	X, Y  float64
}
type etiRepair struct {
	Pitch []float64
	Knots []etiRepairKnot
}

func (m etiRepair) render(base []float64) ([]float64, int, int) {
	y := slices.Clone(base)
	fundamental := etiHarmonicCarrier(m.Pitch)
	grid := etiNewHarmonicGrid(len(y), etiRepairHop, false)
	carrier := slices.Clone(fundamental)
	h := 1
	for _, k := range m.Knots {
		for h < 1+k.Index/etiRepairFrames {
			for i, z := range fundamental {
				carrier[i] *= z
			}
			h++
		}
		j := k.Index % etiRepairFrames
		for i := max(0, (j-3)*etiRepairHop); i < min(len(y), (j+1)*etiRepairHop); i++ {
			w := grid.weights[i][j-i/etiRepairHop]
			y[i] += w * (k.X*real(carrier[i]) - k.Y*imag(carrier[i]))
		}
	}
	return y, len(m.Pitch) + 3*len(m.Knots), len(y) * (1 + h)
}

// Rank each compact cubic basis by projected residual energy. Budget the
// knots globally, then jointly refine the surviving gains per harmonic.
func etiFitRepair(x, base []float64, key int) etiRepair {
	nominal := kit.PitchHz(key)
	m := etiRepair{Pitch: etiHarmonicPitch(x, nominal)}
	residual := kit.Sub(x, base)
	grid := etiNewHarmonicGrid(len(x), etiRepairHop, false)
	fundamental := etiHarmonicCarrier(m.Pitch)
	carrier := slices.Clone(fundamental)
	type peak struct {
		index int
		score float64
	}
	var peaks []peak
	nh := min(72, int(4200/nominal))
	var norm [etiRepairFrames]float64
	for i, w := range grid.weights {
		for k, v := range w {
			norm[i/etiRepairHop+k] += v * v
		}
	}
	for h := range nh {
		var coeff [etiRepairFrames]complex128
		for i, y := range residual {
			if h > 0 {
				carrier[i] *= fundamental[i]
			}
			z := complex(y, 0) * cmplx.Conj(carrier[i])
			for k, v := range grid.weights[i] {
				coeff[i/etiRepairHop+k] += complex(v, 0) * z
			}
		}
		for j, z := range coeff {
			score := real(z*cmplx.Conj(z)) / norm[j]
			if score > 1e-10 {
				peaks = append(peaks, peak{h*etiRepairFrames + j, score})
			}
		}
	}
	slices.SortFunc(peaks, func(a, b peak) int { return cmp.Compare(b.score, a.score) })
	peaks = peaks[:min(len(peaks), 2000)]
	slices.SortFunc(peaks, func(a, b peak) int { return cmp.Compare(a.index, b.index) })
	for _, p := range peaks {
		m.Knots = append(m.Knots, etiRepairKnot{Index: p.index})
	}
	copy(carrier, fundamental)
	for h, idx := 0, 0; h < nh; h++ {
		if h > 0 {
			for i, z := range fundamental {
				carrier[i] *= z
			}
		}
		first := idx
		for idx < len(m.Knots) && m.Knots[idx].Index/etiRepairFrames == h {
			idx++
		}
		for pass := range 6 {
			for r := first; r < idx; r++ {
				t := r
				if pass%2 != 0 {
					t = first + idx - 1 - r
				}
				k := &m.Knots[t]
				j := k.Index % etiRepairFrames
				lo, hi := max(0, (j-3)*etiRepairHop), min(len(x), (j+1)*etiRepairHop)
				var a, b, c, d, e float64
				for i := lo; i < hi; i++ {
					w := grid.weights[i][j-i/etiRepairHop]
					u, v := w*real(carrier[i]), -w*imag(carrier[i])
					a += u * u
					b += u * v
					c += v * v
					d += residual[i] * u
					e += residual[i] * v
				}
				det := a*c - b*b
				if det <= 1e-9*a*c {
					continue
				}
				u, v := (c*d-b*e)/det, (a*e-b*d)/det
				k.X += u
				k.Y += v
				for i := lo; i < hi; i++ {
					w := grid.weights[i][j-i/etiRepairHop]
					residual[i] -= w * (u*real(carrier[i]) - v*imag(carrier[i]))
				}
			}
		}
	}
	return m
}

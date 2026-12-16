package piano

import (
	"math"
	"math/cmplx"

	"github.com/cwbudde/algo-piano/internal/physicalfit"
)

// fitModalBoard removes the estimated single-key loading of the board from
// the hammer coefficients at construction. Each bank is private to the
// instrument. String poles, the passive junction and the renderer are unchanged.
func (sb *StringBank) fitModalBoard(params *Params) {
	sr := float64(sb.sampleRate)
	b := sb.board
	var poles [8]complex128
	for i, p := range b.pole {
		poles[i] = cmplx.Log(p) * complex(sr, 0)
	}
	var w modalBoardWork
	for n := sb.minNote; n <= sb.maxNote; n++ {
		w.fit(params.fit[n], sb.modalGroups[n], poles, b.weight[n]*sr, b.mobility/sr)
	}
}

type modalBoardWork struct {
	freq    []complex128
	weights []float64
	matrix  []complex128
	rhs     [][3]complex128
}

// For one key, y = hammer - A B y. A is the string admittance at
// the attachment point, B the board response. To reproduce the fitted y,
// project A B y onto the existing complex exponentials and add the resulting
// correction to each velocity layer. Use continuous-time pole pairs and
// the positive-frequency target. This approximates the discrete junction,
// most accurately for long-lived modes far below Nyquist.
func (w *modalBoardWork) fit(v *physicalfit.Note, g *ModalStringGroup, board [8]complex128, port, resistance float64) {
	count := len(v.Poles)
	if cap(w.freq) < count {
		w.freq = make([]complex128, count)
		w.weights = make([]float64, count)
		w.matrix = make([]complex128, count*count)
		w.rhs = make([][3]complex128, count)
	}
	freq := w.freq[:count]
	rhs := w.rhs[:count]
	clear(rhs)
	for i, a := range g.gains {
		for j := g.modeStart[i]; j < g.modeStart[i+1]; j++ {
			p := v.Poles[j]
			freq[j] = complex(-p.Rate, 2*math.Pi*p.Hz)
			ratio := port * float64(a*g.gain[j])
			w.weights[j] = ratio * ratio
		}
	}
	for i, f := range freq {
		// Evaluate the Laplace transform against each conjugate basis
		// function. A 0.5/s exponential window discounts very late tails.
		s := -cmplx.Conj(f) + .5
		var strings complex128
		response := complex(resistance, 0)
		for _, z := range board {
			response += 1/(s-z) + 1/(s-cmplx.Conj(z))
		}
		row := w.matrix[i*count : (i+1)*count]
		for j, q := range freq {
			h := 1 / (s - q)
			row[j] = h
			strings += complex(w.weights[j], 0) * (h + 1/(s-cmplx.Conj(q)))
			p := &v.Poles[j]
			for k := range p.X {
				rhs[i][k] += complex(p.X[k], p.Y[k]) * h
			}
		}
		// Relative ridge for poles with nearly identical frequencies and losses.
		row[i] *= 1.0001
		for k := range rhs[i] {
			rhs[i][k] *= strings * response
		}
	}
	// Eliminate only the upper triangle of the Hermitian positive
	// definite Gram matrix, sharing the solve across the three strikes.
	for i := range count {
		row := w.matrix[i*count : (i+1)*count]
		d := complex(1/real(row[i]), 0)
		for j := i + 1; j < count; j++ {
			c := cmplx.Conj(row[j]) * d
			next := w.matrix[j*count : (j+1)*count]
			for k := j; k < count; k++ {
				next[k] -= c * row[k]
			}
			for k := range 3 {
				rhs[j][k] -= c * rhs[i][k]
			}
		}
	}
	for i := count - 1; i >= 0; i-- {
		p := &v.Poles[i]
		row := w.matrix[i*count : (i+1)*count]
		for j := i + 1; j < count; j++ {
			for k := range 3 {
				rhs[i][k] -= row[j] * rhs[j][k]
			}
		}
		for k := range 3 {
			rhs[i][k] /= row[i]
			p.X[k] += real(rhs[i][k])
			p.Y[k] += imag(rhs[i][k])
		}
	}
}

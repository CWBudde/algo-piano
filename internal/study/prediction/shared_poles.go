package main

import (
	"fmt"
	"math"
	"math/cmplx"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// The last prefix window ends exactly at 200 ms. Future windows used
// to audit complex prediction start at or after that sample.
const (
	poleWindow = frames / 25
	poleHop    = frames / 200
	poleStart  = frames / 25
	poleCut    = frames / 5
)

type fundamentalPole struct{ offset, loss float64 }
type poleSet [3]fundamentalPole
type residues [3]complex128

func (p fundamentalPole) at(t float64) complex128 {
	return cmplx.Rect(math.Exp(-p.loss*t), 2*math.Pi*p.offset*t)
}

// Complex projection at the equal-tempered frequency. All time origins
// are relative to the centre of the first window (40 ms).
func baseband(x []float64, hz float64) []complex128 {
	w := kit.Hann(poleWindow)
	gain := 2 / kit.Sum(w)
	mixed := make([]complex128, len(x))
	for i, a := range x {
		mixed[i] = cmplx.Rect(a*gain, -2*math.Pi*hz*float64(i-poleStart)/frames)
	}
	var out []complex128
	for i := poleStart - poleWindow/2; i+poleWindow <= len(x); i += poleHop {
		var z complex128
		for j, a := range w {
			z += complex(a, 0) * mixed[i+j]
		}
		out = append(out, z)
	}
	energy := real(inner(out, out))
	kit.Assert(energy > 0 && !math.IsInf(energy, 0), "invalid fundamental band at %g Hz", hz)
	return out
}

func inner(a, b []complex128) complex128 {
	var sum complex128
	for i, x := range a {
		sum += cmplx.Conj(x) * b[i]
	}
	return sum
}

// Modified Gram-Schmidt. Solve the complex amplitudes independently
// for each strike, while sharing the same basis and equal strike weights.
func (p poleSet) project(signals [][]complex128) ([]residues, float64) {
	n := len(signals[0])
	var q [3][]complex128
	var r [3]residues
	for j, pole := range p {
		col := make([]complex128, n)
		step := pole.at(float64(poleHop) / frames)
		z := complex(1, 0)
		for i := range col {
			col[i] = z
			z *= step
		}
		for k := 0; k < j; k++ {
			r[k][j] = inner(q[k], col)
			for i := range col {
				col[i] -= r[k][j] * q[k][i]
			}
		}
		r[j][j] = complex(math.Sqrt(real(inner(col, col))), 0)
		if real(r[j][j]) < 1e-10 {
			return nil, math.Inf(1)
		}
		for i := range col {
			col[i] /= r[j][j]
		}
		q[j] = col
	}
	coeff := make([]residues, len(signals))
	var score float64
	for i, y := range signals {
		residual := slices.Clone(y)
		for j, col := range q {
			c := inner(col, y)
			coeff[i][j] = c
			for k := range residual {
				residual[k] -= c * col[k]
			}
		}
		score += real(inner(residual, residual)) / real(inner(y, y))
		for j := 2; j >= 0; j-- {
			for k := j + 1; k < 3; k++ {
				coeff[i][j] -= r[j][k] * coeff[i][k]
			}
			coeff[i][j] /= r[j][j]
		}
	}
	return coeff, score / float64(len(signals))
}

func sharedPoles(train [][]complex128) (poleSet, float64) {
	return fitPoleBand(train, nil)
}

// Find a coarse centre on the training signals, then minimize the
// residual after eliminating the linear amplitudes (variable projection).
// A non-nil exclusion masks offsets during both grid and local search.
func fitPoleBand(train [][]complex128, exclude func(float64) bool) (poleSet, float64) {
	bestPower, centre := -1., 0.
	for f := -30.; f <= 30; f += .25 {
		var power float64
		for _, y := range train {
			var z complex128
			for j, a := range y {
				z += a * cmplx.Rect(1, -2*math.Pi*f*float64(j*poleHop)/frames)
			}
			power += real(z*cmplx.Conj(z)) / real(inner(y, y))
		}
		if power > bestPower {
			bestPower, centre = power, f
		}
	}
	// Cover slow, medium and fast decays on each component independently.
	// Select the refined minimum by training residual alone.
	var best poleSet
	cost := math.Inf(1)
	rates := []float64{1, 4, 10}
	for _, x := range rates {
		for _, y := range rates {
			for _, z := range rates {
				p, e := refinePoles(train, centre, [3]float64{x, y, z}, exclude)
				if e < cost {
					best, cost = p, e
				}
			}
		}
	}
	return best, math.Sqrt(cost)
}

func refinePoles(train [][]complex128, centre float64, loss [3]float64, exclude func(float64) bool) (poleSet, float64) {
	var best poleSet
	cost := math.Inf(1)
	try := func(p poleSet) {
		for i, pole := range p {
			if exclude != nil && exclude(pole.offset) {
				return
			}
			if math.Abs(pole.offset-centre) > 10 || pole.loss < .1 || pole.loss > 20 || (i > 0 && pole.offset-p[i-1].offset < .25) {
				return
			}
		}
		if _, e := p.project(train); e < cost {
			best, cost = p, e
		}
	}
	for a := -7.; a <= 5; a++ {
		for b := a + 1; b <= 6; b++ {
			for c := b + 1; c <= 7; c++ {
				try(poleSet{{centre + a, loss[0]}, {centre + b, loss[1]}, {centre + c, loss[2]}})
			}
		}
	}
	for step := .5; step >= .0005; step /= 2 {
		for range 40 {
			start := cost
			for j := range best {
				seed := best
				for _, sign := range []float64{-1, 1} {
					next := seed
					next[j].offset += sign * step
					try(next)
					next = seed
					next[j].loss = min(20, max(.1, next[j].loss+sign*step*4))
					try(next)
				}
			}
			if cost == start {
				break
			}
		}
	}
	return best, cost
}

// The fitted amplitudes include the complex frequency response of
// the analysis window. Undo it before evaluating the real waveform.
func (p poleSet) waveform(hz float64, co residues) []float64 {
	w := kit.Hann(poleWindow)
	y := make([]float64, frames)
	for j, pole := range p {
		var response complex128
		for i, v := range w {
			response += complex(v, 0) * pole.at(float64(i-poleWindow/2)/frames)
		}
		a := co[j] * complex(kit.Sum(w), 0) / response
		pole.offset += hz
		for i := range y {
			y[i] += real(a * pole.at(float64(i-poleStart)/frames))
		}
	}
	return y
}

func (p poleSet) forecast(hz float64, prefix []float64) ([]float64, float64) {
	kit.Assert(len(prefix) == poleCut, "expected exactly 200 ms")
	coeff, e := p.project([][]complex128{baseband(prefix, hz)})
	return p.waveform(hz, coeff[0]), math.Sqrt(e)
}

// This lower bound uses the future signal only for evaluation. Projection
// onto the fixed span is unaffected by shifting the time origin.
func (p poleSet) audit(hz float64, src, pred []float64) (float64, float64) {
	const tail = (poleCut + poleWindow/2 - poleStart) / poleHop
	ref, y := baseband(src, hz)[tail:], baseband(pred, hz)[tail:]
	_, floor := p.project([][]complex128{ref})
	for i := range y {
		y[i] -= ref[i]
	}
	return math.Sqrt(real(inner(y, y)) / real(inner(ref, ref))), math.Sqrt(floor)
}

func runSharedPoles(dir, central string) {
	fmt.Println("midi,velocity,hz1,hz2,hz3,loss1,loss2,loss3,train,prefix,tail,projection_floor,frame,source_h1,predicted_h1")
	for _, key := range traceKeys("shared-poles") {
		takes := make([][]float64, len(grandGrid))
		hz := kit.PitchHz(key)
		for l := range grandGrid {
			_, mid, start := iowaStrike(iowaPath(dir, central, key, l), key, l)
			// Verify that the standard alignment can be reproduced without
			// using anything after the end of the prediction prefix.
			kit.Assert(max(0, globalfit.Onset(mid[:start+poleCut])-4)*96 == start, "onset mismatch MIDI %d layer %d", key, l)
			takes[l] = mid[start : start+frames]
		}
		for held, v := range grandGrid {
			_, train := splitGrid(takes, held, grandGrid)
			p, err := sharedPoles(kit.Map(train, func(x []float64) []complex128 { return baseband(x, hz) }))
			src := takes[held]
			y, prefix := p.forecast(hz, src[:poleCut:poleCut])
			tail, floor := p.audit(hz, src, y)
			recording, model := globalfit.FrameSpectra(src), globalfit.FrameSpectra(y)
			for i := 5; i < 22; i++ {
				fmt.Printf("%d,%d,%.6f,%.6f,%.6f,%.6f,%.6f,%.6f,%.8f,%.8f,%.8f,%.8f,%d,%.10g,%.10g\n", key, v,
					hz+p[0].offset, hz+p[1].offset, hz+p[2].offset, p[0].loss, p[1].loss, p[2].loss, err, prefix, tail, floor, i, decayBand(recording[i], hz+p[1].offset), decayBand(model[i], hz+p[1].offset))
			}
		}
	}
}

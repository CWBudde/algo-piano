// Package modalnoise reconstructs diffuse energy from fitted band envelopes.
package modalnoise

import (
	"math"
	"math/rand/v2"

	fft "github.com/cwbudde/algo-fft"
)

const Size = 2048

// Invert the floor boundaries used by fitNoise, including uneven bands.
func BandForBin(k, bands int) int { return ((k+1)*bands - 1) / (Size / 2) }

func radiation(knots []int, frames [][]float32, frame int, dst []float32) []float32 {
	if len(knots) == 0 {
		return frames[frame]
	}
	for i := 1; i < len(knots); i++ {
		if frame > knots[i] {
			continue
		}
		u := float64(frame-knots[i-1]) / float64(knots[i]-knots[i-1])
		for b, a := range frames[i-1] {
			dst[b] = float32(float64(a) * math.Pow(float64(frames[i][b])/float64(a), u))
		}
		return dst
	}
	return frames[len(frames)-1]
}

// Add synthesizes a seeded residual into y. Empty knots select dense frames.
func Add(y []float64, knots []int, frames [][]float32, noiseGain float64, seed uint64) error {
	if noiseGain == 0 || len(frames) == 0 {
		return nil
	}
	p, err := fft.NewPlanReal64(Size)
	if err != nil {
		return err
	}
	buf := make([]float64, Size)
	spec := make([]complex128, Size/2+1)
	rng := rand.New(rand.NewPCG(seed, 29))
	var win [Size]float64
	for j := range win {
		win[j] = math.Sin(math.Pi * float64(j) / Size)
	}
	scratch := make([]float32, len(frames[0]))
	for frame := 0; frame*(Size/2) < len(y)+Size/2; frame++ {
		levels := radiation(knots, frames, frame, scratch)
		for k := 1; k < Size/2; k++ {
			scale := float64(levels[BandForBin(k, len(levels))]) * noiseGain / math.Sqrt2
			spec[k] = complex(scale*rng.NormFloat64(), scale*rng.NormFloat64())
		}
		if err := p.Inverse(buf, spec); err != nil {
			return err
		}
		for j, x := range buf {
			i := (frame-1)*(Size/2) + j
			if i >= 0 && i < len(y) {
				y[i] += x * win[j]
			}
		}
	}
	return nil
}

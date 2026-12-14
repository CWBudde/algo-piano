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

// Synth reuses FFT scratch across sequential frames and voices.
type Synth struct {
	plan    *fft.PlanReal[float64, complex128]
	spec    [Size/2 + 1]complex128
	win     [Size]float64
	scratch [Size / 2]float32
}

func NewSynth() (*Synth, error) {
	p, err := fft.NewPlanReal64(Size)
	if err != nil {
		return nil, err
	}
	s := &Synth{plan: p}
	for j := range s.win {
		s.win[j] = math.Sin(math.Pi * float64(j) / Size)
	}
	return s, nil
}

// Frame writes a windowed frame for overlap-add at (frame-1)*Size/2.
// Optional low receives the same realization below the given bin.
func (s *Synth) Frame(dst, low []float64, cutoff int, rng *rand.Rand, knots []int, frames [][]float32, frame int, gain float64) error {
	levels := radiation(knots, frames, frame, s.scratch[:len(frames[0])])
	for k := 1; k < Size/2; k++ {
		scale := float64(levels[BandForBin(k, len(levels))]) * gain / math.Sqrt2
		s.spec[k] = complex(scale*rng.NormFloat64(), scale*rng.NormFloat64())
	}
	if err := s.inverse(dst); err != nil {
		return err
	}
	if low != nil {
		clear(s.spec[cutoff:])
		return s.inverse(low)
	}
	return nil
}

func (s *Synth) inverse(dst []float64) error {
	if err := s.plan.Inverse(dst, s.spec[:]); err != nil {
		return err
	}
	for j := range s.win {
		dst[j] *= s.win[j]
	}
	return nil
}

// Add synthesizes a seeded residual into y. Empty knots select dense frames.
func Add(y []float64, knots []int, frames [][]float32, noiseGain float64, seed uint64) error {
	if noiseGain == 0 || len(frames) == 0 {
		return nil
	}
	s, err := NewSynth()
	if err != nil {
		return err
	}
	buf := make([]float64, Size)
	rng := rand.New(rand.NewPCG(seed, 29))
	for frame := 0; frame*(Size/2) < len(y)+Size/2; frame++ {
		if err := s.Frame(buf, nil, 0, rng, knots, frames, frame, noiseGain); err != nil {
			return err
		}
		for j, x := range buf {
			i := (frame-1)*(Size/2) + j
			if i >= 0 && i < len(y) {
				y[i] += x
			}
		}
	}
	return nil
}

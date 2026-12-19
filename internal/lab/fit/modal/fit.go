// Package modal fits measured damped sinusoids jointly across recorded strikes.
// It applies the algo-dsp solver with the conventions shared by the struck
// instrument studies: 48 kHz recordings and a 16 ms onset.
package modal

import (
	"fmt"

	"github.com/cwbudde/algo-dsp/measure/modal"
)

const (
	sr     = 48000
	attack = .016
)

// Pole shares frequency and exponential decay rate (per second) across layers.
// Each layer starts with complex excitation X+iY.
type Pole = modal.Pole

// Options controls one joint fit.
type Options struct {
	Modes    int     // Number of poles.
	Passes   int     // Refinement sweeps after pursuit. Zero skips the final sweeps.
	Duration float64 // Seconds to fit, truncating or zero-padding each layer.
	MinHz    float64 // Zero selects the original 75 Hz search / 70 Hz refinement floors.
}

// Fit takes one mono 48 kHz recording per layer, starting at strike onset.
// It normalizes each layer to unit RMS over the first 200 ms, as in the study.
func Fit(layers [][]float64, opts Options) ([]Pole, error) {
	if opts.Duration == 0 {
		return nil, fmt.Errorf("invalid modal fit options %+v: no duration", opts)
	}
	return modal.Fit(layers, modal.Options{
		SampleRate: sr, Attack: attack,
		Modes: opts.Modes, Passes: opts.Passes, Duration: opts.Duration, MinHz: opts.MinHz,
	})
}

// Extend adds modes to an existing single-strike basis without moving
// its poles. Input amplitudes use Fit's opening-RMS convention. Callers
// can re-solve amplitudes across the whole basis after each expansion.
func Extend(x []float64, seed []Pole, count int, minHz float64) ([]Pole, error) {
	if !(minHz > 0) {
		return nil, fmt.Errorf("invalid basis extension above %g Hz", minHz)
	}
	return modal.Extend(x, seed, modal.Options{SampleRate: sr, Attack: attack, Modes: count, MinHz: minHz})
}

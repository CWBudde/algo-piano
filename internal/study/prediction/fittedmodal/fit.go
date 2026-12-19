// Package fittedmodal predicts a dry strike from three training velocities.
// This baseline uses the lab joint solver and the fitted piano's phase rule,
// without a shipped bank, hammer, bridge or body. The caller calibrates RMS.
package fittedmodal

import (
	"fmt"
	"math"
	"math/cmplx"

	"github.com/cwbudde/algo-piano/internal/lab/fit/modal"
	"github.com/cwbudde/algo-piano/internal/measured"
)

const rate = 48000

// Fit takes two-second mono takes at 48 kHz, in increasing velocity order.
// Fit only the scored first second with 144 modes and two final refinement
// sweeps. The 20 Hz floor includes A0. The output is one second at 48 kHz.
func Fit(key int, velocities []int, train [][]float64, target int) ([]float64, error) {
	if key < 21 || key > 108 || target < 1 || target > 127 || len(velocities) != 3 || len(train) != 3 {
		return nil, fmt.Errorf("expected a piano key, MIDI strike and three training layers")
	}
	for i, v := range velocities {
		if v < 1 || v > 127 || (i > 0 && v <= velocities[i-1]) || len(train[i]) != 2*rate {
			return nil, fmt.Errorf("invalid velocity grid or duration at layer %d", i)
		}
	}
	poles, err := modal.Fit(train, modal.Options{Modes: 144, Passes: 2, Duration: 1, MinHz: 20})
	if err != nil {
		return nil, err
	}
	return predict(key, velocities, poles, target), nil
}

func predict(key int, v []int, poles []modal.Pole, target int) []float64 {
	// Clamp out-of-range timbre. No waveform interpolation at the anchors.
	if target <= v[0] {
		return measured.RenderLayer(poles, 0, rate)
	}
	if target == v[1] {
		return measured.RenderLayer(poles, 1, rate)
	}
	if target >= v[2] {
		return measured.RenderLayer(poles, 2, rate)
	}
	j, outer := 0, 0
	if target > v[1] {
		j, outer = 1, 2
	}
	t := float64(target-v[j]) / float64(v[j+1]-v[j])
	width := int(math.Ceil(rate / (2 * 440 * math.Exp2(float64(key-69)/12))))
	x := measured.RenderLayer(poles, 1, rate/5)
	y := measured.RenderLayer(poles, outer, rate/5+width)
	delta := float64(bestLag(x, y, width)) / rate
	if outer == 0 {
		delta = -delta
	}
	// Rotate both endpoints toward a common phase, restoring the interpolated
	// timing. Equal-level weights since modal.Fit normalizes each take.
	blend := make([]modal.Pole, len(poles))
	for i, p := range poles {
		d := 2 * math.Pi * p.Hz * delta
		z := complex(p.X[j], p.Y[j])*cmplx.Rect(1-t, -t*d) + complex(p.X[j+1], p.Y[j+1])*cmplx.Rect(t, (1-t)*d)
		blend[i] = modal.Pole{Hz: p.Hz, Rate: p.Rate, X: []float64{real(z)}, Y: []float64{imag(z)}}
	}
	return measured.RenderLayer(blend, 0, rate)
}

// Compare the first 200 ms to the middle anchor over one nominal period.
func bestLag(x, y []float64, width int) int {
	lag, best := 0, math.Inf(-1)
	for k := -width; k <= width; k++ {
		var xx, xy, yy float64
		for i := width; i < len(x); i++ {
			a, b := x[i], y[i+k]
			xx += a * a
			xy += a * b
			yy += b * b
		}
		if score := xy / math.Sqrt(xx*yy); score > best {
			lag, best = k, score
		}
	}
	return lag
}

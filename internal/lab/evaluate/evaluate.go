// Package evaluate measures a dry 48 kHz mono strike using the struck study windows.
package evaluate

import (
	"fmt"
	"math"
	"math/cmplx"

	"github.com/cwbudde/algo-dsp/dsp/window"
	stats "github.com/cwbudde/algo-dsp/stats/time"
	fft "github.com/cwbudde/algo-fft"
)

const rate = 48000

// Errors reports magnitudes, with unavailable tail windows encoded as null.
type Errors struct {
	Spectral float64  `json:"spectral_pct"`
	Attack   float64  `json:"attack_db"`
	Tail     *float64 `json:"tail_db"`
	Late     *float64 `json:"late_db"`
	Upper    float64  `json:"upper_db"`
}

func db(x float64) float64 { return 20 * math.Log10(max(x, 1e-10)) }

// Compare level-matches the first 200 ms, without altering the inputs.
func Compare(ref, got []float64) (Errors, error) {
	n := min(len(ref), len(got), 10*rate)
	if n < rate/5 {
		return Errors{}, fmt.Errorf("need at least 200 ms of audio")
	}
	normalize := func(input []float64) ([]float64, error) {
		scale := stats.RMS(input[:rate/5])
		if !(scale > 0) || math.IsInf(scale, 0) {
			return nil, fmt.Errorf("invalid attack level")
		}
		x := make([]float64, n)
		for i, s := range input[:n] {
			x[i] = s / scale
		}
		return x, nil
	}
	x, err := normalize(ref)
	if err != nil {
		return Errors{}, err
	}
	y, err := normalize(got)
	if err != nil {
		return Errors{}, err
	}
	tail := func(start, end int) *float64 {
		end = min(n, end)
		if end-start < rate/2 {
			return nil
		}
		a := stats.RMS(x[start:end])
		if db(a) < -60 {
			return nil
		}
		v := math.Abs(db(stats.RMS(y[start:end]) / a))
		return &v
	}
	result := Errors{Attack: math.Abs(db(stats.RMS(y[:rate/20]) / stats.RMS(x[:rate/20]))), Tail: tail(7*rate/2, 6*rate), Late: tail(6*rate, 10*rate)}
	stop := min(n, 6*rate)
	var power, diff float64
	err = frames(x[:stop], y[:stop], 2048, func(_ int, a, b float64) {
		power += a * a
		diff += (a - b) * (a - b)
	})
	if err != nil {
		return Errors{}, err
	}
	if !(power > 0) {
		return Errors{}, fmt.Errorf("empty spectrum")
	}
	result.Spectral = 100 * math.Sqrt(diff/power)
	var allX, allY, hiX, hiY float64
	err = frames(x[:4800], y[:4800], 4800, func(i int, a, b float64) {
		allX += a * a
		allY += b * b
		if i >= 100 {
			hiX += a * a
			hiY += b * b
		}
	})
	if err != nil {
		return Errors{}, err
	}
	if !(allX > 0 && allY > 0) {
		return Errors{}, fmt.Errorf("empty attack spectrum")
	}
	result.Upper = math.Abs(10 * math.Log10(max(1e-12, hiX/allX)/max(1e-12, hiY/allY)))
	return result, nil
}

// Stream pairs of Hann-windowed magnitude spectra with 50 percent overlap.
func frames(x, y []float64, n int, bin func(int, float64, float64)) error {
	plan, err := fft.NewPlanReal64(n)
	if err != nil {
		return err
	}
	hann := window.Generate(window.TypeHann, n)
	a, b := make([]complex128, n/2+1), make([]complex128, n/2+1)
	buf := make([]float64, n)
	transform := func(z []float64, dst []complex128) error {
		for i, w := range hann {
			buf[i] = w * z[i]
		}
		return plan.Forward(dst, buf)
	}
	for start := 0; start+n <= len(x); start += n / 2 {
		if err := transform(x[start:], a); err != nil {
			return err
		}
		if err := transform(y[start:], b); err != nil {
			return err
		}
		for i := range a {
			bin(i, cmplx.Abs(a[i]), cmplx.Abs(b[i]))
		}
	}
	return nil
}

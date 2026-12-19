package piano_test

import (
	"math"
	"math/cmplx"
	"testing"

	algofft "github.com/cwbudde/algo-fft"
	"github.com/cwbudde/algo-piano/piano"
	"github.com/cwbudde/algo-piano/preset"
)

// C4 reference levels from pianolab diagnose spectral-compare at 48 kHz, in dB of
// unnormalised Hann-windowed FFT magnitude. Keep these here so CI can
// enforce the measured decay even without the untracked reference WAV.
func TestC4UpperBandRetention(t *testing.T) {
	const rate, size = 48000, 4096
	params, err := preset.LoadJSON("../assets/presets/fitted-c4-mayfly.json")
	if err != nil {
		t.Fatal(err)
	}
	p := piano.NewPiano(rate, 16, params)
	p.NoteOn(60, 118)
	mono := make([]float64, 2*rate)
	for pos := 0; pos < len(mono); pos += 128 {
		stereo := p.Process(128)
		for i := range 128 {
			mono[pos+i] = float64(stereo[2*i]+stereo[2*i+1]) / 2
		}
	}
	plan, err := algofft.NewPlanReal64(size)
	if err != nil {
		t.Fatal(err)
	}
	frame := make([]float64, size)
	spec := make([]complex128, size/2+1)
	for _, window := range []struct {
		start, end int
		want       [3]float64
	}{
		{rate / 10, rate / 2, [3]float64{-25, -51, -55}},
		{rate / 2, rate * 2, [3]float64{-42, -56, -55}},
	} {
		mag := make([]float64, len(spec))
		count := 0
		for pos := window.start; pos+size <= window.end; pos += size / 2 {
			for i := range frame {
				frame[i] = mono[pos+i] * (0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/size))
			}
			if err := plan.Forward(spec, frame); err != nil {
				t.Fatal(err)
			}
			for k, z := range spec {
				mag[k] += cmplx.Abs(z)
			}
			count++
		}
		edges := [...]int{3000, 6000, 12000, 20000}
		for i, want := range window.want {
			bins := mag[edges[i]*size/rate : edges[i+1]*size/rate+1]
			var power float64
			for _, m := range bins {
				power += m * m
			}
			got := 10 * math.Log10(power/float64(len(bins)*count*count))
			if !(math.Abs(got-want) < 8) {
				t.Errorf("at %.1f s, %d–%d Hz = %.1f dB, want within 8 dB of %.1f", float64(window.start)/rate, edges[i], edges[i+1], got, want)
			}
		}
	}
}

// Package audio reads stereo Iowa notes for the treble studies.
package audio

import (
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// TrebleAudio decodes a stereo take at 48 kHz, optionally applying the two high-pass sections.
func TrebleAudio(path string, filtered bool) [2][]float64 {
	args := []string{"-threads", "1", "-filter_threads", "1", "-i", path}
	if filtered {
		args = append(args, "-af", "highpass=f=155,highpass=f=155")
	}
	return Stereo(kit.Float32s(kit.FFmpeg(nil, append(args, "-ar", "48000", "-ac", "2", "-f", "f32le", "-")...)))
}

// Stereo splits interleaved audio into left and right channels.
func Stereo(x []float64) (out [2][]float64) {
	kit.Assert(len(x)%2 == 0, "odd interleaved length")
	for j := range out {
		out[j] = make([]float64, len(x)/2)
		for i := range out[j] {
			out[j][i] = x[2*i+j]
		}
	}
	return
}

// TrebleStart detects the first sustained mono attack with 8 ms pre-roll.
func TrebleStart(x [2][]float64) int {
	kit.Assert(min(len(x[0]), len(x[1])) >= 96000, "short stereo recording")
	return Onset(kit.Scaled(kit.Added(x[0][:96000], x[1][:96000]), .5))
}

// Onset requires three consecutive 2 ms blocks above the relative threshold.
func Onset(x []float64) int {
	kit.Assert(len(x) >= 96000, "short mono recording")
	e := make([]float64, 1000)
	for i := range e {
		e[i] = kit.Power(x[96*i : 96*(i+1)])
	}
	threshold := .23 * .23 * slices.Max(e)
	for i := 0; i+2 < len(e); i++ {
		if min(e[i], e[i+1], e[i+2]) >= threshold {
			return 96 * max(0, i-4)
		}
	}
	kit.Assert(false, "no attack in first two seconds")
	return 0
}

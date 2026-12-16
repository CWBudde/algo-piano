package dataset

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/cwbudde/algo-piano/internal/fitcommon"
)

const rate = 48000

// Recording accepts prepared strikes or applies the struck study onset trim
// and PCM16 scaling. The solver handles its own duration and RMS normalization.
func Recording(path string, prepared bool) ([]float64, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("expected a recording file: %s", path)
	}
	var x []float64
	if strings.EqualFold(filepath.Ext(path), ".wav") {
		samples, sr, err := fitcommon.ReadWAVMono(path)
		if err != nil {
			return nil, err
		}
		if sr <= 0 || len(samples) == 0 {
			return nil, fmt.Errorf("invalid WAV: %s", path)
		}
		x, err = fitcommon.ResampleIfNeeded(samples, sr, rate)
		if err != nil {
			return nil, err
		}
	} else {
		abs, err := filepath.Abs(path)
		if err != nil {
			return nil, err
		}
		raw, err := exec.Command("ffmpeg", "-v", "error", "-nostdin", "-i", abs, "-ac", "1", "-ar", "48000", "-f", "f32le", "-").Output()
		if err != nil {
			return nil, fmt.Errorf("decoding %s with ffmpeg: %w", path, err)
		}
		x = make([]float64, len(raw)/4)
		for i := range x {
			x[i] = float64(math.Float32frombits(binary.LittleEndian.Uint32(raw[4*i:])))
		}
	}
	var peak float64
	for _, s := range x {
		peak = max(peak, math.Abs(s))
	}
	if !(peak > 0) || math.IsInf(peak, 0) {
		return nil, fmt.Errorf("silent or non-finite recording: %s", path)
	}
	if !prepared {
		for i, s := range x {
			if math.Abs(s) > .02*peak {
				x = x[max(0, i-48):]
				break
			}
		}
		for i, s := range x {
			x[i] = math.RoundToEven(s / peak * 32000)
		}
	}
	return x, nil
}

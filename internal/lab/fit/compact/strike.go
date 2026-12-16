package compact

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/cwbudde/algo-piano/internal/fitcommon"
)

// LoadStrike adapts one exported Compact voice for the 48 kHz comparison
// pipeline. A single measured dynamic retains its original timbre at any
// velocity. The comparison normalizes each strike independently.
func LoadStrike(path string) (func(int, float64, int) ([]float64, error), error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var v voice
	if err = json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	if !v.valid() {
		return nil, fmt.Errorf("invalid Compact voice %s", path)
	}
	return func(key int, _ float64, frames int) ([]float64, error) {
		raw := v.render(key, v.Gain, v.Seed)
		x, err := fitcommon.ResampleIfNeeded(raw, v.Rate, 48000)
		if err != nil {
			return nil, err
		}
		y := make([]float64, frames)
		copy(y, x)
		return y, nil
	}, nil
}

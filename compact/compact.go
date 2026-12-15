// Package compact plays full-range fitted harmonic and diffuse piano voices.
package compact

import (
	"embed"
	"fmt"
	"sync"

	"github.com/cwbudde/algo-piano/internal/compact"
)

//go:embed banks/*.json.gz
var files embed.FS

func loader(name string) func() *compact.FullBank {
	return sync.OnceValue(func() *compact.FullBank {
		data, err := files.ReadFile("banks/" + name + ".json.gz")
		if err != nil {
			panic(err)
		}
		return compact.DecodeFull(data, name)
	})
}

var banks = map[string]func() *compact.FullBank{
	"steinway":     loader("steinway"),
	"salamander":   loader("salamander"),
	"kawai-grand":  loader("kawai-grand"),
	"meta-upright": loader("meta-upright"),
	"yamaha-c3":    loader("yamaha-c3"),
}

// Engine renders interleaved stereo from MIDI notes 21–108.
type Engine = compact.Engine

// New loads one instrument. Call it outside the audio thread.
func New(rate int, sound string) (*Engine, error) {
	load, ok := banks[sound]
	if !ok || rate < 32000 {
		return nil, fmt.Errorf("invalid Compact sound %q or rate %d", sound, rate)
	}
	return load().New(rate), nil
}

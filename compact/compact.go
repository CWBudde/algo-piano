// Package compact plays full-range fitted harmonic and diffuse piano voices.
package compact

import (
	"fmt"
	"sync"

	"github.com/cwbudde/algo-piano/internal/compact"
)

func loader(name string) func() (*compact.NativeBank, error) {
	return sync.OnceValues(func() (*compact.NativeBank, error) {
		middle, err := readBank(name, false)
		if err != nil {
			return nil, err
		}
		var outer []byte
		if name != "rhodes" {
			outer, err = readBank(name, true)
			if err != nil {
				return nil, err
			}
		}
		return compact.DecodeNative(name, middle, outer)
	})
}

var banks = map[string]func() (*compact.NativeBank, error){
	"rhodes":       loader("rhodes"),
	"steinway":     loader("steinway"),
	"salamander":   loader("salamander"),
	"kawai-grand":  loader("kawai-grand"),
	"meta-upright": loader("meta-upright"),
	"yamaha-c3":    loader("yamaha-c3"),
}

// Engine renders interleaved stereo from MIDI notes 21–108, or 48–83 for Rhodes.
type Engine = compact.Engine

// New loads one instrument. Call it outside the audio thread.
func New(rate int, sound string) (*Engine, error) {
	load, ok := banks[sound]
	if !ok || rate < 32000 {
		return nil, fmt.Errorf("invalid Compact sound %q or rate %d", sound, rate)
	}
	bank, err := load()
	if err != nil {
		return nil, err
	}
	return bank.New(rate), nil
}

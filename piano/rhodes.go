//go:build !js && !wasip1

package piano

import (
	"fmt"
	"sync"

	"github.com/cwbudde/algo-piano/internal/measured"
	"github.com/cwbudde/algo-piano/internal/rhodes"
)

// ModalRhodes is the measured Mark I with continuous sustain and stereo rendering.
type ModalRhodes = measured.Live

var modalRhodesBank = sync.OnceValues(func() (*measured.Bank, error) {
	data, err := readRhodes()
	if err != nil {
		return nil, err
	}
	return measured.DecodeBank(data)
})

// ModalRhodesSettings adds the mode count, bark curve and treble loss.
type ModalRhodesSettings = rhodes.Modal

// NewModalRhodes plays the measured Mark I zones on MIDI keys 21–108.
func NewModalRhodes(rate int, settings ModalRhodesSettings) (*ModalRhodes, error) {
	if rate < 32000 {
		return nil, fmt.Errorf("Rhodes requires at least 32 kHz")
	}
	bank, err := modalRhodesBank()
	if err != nil {
		return nil, err
	}
	return measured.NewConfiguredRhodes(bank, rate, settings)
}

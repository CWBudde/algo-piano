// Package rhodes defines the controls shared by the fitted Mark I voices.
package rhodes

import (
	"encoding/json"
	"fmt"
	"math"
)

// Settings scale the measured envelopes. BarkDB adjusts the upper partials
// of the hardest layer, independently of the modal interpolation curve.
type Settings struct {
	Attack  float64 `json:"tine_attack"`
	Decay   float64 `json:"tine_decay"`
	Release float64 `json:"tine_release"`
	BarkDB  float64 `json:"bark_db"`
}

func Defaults() Settings { return Settings{Attack: 1, Decay: 1, Release: 1} }

func (s Settings) Validate() error {
	if !(s.Attack >= .25 && s.Attack <= 3 && s.Decay >= .25 && s.Decay <= 3 &&
		s.Release >= .25 && s.Release <= 3 && math.Abs(s.BarkDB) <= 12) {
		return fmt.Errorf("invalid Rhodes envelope or bark")
	}
	return nil
}

// Modal adds controls specific to the measured oscillator bank.
type Modal struct {
	Settings
	Modes  int     `json:"modal_modes"`
	Curve  float64 `json:"bark_curve"`
	Treble float64 `json:"tine_treble_loss"`
}

func ParseModal(raw string, curve float64) (Modal, error) {
	s := Modal{Settings: Defaults(), Modes: 144, Curve: curve, Treble: 1}
	if raw != "" {
		if err := json.Unmarshal([]byte(raw), &s); err != nil {
			return s, err
		}
	}
	return s, s.Validate()
}

func (s Modal) Validate() error {
	if !(s.Modes >= 24 && s.Modes <= 144 && s.Curve >= 0 && s.Curve <= 1 && s.Treble >= .25 && s.Treble <= 3) {
		return fmt.Errorf("invalid Rhodes modal settings")
	}
	return s.Settings.Validate()
}

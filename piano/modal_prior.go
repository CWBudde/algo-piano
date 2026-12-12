package piano

import (
	"fmt"
	"math"
)

// ModalPrior expresses offsets in log2 units from the global modal settings.
// A positive residual makes one note darker by increasing the gain exponent
// and shortening both its held and released decay. Zero offsets are neutral.
type ModalPrior struct {
	Bass     ModalRegister   `json:"bass"`
	Middle   ModalRegister   `json:"middle"`
	Treble   ModalRegister   `json:"treble"`
	Residual map[int]float32 `json:"residual,omitempty"`
}

// ModalRegister shares two adjustments across a section of the keyboard.
type ModalRegister struct {
	GainExponent float32 `json:"gain_exponent_log2"`
	Loss         float32 `json:"loss_log2"`
}

// Register returns the shared coefficients for a note, with breaks at C3 and C5.
func (p *ModalPrior) Register(note int) *ModalRegister {
	switch {
	case note < 48:
		return &p.Bass
	case note < 72:
		return &p.Middle
	default:
		return &p.Treble
	}
}

// Validate bounds the register multipliers to [0.5, 2] and the finer
// note corrections to a quarter octave of the parameter scale.
func (p *ModalPrior) Validate() error {
	for _, r := range []ModalRegister{p.Bass, p.Middle, p.Treble} {
		if !(math.Abs(float64(r.GainExponent)) <= 1 && math.Abs(float64(r.Loss)) <= 1) {
			return fmt.Errorf("modal_prior register offsets must be in [-1,1]")
		}
	}
	for n, v := range p.Residual {
		if n < 0 || n > 127 || !(math.Abs(float64(v)) <= .25) {
			return fmt.Errorf("invalid modal_prior residual %g at MIDI %d", v, n)
		}
	}
	return nil
}

func (p *ModalPrior) scales(note int) (gain, loss float32) {
	r := p.Register(note)
	d := p.Residual[note]
	return float32(math.Exp2(float64(r.GainExponent + d))), float32(math.Exp2(float64(r.Loss + d)))
}

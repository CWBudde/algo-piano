package piano

import (
	"slices"
	"testing"
)

func TestModalPriorRegisterAndResidual(t *testing.T) {
	p := NewDefaultParams()
	reference := newModalStringGroup(48000, 60, p)
	p.ModalPrior = &ModalPrior{}
	neutral := newModalStringGroup(48000, 60, p)
	if !slices.Equal(reference.gain, neutral.gain) || !slices.Equal(reference.decayUndamped, neutral.decayUndamped) || !slices.Equal(reference.decayDamped, neutral.decayDamped) {
		t.Fatal("neutral prior changed modal coefficients")
	}
	p.ModalPrior.Middle = ModalRegister{GainExponent: .5, Loss: .5}
	p.ModalPrior.Residual = map[int]float32{60: -.25}
	for _, n := range []int{47, 48, 59, 60, 71, 72} {
		g := newModalStringGroup(48000, n, p)
		switch {
		case n == 47 || n == 72:
			if g.gainExp != reference.gainExp || g.undampedK != reference.undampedK || g.dampedK != reference.dampedK {
				t.Errorf("prior leaked into MIDI %d", n)
			}
		case n == 60:
			if !(g.gain[1] < reference.gain[1] && g.gain[1] > newModalStringGroup(48000, 59, p).gain[1] && g.decayUndamped[1] < reference.decayUndamped[1] && g.decayDamped[1] < reference.decayDamped[1]) {
				t.Fatal("per-note offset did not narrow the shared adjustment")
			}
		default:
			if !(g.gainExp > reference.gainExp && g.undampedK > reference.undampedK && g.dampedK > reference.dampedK) {
				t.Errorf("missing register adjustment at MIDI %d", n)
			}
		}
	}
}

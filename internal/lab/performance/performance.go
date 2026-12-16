// Package performance renders isolated strikes and the full-keyboard Prelude
// as dry, interleaved stereo at 48 kHz.
package performance

import (
	"fmt"
	"io"
	"math"

	"github.com/cwbudde/algo-piano/compact"
	"github.com/cwbudde/algo-piano/dynamics"
	"github.com/cwbudde/algo-piano/internal/physicalfit"
	"github.com/cwbudde/algo-piano/piano"
)

const sr = 48000
const frames = 40 * sr

// Instrument owns playback state. Use a separate instance per concurrent render.
type Instrument struct {
	Name, Credit string
	bank         *Bank
	native       player
}

type player interface {
	SetDynamics(dynamics.Settings) error
	NoteOn(int, int)
	NoteOff(int)
	Reset()
	SetSustainPedal(bool)
	ProcessInto([]float32)
}

// SetDynamics applies a velocity response to future fitted piano strikes.
func (inst *Instrument) SetDynamics(s dynamics.Settings) error {
	if inst.native == nil {
		return fmt.Errorf("dynamics settings require a fitted acoustic piano")
	}
	return inst.native.SetDynamics(s)
}

type compactPlayer struct{ *compact.Engine }

func (c compactPlayer) SetSustainPedal(down bool) {
	if down {
		c.Sustain(1)
	} else {
		c.Sustain(0)
	}
}
func (c compactPlayer) ProcessInto(dst []float32) { c.Render(dst) }

var sounds = map[string]struct{ name, credit string }{
	"steinway":     {"Steinway B", "University of Iowa Musical Instrument Samples, Lawrence Fritts"},
	"salamander":   {"Yamaha C5", "Salamander Grand Piano, Alexander Holm (CC BY 3.0) https://github.com/sfzinstruments/SalamanderGrandPiano"},
	"yamaha-c3":    {"Yamaha C3", "Headroom Piano, Bengt Nilsson (CC BY 4.0) https://github.com/sfzinstruments/BengtNilsson.HeadroomPiano"},
	"kawai-grand":  {"Kawai Grand", "Versilian Community Sample Library (CC0) https://github.com/sgossner/VCSL"},
	"meta-upright": {"Meta Upright", "Meta Piano (CC0) https://github.com/facebookincubator/Meta-open-sound"},
}

// IsPiano reports whether sound identifies a built-in acoustic piano.
func IsPiano(sound string) bool { _, ok := sounds[sound]; return ok }

// New loads either a gzip measured bank or a named full-range acoustic piano.
func New(sound, model string, bank []byte) (*Instrument, error) {
	if model == "measured" {
		b, err := DecodeBank(bank)
		if err != nil {
			return nil, fmt.Errorf("measured bank: %w", err)
		}
		name := b.Name
		if name == "" {
			name = sound
		}
		return &Instrument{Name: name, Credit: b.Credit, bank: b}, nil
	}
	if len(bank) > 0 {
		return nil, fmt.Errorf("external banks require model measured")
	}
	meta, ok := sounds[sound]
	if !ok {
		return nil, fmt.Errorf("unknown acoustic piano %q", sound)
	}
	inst := &Instrument{Name: meta.name, Credit: meta.credit}
	switch model {
	case "compact":
		e, err := compact.New(sr, sound)
		if err != nil {
			return nil, err
		}
		inst.native = compactPlayer{e}
	case "modal", "dwg":
		p := piano.NewDefaultParams()
		p.MinNote, p.MaxNote = 21, 108
		p.StringModel = piano.StringModel(model)
		p.RoomWetMix = 0
		p.Limiter.Enabled = false
		p.ModalGainExponent = .5
		p.ResonanceEnabled = true
		p.ResonanceGain = .00003
		p.UnisonCrossfeed, p.BridgeCoupling = .0001, .004
		if model == "modal" {
			p.UnisonCrossfeed, p.BridgeCoupling = .000002, .000002
		}
		for n := p.MinNote; n <= p.MaxNote; n++ {
			p.PerNote[n] = &piano.NoteParams{StrikePosition: .119}
		}
		e, err := piano.NewFittedPianoWithSound(sr, 32, p, physicalfit.Modes, sound)
		if err != nil {
			return nil, err
		}
		inst.native = e
	default:
		return nil, fmt.Errorf("unknown model %q", model)
	}
	return inst, nil
}

// Prelude takes frame, MIDI key (-1 for sustain) and velocity triples.
func (inst *Instrument) Prelude(r io.Reader) ([]float32, error) {
	seq, err := score(r)
	if err != nil {
		return nil, err
	}
	return inst.play(seq, frames)
}

// Note holds one key for the full requested duration, up to 40 seconds.
func (inst *Instrument) Note(key, velocity int, seconds float64) ([]float32, error) {
	if key < 21 || key > 108 || velocity < 1 || velocity > 127 || !(seconds >= 1./sr && seconds <= 40) {
		return nil, fmt.Errorf("expected key 21–108, velocity 1–127 and duration 1 frame to 40 seconds")
	}
	length := int(math.Round(seconds * sr))
	return inst.play(&sequence{events: []event{{0, key, velocity}}, notes: []note{{0, key, velocity, length}}}, length)
}

func (inst *Instrument) play(seq *sequence, length int) ([]float32, error) {
	if inst.bank != nil {
		return mix(inst.bank, seq.notes, length)
	}
	p := inst.native
	p.Reset()
	p.SetSustainPedal(false)
	audio := make([]float32, 2*length)
	pos := 0
	advance := func(to int) {
		for pos < to {
			next := min(to, pos+128)
			p.ProcessInto(audio[2*pos : 2*next])
			pos = next
		}
	}
	for _, e := range seq.events {
		advance(e.frame)
		switch {
		case e.key == -1:
			p.SetSustainPedal(e.velocity > 0)
		case e.velocity == 0:
			p.NoteOff(e.key)
		default:
			p.NoteOn(e.key, e.velocity)
		}
	}
	advance(length)
	return audio, nil
}

// Package webvoice configures the measured physical voices.
package webvoice

import (
	"encoding/json"
	"fmt"

	"github.com/cwbudde/algo-piano/assets"
	"github.com/cwbudde/algo-piano/internal/compact"
	"github.com/cwbudde/algo-piano/internal/physicalfit"
	"github.com/cwbudde/algo-piano/internal/rhodes"
	"github.com/cwbudde/algo-piano/piano"
	"github.com/cwbudde/algo-piano/preset"
)

type controls struct {
	preset.File
	rhodes.Settings
	Modes int `json:"modal_modes"`
}

func profile(model string) (controls, error) {
	p := piano.NewDefaultParams()
	p.UnisonCrossfeed = .0001
	p.BridgeCoupling = .004
	switch model {
	case "modal":
		p.UnisonCrossfeed = .000002
		p.BridgeCoupling = .000002
	case "dwg":
	default:
		return controls{}, fmt.Errorf("unknown model %q", model)
	}
	p.ModalGainExponent = .5
	p.ResonanceGain = .00003
	p.RoomWetMix = 0
	return controls{Settings: rhodes.Defaults(), Modes: physicalfit.Modes, File: preset.File{
		StringModel: &model, OutputGain: &p.OutputGain,
		BodyDryMix: &p.BodyDryMix, BodyIRGain: &p.BodyIRGain, RoomWetMix: &p.RoomWetMix, RoomGain: &p.RoomGain,
		HammerStiffnessScale: &p.HammerStiffnessScale, HammerExponentScale: &p.HammerExponentScale,
		HammerDampingScale: &p.HammerDampingScale, HammerInitialVelocityScale: &p.HammerInitialVelocityScale,
		HammerContactTimeScale: &p.HammerContactTimeScale, HighFreqDamping: &p.HighFreqDamping,
		UnisonDetuneScale: &p.UnisonDetuneScale, UnisonCrossfeed: &p.UnisonCrossfeed,
		BridgeCoupling: &p.BridgeCoupling, CouplingAmount: &p.CouplingAmount, ResonanceGain: &p.ResonanceGain,
		AttackNoiseLevel: &p.AttackNoiseLevel, AttackNoiseDurationMs: &p.AttackNoiseDurationMs, AttackNoiseColor: &p.AttackNoiseColor,
		ModalGainExponent: &p.ModalGainExponent, ModalExcitation: &p.ModalExcitation,
		ModalUndampedLoss: &p.ModalUndampedLoss, ModalDampedLoss: &p.ModalDampedLoss,
	}}, nil
}

func Defaults(model string) (string, error) {
	f, err := profile(model)
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(f)
	return string(data), err
}

func New(rate int, model, sound, overrides string) (*piano.Piano, error) {
	return NewWithBridge(rate, model, sound, overrides, piano.BridgeParallel)
}

// NewWithBridge selects an experimental fitted bridge at construction.
func NewWithBridge(rate int, model, sound, overrides string, bridge piano.BridgeMode) (*piano.Piano, error) {
	f, err := profile(model)
	if err != nil {
		return nil, err
	}
	if overrides != "" {
		var values map[string]float64
		if err = json.Unmarshal([]byte(overrides), &values); err != nil {
			return nil, err
		}
		if err = json.Unmarshal([]byte(overrides), &f); err != nil {
			return nil, err
		}
	}
	p := piano.NewDefaultParams()
	if err = preset.ApplyFile(p, &f.File); err != nil {
		return nil, err
	}
	p.MinNote, p.MaxNote = compact.MinNote, compact.MaxNote
	p.ResonanceEnabled = true
	p.BridgeMode = bridge
	if sound == "rhodes" {
		p.Rhodes = &f.Settings
	}
	for n := p.MinNote; n <= p.MaxNote; n++ {
		p.PerNote[n] = &piano.NoteParams{StrikePosition: .119}
	}
	engine, err := piano.NewFittedPianoWithSound(rate, 16, p, f.Modes, sound)
	if err != nil {
		return nil, err
	}
	// The calibrated output already includes the instrument body. Keep
	// the room available for live mixing, completely dry initially.
	room, err := assets.Web.ReadFile("ir/default_96k.wav")
	if err != nil {
		return nil, err
	}
	if err = engine.SetRoomIRFromBytes(room); err != nil {
		return nil, err
	}
	return engine, nil
}

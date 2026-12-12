package preset

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/piano"
)

// WriteJSON stores all global values, including explicit zero and false.
func WriteJSON(path string, p *piano.Params) error {
	if p == nil {
		return fmt.Errorf("nil params")
	}
	optional := func(v float32) *float32 {
		if v == 0 {
			return nil
		}
		return &v
	}
	model, mode := string(p.StringModel), string(p.CouplingMode)
	o := File{
		IRSet: p.IRSet, Limiter: &p.Limiter, IRSets: make(map[string]piano.IRPair),
		OutputGain:                 &p.OutputGain,
		MinNote:                    &p.MinNote,
		MaxNote:                    &p.MaxNote,
		IRWavPath:                  RelativeIRPath(path, p.IRWavPath),
		IRWetMix:                   &p.IRWetMix,
		IRDryMix:                   &p.IRDryMix,
		IRGain:                     &p.IRGain,
		BodyIRWavPath:              RelativeIRPath(path, p.BodyIRWavPath),
		BodyIRGain:                 &p.BodyIRGain,
		BodyDryMix:                 &p.BodyDryMix,
		RoomIRWavPath:              RelativeIRPath(path, p.RoomIRWavPath),
		RoomWetMix:                 &p.RoomWetMix,
		RoomGain:                   &p.RoomGain,
		ResonanceEnabled:           &p.ResonanceEnabled,
		ResonanceGain:              &p.ResonanceGain,
		ResonancePerNoteFilter:     &p.ResonancePerNoteFilter,
		HammerStiffnessScale:       &p.HammerStiffnessScale,
		HammerExponentScale:        &p.HammerExponentScale,
		HammerDampingScale:         &p.HammerDampingScale,
		HammerInitialVelocityScale: &p.HammerInitialVelocityScale,
		HammerContactTimeScale:     &p.HammerContactTimeScale,
		HighFreqDamping:            &p.HighFreqDamping,
		UnisonDetuneScale:          &p.UnisonDetuneScale,
		UnisonCrossfeed:            &p.UnisonCrossfeed,
		BridgeCoupling:             &p.BridgeCoupling,
		SoftPedalStrikeOffset:      &p.SoftPedalStrikeOffset,
		SoftPedalHardness:          &p.SoftPedalHardness,
		KeyOffNoiseLevel:           &p.KeyOffNoiseLevel,
		PedalNoiseLevel:            &p.PedalNoiseLevel,
		AttackNoiseLevel:           &p.AttackNoiseLevel,
		AttackNoiseDurationMs:      &p.AttackNoiseDurationMs,
		AttackNoiseColor:           &p.AttackNoiseColor,
		StringModel:                &model,
		ModalPartials:              &p.ModalPartials,
		ModalPrior:                 p.ModalPrior,
		ModalGainExponent:          &p.ModalGainExponent,
		ModalExcitation:            &p.ModalExcitation,
		ModalUndampedLoss:          &p.ModalUndampedLoss,
		ModalDampedLoss:            &p.ModalDampedLoss,
		CouplingEnabled:            &p.CouplingEnabled,
		CouplingOctaveGain:         &p.CouplingOctaveGain,
		CouplingFifthGain:          &p.CouplingFifthGain,
		CouplingMaxForce:           &p.CouplingMaxForce,
		CouplingMode:               &mode,
		CouplingAmount:             &p.CouplingAmount,
		CouplingHarmonicFalloff:    &p.CouplingHarmonicFalloff,
		CouplingDetuneSigmaCents:   &p.CouplingDetuneSigmaCents,
		CouplingDistanceExponent:   &p.CouplingDistanceExponent,
		CouplingMaxNeighbors:       &p.CouplingMaxNeighbors,
		PerNote:                    map[string]NoteSetting{},
	}
	for name, pair := range p.IRSets {
		o.IRSets[name] = piano.IRPair{Body: RelativeIRPath(path, pair.Body), Room: RelativeIRPath(path, pair.Room)}
	}
	for k, np := range p.PerNote {
		if np == nil {
			continue
		}
		o.PerNote[strconv.Itoa(k)] = NoteSetting{DetuneCents: np.DetuneCents, StringGains: np.StringGains,
			F0:             optional(np.F0),
			Inharmonicity:  &np.Inharmonicity,
			Loss:           optional(np.Loss),
			StrikePosition: optional(np.StrikePosition),
		}
	}
	data, err := json.MarshalIndent(o, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0644)
}

func RelativeIRPath(presetPath string, irPath string) string {
	irPath = strings.TrimSpace(irPath)
	if irPath == "" {
		return ""
	}

	presetDir := filepath.Dir(presetPath)
	presetDirAbs, err := filepath.Abs(presetDir)
	if err != nil {
		return irPath
	}

	irAbs := irPath
	if !filepath.IsAbs(irAbs) {
		irAbs, err = filepath.Abs(irAbs)
		if err != nil {
			return irPath
		}
	}

	rel, err := filepath.Rel(presetDirAbs, irAbs)
	if err != nil {
		return irPath
	}
	return filepath.ToSlash(rel)
}

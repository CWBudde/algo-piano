package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/cwbudde/algo-piano/irsynth"
	"github.com/cwbudde/algo-piano/piano"
)

// noteField identifies which per-note field a knob targets. Knobs that are not
// per-note use noteFieldNone.
type noteField uint8

const (
	noteFieldNone noteField = iota
	noteFieldLoss
	noteFieldInharmonicity
	noteFieldStrikePosition
)

type knobDef struct {
	Name     string
	Min      float64
	Max      float64
	IsInt    bool
	LogScale bool // Map [0,1] logarithmically; Min must be > 0
	// Note is the MIDI note a per-note knob targets; 0 when NoteField is
	// noteFieldNone.
	Note      int
	NoteField noteField
}

// defaultNoteParams returns the seed values used when a preset carries no entry
// for a note.
func defaultNoteParams() *piano.NoteParams {
	return &piano.NoteParams{Loss: 0.9990, Inharmonicity: 0.12, StrikePosition: 0.18}
}

// perNoteFor returns the per-note parameter block for note, creating it (and the
// map) on demand.
func perNoteFor(params *piano.Params, note int) *piano.NoteParams {
	if params.PerNote == nil {
		params.PerNote = make(map[int]*piano.NoteParams)
	}
	np := params.PerNote[note]
	if np == nil {
		np = &piano.NoteParams{}
		params.PerNote[note] = np
	}
	return np
}

type candidate struct {
	Vals []float64
}

type irConfigs struct {
	body      irsynth.BodyConfig
	modalBody irsynth.ModalBodyConfig
	room      irsynth.RoomConfig
}

// modalBodyGroup is an internal source-selection marker installed by
// --body-transfer. It is deliberately not accepted by --optimize: body-ir is
// still the public knob group, and this marker only selects its implementation.
const modalBodyGroup = "body-transfer"

// parseOptimizeGroups parses a comma-separated string of group names.
// Valid groups: piano, coupling, body-ir, room-ir, mix.
func parseOptimizeGroups(raw string) (map[string]bool, error) {
	valid := map[string]bool{"piano": true, "coupling": true, "body-ir": true, "room-ir": true, "mix": true}
	groups := make(map[string]bool)
	for _, s := range strings.Split(raw, ",") {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if !valid[s] {
			return nil, fmt.Errorf("unknown optimize group %q (valid: piano, coupling, body-ir, room-ir, mix)", s)
		}
		groups[s] = true
	}
	if len(groups) == 0 {
		return nil, fmt.Errorf("no optimize groups specified")
	}
	return groups, nil
}

// needsIRSynthesis returns true if body-ir or room-ir is in the active groups.
func needsIRSynthesis(groups map[string]bool) bool {
	return groups["body-ir"] || groups["room-ir"] || groups[modalBodyGroup]
}

func initCandidate(
	base *piano.Params,
	sampleRate int,
	notes []int,
	baseVelocity int,
	baseReleaseAfter float64,
	groups map[string]bool,
	matchOutputGain bool,
) ([]knobDef, candidate) {
	bodyCfg := irsynth.DefaultBodyConfig()
	bodyCfg.SampleRate = sampleRate
	modalBodyCfg := irsynth.DefaultModalBodyConfig()
	modalBodyCfg.SampleRate = sampleRate
	roomCfg := irsynth.DefaultRoomConfig()
	roomCfg.SampleRate = sampleRate

	defs := make([]knobDef, 0, 32)
	vals := make([]float64, 0, 32)
	addKnob := func(def knobDef, val float64) {
		for _, d := range defs {
			if d.Name == def.Name {
				return
			}
		}
		defs = append(defs, def)
		vals = append(vals, val)
	}

	// Piano group knobs.
	if groups["piano"] {
		// output_gain is score-invariant: analysis.Compare RMS-normalises both
		// signals before it computes anything, so no value of this knob can
		// move the score. Searching it therefore spends the eval budget on a
		// flat dimension. When the closed-form match is active it is left out
		// of the search entirely and solved once at the end instead, which
		// also frees it from the [0.01, 5.0] search bounds.
		if !matchOutputGain {
			addKnob(knobDef{Name: "output_gain", Min: 0.01, Max: 5.0}, float64(base.OutputGain))
		}
		addKnob(knobDef{Name: "hammer_stiffness_scale", Min: 0.6, Max: 1.8}, float64(base.HammerStiffnessScale))
		addKnob(knobDef{Name: "hammer_exponent_scale", Min: 0.8, Max: 1.2}, float64(base.HammerExponentScale))
		addKnob(knobDef{Name: "hammer_damping_scale", Min: 0.6, Max: 1.8}, float64(base.HammerDampingScale))
		addKnob(knobDef{Name: "hammer_initial_velocity_scale", Min: 0.7, Max: 1.4}, float64(base.HammerInitialVelocityScale))
		addKnob(knobDef{Name: "hammer_contact_time_scale", Min: 0.7, Max: 1.6}, float64(base.HammerContactTimeScale))
		addKnob(knobDef{Name: "high_freq_damping", Min: 0.0, Max: 0.6}, float64(base.HighFreqDamping))
		addKnob(knobDef{Name: "unison_detune_scale", Min: 0.0, Max: 2.0}, float64(base.UnisonDetuneScale))
		addKnob(knobDef{Name: "unison_crossfeed", Min: 0.0, Max: 0.005}, float64(base.UnisonCrossfeed))
		for _, n := range notes {
			np := base.PerNote[n]
			if np == nil {
				np = defaultNoteParams()
			}
			addKnob(knobDef{
				Name: fmt.Sprintf("per_note.%d.loss", n), Min: 0.985, Max: 0.99995,
				Note: n, NoteField: noteFieldLoss,
			}, float64(np.Loss))
			addKnob(knobDef{
				Name: fmt.Sprintf("per_note.%d.inharmonicity", n), Min: 0.0, Max: 0.6,
				Note: n, NoteField: noteFieldInharmonicity,
			}, float64(np.Inharmonicity))
			addKnob(knobDef{
				Name: fmt.Sprintf("per_note.%d.strike_position", n), Min: 0.08, Max: 0.45,
				Note: n, NoteField: noteFieldStrikePosition,
			}, float64(np.StrikePosition))
		}
		addKnob(knobDef{Name: "attack_noise_level", Min: 0.0, Max: 0.5}, float64(base.AttackNoiseLevel))
		addKnob(knobDef{Name: "attack_noise_duration_ms", Min: 0.5, Max: 8.0}, float64(base.AttackNoiseDurationMs))
		addKnob(knobDef{Name: "attack_noise_color", Min: -12.0, Max: 0.0}, float64(base.AttackNoiseColor))
		addKnob(knobDef{Name: "render.velocity", Min: 40, Max: 127, IsInt: true}, float64(baseVelocity))
		addKnob(knobDef{Name: "render.release_after", Min: 0.2, Max: 3.5}, baseReleaseAfter)
	}

	// One graph shared by every target. Keep this separate from piano so
	// existing fits retain their original search space and coupling mode.
	if groups["coupling"] {
		addKnob(knobDef{Name: "coupling_amount", Min: 0, Max: 1}, float64(base.CouplingAmount))
		addKnob(knobDef{Name: "coupling_harmonic_falloff", Min: 0.25, Max: 3}, float64(base.CouplingHarmonicFalloff))
		addKnob(knobDef{Name: "coupling_detune_sigma_cents", Min: 4, Max: 112, LogScale: true}, float64(base.CouplingDetuneSigmaCents))
		addKnob(knobDef{Name: "coupling_distance_exponent", Min: 0, Max: 3}, float64(base.CouplingDistanceExponent))
		addKnob(knobDef{Name: "coupling_max_neighbors", Min: 1, Max: 24, IsInt: true}, float64(base.CouplingMaxNeighbors))
	}

	// Body IR group knobs.
	if groups["body-ir"] {
		if groups[modalBodyGroup] {
			addKnob(knobDef{Name: "body_transfer_gain", Min: 0.01, Max: 100, LogScale: true}, modalBodyCfg.TransferGain)
			addKnob(knobDef{Name: "body_loss_scale", Min: 0.25, Max: 4, LogScale: true}, modalBodyCfg.LossScale)
			addKnob(knobDef{Name: "body_duration", Min: 0.02, Max: 1, LogScale: true}, modalBodyCfg.DurationS)
			addKnob(knobDef{Name: "body_fadeout", Min: 0.001, Max: 0.1, LogScale: true}, modalBodyCfg.FadeOutS)
		} else {
			addKnob(knobDef{Name: "body_modes", Min: 8, Max: 96, IsInt: true}, float64(bodyCfg.Modes))
			addKnob(knobDef{Name: "body_brightness", Min: 0.5, Max: 2.5}, bodyCfg.Brightness)
			addKnob(knobDef{Name: "body_plate_ratio", Min: 0.8, Max: 3.0}, bodyCfg.PlateRatio)
			addKnob(knobDef{Name: "body_stiffness_ratio", Min: 3.0, Max: 25.0, LogScale: true}, bodyCfg.StiffnessRatio)
			addKnob(knobDef{Name: "body_mode_warp", Min: 0.5, Max: 2.0}, bodyCfg.ModeWarp)
			addKnob(knobDef{Name: "body_direct", Min: 0.1, Max: 1.2}, bodyCfg.DirectLevel)
			addKnob(knobDef{Name: "body_low_decay", Min: 0.01, Max: 0.5, LogScale: true}, bodyCfg.LowDecayS)
			addKnob(knobDef{Name: "body_high_decay", Min: 0.001, Max: 0.15, LogScale: true}, bodyCfg.HighDecayS)
			addKnob(knobDef{Name: "body_crossover", Min: 200, Max: 3000, LogScale: true}, bodyCfg.CrossoverHz)
			addKnob(knobDef{Name: "body_duration", Min: 0.005, Max: 0.3, LogScale: true}, bodyCfg.DurationS)
			addKnob(knobDef{Name: "body_fadeout", Min: 0.001, Max: 0.05, LogScale: true}, bodyCfg.FadeOutS)
		}
	}

	// Room IR group knobs.
	if groups["room-ir"] {
		addKnob(knobDef{Name: "room_early", Min: 0, Max: 64, IsInt: true}, float64(roomCfg.EarlyCount))
		addKnob(knobDef{Name: "room_late", Min: 0.0, Max: 0.15}, roomCfg.LateLevel)
		addKnob(knobDef{Name: "room_stereo_width", Min: 0.0, Max: 1.0}, roomCfg.StereoWidth)
		addKnob(knobDef{Name: "room_brightness", Min: 0.3, Max: 2.0}, roomCfg.Brightness)
		addKnob(knobDef{Name: "room_low_decay", Min: 0.05, Max: 3.0, LogScale: true}, roomCfg.LowDecayS)
		addKnob(knobDef{Name: "room_high_decay", Min: 0.01, Max: 0.8, LogScale: true}, roomCfg.HighDecayS)
		addKnob(knobDef{Name: "room_duration", Min: 0.1, Max: 2.0, LogScale: true}, roomCfg.DurationS)
		addKnob(knobDef{Name: "room_fadeout", Min: 0.005, Max: 0.1, LogScale: true}, roomCfg.FadeOutS)
	}

	// Mix group knobs: dual-IR vs legacy mode.
	if groups["mix"] {
		dualIR := needsIRSynthesis(groups) || base.BodyIRWavPath != "" || base.RoomIRWavPath != ""
		if dualIR {
			addKnob(knobDef{Name: "body_dry", Min: 0.2, Max: 1.5}, float64(base.BodyDryMix))
			addKnob(knobDef{Name: "body_gain", Min: 0.3, Max: 2.0}, float64(base.BodyIRGain))
			addKnob(knobDef{Name: "room_wet", Min: 0.0, Max: 1.0}, float64(base.RoomWetMix))
			addKnob(knobDef{Name: "room_gain", Min: 0.3, Max: 2.0}, float64(base.RoomGain))
		} else {
			addKnob(knobDef{Name: "ir_wet_mix", Min: 0.2, Max: 1.6}, float64(base.IRWetMix))
			addKnob(knobDef{Name: "ir_dry_mix", Min: 0.0, Max: 0.8}, float64(base.IRDryMix))
			addKnob(knobDef{Name: "ir_gain", Min: 0.4, Max: 2.2}, float64(base.IRGain))
		}
	}

	for i := range vals {
		vals[i] = clamp(vals[i], defs[i].Min, defs[i].Max)
		if defs[i].IsInt {
			vals[i] = math.Round(vals[i])
		}
	}
	return defs, candidate{Vals: vals}
}

func applyCandidate(
	base *piano.Params,
	sampleRate int,
	baseVelocity int,
	baseReleaseAfter float64,
	defs []knobDef,
	c candidate,
) (irConfigs, *piano.Params, int, float64) {
	bodyCfg := irsynth.DefaultBodyConfig()
	bodyCfg.SampleRate = sampleRate
	modalBodyCfg := irsynth.DefaultModalBodyConfig()
	modalBodyCfg.SampleRate = sampleRate
	roomCfg := irsynth.DefaultRoomConfig()
	roomCfg.SampleRate = sampleRate
	params := cloneParams(base)
	velocity := baseVelocity
	releaseAfter := baseReleaseAfter

	for i, def := range defs {
		v := c.Vals[i]
		if def.NoteField != noteFieldNone {
			np := perNoteFor(params, def.Note)
			switch def.NoteField {
			case noteFieldLoss:
				np.Loss = float32(v)
			case noteFieldInharmonicity:
				np.Inharmonicity = float32(v)
			case noteFieldStrikePosition:
				np.StrikePosition = float32(v)
			case noteFieldNone:
			}
			continue
		}
		switch def.Name {
		// Piano knobs.
		case "output_gain":
			params.OutputGain = float32(v)
		case "hammer_stiffness_scale":
			params.HammerStiffnessScale = float32(v)
		case "hammer_exponent_scale":
			params.HammerExponentScale = float32(v)
		case "hammer_damping_scale":
			params.HammerDampingScale = float32(v)
		case "hammer_initial_velocity_scale":
			params.HammerInitialVelocityScale = float32(v)
		case "hammer_contact_time_scale":
			params.HammerContactTimeScale = float32(v)
		case "high_freq_damping":
			params.HighFreqDamping = float32(v)
		case "unison_detune_scale":
			params.UnisonDetuneScale = float32(v)
		case "unison_crossfeed":
			params.UnisonCrossfeed = float32(v)
		case "coupling_amount":
			params.CouplingEnabled = true
			params.CouplingMode = piano.CouplingModePhysical
			params.CouplingAmount = float32(v)
		case "coupling_harmonic_falloff":
			params.CouplingHarmonicFalloff = float32(v)
		case "coupling_detune_sigma_cents":
			params.CouplingDetuneSigmaCents = float32(v)
		case "coupling_distance_exponent":
			params.CouplingDistanceExponent = float32(v)
		case "coupling_max_neighbors":
			params.CouplingMaxNeighbors = int(math.Round(v))
		case "attack_noise_level":
			params.AttackNoiseLevel = float32(v)
		case "attack_noise_duration_ms":
			params.AttackNoiseDurationMs = float32(v)
		case "attack_noise_color":
			params.AttackNoiseColor = float32(v)
		case "render.velocity":
			velocity = int(math.Round(v))
		case "render.release_after":
			releaseAfter = v
		// Body IR knobs.
		case "body_modes":
			bodyCfg.Modes = int(math.Round(v))
		case "body_brightness":
			bodyCfg.Brightness = v
		case "body_plate_ratio":
			bodyCfg.PlateRatio = v
		case "body_stiffness_ratio":
			bodyCfg.StiffnessRatio = v
		case "body_mode_warp":
			bodyCfg.ModeWarp = v
		case "body_direct":
			bodyCfg.DirectLevel = v
		case "body_low_decay":
			bodyCfg.LowDecayS = v
		case "body_high_decay":
			bodyCfg.HighDecayS = v
		case "body_crossover":
			bodyCfg.CrossoverHz = v
		case "body_duration":
			bodyCfg.DurationS = v
			modalBodyCfg.DurationS = v
		case "body_fadeout":
			bodyCfg.FadeOutS = v
			modalBodyCfg.FadeOutS = v
		case "body_transfer_gain":
			modalBodyCfg.TransferGain = v
		case "body_loss_scale":
			modalBodyCfg.LossScale = v
		// Room IR knobs.
		case "room_early":
			roomCfg.EarlyCount = int(math.Round(v))
		case "room_late":
			roomCfg.LateLevel = v
		case "room_stereo_width":
			roomCfg.StereoWidth = v
		case "room_brightness":
			roomCfg.Brightness = v
		case "room_low_decay":
			roomCfg.LowDecayS = v
		case "room_high_decay":
			roomCfg.HighDecayS = v
		case "room_duration":
			roomCfg.DurationS = v
		case "room_fadeout":
			roomCfg.FadeOutS = v
		// Mix knobs (dual-IR).
		case "body_dry":
			params.BodyDryMix = float32(v)
		case "body_gain":
			params.BodyIRGain = float32(v)
		case "room_wet":
			params.RoomWetMix = float32(v)
		case "room_gain":
			params.RoomGain = float32(v)
		// Mix knobs (legacy).
		case "ir_wet_mix":
			params.IRWetMix = float32(v)
		case "ir_dry_mix":
			params.IRDryMix = float32(v)
		case "ir_gain":
			params.IRGain = float32(v)
		}
	}

	if bodyCfg.Modes < 1 {
		bodyCfg.Modes = 1
	}
	if roomCfg.EarlyCount < 0 {
		roomCfg.EarlyCount = 0
	}
	if velocity < 1 {
		velocity = 1
	}
	if velocity > 127 {
		velocity = 127
	}
	if releaseAfter < 0.05 {
		releaseAfter = 0.05
	}
	return irConfigs{body: bodyCfg, modalBody: modalBodyCfg, room: roomCfg}, params, velocity, releaseAfter
}

func fromNormalized(pos []float64, defs []knobDef) candidate {
	vals := make([]float64, len(defs))
	for i := range defs {
		x := 0.0
		if i < len(pos) {
			x = clamp(pos[i], 0, 1)
		}
		var v float64
		if defs[i].LogScale {
			v = math.Exp(math.Log(defs[i].Min) + x*(math.Log(defs[i].Max)-math.Log(defs[i].Min)))
		} else {
			v = defs[i].Min + x*(defs[i].Max-defs[i].Min)
		}
		if defs[i].IsInt {
			v = math.Round(v)
		}
		vals[i] = v
	}
	return candidate{Vals: vals}
}

// toNormalized is the inverse of fromNormalized: it maps concrete knob values
// back into the unit hypercube the optimizer searches.
func toNormalized(c candidate, defs []knobDef) []float64 {
	pos := make([]float64, len(defs))
	for i := range defs {
		v := 0.0
		if i < len(c.Vals) {
			v = c.Vals[i]
		}
		d := defs[i]
		x := 0.0
		switch {
		case d.Max == d.Min:
			x = 0.0
		case d.LogScale && !d.IsInt:
			if v > 0 && d.Min > 0 && d.Max > 0 {
				x = (math.Log(v) - math.Log(d.Min)) / (math.Log(d.Max) - math.Log(d.Min))
			}
		default:
			x = (v - d.Min) / (d.Max - d.Min)
		}
		pos[i] = clamp(x, 0, 1)
	}
	return pos
}

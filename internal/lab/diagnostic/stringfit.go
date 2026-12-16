package diagnostic

import (
	"encoding/json"
	"fmt"
	"math"

	"github.com/cwbudde/algo-piano/analysis"
	"github.com/cwbudde/algo-piano/internal/fitcommon"
)

type setting struct {
	Loss          float64 `json:"loss"`
	Inharmonicity float64 `json:"inharmonicity"`
}

type report struct {
	Model      string                 `json:"string_model"`
	Rate       int                    `json:"sample_rate"`
	Decay      analysis.DecayFit      `json:"decay_fit"`
	Stretch    analysis.DispersionFit `json:"dispersion_fit"`
	ModalScale float64                `json:"modal_undamped_loss,omitempty"`
	PerNote    map[int]setting        `json:"per_note"`
}

func fit(path string, note int, model string) (report, error) {
	if model != "dwg" && model != "modal" {
		return report{}, fmt.Errorf("unknown string model %q", model)
	}
	x, rate, err := fitcommon.ReadWAVMono(path)
	if err != nil {
		return report{}, err
	}
	d, err := analysis.FitDecay(x, rate, note)
	if err != nil {
		return report{}, err
	}
	h, err := analysis.FitDispersion(x, rate, note)
	if err != nil {
		return report{}, err
	}
	r := report{Model: model, Rate: rate, Decay: d, Stretch: h}
	loss := d.Loss
	if model == "modal" {
		// Invert modalDecay at order one with default high-frequency damping.
		// Its input ceiling limits sustain. Use the undamped scale for the rest.
		freq := analysis.MIDIToHz(note) * math.Sqrt(1+h.B)
		damping := .00000035 * freq
		loss = max(.94, min(.99995, d.PerSample+damping))
		r.ModalScale = (1 - d.PerSample) / (1 - loss + damping)
	}
	r.PerNote = map[int]setting{note: {loss, h.Inharmonicity}}
	return r, nil
}

func (c *command) stringFit(args []string) error {
	path := c.String("reference", "reference/c4.wav", "isolated note WAV")
	note := c.Int("note", 60, "MIDI note number")
	model := c.String("string-model", "dwg", "dwg or modal")
	if err := c.Parse(args); err != nil {
		return err
	}
	r, err := fit(*path, *note, *model)
	if err == nil {
		enc := json.NewEncoder(c.out)
		enc.SetIndent("", "  ")
		err = enc.Encode(r)
	}
	return err
}

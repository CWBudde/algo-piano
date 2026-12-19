// Package bandwidth compares the shipped renderer to a simulated recording
// chain. The experimental conversion is never installed in the piano engine.
package bandwidth

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"

	"github.com/cwbudde/algo-piano/analysis"
	"github.com/cwbudde/algo-piano/internal/c4diag"
	"github.com/cwbudde/algo-piano/internal/fitcommon"
	"github.com/cwbudde/algo-piano/internal/gate"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/piano"
	"github.com/cwbudde/algo-piano/preset"
)

const rate = c4diag.Rate

// Run executes the study step with its own flags.
func Run(args []string) {
	fs := flag.NewFlagSet("studies c4 bandwidth", flag.ExitOnError)
	samples := fs.String("samples", "", "Salamander excerpt directory (see docs/multinote-validation.md)")
	out := fs.String("out", "out/c4-bandwidth", "directory for experimental presets")
	_ = fs.Parse(args) // ExitOnError
	if *samples == "" {
		fs.Usage()
		os.Exit(2)
	}
	kit.Check(run(*samples, *out))
}

// Feed the same 48 kHz mono render through a 44.1 kHz recording path and
// the gate's reference resampler. Keep exactly the control sample count.
// Let the gate handle latency through the same automatic lag estimation.
func capture(x []float64) ([]float64, error) {
	recorded, err := fitcommon.ResampleIfNeeded(x, rate, 44100)
	if err != nil {
		return nil, err
	}
	y, err := fitcommon.ResampleIfNeeded(recorded, 44100, rate)
	if err != nil {
		return nil, err
	}
	if len(y) < len(x) {
		return nil, fmt.Errorf("short resampler output %d < %d", len(y), len(x))
	}
	return y[:len(x)], nil
}

type result struct {
	Score    float64 `json:"score"`
	Spectral float64 `json:"spectral_rmse_db"`
	Time     float64 `json:"time_rmse"`
	Envelope float64 `json:"envelope_rmse_db"`
	Decay    float64 `json:"decay_diff_db_per_s"`
	Target   float64 `json:"sustain_above_22050_db"`
	Headroom float64 `json:"minimum_fractional_headroom,omitempty"`
}

func measure(ref, audio []float64, note int, spec *gate.Spec) (result, error) {
	m, t := analysis.CompareWithSpectralTrace(ref, audio, rate, analysis.Options{MIDINote: note})
	if len(t.Frames) == 0 {
		return result{}, fmt.Errorf("empty trace for MIDI %d", note)
	}
	m = m.Sanitized()
	v := result{Score: m.Score, Spectral: m.SpectralRMSEDB, Time: m.TimeRMSE, Envelope: m.EnvelopeRMSEDB, Decay: m.DecayDiffDBPerS}
	for _, w := range c4diag.Summarize(t).Windows {
		if w.Phase == "sustain" {
			for _, c := range w.Cells {
				if c.Lower == 22050 {
					v.Target = math.Hypot(v.Target, c.Contribution)
				}
			}
		}
	}
	if spec != nil {
		_, used, _, err := gate.Evaluate(*spec, m)
		if err != nil {
			return result{}, err
		}
		v.Headroom = 1 - used
	}
	return v, nil
}

type trial struct {
	Level     float32 `json:"level"`
	Color     float32 `json:"color"`
	Control   result  `json:"control"`
	Candidate result  `json:"candidate"`
}

func evaluate(ref []float64, params piano.Params, spec gate.Spec) (trial, error) {
	x := c4diag.Render(params, 60, 118, false, 0)
	y, err := capture(x)
	if err != nil {
		return trial{}, err
	}
	v := trial{Level: params.AttackNoiseLevel, Color: params.AttackNoiseColor}
	v.Control, err = measure(ref, x, 60, &spec)
	if err != nil {
		return trial{}, err
	}
	v.Candidate, err = measure(ref, y, 60, &spec)
	return v, err
}

type holdout struct {
	Sample    string `json:"sample"`
	Shipped   result `json:"shipped"`
	Control   result `json:"control"`
	Candidate result `json:"candidate"`
}

type experiment struct {
	Fixed     trial     `json:"fixed"`
	Trials    []trial   `json:"trials"`
	Control   []result  `json:"control_replays"`
	Candidate []result  `json:"candidate_replays"`
	Holdouts  []holdout `json:"holdouts"`
}

func run(samples, out string) error {
	spec, err := gate.LoadSpec("assets/thresholds/c4.json")
	if err != nil {
		return err
	}
	base, err := preset.LoadJSON("assets/presets/fitted-c4-mayfly.json")
	if err != nil {
		return err
	}
	piano.ApplyDefaultRoomIR(base)
	ref, sr, err := fitcommon.ReadWAVMono("reference/c4.wav")
	if err != nil {
		return err
	}
	ref, err = fitcommon.ResampleIfNeeded(ref, sr, rate)
	if err != nil {
		return err
	}
	var e experiment
	e.Fixed, err = evaluate(ref, *base, spec)
	if err != nil {
		return err
	}
	if e.Fixed.Candidate.Target >= e.Fixed.Control.Target || e.Fixed.Candidate.Spectral >= e.Fixed.Control.Spectral {
		return fmt.Errorf("no fixed improvement, stopping before fit")
	}

	if err := e.fit(ref, *base, spec); err != nil {
		return err
	}
	var winners [2]*piano.Params
	for arm, name := range []string{"control", "candidate"} {
		p, err := e.exportAndReplay(ref, *base, spec, filepath.Join(out, name+".json"), arm == 1)
		if err != nil {
			return err
		}
		winners[arm] = p
	}
	if err := e.validate(samples, base, winners[0], winners[1]); err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(e)
}

func (e *experiment) fit(ref []float64, base piano.Params, spec gate.Spec) error {
	// Both arms receive the very same draws and always include the original.
	e.Trials = append(e.Trials, e.Fixed)
	for _, seed := range []uint64{1, 7} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 8 {
			p := base
			p.AttackNoiseLevel = 0.5 * rng.Float32()
			p.AttackNoiseColor = -12 * rng.Float32()
			t, err := evaluate(ref, p, spec)
			if err != nil {
				return err
			}
			e.Trials = append(e.Trials, t)
		}
	}
	return nil
}

func (e *experiment) exportAndReplay(ref []float64, p piano.Params, spec gate.Spec, path string, candidate bool) (*piano.Params, error) {
	best := math.Inf(1)
	for _, t := range e.Trials {
		v := t.Control
		if candidate {
			v = t.Candidate
		}
		if v.Headroom >= 0.01 && v.Score < best {
			p.AttackNoiseLevel, p.AttackNoiseColor = t.Level, t.Color
			best = v.Score
		}
	}
	if math.IsInf(best, 1) {
		return nil, fmt.Errorf("no trial with one percent margin for %s", path)
	}
	var winner *piano.Params
	if err := preset.WriteJSON(path, &p); err != nil {
		return nil, err
	}
	for range 2 {
		reloaded, err := preset.LoadJSON(path)
		if err != nil {
			return nil, err
		}
		if !reloaded.ResonanceEnabled {
			return nil, fmt.Errorf("%s replay requires resonance", path)
		}
		winner = reloaded
		v, err := evaluate(ref, *winner, spec)
		if err != nil {
			return nil, err
		}
		if candidate {
			e.Candidate = append(e.Candidate, v.Candidate)
		} else {
			e.Control = append(e.Control, v.Control)
		}
	}
	return winner, nil
}

func (e *experiment) validate(samples string, shipped, control, candidate *piano.Params) error {
	for _, key := range []struct {
		name string
		note int
	}{{"C2", 36}, {"C3", 48}, {"C5", 72}, {"A5", 81}} {
		note := key.note
		for j, vel := range []int{100, 108} {
			h := holdout{Sample: fmt.Sprintf("%sv%d.wav", key.name, j+13)}
			ref, sr, err := fitcommon.ReadWAVMono(filepath.Join(samples, h.Sample))
			if err != nil {
				return err
			}
			if sr != rate || len(ref) != rate*7/2 {
				return fmt.Errorf("%s must be a 3.5 s, 48 kHz excerpt", h.Sample)
			}
			for _, arm := range []struct {
				params *piano.Params
				result *result
				record bool
			}{{shipped, &h.Shipped, false}, {control, &h.Control, false}, {candidate, &h.Candidate, true}} {
				audio := c4diag.Render(*arm.params, note, vel, false, len(ref))
				if arm.record {
					audio, err = capture(audio)
					if err != nil {
						return err
					}
				}
				v, err := measure(ref, audio, note, nil)
				if err != nil {
					return err
				}
				*arm.result = v
			}
			e.Holdouts = append(e.Holdouts, h)
		}
	}
	return nil
}

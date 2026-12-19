// Package prior fits shared modal gain and loss adjustments to
// isolated note recordings. Validation takes never enter the search.
package prior

import (
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sync"

	"github.com/cwbudde/algo-piano/analysis"
	"github.com/cwbudde/algo-piano/internal/fitcommon"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/piano"
	"github.com/cwbudde/algo-piano/preset"
)

const rate = 48000

type recording struct {
	Note               int     `json:"note"`
	Velocity           int     `json:"velocity"`
	ValidationVelocity int     `json:"validation_velocity,omitempty"`
	HoldOnly           bool    `json:"hold_only,omitempty"`
	Release            float64 `json:"release_after"`
	Train              string  `json:"train"`
	Validation         string  `json:"validation"`
	train, validation  []float64
}

func load(path string, base *piano.Params) ([]recording, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }() // Read-only manifest; decoder errors are handled below.
	dec := json.NewDecoder(f)
	dec.DisallowUnknownFields()
	var rows []recording
	if err := dec.Decode(&rows); err != nil {
		return nil, err
	}
	if dec.Decode(new(any)) != io.EOF {
		return nil, fmt.Errorf("unexpected trailing manifest data")
	}
	seen := map[int]bool{}
	files := map[[32]byte]bool{}
	for i := range rows {
		r := &rows[i]
		if seen[r.Note] || r.Note < base.MinNote || r.Note > base.MaxNote || r.Velocity < 1 || r.Velocity > 127 || r.ValidationVelocity < 0 || r.ValidationVelocity > 127 {
			return nil, fmt.Errorf("invalid or duplicate note at row %d", i+1)
		}
		if (r.HoldOnly && r.Release != 0) || (!r.HoldOnly && r.Release < .05) {
			return nil, fmt.Errorf("row %d requires either hold_only or a release_after time of at least 0.05 s", i+1)
		}
		seen[r.Note] = true
		for j, name := range []string{r.Train, r.Validation} {
			if !filepath.IsAbs(name) {
				name = filepath.Join(filepath.Dir(path), name)
			}
			data, err := os.ReadFile(name)
			if err != nil {
				return nil, err
			}
			hash := sha256.Sum256(data)
			if files[hash] {
				return nil, fmt.Errorf("reused recording %s", name)
			}
			files[hash] = true
			x, sr, err := fitcommon.ReadWAVMono(name)
			if err != nil {
				return nil, err
			}
			x, err = fitcommon.ResampleIfNeeded(x, sr, rate)
			if err != nil {
				return nil, err
			}
			var energy float64
			for _, v := range x {
				energy += v * v
			}
			if !(energy > 0) || math.IsInf(energy, 0) || float64(len(x))/rate < r.Release+.1 {
				return nil, fmt.Errorf("%s needs finite signal and at least 100 ms beyond the start or specified release", name)
			}
			if j == 0 {
				r.train = x
			} else {
				r.validation = x
			}
		}
	}
	if len(rows) < 2 {
		return nil, fmt.Errorf("need at least two distinct notes")
	}
	return rows, nil
}

func score(params *piano.Params, r recording, ref []float64, w analysis.Weights) float64 {
	p := piano.NewPiano(rate, 16, params)
	p.NoteOn(r.Note, r.Velocity)
	off := int(math.Round(r.Release * rate))
	if r.HoldOnly {
		off = len(ref)
	}
	out := make([]float64, len(ref))
	var energy float64
	for pos := 0; pos < len(out); {
		n := min(128, len(out)-pos)
		if pos == off {
			p.NoteOff(r.Note)
		} else if pos < off {
			n = min(n, off-pos)
		}
		stereo := p.Process(n)
		for i := range n {
			v := .5 * float64(stereo[2*i]+stereo[2*i+1])
			out[pos+i] = v
			energy += v * v
		}
		pos += n
	}
	if !(energy > 0) || math.IsInf(energy, 0) {
		return math.Inf(1)
	}
	return analysis.CompareWithOptions(ref, out, rate, analysis.Options{MIDINote: r.Note, Weights: w}).Score
}

// Groups are visited in manifest order. The shared coordinates are updated
// first, leaving each note only a small correction. A tie keeps the prior.
func fit(rows []recording, objective func(*piano.ModalPrior) float64) (*piano.ModalPrior, int, error) {
	p := &piano.ModalPrior{Residual: make(map[int]float32)}
	var shared []*float32
	seen := map[*piano.ModalRegister]bool{}
	for _, r := range rows {
		reg := p.Register(r.Note)
		if !seen[reg] {
			shared = append(shared, &reg.GainExponent, &reg.Loss)
			seen[reg] = true
		}
	}
	dims := len(shared) + len(rows)
	if dims >= 3*len(rows) {
		return nil, 0, fmt.Errorf("include multiple notes in at least one register to reduce the parameter count")
	}
	best := objective(p)
	if math.IsNaN(best) || math.IsInf(best, 0) {
		return nil, 0, fmt.Errorf("invalid baseline score")
	}
	improve := func(start, step, limit float32, set func(float32)) {
		chosen := start
		for _, v := range []float32{start - step, start + step} {
			if v < -limit || v > limit {
				continue
			}
			set(v)
			if s := objective(p); s < best {
				best = s
				chosen = v
			}
		}
		set(chosen)
	}
	for _, step := range []float32{.5, .25, .125} {
		for _, c := range shared {
			improve(*c, step, 1, func(v float32) { *c = v })
		}
		for _, r := range rows {
			improve(p.Residual[r.Note], step/4, .25, func(v float32) { p.Residual[r.Note] = v })
		}
	}
	for k, v := range p.Residual {
		if v == 0 {
			delete(p.Residual, k)
		}
	}
	return p, dims, nil
}

func run(input, manifest, output string, w io.Writer) error {
	if manifest == "" || output == "" {
		return fmt.Errorf("provide --recordings and --output-preset")
	}
	base, err := preset.LoadJSON(input)
	if err != nil {
		return err
	}
	if base.StringModel != piano.StringModelModal || base.ModalPrior != nil {
		return fmt.Errorf("start from a modal preset without a prior")
	}
	rows, err := load(manifest, base)
	if err != nil {
		return err
	}
	weights, err := analysis.WeightsForProfile(analysis.ProfileBalancedV2)
	if err != nil {
		return err
	}
	return fitAndValidate(rows, base, output, w, func(p *piano.Params, row recording, samples []float64) float64 {
		return score(p, row, samples, weights)
	})
}

func fitAndValidate(rows []recording, base *piano.Params, output string, w io.Writer, evaluate func(*piano.Params, recording, []float64) float64) error {
	candidate := *base
	scores := make([]float64, len(rows))
	prior, dims, err := fit(rows, func(p *piano.ModalPrior) float64 {
		candidate.ModalPrior = p
		// Independent renders may run concurrently. Sum in manifest order
		// so scheduling cannot change the search.
		var workers sync.WaitGroup
		n := min(6, len(rows))
		for j := range n {
			workers.Go(func() {
				for i := j; i < len(rows); i += n {
					r := rows[i]
					scores[i] = evaluate(&candidate, r, r.train)
				}
			})
		}
		workers.Wait()
		var total float64
		for _, s := range scores {
			total += s
		}
		return total / float64(len(rows))
	})
	if err != nil {
		return err
	}
	candidate.ModalPrior = prior
	if _, err := fmt.Fprintf(w, "%s parameters %d vs %d independent\n", analysis.ProfileBalancedV2, dims, 3*len(rows)); err != nil {
		return fmt.Errorf("write fit report: %w", err)
	}
	pass := true
	for _, r := range rows {
		if r.ValidationVelocity != 0 {
			r.Velocity = r.ValidationVelocity
		}
		baseline := evaluate(base, r, r.validation)
		fitted := evaluate(&candidate, r, r.validation)
		if _, err := fmt.Fprintf(w, "MIDI %d validation baseline %.8f fitted %.8f\n", r.Note, baseline, fitted); err != nil {
			return fmt.Errorf("write MIDI %d validation report: %w", r.Note, err)
		}
		if !(fitted <= baseline) || math.IsInf(baseline, 0) {
			pass = false
		}
	}
	if !pass {
		return fmt.Errorf("validation regressed or failed, preset not written")
	}
	return preset.WriteJSON(output, &candidate)
}

// Run executes the study step with its own flags.
func Run(args []string) {
	fs := flag.NewFlagSet("studies c4 modal-prior", flag.ExitOnError)
	input := fs.String("preset", "assets/presets/modal-calibrated.json", "baseline modal preset")
	manifest := fs.String("recordings", "", "JSON recording pairs")
	output := fs.String("output-preset", "", "destination for a validated preset")
	_ = fs.Parse(args) // ExitOnError
	kit.Check(run(*input, *manifest, *output, os.Stdout))
}

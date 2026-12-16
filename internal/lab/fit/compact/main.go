// Package compact fits and evaluates individual compact voices.
package compact

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/cwbudde/algo-piano/analysis"
	"github.com/cwbudde/algo-piano/internal/fitcommon"
)

// The numerical helpers use check to unwind errors through nested DSP calls.
// Recover only these failures, so programming errors still surface.
type fitError struct{ error }

func check(err error) {
	if err != nil {
		panic(fitError{err})
	}
}

func read(path string) ([]float64, int) {
	x, s, e := fitcommon.ReadWAVMono(path)
	check(e)
	if len(x) < s/4 || (s != 44100 && s != 48000) {
		check(fmt.Errorf("%s: expected at least 250 ms of 44.1/48 kHz audio", path))
	}
	return x, s
}

func at48(x []float64, rate int) []float64 {
	y, e := fitcommon.ResampleIfNeeded(x, rate, 48000)
	check(e)
	return y
}

func write(path string, data any) {
	b, e := json.Marshal(data)
	check(e)
	check(os.WriteFile(path, append(b, '\n'), 0o644))
}

func audio(path string, x []float64, rate int) {
	var peak float64
	for _, s := range x {
		peak = max(peak, math.Abs(s))
	}
	if !(peak > 0 && peak < math.Inf(1)) {
		check(fmt.Errorf("invalid render"))
	}
	samples := make([]float32, len(x))
	for i, s := range x {
		samples[i] = float32(.9 * s / peak)
	}
	check(fitcommon.WriteMonoFloat32WAV(path, samples, rate))
}

func measure(ref, y []float64, note int) analysis.Metrics {
	return analysis.CompareWithOptions(ref, y, 48000, analysis.Options{MIDINote: note}).Sanitized()
}

type result struct {
	Evaluations        int
	Metrics            analysis.Metrics
	RenderSeconds, RTF float64
	StoredFloats       int
}

// Run fits with fresh output paths for pianolab. Arguments omit the command name.
func Run(args []string, out io.Writer) error { return run(args, out, false) }

// RunStandalone retains the legacy piano-study defaults and overwrite behavior.
func RunStandalone(args []string, out io.Writer) error { return run(args, out, true) }

func run(args []string, stdout io.Writer, standalone bool) (err error) {
	name := "pianolab fit compact"
	if standalone {
		name = "piano-study"
	}
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stdout)
	defer func() {
		if v := recover(); v != nil {
			e, ok := v.(fitError)
			if !ok {
				panic(v)
			}
			err = e.error
		}
	}()

	ref := fs.String("ref", "reference/c4.wav", "evaluation recording")
	train := fs.String("train", "", "fit recording (default evaluation recording)")
	out := fs.String("out", "", "output path prefix for voice, WAV and report")
	load := fs.String("load", "", "render an exported voice instead of fitting")
	note := fs.Int("note", 60, "evaluation MIDI pitch")
	source := fs.Int("source-note", 60, "fit MIDI pitch")
	modes := fs.Int("modes", 24, "maximum sinusoidal modes")
	maxHz := fs.Float64("max-mode-hz", 0, "upper frequency for oscillator peak search in Hz (0 uses Nyquist)")
	hop := fs.Int("hop", 1024, "samples per amplitude control step")
	bands := fs.Int("bands", 32, "diffuse bands, 0 to disable")
	gain := fs.Float64("noise", 1, "diffuse gain")
	seed := fs.Uint64("seed", 1, "noise seed")
	poles := fs.Int("poles", 0, "damped oscillators per partial, 0 retains the measured trajectory")
	rise := fs.Float64("rise", .032, "excitation rise duration in seconds")
	weight := fs.Float64("tail-weight", 0, "Exponential loss weighting in inverse seconds")
	limit := fs.Int("limit", 0, "retain this many energy-ranked poles, zero for all")
	tilt := fs.Float64("tilt", 0, "frequency exponent for pole ranking")
	points := fs.Int("points", 0, "total control points for sparse trajectories including endpoints")
	generations := fs.Int("generations", 0, "CMA generations for spectral balance and decay refinement")
	searchSeed := fs.Int64("search-seed", 1, "CMA seed")
	onset := fs.Float64("onset-low", 1, "diffuse gain below 2 kHz through 80 ms, fading to unity by 180 ms")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	if !(*maxHz >= 0 && *maxHz <= 24000) || (*load != "" && *maxHz != 0) {
		return fmt.Errorf("max-mode-hz must be in [0,24000] and requires a new fit")
	}
	if !(*onset > 0 && *onset <= 1) {
		return fmt.Errorf("onset-low must be in (0,1]")
	}
	if *points != 0 && (*points < 2*(*modes) || *poles != 0) {
		return fmt.Errorf("sparse trajectories require two endpoints per mode and zero poles")
	}
	if *limit < 0 || !(*tilt >= -2 && *tilt <= 2) {
		return fmt.Errorf("invalid pruning settings")
	}
	supplied := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { supplied[f.Name] = true })
	if !(*weight >= 0 && *weight <= 10 && *gain >= 0 && *gain <= 100) || *poles < 0 || *poles > 12 || !(*rise > 0 && *rise <= .2) {
		return fmt.Errorf("invalid pole options")
	}
	if *note < 21 || *note > 108 || *source < 21 || *source > 108 || *hop < 32 || *hop > 8192 || *bands < 0 || *bands > 256 || *modes < 1 || *modes > 128 {
		return fmt.Errorf("invalid model settings")
	}
	if !standalone && *out != "" {
		for _, suffix := range []string{".wav", ".voice.json", ".json"} {
			path := *out + suffix
			if _, err := os.Lstat(path); err == nil {
				return fmt.Errorf("keeping existing file %s, choose a new --out prefix", path)
			} else if !os.IsNotExist(err) {
				return err
			}
		}
		if err := os.MkdirAll(filepath.Dir(*out), 0755); err != nil {
			return err
		}
	}
	x, r := read(*ref)
	v := voice{Gain: 1, Seed: 1}
	if *load != "" {
		b, e := os.ReadFile(*load)
		check(e)
		check(json.Unmarshal(b, &v))
		if !supplied["noise"] {
			*gain = v.Gain
		}
		if !supplied["seed"] {
			*seed = v.Seed
		}
		if !supplied["note"] {
			*note = v.Note
			if v.RenderNote != 0 {
				*note = v.RenderNote
			}
		}
	} else {
		if !supplied["source-note"] && *train == "" {
			*source = *note
		}
		a, s := x, r
		if *train != "" {
			a, s = read(*train)
		}
		if *maxHz > 0 && *maxHz < analysis.MIDIToHz(*source) {
			return fmt.Errorf("max-mode-hz below fundamental")
		}
		v = fitVoice(a, s, *source, *modes, *hop, *bands, *maxHz)
		v.TailWeight, v.PolesPerMode = *weight, *poles
		if *points > 0 {
			v.sparse(*points, *weight)
		}
		if *poles > 0 {
			v.compress(*poles, *rise, *weight)
		}
	}
	v.RenderNote = *note
	v.Gain, v.Seed = *gain, *seed
	if !v.valid() {
		return fmt.Errorf("invalid voice")
	}
	v.prune(*limit, *tilt)
	evals := 0
	if *generations > 0 {
		if *train != "" || *note != v.Note || len(v.Noise) == 0 {
			return fmt.Errorf("refinement requires a same-note training reference and diffuse bands")
		}
		v, evals = refine(v, at48(x, r), *generations, *searchSeed)
	}
	bandsUsed := 0
	if len(v.Noise) > 0 {
		bandsUsed = len(v.Noise[0])
	}
	if *onset != 1 {
		v.shapeOnset(*onset)
	}
	start := time.Now()
	y := v.render(*note, *gain, *seed)
	sec := time.Since(start).Seconds()
	res := result{Evaluations: evals, Metrics: measure(at48(x, r), at48(y, v.Rate), *note), RenderSeconds: sec, RTF: sec * float64(v.Rate) / float64(len(y))}
	res.StoredFloats += 10*len(v.Poles) + len(v.Knots) + 2
	for _, m := range v.Modes {
		res.StoredFloats += 2*len(m.Controls) + len(m.Index) + 2
	}
	for _, a := range v.Noise {
		res.StoredFloats += len(a)
	}
	if *out != "" {
		audio(*out+".wav", y, v.Rate)
		write(*out+".voice.json", v)
		write(*out+".json", res)
	}
	_, err = fmt.Fprintf(stdout, "%d,%g,%d,%d,%d,%d,%d,%g,%d,%.8f,%.6f,%.6f,%.6f,%.6f,%.4f,%.6f,%d,%g\n", v.PolesPerMode, v.Rise, v.Note, *note, v.RequestedModes, v.Hop, bandsUsed, *gain, *seed, res.Metrics.Score, res.Metrics.SpectralRMSEDB, res.Metrics.TimeRMSE, res.Metrics.EnvelopeRMSEDB, res.Metrics.DecayDiffDBPerS, res.Metrics.AttackRiseDiffMS, res.RTF, res.StoredFloats, v.TailWeight)
	return err
}

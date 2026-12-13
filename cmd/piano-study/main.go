// Command piano-study fits and evaluates offline piano model experiments.
// It never writes to the production asset tree.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"time"

	"github.com/cwbudde/algo-piano/analysis"
	"github.com/cwbudde/algo-piano/internal/fitcommon"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func read(path string) ([]float64, int) {
	x, s, e := fitcommon.ReadWAVMono(path)
	check(e)
	if len(x) < s/4 || (s != 44100 && s != 48000) {
		panic("expected at least 250 ms of 44.1/48 kHz audio")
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
		panic("invalid render")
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

func main() {
	ref := flag.String("ref", "reference/c4.wav", "evaluation recording")
	train := flag.String("train", "", "fit recording (default evaluation recording)")
	out := flag.String("out", "", "output path prefix for voice, WAV and report")
	load := flag.String("load", "", "render an exported voice instead of fitting")
	note := flag.Int("note", 60, "evaluation MIDI pitch")
	source := flag.Int("source-note", 60, "fit MIDI pitch")
	modes := flag.Int("modes", 24, "maximum sinusoidal modes")
	hop := flag.Int("hop", 1024, "samples per amplitude control step")
	bands := flag.Int("bands", 32, "diffuse bands, 0 to disable")
	gain := flag.Float64("noise", 1, "diffuse gain")
	seed := flag.Uint64("seed", 1, "noise seed")
	poles := flag.Int("poles", 0, "damped oscillators per partial, 0 retains the measured trajectory")
	rise := flag.Float64("rise", .032, "excitation rise duration in seconds")
	weight := flag.Float64("tail-weight", 0, "Exponential loss weighting in inverse seconds")
	limit := flag.Int("limit", 0, "retain this many energy-ranked poles, zero for all")
	tilt := flag.Float64("tilt", 0, "frequency exponent for pole ranking")
	points := flag.Int("points", 0, "total control points for sparse trajectories including endpoints")
	generations := flag.Int("generations", 0, "CMA generations for spectral balance and decay refinement")
	searchSeed := flag.Int64("search-seed", 1, "CMA seed")
	onset := flag.Float64("onset-low", 1, "diffuse gain below 2 kHz through 80 ms, fading to unity by 180 ms")
	flag.Parse()
	if !(*onset > 0 && *onset <= 1) {
		panic("onset-low must be in (0,1]")
	}
	if *points != 0 && (*points < 2*(*modes) || *poles != 0) {
		panic("sparse trajectories require two endpoints per mode and zero poles")
	}
	if *limit < 0 || !(*tilt >= -2 && *tilt <= 2) {
		panic("invalid pruning settings")
	}
	supplied := map[string]bool{}
	flag.Visit(func(f *flag.Flag) { supplied[f.Name] = true })
	if !(*weight >= 0 && *weight <= 10 && *gain >= 0 && *gain <= 100) || *poles < 0 || *poles > 12 || !(*rise > 0 && *rise <= .2) {
		panic("invalid pole options")
	}
	if *note < 21 || *note > 108 || *source < 21 || *source > 108 || *hop < 32 || *hop > 8192 || *bands < 0 || *bands > 256 || *modes < 1 || *modes > 128 {
		panic("invalid model settings")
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
		v = fitVoice(a, s, *source, *modes, *hop, *bands)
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
		panic("invalid voice")
	}
	v.prune(*limit, *tilt)
	evals := 0
	if *generations > 0 {
		if *train != "" || *note != v.Note || len(v.Noise) == 0 {
			panic("refinement requires a same-note training reference and diffuse bands")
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
	fmt.Printf("%d,%g,%d,%d,%d,%d,%d,%g,%d,%.8f,%.6f,%.6f,%.6f,%.6f,%.4f,%.6f,%d,%g\n", v.PolesPerMode, v.Rise, v.Note, *note, v.RequestedModes, v.Hop, bandsUsed, *gain, *seed, res.Metrics.Score, res.Metrics.SpectralRMSEDB, res.Metrics.TimeRMSE, res.Metrics.EnvelopeRMSEDB, res.Metrics.DecayDiffDBPerS, res.Metrics.AttackRiseDiffMS, res.RTF, res.StoredFloats, v.TailWeight)
}

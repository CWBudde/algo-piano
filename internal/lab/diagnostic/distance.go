package diagnostic

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/cwbudde/algo-piano/analysis"
	"github.com/cwbudde/algo-piano/internal/fitcommon"
	"github.com/cwbudde/algo-piano/internal/gate"
	"github.com/cwbudde/algo-piano/internal/render"
	"github.com/cwbudde/algo-piano/piano"
	"github.com/cwbudde/algo-piano/preset"
	"github.com/cwbudde/wav"
	"github.com/go-audio/audio"
)

func (c *command) distance(args []string) error {
	referencePath := c.String("reference", "reference/c4.wav", "Reference WAV path")
	candidatePath := c.String("candidate", "", "Candidate WAV path; if empty, render candidate from piano model")
	presetPath := c.String("preset", "assets/presets/default.json", "Preset JSON path for rendered candidate")
	note := c.Int("note", 60, "MIDI note for rendered candidate")
	velocity := c.Int("velocity", 100, "MIDI velocity for rendered candidate")
	sampleRate := c.Int("sample-rate", 48000, "Analysis sample rate in Hz")
	decayDBFS := c.Float64("decay-dbfs", -90.0, "Auto-stop threshold in dBFS for rendered candidate")
	decayHoldBlocks := c.Int("decay-hold-blocks", 6, "Consecutive below-threshold blocks required for stop")
	decayRelative := c.Bool("decay-relative", true, "Stop the auto-decay render N dB below the render's OWN running peak rather than N dB below full scale. "+
		"Relative makes the render length independent of the absolute output level, which is what makes output_gain score-invariant; "+
		"false restores the pre-2026-08-22 absolute threshold so numbers measured under it can be reproduced")
	minDuration := c.Float64("min-duration", 2.0, "Minimum rendered duration in seconds")
	maxDuration := c.Float64("max-duration", 30.0, "Maximum rendered duration in seconds")
	releaseAfter := c.Float64("release-after", 2.0, "Note hold time before NoteOff for rendered candidate")
	writeCandidate := c.String("write-candidate", "", "Optional path to write rendered candidate WAV")
	overwrite := c.Bool("overwrite", false, "Replace an existing --write-candidate file")
	jsonOut := c.Bool("json", false, "Print metrics as JSON")
	thresholdsPath := c.String("thresholds", "", "Optional gate threshold JSON path; exit 2 when a metric exceeds its max")
	if err := c.Parse(args); err != nil {
		return err
	}

	if *sampleRate <= 0 {
		return fmt.Errorf("invalid sample rate %d", *sampleRate)
	}
	ref, refSR, err := fitcommon.ReadWAVMono(*referencePath)
	if err != nil {
		return fmt.Errorf("failed to read reference: %w", err)
	}
	ref, err = fitcommon.ResampleIfNeeded(ref, refSR, *sampleRate)
	if err != nil {
		return fmt.Errorf("failed to resample reference: %w", err)
	}

	var cand []float64
	if *candidatePath != "" {
		candRaw, candSR, err := fitcommon.ReadWAVMono(*candidatePath)
		if err != nil {
			return fmt.Errorf("failed to read candidate: %w", err)
		}
		cand, err = fitcommon.ResampleIfNeeded(candRaw, candSR, *sampleRate)
		if err != nil {
			return fmt.Errorf("failed to resample candidate: %w", err)
		}
	} else {
		stereo, mono, err := renderCandidate(
			*presetPath,
			*note,
			*velocity,
			*sampleRate,
			*decayDBFS,
			*decayHoldBlocks,
			*decayRelative,
			*minDuration,
			*maxDuration,
			*releaseAfter,
		)
		if err != nil {
			return fmt.Errorf("failed to render candidate: %w", err)
		}
		cand = mono
		if *writeCandidate != "" {
			if err := saveCandidate(*writeCandidate, stereo, *sampleRate, *overwrite); err != nil {
				return fmt.Errorf("failed to write candidate wav: %w", err)
			}
		}
	}

	// The MIDI note is the only thing that says which pitch is being compared.
	// Without it the fundamental is estimated from the spectrum, and a
	// mis-estimated f0 biases every partial ratio derived from it.
	metrics := analysis.CompareWithOptions(ref, cand, *sampleRate, analysis.Options{MIDINote: *note}).Sanitized()
	if *jsonOut {
		enc := json.NewEncoder(c.out)
		enc.SetIndent("", "  ")
		if err := enc.Encode(metrics); err != nil {
			return fmt.Errorf("json encode failed: %w", err)
		}
		return c.runGate(*thresholdsPath, metrics)
	}

	c.printf("Reference frames: %d\n", metrics.ReferenceFrames)
	c.printf("Candidate frames: %d\n", metrics.CandidateFrames)
	c.printf("Aligned frames:   %d\n", metrics.AlignedFrames)
	c.printf("Lag:              %d samples (%.3f ms)\n", metrics.LagSamples, 1000.0*float64(metrics.LagSamples)/float64(metrics.SampleRate))
	c.printf("\n")
	c.printf("Component        Raw          Norm   Weight  Contribution\n")
	c.printf("─────────────────────────────────────────────────────────\n")
	printComp := func(name string, raw string, norm, weight float64, dominant bool) {
		contrib := norm * weight
		marker := ""
		if dominant {
			marker = " ◄"
		}
		c.printf("%-16s %-12s %5.1f%%  ×%.2f   → %.4f%s\n", name, raw, norm*100, weight, contrib, marker)
	}
	printComp("Time RMSE", fmt.Sprintf("%.6f", metrics.TimeRMSE), metrics.TimeNorm, analysis.WeightTime, metrics.Dominant == "time")
	printComp("Envelope RMSE", fmt.Sprintf("%.1f dB", metrics.EnvelopeRMSEDB), metrics.EnvelopeNorm, analysis.WeightEnvelope, metrics.Dominant == "envelope")
	printComp("Spectral RMSE", fmt.Sprintf("%.1f dB", metrics.SpectralRMSEDB), metrics.SpectralNorm, analysis.WeightSpectral, metrics.Dominant == "spectral")
	printComp("Decay diff", fmt.Sprintf("%.1f dB/s", metrics.DecayDiffDBPerS), metrics.DecayNorm, analysis.WeightDecay, metrics.Dominant == "decay")
	c.printf("─────────────────────────────────────────────────────────\n")
	c.printf("Score:            %.4f  (0 best, 1 worst)\n", metrics.Score)
	c.printf("Similarity:       %.2f%%\n", metrics.Similarity*100.0)
	c.printf("Dominant factor:  %s\n", metrics.Dominant)
	c.printf("\nDecay slopes: ref=%.1f dB/s  cand=%.1f dB/s\n", metrics.RefDecayDBPerS, metrics.CandDecayDBPerS)
	c.printf("\nSpectral bands:   low(0-500Hz)=%.1f dB  mid(500-2k)=%.1f dB  high(2k+)=%.1f dB\n",
		metrics.SpectralLowRMSEDB, metrics.SpectralMidRMSEDB, metrics.SpectralHighRMSEDB)

	c.printf("\nPartials:         f0=%.2f Hz  level=%.1f dB  freq=%.1f cents  tristimulus=%.3f\n",
		metrics.F0Hz, metrics.PartialLevelRMSEDB, metrics.PartialFreqRMSECents, metrics.TristimulusDistance)
	if metrics.AttackAvailable {
		c.printf("Attack:           rise ref=%.1f ms cand=%.1f ms (diff %.1f ms)  centroid ref=%.0f Hz cand=%.0f Hz (%.3f oct)\n",
			metrics.RefRiseTimeMS, metrics.CandRiseTimeMS, metrics.AttackRiseDiffMS,
			metrics.RefAttackCentroidHz, metrics.CandAttackCentroidHz, metrics.AttackCentroidRMSEOct)
	} else {
		c.printf("Attack:           unavailable (no rising onset in the compared window)\n")
	}

	c.printSaturationWarnings(metrics)

	return c.runGate(*thresholdsPath, metrics)
}

// runGate evaluates the threshold file at path against m, prints the verdict,
// and returns ErrGate when any enforced metric is breached. An empty path
// disables the gate entirely.
func (c *command) runGate(path string, m analysis.Metrics) error {
	if path == "" {
		return nil
	}
	spec, err := gate.LoadSpec(path)
	if err != nil {
		return err
	}
	breaches, worstUsed, worstMetric, err := gate.Evaluate(spec, m)
	if err != nil {
		return err
	}
	enforced := spec.EnforcedCount()
	if len(breaches) > 0 {
		for _, b := range breaches {
			fmt.Fprintln(os.Stderr, formatBreach(b))
		}
		fmt.Fprintf(os.Stderr, "gate: %d of %d enforced metrics breached\n", len(breaches), enforced)
		return ErrGate
	}
	c.printf("gate: PASS %d enforced metrics within thresholds\n", enforced)
	if worstMetric != "" {
		values := gate.MetricsByJSONTag(m)
		c.printf("gate: worst headroom %s %.2f/%.2f (%.0f%% of budget used)\n",
			worstMetric, values[worstMetric], *spec.Max[worstMetric], worstUsed*100.0)
	}
	return nil
}

// saturationWarning describes one component whose norm is pinned at 1.0.
type saturationWarning struct {
	name      string
	saturated bool
	raw       float64
	unit      string
	norm      float64
	normName  string
}

// printSaturationWarnings reports every component whose raw value has met or
// exceeded its normalization constant. Such a component is clamped to 1.0 and
// therefore contributes a constant to the score: it cannot distinguish two
// candidates and gives an optimizer no gradient at all. That is a property of
// the norm, not of the audio, and it is invisible in the score itself, so it
// is called out explicitly.
func (c *command) printSaturationWarnings(m analysis.Metrics) {
	warnings := []saturationWarning{
		{"time", m.TimeSaturated, m.TimeRMSE, "", analysis.NormTime, "NormTime"},
		{"envelope", m.EnvelopeSaturated, m.EnvelopeRMSEDB, " dB", analysis.NormEnvelope, "NormEnvelope"},
		{"spectral", m.SpectralSaturated, m.SpectralRMSEDB, " dB", analysis.NormSpectral, "NormSpectral"},
		{"decay", m.DecaySaturated, m.DecayDiffDBPerS, " dB/s", analysis.NormDecay, "NormDecay"},
		{"partial_level", m.PartialLevelSaturated, m.PartialLevelRMSEDB, " dB", analysis.NormPartialLevel, "NormPartialLevel"},
		{"partial_freq", m.PartialFreqSaturated, m.PartialFreqRMSECents, " cents", analysis.NormPartialFreq, "NormPartialFreq"},
		{"tristimulus", m.TristimulusSaturated, m.TristimulusDistance, "", analysis.NormTristimulus, "NormTristimulus"},
		{"decay_segment", m.DecaySegmentSaturated, m.DecaySegmentRMSEDBPerS, " dB/s", analysis.NormDecaySegment, "NormDecaySegment"},
	}
	first := true
	for _, w := range warnings {
		if !w.saturated {
			continue
		}
		if first {
			c.printf("\n")
			first = false
		}
		fmt.Fprintf(os.Stderr,
			"WARNING: %s component saturated (%.1f%s >= %s %.1f) - this component provides no gradient\n",
			w.name, w.raw, w.unit, w.normName, w.norm)
	}
	if m.AttackSaturated {
		if first {
			c.printf("\n")
		}
		fmt.Fprintf(os.Stderr,
			"WARNING: attack component saturated (rise %.1f ms >= NormAttackRise %.1f and centroid %.3f oct >= NormAttackCentroid %.3f) - this component provides no gradient\n",
			m.AttackRiseDiffMS, analysis.NormAttackRise, m.AttackCentroidRMSEOct, analysis.NormAttackCentroid)
	}
}

func renderCandidate(
	presetPath string,
	note int,
	velocity int,
	sampleRate int,
	decayDBFS float64,
	decayHoldBlocks int,
	decayRelative bool,
	minDuration float64,
	maxDuration float64,
	releaseAfter float64,
) ([]float32, []float64, error) {
	params, err := preset.LoadJSON(presetPath)
	if err != nil {
		return nil, nil, err
	}
	// Fall back to the shipped IR as the *room* stage of the radiation path, so
	// scoring never silently selects the legacy single-IR path as its default.
	piano.ApplyDefaultRoomIR(params)

	p := piano.NewPiano(sampleRate, 16, params)
	p.NoteOn(note, velocity)

	if decayHoldBlocks < 1 {
		decayHoldBlocks = 1
	}
	if minDuration < 0 {
		minDuration = 0
	}
	if maxDuration < minDuration {
		maxDuration = minDuration
	}

	minFrames := int(float64(sampleRate) * minDuration)
	maxFrames := int(float64(sampleRate) * maxDuration)
	releaseAtFrame := int(float64(sampleRate) * releaseAfter)
	if releaseAtFrame < 0 {
		releaseAtFrame = 0
	}
	if maxFrames < 1 {
		return nil, nil, errors.New("max duration too small")
	}

	detector := render.NewDecayDetector(decayDBFS, decayHoldBlocks, decayRelative)
	blockSize := 128
	framesRendered := 0
	noteReleased := false
	stereo := make([]float32, 0, maxFrames*2)

	for framesRendered < maxFrames {
		framesToRender := blockSize
		if framesRendered+framesToRender > maxFrames {
			framesToRender = maxFrames - framesRendered
		}
		if !noteReleased && framesRendered >= releaseAtFrame {
			p.NoteOff(note)
			noteReleased = true
		}
		block := p.Process(framesToRender)
		stereo = append(stereo, block...)
		framesRendered += framesToRender

		if framesRendered >= minFrames {
			if detector.Update(block) {
				break
			}
		} else {
			detector.Track(block)
		}
	}

	mono := fitcommon.StereoToMono64(stereo)
	return stereo, mono, nil
}

// saveCandidate writes stereo PCM16. It reserves a new file unless the caller
// asked to replace an existing one.
func saveCandidate(path string, samples []float32, rate int, overwrite bool) error {
	flags := os.O_CREATE | os.O_WRONLY | os.O_EXCL
	if overwrite {
		flags = os.O_CREATE | os.O_WRONLY | os.O_TRUNC
	}
	f, err := os.OpenFile(path, flags, 0666)
	if err != nil {
		return err
	}
	enc := wav.NewEncoder(f, rate, 16, 2, 1)
	err = enc.Write(&audio.Float32Buffer{
		Format: &audio.Format{SampleRate: rate, NumChannels: 2}, Data: samples, SourceBitDepth: 16,
	})
	err = errors.Join(err, enc.Close(), f.Close())
	if err != nil && !overwrite {
		return errors.Join(err, os.Remove(path))
	}
	return err
}

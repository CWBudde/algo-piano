package cli

import (
	"flag"
	"fmt"
	"io"
	"math"

	"github.com/cwbudde/algo-piano/internal/fitcommon"
	autostop "github.com/cwbudde/algo-piano/internal/render"
	"github.com/cwbudde/algo-piano/irsynth"
	"github.com/cwbudde/algo-piano/piano"
	"github.com/cwbudde/algo-piano/preset"
)

// renderPreset plays one note of a JSON preset to a stereo PCM16 WAV.
func renderPreset(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("pianolab render preset", flag.ContinueOnError)
	fs.SetOutput(out)
	note := fs.Int("note", 69, "MIDI note number (69 = A4 = 440 Hz)")
	velocity := fs.Int("velocity", 100, "MIDI velocity (0-127)")
	duration := fs.Float64("duration", 2.0, "Duration in seconds")
	decayDBFS := fs.Float64("decay-dbfs", math.Inf(1), "Auto-stop when stereo block RMS falls below this dBFS (e.g. -90). Disabled by default")
	decayHoldBlocks := fs.Int("decay-hold-blocks", 6, "Consecutive below-threshold blocks required to stop in auto-decay mode")
	decayRelative := fs.Bool("decay-relative", true, "Stop the auto-decay render N dB below the render's OWN running peak rather than N dB below full scale. "+
		"Relative makes the render length independent of the absolute output level, which is what makes output_gain score-invariant; "+
		"false restores the pre-2026-08-22 absolute threshold so numbers measured under it can be reproduced. "+
		"Only consulted when -decay-dbfs is set")
	minDuration := fs.Float64("min-duration", 0.5, "Minimum render duration in seconds when using -decay-dbfs")
	maxDuration := fs.Float64("max-duration", 20.0, "Maximum render duration in seconds when using -decay-dbfs")
	releaseAfter := fs.Float64("release-after", 0.12, "Send NoteOff after this many seconds in auto-decay mode")
	sampleRate := fs.Int("sample-rate", 48000, "Render sample rate in Hz")
	presetPath := fs.String("preset", "assets/presets/default.json", "Preset JSON file path")
	profile := fs.String("profile", "", "Optional core profile: low-cpu or high-accuracy")
	irPath := fs.String("ir", "", "IR WAV path override (optional)")
	output := fs.String("output", "output.wav", "Output WAV file path")
	overwrite := fs.Bool("overwrite", false, "Replace an existing --output file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	if !*overwrite {
		if err := available(*output); err != nil {
			return err
		}
	}

	params, err := preset.LoadJSON(*presetPath)
	if err != nil {
		return fmt.Errorf("load preset %q: %w", *presetPath, err)
	}
	if *profile != "" {
		if err := params.SetProfile(*profile); err != nil {
			return err
		}
	}
	if *irPath != "" {
		if params.RoomIRWavPath != "" {
			params.RoomIRWavPath = *irPath
		} else {
			params.IRWavPath = *irPath
		}
	}
	// Fall back to the shipped IR as the *room* stage of the radiation path.
	// The legacy single-IR field is only used when the caller or preset set it
	// explicitly, never as the default.
	piano.ApplyDefaultRoomIR(params)

	// Report the IR the engine will actually load for the room stage: either the
	// dual-IR room path or the legacy single-IR path it falls back to.
	reportedIR := params.RoomIRWavPath
	if reportedIR == "" {
		reportedIR = params.IRWavPath
	}
	if _, err := fmt.Fprintf(out, "Rendering note %d, velocity %d, for %.2f seconds at %d Hz (preset: %s, IR: %s)...\n", *note, *velocity, *duration, *sampleRate, *presetPath, reportedIR); err != nil {
		return err
	}

	const blockSize = 128
	p := piano.NewPiano(*sampleRate, 16, params)
	p.NoteOn(*note, *velocity)
	seconds := func(s float64) int { return int(float64(*sampleRate) * s) }

	var samples []float32
	frames := 0
	process := func(limit int) []float32 {
		n := min(blockSize, limit-frames)
		block := p.Process(n)
		samples = append(samples, block...)
		frames += n
		return block
	}
	if math.IsInf(*decayDBFS, 1) {
		for total := max(1, seconds(*duration)); frames < total; {
			process(total)
		}
	} else {
		least := seconds(*minDuration)
		most := max(least, seconds(*maxDuration))
		if most < 1 {
			most = blockSize
		}
		release := max(0, seconds(*releaseAfter))
		detector := autostop.NewDecayDetector(*decayDBFS, *decayHoldBlocks, *decayRelative)
		released := false
		for frames < most {
			if !released && frames >= release {
				p.NoteOff(*note)
				released = true
			}
			block := process(most)
			if frames < least {
				detector.Track(block)
			} else if detector.Update(block) {
				break
			}
		}
		scale := "below full scale"
		if *decayRelative {
			scale = fmt.Sprintf("below the render peak %.4f", detector.Peak())
		}
		if _, err := fmt.Fprintf(out, "Auto-stop at %d frames (%.3fs), threshold %.1f dB %s\n",
			frames, float64(frames)/float64(*sampleRate), *decayDBFS, scale); err != nil {
			return err
		}
	}
	if err := fitcommon.WriteStereoInterleavedWAV(*output, samples, *sampleRate); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Successfully wrote %s (%d frames)\n", *output, frames)
	return err
}

// synthesizeIR writes a synthetic stereo impulse response.
func synthesizeIR(args []string, out io.Writer) error {
	cfg := irsynth.DefaultConfig()
	fs := flag.NewFlagSet("pianolab ir", flag.ContinueOnError)
	fs.SetOutput(out)
	output := fs.String("output", "assets/ir/synth_96k.wav", "Output WAV path")
	overwrite := fs.Bool("overwrite", false, "Replace an existing --output file")
	fs.IntVar(&cfg.SampleRate, "sample-rate", cfg.SampleRate, "Output sample rate")
	fs.Float64Var(&cfg.DurationS, "duration", cfg.DurationS, "IR length in seconds")
	fs.IntVar(&cfg.Modes, "modes", cfg.Modes, "Number of damped modes")
	fs.Int64Var(&cfg.Seed, "seed", cfg.Seed, "Random seed")
	fs.Float64Var(&cfg.Brightness, "brightness", cfg.Brightness, "Spectral brightness control (>0)")
	fs.Float64Var(&cfg.StereoWidth, "stereo-width", cfg.StereoWidth, "Stereo decorrelation width")
	fs.Float64Var(&cfg.DirectLevel, "direct", cfg.DirectLevel, "Direct impulse level")
	fs.IntVar(&cfg.EarlyCount, "early", cfg.EarlyCount, "Number of early reflections")
	fs.Float64Var(&cfg.LateLevel, "late", cfg.LateLevel, "Diffuse late-tail level")
	fs.Float64Var(&cfg.LowDecayS, "low-decay", cfg.LowDecayS, "Low-frequency decay time (s)")
	fs.Float64Var(&cfg.HighDecayS, "high-decay", cfg.HighDecayS, "High-frequency decay time (s)")
	fs.Float64Var(&cfg.NormalizePeak, "normalize", cfg.NormalizePeak, "Peak normalization target")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	if !*overwrite {
		if err := available(*output); err != nil {
			return err
		}
	}
	left, right, err := irsynth.GenerateStereo(cfg)
	if err != nil {
		return err
	}
	if err := fitcommon.WriteStereoWAVLR(*output, left, right, cfg.SampleRate); err != nil {
		return err
	}
	var peak, sum float64
	for i := range left {
		l, r := float64(left[i]), float64(right[i])
		peak = max(peak, math.Abs(l), math.Abs(r))
		sum += l*l + r*r
	}
	_, err = fmt.Fprintf(out, "Wrote %s\nSampleRate: %d Hz, Duration: %.3f s, Samples: %d\nPeak: %.6f, RMS: %.6f\n",
		*output, cfg.SampleRate, cfg.DurationS, len(left), peak, math.Sqrt(sum/float64(2*len(left))))
	return err
}

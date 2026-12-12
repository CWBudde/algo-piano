package main

import (
	"flag"
	"fmt"
	"math"
	"os"

	"github.com/cwbudde/algo-piano/internal/render"
	"github.com/cwbudde/algo-piano/piano"
	"github.com/cwbudde/algo-piano/preset"
	"github.com/cwbudde/wav"
	"github.com/go-audio/audio"
)

func main() {
	// Command-line flags
	note := flag.Int("note", 69, "MIDI note number (69 = A4 = 440 Hz)")
	velocity := flag.Int("velocity", 100, "MIDI velocity (0-127)")
	duration := flag.Float64("duration", 2.0, "Duration in seconds")
	decayDBFS := flag.Float64("decay-dbfs", math.Inf(1), "Auto-stop when stereo block RMS falls below this dBFS (e.g. -90). Disabled by default")
	decayHoldBlocks := flag.Int("decay-hold-blocks", 6, "Consecutive below-threshold blocks required to stop in auto-decay mode")
	decayRelative := flag.Bool("decay-relative", true, "Stop the auto-decay render N dB below the render's OWN running peak rather than N dB below full scale. "+
		"Relative makes the render length independent of the absolute output level, which is what makes output_gain score-invariant; "+
		"false restores the pre-2026-08-22 absolute threshold so numbers measured under it can be reproduced. "+
		"Only consulted when -decay-dbfs is set")
	minDuration := flag.Float64("min-duration", 0.5, "Minimum render duration in seconds when using -decay-dbfs")
	maxDuration := flag.Float64("max-duration", 20.0, "Maximum render duration in seconds when using -decay-dbfs")
	releaseAfter := flag.Float64("release-after", 0.12, "Send NoteOff after this many seconds in auto-decay mode")
	sampleRate := flag.Int("sample-rate", 48000, "Render sample rate in Hz")
	presetPath := flag.String("preset", "assets/presets/default.json", "Preset JSON file path")
	profile := flag.String("profile", "", "Optional core profile: low-cpu or high-accuracy")
	irPath := flag.String("ir", "", "IR WAV path override (optional)")
	output := flag.String("output", "output.wav", "Output WAV file path")
	flag.Parse()

	// Create piano engine
	numChannels := 2 // stereo
	maxPolyphony := 16

	params, err := preset.LoadJSON(*presetPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading preset %q: %v\n", *presetPath, err)
		os.Exit(1)
	}
	if *profile != "" {
		if err := params.SetProfile(*profile); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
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
	fmt.Printf("Rendering note %d, velocity %d, for %.2f seconds at %d Hz (preset: %s, IR: %s)...\n", *note, *velocity, *duration, *sampleRate, *presetPath, reportedIR)

	p := piano.NewPiano(*sampleRate, maxPolyphony, params)

	// Trigger note
	p.NoteOn(*note, *velocity)

	blockSize := 128 // process in blocks
	autoStop := !math.IsInf(*decayDBFS, 1)

	var totalFrames int
	if !autoStop {
		totalFrames = int(float64(*sampleRate) * (*duration))
		if totalFrames < 1 {
			totalFrames = 1
		}
	}

	// Allocate output buffer.
	initialFrames := totalFrames
	if autoStop {
		initialFrames = int(float64(*sampleRate) * (*minDuration))
		if initialFrames < blockSize {
			initialFrames = blockSize
		}
	}
	samples := make([]float32, 0, initialFrames*numChannels)

	framesRendered := 0
	if autoStop {
		minFrames := int(float64(*sampleRate) * (*minDuration))
		maxFrames := int(float64(*sampleRate) * (*maxDuration))
		releaseAtFrame := int(float64(*sampleRate) * (*releaseAfter))
		if releaseAtFrame < 0 {
			releaseAtFrame = 0
		}
		if maxFrames < minFrames {
			maxFrames = minFrames
		}
		if maxFrames < 1 {
			maxFrames = blockSize
		}

		detector := render.NewDecayDetector(*decayDBFS, *decayHoldBlocks, *decayRelative)
		noteReleased := false
		for framesRendered < maxFrames {
			framesToRender := blockSize
			if framesRendered+framesToRender > maxFrames {
				framesToRender = maxFrames - framesRendered
			}

			if !noteReleased && framesRendered >= releaseAtFrame {
				p.NoteOff(*note)
				noteReleased = true
			}

			block := p.Process(framesToRender)
			samples = append(samples, block...)
			framesRendered += framesToRender

			if framesRendered >= minFrames {
				if detector.Update(block) {
					break
				}
			} else {
				detector.Track(block)
			}
		}
		totalFrames = framesRendered
		scale := "below full scale"
		if *decayRelative {
			scale = fmt.Sprintf("below the render peak %.4f", detector.Peak())
		}
		fmt.Printf("Auto-stop at %d frames (%.3fs), threshold %.1f dB %s\n",
			totalFrames, float64(totalFrames)/float64(*sampleRate), *decayDBFS, scale)
	} else {
		for framesRendered < totalFrames {
			framesToRender := blockSize
			if framesRendered+framesToRender > totalFrames {
				framesToRender = totalFrames - framesRendered
			}

			block := p.Process(framesToRender)
			samples = append(samples, block...)
			framesRendered += framesToRender
		}
	}

	// Write to WAV file
	file, err := os.Create(*output)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating output file: %v\n", err)
		os.Exit(1)
	}
	defer func() { _ = file.Close() }()

	// Create encoder with 16-bit PCM (audioFormat = 1)
	encoder := wav.NewEncoder(file, *sampleRate, 16, numChannels, 1)
	defer func() { _ = encoder.Close() }()

	// Create audio buffer
	buf := &audio.Float32Buffer{
		Format: &audio.Format{
			SampleRate:  *sampleRate,
			NumChannels: numChannels,
		},
		Data:           samples,
		SourceBitDepth: 16,
	}

	// Write the buffer
	if err := encoder.Write(buf); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing WAV file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Successfully wrote %s (%d frames)\n", *output, totalFrames)
}

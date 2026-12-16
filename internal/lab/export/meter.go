package export

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/cwbudde/algo-dsp/dsp/core"
	"github.com/cwbudde/algo-dsp/measure/loudness"
	"github.com/cwbudde/algo-dsp/measure/truepeak"
)

const (
	targetLUFS  = -17.6
	ceilingDBTP = -1.5
	blockFrames = 4096
)

type levels struct {
	integrated loudness.IntegratedResult
	peakDBTP   float64
}

func (l levels) gain() (float32, error) {
	// Missing integrated loudness (short or below gate) permits attenuation only.
	db := 0.0
	if l.integrated.Frames > 0 {
		plan, err := loudness.PlanNormalization(l.integrated, targetLUFS)
		if err != nil {
			return 0, err
		}
		db = plan.GainDB
	}
	return float32(core.DBToLinear(min(db, ceilingDBTP-l.peakDBTP))), nil
}

func measure(samples []float32) (levels, error) {
	return measureBlocks(len(samples)/2, func() ([]float32, error) {
		n := min(len(samples), 2*blockFrames)
		block := samples[:n]
		samples = samples[n:]
		return block, nil
	})
}

// Both meters see the same stereo frames. Only the interpolator needs a tail.
func measureBlocks(maxFrames int, next func() ([]float32, error)) (levels, error) {
	a, err := loudness.NewIntegratedAnalyzer(loudness.IntegratedConfig{SampleRate: sampleRate, Channels: 2, MaxFrames: int64(maxFrames)})
	if err != nil {
		return levels{}, err
	}
	peak, err := truepeak.NewMeter(2)
	if err != nil {
		return levels{}, err
	}
	var left, right [blockFrames]float32
	for {
		block, err := next()
		if err != nil {
			return levels{}, err
		}
		if len(block) == 0 {
			break
		}
		if err := peak.ProcessInterleaved32(block); err != nil {
			return levels{}, err
		}
		n := len(block) / 2
		for i := range n {
			left[i], right[i] = block[2*i], block[2*i+1]
		}
		if err := a.ProcessPlanar32([][]float32{left[:n], right[:n]}); err != nil {
			return levels{}, err
		}
	}
	peak.Flush()
	var peaks [2]float64
	if err := peak.PeaksInto(peaks[:]); err != nil {
		return levels{}, err
	}
	out := levels{peakDBTP: core.LinearToDB(max(peaks[0], peaks[1]))}
	for {
		done, err := a.FinishStep(1024)
		if errors.Is(err, loudness.ErrTooShort) || errors.Is(err, loudness.ErrBelowGate) {
			return out, nil
		}
		if err != nil {
			return levels{}, err
		}
		if done {
			break
		}
	}
	out.integrated, err = a.Result()
	return out, err
}

// Decode the written file to include codec-induced level changes in the report.
func measureEncoded(path string, frames int) (levels, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return levels{}, err
	}
	cmd := exec.Command("ffmpeg", "-v", "error", "-nostdin", "-xerror", "-i", abs, "-f", "f32le", "pipe:1")
	var log strings.Builder
	cmd.Stderr = &log
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return levels{}, err
	}
	if err = cmd.Start(); err != nil {
		return levels{}, err
	}
	var raw [8 * blockFrames]byte
	var samples [2 * blockFrames]float32
	// Allow for padding at codec frame boundaries.
	l, err := measureBlocks(frames+blockFrames, func() ([]float32, error) {
		n, err := io.ReadFull(pipe, raw[:])
		if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
			return nil, err
		}
		if n%8 != 0 {
			return nil, io.ErrUnexpectedEOF
		}
		block := samples[:n/4]
		if _, err := binary.Decode(raw[:n], binary.LittleEndian, block); err != nil {
			return nil, err
		}
		return block, nil
	})
	_ = pipe.Close()
	waitErr := cmd.Wait()
	if err != nil {
		return levels{}, err
	}
	if waitErr != nil {
		return levels{}, fmt.Errorf("ffmpeg: %w\n%s", waitErr, log.String())
	}
	return l, nil
}

func (l levels) report(w io.Writer, path string) error {
	level := l.integrated.LUFS
	if l.integrated.Frames == 0 {
		level = -70 // Preserve the EBU report floor.
	}
	peak := fmt.Sprintf("%.1f", l.peakDBTP)
	if math.IsInf(l.peakDBTP, -1) {
		peak = "-inf"
	}
	_, err := fmt.Fprintf(w, "%s   %.1f LUFS   %s dBTP\n", path, level, peak)
	return err
}

// Package export writes 48 kHz stereo listening renders.
package export

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/cwbudde/wav"
	"github.com/go-audio/audio"
)

const sampleRate = 48000

// Options selects the listening room, constant loudness gain and file metadata.
type Options struct {
	Room, Normalize         bool
	Title, Credit, Composer string
	Report                  io.Writer // optional decoded level report for normalized exports
}

// Write creates a new file without changing the interleaved stereo input.
// Only compressed formats require FFmpeg.
func Write(path string, stereo []float32, opts Options) error {
	ext := strings.ToLower(filepath.Ext(path))
	if ext != ".wav" && ext != ".mp3" && ext != ".flac" {
		return fmt.Errorf("unsupported output format %q", ext)
	}
	if len(stereo) == 0 || len(stereo)%2 != 0 {
		return errors.New("expected nonempty interleaved stereo audio")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	samples, err := prepare(stereo, opts)
	if err == nil {
		err = writeAudio(f, ext, samples, opts)
	}
	err = errors.Join(err, f.Close())
	if err != nil {
		return errors.Join(err, os.Remove(path))
	}
	if opts.Report != nil && opts.Normalize {
		var l levels
		if ext == ".wav" {
			l, err = measure(samples)
		} else {
			l, err = measureEncoded(path, len(samples)/2)
		}
		if err != nil {
			return fmt.Errorf("measuring %s: %w", path, err)
		}
		return l.report(opts.Report, path)
	}
	return nil
}

func prepare(samples []float32, opts Options) ([]float32, error) {
	if opts.Room {
		samples = Room(samples)
	}
	var peak float64
	for _, s := range samples {
		peak = max(peak, math.Abs(float64(s)))
	}
	if math.IsNaN(peak) || math.IsInf(peak, 0) {
		return nil, errors.New("non-finite sample")
	}
	if opts.Normalize && peak > 0 {
		l, err := measure(samples)
		if err != nil {
			return nil, err
		}
		gain, err := l.gain()
		if err != nil {
			return nil, err
		}
		if !opts.Room {
			samples = append([]float32(nil), samples...)
		}
		for i := range samples {
			samples[i] *= gain
		}
	} else if peak > 1 {
		return nil, fmt.Errorf("sample peak %.3f exceeds full scale, enable normalization", peak)
	}
	return samples, nil
}

func writeAudio(f *os.File, ext string, samples []float32, opts Options) error {
	if ext == ".wav" {
		enc := wav.NewEncoder(f, sampleRate, 32, 2, 3)
		enc.Metadata = &wav.Metadata{Title: opts.Title, Artist: "Algo Piano", Comments: opts.Credit}
		buf := &audio.Float32Buffer{Format: &audio.Format{SampleRate: sampleRate, NumChannels: 2}, Data: samples, SourceBitDepth: 32}
		if err := enc.Write(buf); err != nil {
			return err
		}
		return enc.Close()
	}
	args := []string{"-v", "error", "-metadata", "title=" + opts.Title, "-metadata", "artist=Algo Piano", "-metadata", "comment=" + opts.Credit, "-metadata", "composer=" + opts.Composer}
	if ext == ".mp3" {
		args = append(args, "-c:a", "libmp3lame", "-b:a", "320k", "-id3v2_version", "3")
	}
	// FFmpeg's fd protocol preserves seekability so the muxer can finalize headers.
	args = append(args, "-f", ext[1:], "fd:")
	var raw, log bytes.Buffer
	if err := binary.Write(&raw, binary.LittleEndian, samples); err != nil {
		return err
	}
	input := []string{"-hide_banner", "-nostats", "-xerror"}
	input = append(input, "-f", "f32le", "-ar", strconv.Itoa(sampleRate), "-ac", "2", "-i", "pipe:0")
	cmd := exec.Command("ffmpeg", append(input, args...)...)
	cmd.Stdin = &raw
	cmd.Stderr = &log
	cmd.Stdout = f
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ffmpeg: %w\n%s", err, log.String())
	}
	return nil
}

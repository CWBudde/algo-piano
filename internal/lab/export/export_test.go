package export

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/fitcommon"
)

func TestWriteWAV(t *testing.T) {
	t.Setenv("PATH", "")
	path := filepath.Join(t.TempDir(), "nested", "short.wav")
	input := []float32{.5, .25, -.25, -.5}
	if err := Write(path, input, Options{Title: "test", Credit: "credit"}); err != nil {
		t.Fatal(err)
	}
	if err := Write(path, []float32{0, 0}, Options{}); !errors.Is(err, os.ErrExist) {
		t.Fatalf("overwrite: %v", err)
	}
	x, sr, err := fitcommon.ReadWAVMono(path)
	if err != nil || sr != sampleRate || len(x) != 2 || x[0] != .375 || x[1] != -.375 {
		t.Fatalf("decoded %v at %d Hz: %v", x, sr, err)
	}
}

func TestWriteFailure(t *testing.T) {
	t.Setenv("PATH", "")
	for _, sample := range [][]float32{nil, {1}, {2, 2}, {float32(math.NaN()), 0}, {0, 0}} {
		path := filepath.Join(t.TempDir(), "fail.mp3")
		if err := Write(path, sample, Options{}); err == nil {
			t.Fatal("expected failure")
		}
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("partial output: %v", err)
		}
	}
}

func TestNormalize(t *testing.T) {
	samples := make([]float32, 2*sampleRate)
	for i := range sampleRate {
		x := float32(.02 * math.Sin(2*math.Pi*440*float64(i)/sampleRate))
		samples[2*i], samples[2*i+1] = x, x
	}
	for _, ext := range []string{"wav", "mp3", "flac"} {
		t.Run(ext, func(t *testing.T) {
			if ext == "wav" {
				t.Setenv("PATH", "")
			} else if _, err := exec.LookPath("ffmpeg"); err != nil {
				t.Skip("requires ffmpeg")
			}
			var report bytes.Buffer
			path := filepath.Join(t.TempDir(), "out."+ext)
			if err := Write(path, samples, Options{Title: "test", Credit: "test", Normalize: true, Room: true, Report: &report}); err != nil {
				t.Fatal(err)
			}
			var loudness, peak float64
			_, err := fmt.Sscanf(strings.TrimSpace(strings.TrimPrefix(report.String(), path)), "%f LUFS %f dBTP", &loudness, &peak)
			if err != nil || math.Abs(loudness+17.6) > .2 || peak > -1 {
				t.Fatal(report.String())
			}
			t.Log(report.String())
		})
	}
}

func TestRoom(t *testing.T) {
	dry := make([]float32, 2*sampleRate)
	dry[0], dry[1] = 1, 1
	wet := Room(dry)
	if len(wet) != len(dry) || wet[0] != 1 || wet[1] != 1 || wet[1018] <= 0 || wet[1019] != 0 || wet[1227] <= 0 || dry[1018] != 0 {
		t.Fatal("wrong room taps or changed input")
	}
}

func TestNormalizeShortAndBelowGate(t *testing.T) {
	quiet := make([]float32, 2*sampleRate)
	for i := range quiet {
		quiet[i] = 1e-6
	}
	for _, input := range [][]float32{{0, 0}, {.1, -.2}, quiet} {
		got, err := prepare(input, Options{Normalize: true})
		if err != nil || !slices.Equal(got, input) {
			t.Fatalf("unexpected change to %d samples: %v", len(input), err)
		}
	}
	for _, x := range []float32{float32(math.NaN()), float32(math.Inf(1))} {
		if _, err := prepare([]float32{x, 0}, Options{Normalize: true}); err == nil {
			t.Fatal("accepted nonfinite input")
		}
	}
}

func TestLinkedTruePeak(t *testing.T) {
	// Two adjacent peaks straddle a block boundary and end the clip.
	input := make([]float32, 2*(blockFrames+1))
	for i := len(input) - 4; i < len(input); i += 2 {
		input[i], input[i+1] = -.25, 1
	}
	before, err := measure(input)
	if err != nil || before.peakDBTP <= 0 {
		t.Fatalf("missed intersample peak: %v %v", before, err)
	}
	got, err := prepare(input, Options{Normalize: true})
	if err != nil {
		t.Fatal(err)
	}
	after, err := measure(got)
	if err != nil || math.Abs(after.peakDBTP-ceilingDBTP) > 1e-5 {
		t.Fatalf("peak: %v %v", after, err)
	}
	n := len(input)
	if input[n-1] != 1 || got[n-2] != -.25*got[n-1] {
		t.Fatal("input changed or stereo balance lost")
	}
}

// Reference readings from FFmpeg ebur128 on a 1 s stereo sine at 48 kHz.
func TestMeterReference(t *testing.T) {
	samples := make([]float32, 2*sampleRate)
	for i := range sampleRate {
		x := float32(.33 * math.Sin(2*math.Pi*1000*float64(i)/sampleRate))
		samples[2*i], samples[2*i+1] = x, -.2*x
	}
	l, err := measure(samples)
	if err != nil || math.Abs(l.integrated.LUFS+12.5) > .1 || math.Abs(l.peakDBTP+9.6) > .3 {
		t.Fatalf("meter: %+v %v", l, err)
	}
}

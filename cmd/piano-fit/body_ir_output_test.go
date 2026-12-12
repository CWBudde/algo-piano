package main

import (
	"math"
	"path/filepath"
	"testing"

	"github.com/cwbudde/algo-piano/piano"
	"github.com/cwbudde/algo-piano/preset"
)

func TestWriteOutputsPreservesHotBodyIRResponse(t *testing.T) {
	dir := t.TempDir()
	originalIR := []float32{2.469134, -3.75, 4, -0.1875}
	const originalGain = float32(0.75)
	params := piano.NewDefaultParams()
	params.BodyIRGain = originalGain
	req := outputRequest{
		outputIR:     filepath.Join(dir, "modal.wav"),
		outputPreset: filepath.Join(dir, "fitted.json"),
		sampleRate:   48000,
		bestParams:   params,
		bestBodyIR:   originalIR,
	}
	if err := writeOutputs(req); err != nil {
		t.Fatalf("writeOutputs: %v", err)
	}

	loaded, err := preset.LoadJSON(req.outputPreset)
	if err != nil {
		t.Fatalf("load written preset: %v", err)
	}
	if loaded.BodyIRGain != 3 { // peak 4 => exact power-of-two scale 4
		t.Fatalf("BodyIRGain = %g, want 3", loaded.BodyIRGain)
	}
	persisted, sampleRate, err := readWAVMono(loaded.BodyIRWavPath)
	if err != nil {
		t.Fatalf("read written body IR: %v", err)
	}
	if sampleRate != req.sampleRate {
		t.Fatalf("sample rate = %d, want %d", sampleRate, req.sampleRate)
	}
	if len(persisted) != len(originalIR) {
		t.Fatalf("body IR length = %d, want %d", len(persisted), len(originalIR))
	}
	for i, sample := range persisted {
		if math.Abs(sample) > 1 {
			t.Fatalf("persisted sample %d = %g, outside [-1,1]", i, sample)
		}
		got := sample * float64(loaded.BodyIRGain)
		want := float64(originalIR[i]) * float64(originalGain)
		if math.Abs(got-want) > 1e-6 {
			t.Fatalf("effective sample %d = %.9g, want %.9g", i, got, want)
		}
	}
}

func TestSingleIRStagePreservesFixedResponse(t *testing.T) {
	for _, body := range []bool{true, false} {
		dir := t.TempDir()
		p := piano.NewDefaultParams()
		p.BodyIRWavPath = filepath.Join(dir, "fixed-body.wav")
		p.RoomIRWavPath = filepath.Join(dir, "fixed-room.wav")
		req := outputRequest{outputIR: filepath.Join(dir, "out.wav"), outputPreset: filepath.Join(dir, "out.json"), sampleRate: 48000, bestParams: p}
		if body {
			req.bestBodyIR = []float32{1}
		} else {
			req.bestRoomIRL = []float32{1}
			req.bestRoomIRR = []float32{1}
		}
		prepareIRPaths(p, req.bestBodyIR, req.bestRoomIRL)
		if (p.BodyIRWavPath == "") != body || (p.RoomIRWavPath == "") == body {
			t.Fatalf("incorrect evaluation paths %q %q", p.BodyIRWavPath, p.RoomIRWavPath)
		}
		if err := writeOutputs(req); err != nil {
			t.Fatal(err)
		}
		loaded, err := preset.LoadJSON(req.outputPreset)
		if err != nil {
			t.Fatal(err)
		}
		if body && loaded.RoomIRWavPath != filepath.Join(dir, "fixed-room.wav") || !body && loaded.BodyIRWavPath != filepath.Join(dir, "fixed-body.wav") {
			t.Fatalf("lost fixed response %q %q", loaded.BodyIRWavPath, loaded.RoomIRWavPath)
		}
	}
}

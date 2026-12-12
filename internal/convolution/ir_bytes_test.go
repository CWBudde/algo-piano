//go:build !js

package convolution

import (
	"os"
	"testing"
)

const testIRPath = "../../assets/ir/default_96k.wav"

// impulse returns a unit impulse followed by silence.
func impulse(n int) []float32 {
	in := make([]float32, n)
	in[0] = 1.0
	return in
}

func readTestIR(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile(testIRPath)
	if err != nil {
		t.Fatalf("read %s: %v", testIRPath, err)
	}
	return data
}

func TestSoundboardConvolverSetIRFromBytesMatchesWAV(t *testing.T) {
	const rate = 48000
	fromFile := NewSoundboardConvolver(rate)
	if err := fromFile.SetIRFromWAV(testIRPath); err != nil {
		t.Fatalf("SetIRFromWAV: %v", err)
	}

	fromBytes := NewSoundboardConvolver(rate)
	if err := fromBytes.SetIRFromBytes(readTestIR(t)); err != nil {
		t.Fatalf("SetIRFromBytes: %v", err)
	}

	if fromFile.irLen != fromBytes.irLen {
		t.Fatalf("irLen mismatch: file=%d bytes=%d", fromFile.irLen, fromBytes.irLen)
	}

	in := impulse(4096)
	a := fromFile.Process(in)
	b := fromBytes.Process(in)
	if len(a) != len(b) {
		t.Fatalf("output length mismatch: %d vs %d", len(a), len(b))
	}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("sample %d differs: file=%v bytes=%v", i, a[i], b[i])
		}
	}
}

func TestBodyConvolverSetIRFromBytesMatchesWAV(t *testing.T) {
	const rate = 44100
	fromFile := NewBodyConvolver(rate)
	if err := fromFile.SetIRFromWAV(testIRPath, rate); err != nil {
		t.Fatalf("SetIRFromWAV: %v", err)
	}

	fromBytes := NewBodyConvolver(rate)
	if err := fromBytes.SetIRFromBytes(readTestIR(t), rate); err != nil {
		t.Fatalf("SetIRFromBytes: %v", err)
	}

	in := impulse(4096)
	a := fromFile.Process(in)
	b := fromBytes.Process(in)
	if len(a) != len(b) {
		t.Fatalf("output length mismatch: %d vs %d", len(a), len(b))
	}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("sample %d differs: file=%v bytes=%v", i, a[i], b[i])
		}
	}
}

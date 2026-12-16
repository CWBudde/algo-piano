package compact

import (
	"bytes"
	"errors"
	"flag"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/fitcommon"
)

func TestRunCompact(t *testing.T) {
	var out bytes.Buffer
	if err := Run([]string{"--help"}, &out); !errors.Is(err, flag.ErrHelp) || !strings.Contains(out.String(), "fit compact") {
		t.Fatalf("help: %v, %q", err, out.String())
	}
	dir := t.TempDir()
	ref := filepath.Join(dir, "tone.wav")
	prefix := filepath.Join(dir, "test", "voice")
	args := []string{"--ref", ref, "--out", prefix, "--modes", "2", "--bands", "0"}
	if err := Run(args, io.Discard); err == nil {
		t.Fatal("missing input accepted")
	}
	samples := tone()
	x := make([]float32, len(samples))
	for i, v := range samples {
		x[i] = float32(v)
	}
	if err := fitcommon.WriteMonoWAV(ref, x, 48000); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := Run(args, &out); err != nil || out.Len() == 0 {
		t.Fatalf("fit: %v, %s", err, out.String())
	}
	for _, suffix := range []string{".wav", ".voice.json", ".json"} {
		if info, err := os.Stat(prefix + suffix); err != nil || info.Size() == 0 {
			t.Fatalf("missing output %s: %v", suffix, err)
		}
	}
	if err := Run(args, io.Discard); err == nil || !strings.Contains(err.Error(), "keeping existing") {
		t.Fatalf("reused output: %v", err)
	}
	if err := Run([]string{"--ref", ref, "--load", prefix + ".voice.json"}, io.Discard); err != nil {
		t.Fatal(err)
	}
}

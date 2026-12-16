package dwg

import (
	"bytes"
	"errors"
	"flag"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/fitcommon"
	"github.com/cwbudde/algo-piano/piano"
	"github.com/cwbudde/algo-piano/preset"
)

func TestRunDWG(t *testing.T) {
	var out bytes.Buffer
	if err := Run([]string{"--help"}, &out); !errors.Is(err, flag.ErrHelp) || !strings.Contains(out.String(), "out/dwg.json") {
		t.Fatalf("help: %v, %q", err, out.String())
	}
	dir := t.TempDir()
	ref := filepath.Join(dir, "tone.wav")
	path := filepath.Join(dir, "test", "fitted.json")
	args := []string{"--reference", ref, "--preset", "../../../../assets/presets/default.json", "--output-preset", path,
		"--search", "random", "--max-evals", "2", "--workers", "2", "--min-duration", ".3", "--max-duration", ".5"}
	x := make([]float32, 24000)
	for i := range x {
		x[i] = float32(.4 * math.Sin(2*math.Pi*262*float64(i)/48000))
	}
	if err := fitcommon.WriteMonoWAV(ref, x, 48000); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := Run(args, &out); err != nil || !strings.Contains(out.String(), "Done evals=") {
		t.Fatalf("fit: %v, %s", err, out.String())
	}
	p, err := preset.LoadJSON(path)
	if err != nil {
		t.Fatal(err)
	}
	if p.StringModel != piano.StringModelDWG {
		t.Fatal(p.StringModel)
	}
	if _, err := os.Stat(path + ".report.json"); err != nil {
		t.Fatal(err)
	}
	if err := Run(args, io.Discard); err == nil || !strings.Contains(err.Error(), "keeping existing") {
		t.Fatalf("reused output: %v", err)
	}
}

func TestRunDWGGuards(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "existing")
	if err := os.WriteFile(path, []byte("existing"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"--report", path}, {"--trace", path}, {"--cpuprofile", path}, {"--sweep", "--sweep-out", path}} {
		if err := Run(args, io.Discard); err == nil || !strings.Contains(err.Error(), "keeping existing") {
			t.Errorf("%v: %v", args, err)
		}
	}
	if err := Run([]string{"--output-preset", path + "-new", "--trace", path + "-new"}, io.Discard); err == nil || !strings.Contains(err.Error(), "duplicate output") {
		t.Fatal(err)
	}
}

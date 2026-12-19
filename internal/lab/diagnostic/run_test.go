package diagnostic

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/analysis"
)

func TestRunIndependentFlags(t *testing.T) {
	for _, name := range []string{"piano-distance", "distance", "spectral-compare", "spectral", "piano-string-fit", "string-fit", "c4-attribution", "c4", "body-ir-audit", "body-ir"} {
		var help bytes.Buffer
		if err := Run([]string{name, "--help"}, &help); err != nil || !strings.Contains(help.String(), "-reference") {
			t.Fatalf("%s help: %v %q", name, err, help.String())
		}
		if err := Run([]string{name, "--unknown"}, io.Discard); err == nil {
			t.Fatalf("%s accepted invalid flag", name)
		}
	}
}

func TestGateResult(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gate.json")
	if err := os.WriteFile(path, []byte(`{"max":{"score":0.5}}`), 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	c := command{out: &out}
	if err := c.runGate(path, analysis.Metrics{Score: .4}); err != nil || !strings.Contains(out.String(), "gate: PASS") {
		t.Fatalf("passing gate: %v %q", err, out.String())
	}
	if err := c.runGate(path, analysis.Metrics{Score: .6}); !errors.Is(err, ErrGate) {
		t.Fatalf("failed gate returned %v", err)
	}
}

func TestCandidateNoOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "candidate.wav")
	x := []float32{.123, .12, .1, .09}
	if err := saveCandidate(path, x, 48000, false); err != nil {
		t.Fatal(err)
	}
	if err := saveCandidate(path, x, 48000, false); !errors.Is(err, os.ErrExist) {
		t.Fatalf("existing file: %v", err)
	}
	if err := saveCandidate(path, x, 48000, true); err != nil {
		t.Fatalf("requested replacement: %v", err)
	}
}

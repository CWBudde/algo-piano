package cli

import (
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/fitcommon"
)

func TestRenderPresetAndIR(t *testing.T) {
	t.Chdir("../../..") // Presets name their impulse responses from here.
	dir := t.TempDir()
	for _, c := range []struct {
		args   []string
		rate   int
		frames int
	}{
		{[]string{"render", "preset", "--note", "60", "--duration", "0.1"}, 48000, 4800},
		{[]string{"render", "preset", "--profile", "low-cpu", "--decay-dbfs", "-90", "--min-duration", "0.1", "--max-duration", "0.2"}, 48000, 9600},
		{[]string{"ir", "--sample-rate", "8000", "--duration", "0.1", "--modes", "4"}, 8000, 800},
	} {
		path := filepath.Join(dir, c.args[0]+c.args[len(c.args)-1]+".wav")
		args := append(c.args, "--output", path)
		if err := Run(args, io.Discard); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		x, rate, err := fitcommon.ReadWAVMono(path)
		if err != nil || rate != c.rate || len(x) != c.frames {
			t.Fatalf("%v: %d frames at %d Hz, %v", args, len(x), rate, err)
		}
		if err := Run(args, io.Discard); err == nil || !strings.Contains(err.Error(), "keeping existing") {
			t.Fatalf("%v replaced its output: %v", args, err)
		}
		if err := Run(append(args, "--overwrite"), io.Discard); err != nil {
			t.Fatal(err)
		}
	}
}

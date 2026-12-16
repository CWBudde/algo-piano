package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/fitcommon"
	metrics "github.com/cwbudde/algo-piano/internal/lab/evaluate"
	"github.com/cwbudde/algo-piano/internal/lab/performance"
)

func TestPitch(t *testing.T) {
	for s, want := range map[string]int{"A0": 21, "c4": 60, "Db4": 61, "c#4": 61, "bb3": 58, "C8": 108, "55": 55} {
		if k, err := key(s); err != nil || k != want {
			t.Errorf("%s: %d %v", s, k, err)
		}
	}
	for _, s := range []string{"", "A", "H2", "109", "C0", "C#8"} {
		if _, err := key(s); err == nil {
			t.Errorf("accepted %q", s)
		}
	}
}

func TestOfflineRoundTrip(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("PATH", "")
	dir := t.TempDir()
	input := filepath.Join(dir, "strike.wav")
	samples := make([]float32, rate/2)
	for i := range samples {
		u := min(1., float64(i+1)/(rate*.016))
		rise := u * u * u * (4 - 3*u + 14*u*u*(1-u)*(1-u))
		sec := float64(i) / rate
		samples[i] = float32(.5 * rise * math.Exp(-1.5*sec) * math.Cos(2*math.Pi*440*sec))
	}
	if err := fitcommon.WriteMonoFloat32WAV(input, samples, rate); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "tones.json.gz")
	args := []string{"fit", "tone", "--out", path, "--notes", "A4,B4", "--velocities", "32,96", "--modes", "1", "--duration", "0.5", "--prepared", input, input, input, input}
	if err := Run(args, io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := Run(args, io.Discard); err == nil {
		t.Fatal("overwriting a fit should fail")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	b, err := performance.DecodeBank(data)
	if err != nil || len(b.Zones) != 2 || b.Zones[0].High != 70 || b.Zones[1].High != 108 {
		t.Fatalf("zones: %v %v", b, err)
	}
	var report bytes.Buffer
	if err := Run([]string{"evaluate", path, "--note", "A4", "--prepared", input}, &report); err != nil {
		t.Fatal(err)
	}
	var result metrics.Errors
	if err := json.Unmarshal(report.Bytes(), &result); err != nil || result.Spectral > .5 || result.Tail != nil {
		t.Fatalf("unexpected result %s: %v", report.String(), err)
	}
	wav := filepath.Join(dir, "note.wav")
	args = []string{"render", "note", path, "--note", "A4", "--duration", "0.3", "--out", wav}
	if err := Run(args, io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := Run(args, io.Discard); err == nil {
		t.Fatal("overwriting a render should fail")
	}
	x, sr, err := fitcommon.ReadWAVMono(wav)
	if err != nil || sr != rate || len(x) != 14400 {
		t.Fatalf("invalid note %d %d %v", len(x), sr, err)
	}
}

func TestInvalidArguments(t *testing.T) {
	for _, args := range [][]string{
		{"render", "demo", "steinway", "--dynamics", "unknown"},
		{"render", "demo", "rhodes", "--dynamics", "balanced"},
		{"render", "demo", "rhodes", "--dynamics", "measured"},
		{"fit", "x", "--notes", "A4,A3", "--out", "x.json.gz"},
		{"fit", "x", "--velocities", "127,50", "--out", "x.json.gz"},
		{"fit", "x", "--out", "x.json.gz", "--notes", "60,62", "only-one.wav"},
		{"evaluate", "rhodes"}, {"render", "demo", "unknown"}, {"render", "note", "rhodes", "--velocity", "0"},
	} {
		if err := Run(args, io.Discard); err == nil {
			t.Errorf("accepted %v", args)
		}
	}
}

func TestPianoDynamics(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, mode := range []string{"original", "measured", "balanced"} {
		args := []string{"render", "note", "steinway", "--velocity", "32", "--duration", "0.2"}
		stem := "out/algo-piano-steinway-modal"
		if mode != "balanced" {
			args = append(args, "--dynamics", mode)
		}
		if mode != "original" {
			stem += "-" + mode
		}
		if err := Run(args, io.Discard); err != nil {
			t.Fatal(err)
		}
		x, _, err := fitcommon.ReadWAVMono(stem + "-60-v32.wav")
		if err != nil {
			t.Fatal(err)
		}
		var power float64
		for _, sample := range x {
			power += float64(sample) * float64(sample)
		}
		rms := math.Sqrt(power / float64(len(x)))
		if !(rms > 0) || (rms < .02) != (mode != "original") {
			t.Errorf("%s C4 soft strike RMS %g", mode, rms)
		}

		path := stem + "-rachmaninoff.mp3"
		if err := os.WriteFile(path, nil, 0600); err != nil {
			t.Fatal(err)
		}
		var report bytes.Buffer
		if err := Run([]string{"render", "demo", "steinway", "--dynamics", mode, "--reuse"}, &report); err != nil || !strings.Contains(report.String(), path) {
			t.Fatalf("reusing %s: %v %s", path, err, report.String())
		}
	}
}

func TestDatasetWorkflow(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", dir)
	t.Setenv("PATH", "")
	manifest := filepath.Join(dir, "instrument.json")
	raw := `{"name":"Test","notes":[69],"velocities":[24,60,120],"files":[["soft.wav","middle.wav","loud.wav"]]}`
	if err := os.WriteFile(manifest, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	for i, file := range []string{"soft.wav", "middle.wav", "loud.wav"} {
		x := make([]float32, 12000)
		for j := range x {
			phase := 2 * math.Pi * 440 * float64(j) / rate
			x[j] = float32(.5*math.Sin(phase) + float64(i)*.1*math.Sin(2*phase))
		}
		if err := fitcommon.WriteMonoWAV(filepath.Join(dir, file), x, rate); err != nil {
			t.Fatal(err)
		}
	}
	run := func(args ...string) string {
		t.Helper()
		var b bytes.Buffer
		if err := Run(args, &b); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		return b.String()
	}
	run("dataset", "prepare", manifest)
	bank := filepath.Join(dir, "test.json.gz")
	run("fit", manifest, "--modes", "1", "--duration", ".25", "--out", bank)
	path := filepath.Join(dir, "hold")
	run("evaluate", manifest, "--holdout", "velocity", "--modes", "1", "--duration", ".25", "--out", path)
	if s := run("report", path); !strings.Contains(s, "1 strike") {
		t.Fatal(s)
	}
	sweep := filepath.Join(dir, "sweep")
	if s := run("sweep", manifest, "--modes", "1,2", "--duration", ".25", "--out", sweep); !strings.Contains(s, "cached MIDI 69") {
		t.Fatal(s)
	}
	run("compare", manifest, "--baseline", "original", "--candidate", bank, "--out", filepath.Join(dir, "pair"))
}

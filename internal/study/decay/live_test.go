package decay

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestLiveSchedule(t *testing.T) {
	d := t.TempDir()
	for _, mode := range []string{"keyboard", "cpu"} {
		kit.WriteJSON(filepath.Join(d, mode+".json"), kit.NewObject("Replace", kit.NewObject()))
	}
	liveNative([]string{d})
	events := kit.ReadJSON(filepath.Join(d, "events.json")).([]any)
	cycle := len(kit.ReadJSON(here("../midi.json")).([]any)) + 18*16 + 2
	if len(events) != 2*cycle {
		t.Fatalf("got %d events, want %d", len(events), 2*cycle)
	}
	last := 0.0
	var chord []int
	for i, v := range events[:cycle] {
		a, b := v.(*kit.Object), events[i+cycle].(*kit.Object)
		if a.Float("time") < last || !kit.Equal(a.With("time", a.Float("time")+60), b) {
			t.Fatalf("out of order or mismatched event %d", i)
		}
		last = a.Float("time")
		if last == 39 {
			chord = append(chord, a.Int("key"))
		}
	}
	if !slices.Equal(chord, []int{64, 65, 76, 36, 48, 55, 60, 64, 72}) {
		t.Errorf("pedal and simultaneous strikes: %v", chord)
	}
	ov := kit.ReadObject(filepath.Join(d, "cpu-live.json")).Object("Replace")
	if ov.Text(kit.Root("piano/live_matched_test.go")) != here("live_matched_test.go.in") {
		t.Fatal("missing matched test overlay")
	}
}

// Replay published per-second data without timing the engine during unit tests.
func TestLiveReports(t *testing.T) {
	for _, name := range []string{"live", "batch"} {
		t.Run(name, func(t *testing.T) {
			d := t.TempDir()
			out := kit.MakeDir(d, name)
			prior := here("results", name)
			batch := name == "batch"
			modes := []string{"keyboard", "cpu"}
			matched := []string{"indexed", "fused", "simd", "gate", "both"}
			if batch {
				modes = []string{"before", "batch", "cheap"}
				matched = []string{"both", "batch", "cheap"}
			}
			log := func(file, data string) {
				kit.WriteFile(filepath.Join(d, file+".log"), []byte("=== RUN\n"+data+"PASS\n"))
			}
			log("matched", readText(filepath.Join(prior, "matched-seconds.csv")))
			matchedReport(d, out, "matched", matched)
			seconds := readText(filepath.Join(prior, "native-seconds.csv"))
			for _, mode := range modes {
				var rows strings.Builder
				for line := range strings.Lines(seconds) {
					if prefix, v, ok := strings.Cut(line, ","); ok && (prefix == mode || prefix == "mode") {
						rows.WriteString(v)
					}
				}
				file := mode
				if !batch {
					file += "-live"
				}
				log(file, rows.String())
			}
			nativeReport(d, out, modes, batch)
			for _, file := range []string{"matched.csv", "native.csv", "matched-seconds.csv", "native-seconds.csv"} {
				if readText(filepath.Join(out, file)) != readText(filepath.Join(prior, file)) {
					t.Errorf("%s differs from published table", file)
				}
			}
		})
	}
}

func TestBrowserCallbacks(t *testing.T) {
	d := t.TempDir()
	data := make([][]float64, 11250)
	for i := range data {
		data[i] = []float64{1, 5, float64(i) * 5}
	}
	// Callback 7312 starts just before the chord. The next one is inside it.
	data[7312][0] = 6
	data[7313][1] = 11
	run := kit.NewObject("hash", "same", "peak", 0.5, "calls", 0, "rows", data)
	for _, mode := range []string{"vector", "scalar"} {
		kit.WriteJSON(filepath.Join(d, mode+".browser"), run)
	}
	report := func() { browserReport(d, d, []string{"vector", "scalar"}, false) }
	report()
	rows := kit.ReadCSV(filepath.Join(d, "browser.csv"))
	if rows[1].Int("callbacks") != 7313 || rows[1].Int("over_budget") != 1 || rows[2].Int("over_budget") != 0 || rows[2].Int("gaps_over_two_periods") != 1 {
		t.Fatal("callbacks assigned to incorrect windows")
	}
	kit.WriteJSON(filepath.Join(d, "scalar.browser"), run.With("hash", "different"))
	if err := kit.Run(report); err == nil || !strings.Contains(err.Error(), "hashes differ") {
		t.Fatalf("expected hash mismatch, got %v", err)
	}
}

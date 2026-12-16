package decay

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// The live tests print a CSV table between the Go test banner and footer.
func liveLog(path string, count int) []*kit.Object {
	lines := strings.Split(strings.TrimSpace(readText(path)), "\n")
	kit.Assert(len(lines) >= count+3 && lines[len(lines)-1] == "PASS", "incomplete test log %s", path)
	table := kit.Must(csv.NewReader(strings.NewReader(strings.Join(lines[1:count+2], "\n"))).ReadAll())
	kit.Assert(len(table) == count+1, "expected %d records in %s", count, path)
	rows := make([]*kit.Object, count)
	for i, cells := range table[1:] {
		row := kit.NewObject()
		for j, v := range cells {
			row.Set(table[0][j], v)
		}
		rows[i] = row
	}
	return rows
}

func liveTable(out, name string, rows []*kit.Object) {
	header := rows[0].Keys()
	kit.WriteTable(filepath.Join(out, name+".csv"), header, kit.Map(rows, func(row *kit.Object) []any { return kit.Map(header, row.Get) }))
}

func liveReport(args []string) {
	d := liveDir(args, "live-report")
	folder := "live"
	native := []string{"keyboard", "cpu"}
	matched := []string{"indexed", "fused", "simd", "gate", "both"}
	browser := []string{"original", "vector", "scalar"}
	batch := os.Getenv("BATCH") == "1"
	if batch {
		folder = "batch"
		native = []string{"before", "batch", "cheap"}
		matched = []string{"both", "batch", "cheap"}
		browser = []string{"vector", "batch", "cheap"}
	}
	out := kit.MakeDir(d, folder)
	if batch && kit.Exists(filepath.Join(d, "avx.log")) {
		matchedReport(d, out, "avx", matched)
	}
	matchedReport(d, out, "matched", matched)
	nativeReport(d, out, native, batch)
	browserReport(d, out, browser, batch)
}

func matchedReport(d, out, name string, modes []string) {
	data := liveLog(filepath.Join(d, name+".log"), 12*len(modes))
	var summary [][]any
	for _, mode := range modes {
		var means []float64
		over := 0
		var first, last string
		for _, r := range data {
			if r.Text("mode") != mode {
				continue
			}
			if len(means) == 0 {
				first = r.Text("awake")
			}
			last = r.Text("awake")
			means = append(means, r.Float("mean_ms"))
			over += r.Int("over_budget")
		}
		kit.Assert(len(means) == 12, "expected 12 rows for %s in %s", mode, name)
		summary = append(summary, []any{mode, 4500, kit.Decimals(kit.Mean(means), 5), over, first, last})
	}
	liveTable(out, name+"-seconds", data)
	kit.WriteTable(filepath.Join(out, name+".csv"), strings.Fields("mode blocks mean_ms over_budget awake_at_1s awake_at_12s"), summary)
}

func nativeReport(d, out string, modes []string, batch bool) {
	var seconds []*kit.Object
	var summary [][]any
	for _, mode := range modes {
		name := mode
		if !batch {
			name += "-live"
		}
		rows := liveLog(filepath.Join(d, name+".log"), 120)
		for _, r := range rows {
			seconds = append(seconds, kit.NewObject("mode", mode).Update(r))
		}
		for _, span := range [][2]int{{0, 120}, {0, 60}, {60, 120}, {60, 99}, {99, 117}, {117, 120}} {
			a, b := span[0], span[1]
			var mean, peak, slow float64
			var over, late int
			for _, r := range rows[a:b] {
				mean += r.Float("mean_ms")
				slow = max(slow, r.Float("max_ms"))
				peak = max(peak, r.Float("peak"))
				over += r.Int("over_budget")
				late += r.Int("late_finish")
			}
			summary = append(summary, []any{mode, a, b, 375 * (b - a), kit.Decimals(mean/float64(b-a), 4), slow, over, late, peak})
		}
	}
	liveTable(out, "native-seconds", seconds)
	kit.WriteTable(filepath.Join(out, "native.csv"), strings.Fields("mode start end blocks mean_ms max_ms over_budget late_finish peak"), summary)
}

// Assign each 256-frame callback to the second of its first sample at 48 kHz.
func callbackIndex(sec int) int { return (sec*48000 + 255) / 256 }

func browserReport(d, out string, modes []string, batch bool) {
	var summary, seconds [][]any
	hashes := kit.NewObject()
	for _, mode := range modes {
		run := kit.ReadObject(filepath.Join(d, mode+".browser"))
		x := run.Rows("rows")
		kit.Assert(len(x) == callbackIndex(60), "expected 60 seconds of callbacks for %s", mode)
		for _, row := range x {
			kit.Assert(len(row) == 3 && kit.Finite(row), "invalid %s callback", mode)
		}
		hashes.Set(mode, run.Text("hash"))
		for _, span := range [][2]int{{0, 60}, {0, 39}, {39, 57}, {57, 60}} {
			a, b := span[0], span[1]
			group := x[callbackIndex(a):callbackIndex(b)]
			last := group[len(group)-1]
			duration := (last[2] + last[0] - group[0][2]) / 1000
			costs := kit.Column(group, 0)
			gaps := 0
			for _, r := range group {
				if r[1] > 512.0/48 {
					gaps++
				}
			}
			summary = append(summary, []any{mode, a, b, len(group), kit.Decimals(duration, 4), kit.Decimals(kit.Mean(costs), 4),
				kit.Decimals(kit.Percentile(costs, 95), 3), kit.Decimals(kit.Percentile(costs, 99), 3), kit.Decimals(slices.Max(costs), 3),
				overBudget(costs), gaps, kit.Decimals(run.Float("peak"), 7), run.Int("calls")})
		}
		for i := range 60 {
			group := x[callbackIndex(i):callbackIndex(i+1)]
			costs := kit.Column(group, 0)
			seconds = append(seconds, []any{mode, i, len(group), kit.Decimals(kit.Mean(costs), 4), overBudget(costs), kit.Decimals(slices.Max(kit.Column(group, 1)), 4)})
		}
		if mode == "cheap" {
			residual := run.List("residual")
			kit.Assert(len(residual) == 4, "expected four browser residuals")
			liveTable(out, "browser-residual", kit.Map(residual, func(v any) *kit.Object {
				r := v.(*kit.Object)
				kit.Assert(kit.Finite([]float64{r.Float("relative_db")}), "nonfinite browser residual")
				return r
			}))
		}
	}
	kit.WriteTable(filepath.Join(out, "browser.csv"), strings.Fields("mode start end callbacks span_s mean_ms p95_ms p99_ms max_ms over_budget gaps_over_two_periods peak_full_run simd_calls_full_run"), summary)
	kit.WriteTable(filepath.Join(out, "browser-seconds.csv"), strings.Fields("mode second callbacks mean_ms over_budget max_interval_ms"), seconds)
	kit.WriteFile(filepath.Join(out, "left-sha256.json"), append(kit.Must(json.MarshalIndent(hashes, "", "  ")), '\n'))
	other := "scalar"
	if batch {
		other = "batch"
	}
	kit.Assert(hashes.Text("vector") == hashes.Text(other), "vector and %s hashes differ", other)
}

func overBudget(costs []float64) int {
	count := 0
	for _, v := range costs {
		if v > 256.0/48 {
			count++
		}
	}
	return count
}

// batchChecks compares held waveforms and pedal metrics to the gated SIMD baseline.
func batchChecks(args []string) {
	d := liveDir(args, "batch-checks")
	kit.Assert(os.Getenv("BATCH") == "1", "batch-checks requires BATCH=1")
	out := kit.MakeDir(d, "batch")
	holds := cpuRecords(d, "check.log", "held,")
	prior := kit.ReadCSV(here("results/cpu/holds.csv"))
	reference := kit.Map(prior, func(r *kit.Object) []any { return kit.Map(r.Keys(), r.Get) })
	slices.SortFunc(reference, compareRecords)
	kit.Assert(len(holds) == 270 && slices.EqualFunc(holds, reference, func(a, b []any) bool { return slices.Equal(a, b) }), "held waveforms differ")
	diff := cpuRecords(d, "check.log", "compare,")
	kit.Assert(len(diff) == 12, "expected 12 comparisons")
	for _, row := range diff {
		kit.Assert(len(row) == 5 && (row[2] != "batch" || kit.Number(row[4]) == 0), "unexpected comparison %v", row)
	}
	kit.WriteTable(filepath.Join(out, "differences.csv"), strings.Fields("rate pedal mode relative_db max_abs"), diff)
	baseline := kit.ReadCSV(here("results/cpu/release.csv"))
	byKey := map[[3]string]*kit.Object{}
	for _, r := range baseline {
		if r.Text("mode") == "both" {
			byKey[[3]string{r.Text("rate"), r.Text("lowest_midi"), r.Text("pedal")}] = r
		}
	}
	metrics := baseline[0].Keys()[4:]
	maxima := make([]float64, len(metrics))
	var release []*kit.Object
	for _, row := range cpuRecords(d, "release.log", "measure,") {
		kit.Assert(len(row) == 4+len(metrics), "unexpected measurement %v", row)
		key := [3]string(kit.Map(row[1:4], kit.Text))
		ref := byKey[key]
		kit.Assert(ref != nil, "unexpected release case %v", key)
		delete(byKey, key)
		result := kit.NewObject("rate", key[0], "lowest_midi", key[1], "pedal", key[2])
		for i, k := range metrics {
			delta := kit.Decimals(kit.Number(row[i+4])-ref.Float(k), 4)
			result.Set(k, row[i+4])
			result.Set("delta_"+k, delta)
			maxima[i] = max(maxima[i], math.Abs(delta))
		}
		release = append(release, result)
	}
	kit.Assert(len(release) == 18 && len(byKey) == 0, "incomplete release measurements")
	liveTable(out, "release", release)
	for i, k := range metrics {
		fmt.Println(k, kit.Repr(maxima[i]))
	}
}

package pnc

import (
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/cwbudde/algo-dsp/measure/music/align"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// predictStrike fits one take to another. The attack determines a delay and a
// nonnegative gain, the late audio never affects the fit.
func predictStrike(y, x []float64) *kit.Object {
	fitter := kit.Must(align.NewDelayFitter(x, trainEnd, lagLimit))
	fit := kit.Must(fitter.Fit(y[:trainEnd], separate))
	shifted := align.Shift(x, fit.Lag)
	row := kit.NewObject("lag_ms", fit.Lag*1000/kit.SampleRate, "gain", fit.Gain, "margin", fit.Margin,
		"bound", int(kit.Number(math.Abs(fit.Lag) >= lagLimit-1)))
	kit.Assert(kit.Peak(y[:trainEnd]) > 0 && kit.Peak(y[testStart:testEnd]) > 0, "silent analysis window")
	scaled := kit.Scaled(shifted, fit.Gain)
	for _, w := range []struct {
		name string
		a, b int
	}{{"train", 0, trainEnd}, {"test", testStart, testEnd}} {
		for _, e := range []struct {
			name string
			x    []float64
		}{{"raw", x}, {"timing", shifted}, {"fit", scaled}} {
			row.Set(e.name+"_"+w.name+"_db", db(errorRatio(y[w.a:w.b], e.x[w.a:w.b])))
		}
	}
	return row
}

// measureRepeats shows how well one isolated strike predicts another on the
// same key. Each row averages the scores of both directions. Human velocity
// labels are estimates, so the distributions are context for the chord
// residuals and neither a bound nor a measurement of string coupling.
func measureRepeats(args []string) {
	kit.Args(args, 1, 1, "pnc repeats DIR")
	var rows []*kit.Object
	for _, piano := range Acoustic {
		for _, k := range Keys {
			path := filepath.Join(args[0], piano, k.name+".npz")
			if !kit.Exists(path) {
				continue
			}
			data := loadTakes(path)
			signals := make([][]float64, len(data.take))
			kit.Parallel(len(signals), 8, func(i int) { signals[i], _ = crop(Clean(data.take[i])) })
			var group []*kit.Object
			var picks [][]int
			for _, p := range kit.Combinations(len(signals), 2) {
				i, j := p[0], p[1]
				delta := int(math.Abs(float64(int(data.v.Data[i]) - int(data.v.Data[j]))))
				name := "near1to5"
				switch {
				case piano == "Disk2":
					if delta != 10 {
						continue
					}
					name = "adjacent10"
				case delta > 5:
					continue
				case delta == 0:
					name = "exact"
				}
				group = append(group, kit.NewObject("piano", piano, "label", k.name, "midi", k.midi, "group", name,
					"i", i, "j", j, "velocity_i", data.cell(i), "velocity_j", data.cell(j), "delta", delta))
				picks = append(picks, p)
			}
			kit.Parallel(len(group), 8, func(n int) {
				i, j, pair := picks[n][0], picks[n][1], group[n]
				a, b := predictStrike(signals[j], signals[i]), predictStrike(signals[i], signals[j])
				for _, key := range a.Keys() {
					if strings.HasSuffix(key, "_db") {
						pair.Set(key, (a.Float(key)+b.Float(key))/2)
					}
					pair.Set("i_to_j_"+key, a.Get(key))
					pair.Set("j_to_i_"+key, b.Get(key))
				}
			})
			rows = append(rows, group...)
		}
	}
	kit.WriteCSV(filepath.Join(args[0], "repeats.csv"), rows)
	fmt.Println("piano group pairs keys median_raw_db median_timing_db fit_test_db_q25_q50_q75")
	for _, piano := range Acoustic {
		for _, name := range []string{"exact", "near1to5", "within5", "adjacent10"} {
			labels := map[string]bool{}
			var raw, timing, fit []float64
			for _, r := range rows {
				if r.Text("piano") == piano && (r.Text("group") == name || name == "within5" && r.Float("delta") <= 5) {
					labels[r.Text("label")] = true
					raw = append(raw, r.Float("raw_test_db"))
					timing = append(timing, r.Float("timing_test_db"))
					fit = append(fit, r.Float("fit_test_db"))
				}
			}
			if len(raw) > 0 {
				fmt.Println(piano, name, len(raw), len(labels),
					kit.Decimals(kit.Median(raw), 3), kit.Decimals(kit.Median(timing), 3),
					kit.Decimals(kit.Percentile(fit, 25), 3), kit.Decimals(kit.Percentile(fit, 50), 3),
					kit.Decimals(kit.Percentile(fit, 75), 3))
			}
		}
	}
}

// summarize prints descriptive medians, one vote per take, with no
// independence assumption.
func summarize(args []string) {
	kit.Args(args, 1, 1, "pnc summarize DIR")
	report := func(table, fields string, by, absolute []string, keep func(r *kit.Object) bool) {
		type group struct {
			labels []string
			rows   []*kit.Object
		}
		groups := map[string]*group{}
		for _, r := range kit.ReadCSV(filepath.Join(args[0], table+".csv")) {
			if keep != nil && !keep(r) {
				continue
			}
			name := r.Text("piano")
			if strings.HasPrefix(name, "Kont") || strings.HasPrefix(name, "Teq") {
				name = strings.TrimRight(name, "123")
			}
			r.Set("group", name)
			if r.Has("id") {
				r.Set("reg", r.Text("id")[:2])
			}
			labels := kit.Map(by, r.Text)
			k := strings.Join(labels, "\x00")
			if groups[k] == nil {
				groups[k] = &group{labels: labels}
			}
			groups[k].rows = append(groups[k].rows, r)
		}
		fmt.Println(table, strings.Join(by, " "), "n", fields)
		names := []string{}
		for k := range groups {
			names = append(names, k)
		}
		sort.Strings(names)
		for _, k := range names {
			g := groups[k]
			fmt.Print(strings.Join(g.labels, " "), " ", len(g.rows))
			for _, f := range strings.Fields(fields) {
				fmt.Printf(" %.5g", kit.Median(kit.Map(g.rows, func(r *kit.Object) float64 {
					if slices.Contains(absolute, f) {
						return math.Abs(r.Float(f))
					}
					return r.Float(f)
				})))
			}
			fmt.Println()
		}
	}
	report("triads", "raw_test_db timing_test_db fit_train_db fit_test_db fit_spec power_spec band_5000_delta_db",
		[]string{"group"}, nil, nil)
	report("windows", "chord_drop_ms train80 residual_150 level_400 late80", []string{"group", "reg"}, nil, nil)
	report("triads", "fit_train_db fit_test_db", []string{"group"}, nil,
		func(r *kit.Object) bool { return r.Int("mismatch") <= 5 })
	report("repeats", "fit_train_db fit_test_db", []string{"piano", "delta"}, nil,
		func(r *kit.Object) bool { d := r.Int("delta"); return d == 0 || d == 10 })
	report("predictions", "spectral attack tail_db brightness_db sum_spec level_sum_spec",
		[]string{"piano", "model"}, []string{"tail_db", "brightness_db"}, nil)
	report("singles", "spectral attack tail_db", []string{"model", "training"}, []string{"tail_db"}, nil)
	report("interaction", "sum_early sum_late held_late dampers_late spectral", []string{"model", "condition"}, nil, nil)
}

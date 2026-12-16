package pnc

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

var models = []string{"modal", "dwg"}

// shape compares the first 1.5 s of two strikes, each normalized once on its
// attack.
func shape(x, y []float64) *kit.Object {
	x = kit.Scaled(x, 1/kit.RMS(x[:9600]))
	y = kit.Scaled(y, 1/kit.RMS(y[:9600]))
	a, b := spectra(x[:trainEnd]), spectra(y[:trainEnd])
	c, d := spectra(x[testStart:testEnd]), spectra(y[testStart:testEnd])
	unit := func(s [][]float64) [][]float64 {
		n := norm2(s)
		return kit.Map(s, func(row []float64) []float64 { return kit.Scaled(row, 1/n) })
	}
	return kit.NewObject(
		"spectral", distance(spectra(x[:testEnd]), spectra(y[:testEnd])),
		"attack", distance(a, b),
		"tail_shape", distance(unit(c), unit(d)),
		"tail_db", db(kit.Power(y[testStart:testEnd])/kit.Power(x[testStart:testEnd])),
		"brightness_db", db(kit.Sum(levels(b)[3:])/kit.Sum(levels(a)[3:])),
		"drop_ms", int(decayTime(y)-decayTime(x)),
	)
}

// loadRender reads two seconds of engine output below full scale.
func loadRender(path string) []float64 {
	x := kit.ReadF32(path)
	peak := kit.Peak(x)
	kit.Assert(len(x) == 2*kit.SampleRate && kit.Finite(x) && peak > 0 && peak < 1, "unexpected render %s", path)
	return x
}

// target holds the level curve of one isolated key.
type target struct{ velocity, level []float64 }

func readTargets(path string) (map[string]target, []*kit.Object) {
	rows := kit.ReadCSV(path)
	out := map[string]target{}
	for _, r := range rows {
		t := out[r.Text("label")]
		t.velocity = append(t.velocity, r.Float("velocity"))
		t.level = append(t.level, r.Float("attack_rms"))
		out[r.Text("label")] = t
	}
	return out, rows
}

func predictChord(folder, model string, t triad, targets map[string]target) (line *kit.Object, checks, singles []*kit.Object) {
	id := t.row.Text("id")
	load := func(arm, condition string) []float64 {
		return loadRender(filepath.Join(folder, "renders", fmt.Sprintf("%s-%s-%s-%s.f32", model, id, condition, arm)))
	}
	meta := kit.NewObject("piano", filepath.Base(folder), "model", model, "id", id,
		"velocity", t.row.Get("velocity"), "mismatch", t.row.Get("mismatch"))
	var chord, solo []float64
	for _, condition := range []string{"off", "coupling", "resonance", "default"} {
		chord, solo = load("chord", condition), load("solo", condition)
		held := load("held", condition)
		r := meta.Clone()
		r.Set("condition", condition)
		for _, s := range []struct {
			name string
			x    []float64
		}{{"sum", solo}, {"held", held}} {
			r.Set(s.name+"_early", db(errorRatio(chord[:trainEnd], s.x[:trainEnd])))
			r.Set(s.name+"_late", db(errorRatio(chord[testStart:testEnd], s.x[testStart:testEnd])))
		}
		r.Set("dampers_late", db(errorRatio(held[testStart:testEnd], solo[testStart:testEnd])))
		r.Set("peak", kit.Peak(chord))
		r.Set("spectral", shape(t.chord, Clean(chord)).Get("spectral"))
		checks = append(checks, r)
	}
	x := [][]float64{load("solo1", "default"), load("solo2", "default"), load("solo3", "default")}
	for i, v := range kit.Added(x...) {
		kit.Assert(math.Abs(v-solo[i]) <= 2e-7+1e-5*math.Abs(solo[i]), "solos do not add up at sample %d", i)
	}
	line = meta.Clone().Update(shape(t.chord, Clean(chord)))
	line.Set("sum_spec", shape(t.chord, Clean(solo)).Get("spectral"))
	// Level estimates come from the three training singles only. Compare the
	// prediction to the equalized engine sum without retraining anything.
	labels := chordNotes(filepath.Base(folder), id[:2])
	scaled := make([][]float64, 3)
	for i, n := range labels {
		level := kit.Interp(t.row.Float("velocity"), targets[n].velocity, targets[n].level)
		scaled[i] = kit.Scaled(x[i], level/kit.RMS(x[i][:9600]))
	}
	line.Set("level_sum_spec", shape(t.chord, Clean(kit.Added(scaled...))).Get("spectral"))
	if filepath.Base(folder) == "Disk2" {
		for i, n := range labels {
			r := meta.Clone()
			r.Set("label", n)
			r.Set("training", int(kit.Number(slices.Contains(targets[n].velocity, t.row.Float("velocity")))))
			singles = append(singles, r.Update(shape(t.solos[i], Clean(x[i]))))
		}
	}
	return line, checks, singles
}

// evaluate measures prediction errors on held-out chords and the engine's own
// null conditions.
func evaluate(args []string) {
	kit.Args(args, 1, 1, "pnc evaluate DIR")
	var results, checks, singles []*kit.Object
	for _, name := range Acoustic {
		folder := filepath.Join(args[0], name)
		targets, samples := readTargets(filepath.Join(folder, "targets.csv"))
		for _, model := range models {
			bank := kit.ReadObject(filepath.Join(folder, "banks", model+".json.gz"))
			assertKeys(bank, samples)
			for _, register := range []string{"A2", "A3"} {
				data := triads(folder, register)
				lines := make([]*kit.Object, len(data))
				c, s := make([][]*kit.Object, len(data)), make([][]*kit.Object, len(data))
				kit.Parallel(len(data), 8, func(i int) {
					lines[i], c[i], s[i] = predictChord(folder, model, data[i], targets)
				})
				results = append(results, lines...)
				checks = append(checks, slices.Concat(c...)...)
				singles = append(singles, slices.Concat(s...)...)
			}
		}
	}
	kit.Assert(len(results) == 80 && len(checks) == 320 && len(singles) == 84,
		"unexpected counts %d %d %d", len(results), len(checks), len(singles))
	kit.WriteCSV(filepath.Join(args[0], "predictions.csv"), results)
	kit.WriteCSV(filepath.Join(args[0], "interaction.csv"), checks)
	kit.WriteCSV(filepath.Join(args[0], "singles.csv"), singles)
}

// assertKeys checks that the bank holds exactly the six prepared keys.
func assertKeys(bank *kit.Object, samples []*kit.Object) {
	keys := map[string]bool{}
	for _, r := range samples {
		keys[r.Text("midi")] = true
		kit.Assert(bank.Has(r.Text("midi")), "bank lacks key %s", r.Text("midi"))
	}
	kit.Assert(len(keys) == 6 && bank.Len() == 6, "expected six keys, got %d of %d", bank.Len(), len(keys))
}

func equalJSON(a, b any) bool { return string(kit.Encode(a, true)) == string(kit.Encode(b, true)) }

func logLines(path, key string, column int) [][]string {
	var out [][]string
	for _, line := range strings.Split(string(kit.Must(os.ReadFile(path))), "\n") {
		if f := strings.Fields(line); len(f) > column && f[column] == key {
			out = append(out, f)
		}
	}
	return out
}

// verify audits the chosen coefficients, gates, render counts and nulls.
func verify(args []string) {
	kit.Args(args, 1, 1, "pnc verify DIR")
	var selected []*kit.Object
	for _, piano := range Acoustic {
		folder := filepath.Join(args[0], piano)
		records := kit.ReadCSV(filepath.Join(folder, "targets.csv"))
		kit.Assert(len(records) == 18, "%s: %d targets", piano, len(records))
		for _, r := range records {
			kit.Assert(r.Int("trim_samples")+79200 <= 96000, "%s: late onset", piano)
		}
		for _, model := range models {
			bank := kit.ReadObject(filepath.Join(folder, "banks", model+".json.gz"))
			assertKeys(bank, records)
			var choices []*kit.Object
			for _, r := range kit.ReadCSV(filepath.Join(folder, "selection.csv")) {
				if r.Text("model") == model && r.Text("selected") == "1" {
					choices = append(choices, r)
				}
			}
			kit.Assert(len(choices) == 6, "%s %s: %d choices", piano, model, len(choices))
			seen := map[string]bool{}
			for _, r := range choices {
				key := r.Text("key")
				seen[key] = true
				run := filepath.Join(folder, "I", r.Text("run"))
				file := "final.json"
				if model == "modal" {
					file = "aligned.json"
				}
				params := kit.ReadObject(filepath.Join(run, file)).Object(key)
				note := bank.Object(key)
				for _, k := range note.Keys() {
					kit.Assert(equalJSON(note.Get(k), params.Get(k)), "%s %s key %s: %s differs", piano, model, key, k)
				}
				sweep := logLines(filepath.Join(run, "sweep.log"), key, 1)
				rates, rise := map[string]bool{}, math.Inf(1)
				for _, s := range sweep {
					rates[s[2]] = true
					rise = min(rise, kit.Number(s[3]))
				}
				kit.Assert(len(rates) == 2 && rates["44100"] && rates["48000"] && rise > 0,
					"%s %s key %s: sweep %v", piano, model, key, sweep)
				scores := logLines(filepath.Join(run, "metrics.csv"), key, 0)
				layers, worst := map[string]bool{}, 0.0
				for _, s := range scores {
					layers[s[1]] = true
					worst = max(worst, math.Abs(kit.Number(s[len(s)-1])))
				}
				kit.Assert(len(scores) == 3 && layers["0"] && layers["1"] && layers["2"] && worst <= .25,
					"%s %s key %s: scores %v", piano, model, key, scores)
				row := r.Clone()
				row.Set("bank", piano)
				row.Set("min_step_db", rise)
				row.Set("max_abs_level_db", worst)
				selected = append(selected, row)
			}
			kit.Assert(len(seen) == 6, "%s %s: repeated choices", piano, model)
			fmt.Print(piano, " ", model)
			for _, k := range []string{"spectrum", "attack", "late_db"} {
				fmt.Print(" ", kit.Decimals(kit.Mean(kit.Map(choices, func(r *kit.Object) float64 { return r.Float(k) })), 4))
			}
			fmt.Println()
		}
	}
	kit.WriteCSV(filepath.Join(args[0], "selected.csv"), selected)
	for _, t := range []struct {
		name string
		rows int
	}{{"triads", 124}, {"windows", 124}, {"repeats", 139}, {"predictions", 80}, {"interaction", 320}, {"singles", 84}} {
		rows := kit.ReadCSV(filepath.Join(args[0], t.name+".csv"))
		kit.Assert(len(rows) == t.rows, "%s: %d rows", t.name, len(rows))
		for _, r := range rows {
			for _, k := range r.Keys() {
				v := strings.ToLower(r.Text(k))
				kit.Assert(v != "nan" && !strings.HasSuffix(v, "inf"), "%s: %s is %s", t.name, k, v)
			}
			if t.name == "interaction" && r.Text("condition") == "off" {
				for _, k := range []string{"sum_early", "sum_late", "held_early", "held_late"} {
					kit.Assert(r.Float(k) < -90, "%s: %s = %s", r.Text("id"), k, r.Text(k))
				}
			}
			if t.name == "triads" {
				kit.Assert(r.Float("fit_train_db") <= r.Float("timing_train_db")+.0001, "%s: worse fit", r.Text("id"))
			}
		}
	}
}

package pnc

import (
	"fmt"
	"math"
	"path/filepath"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// pool fits a robust affine pitch trend to each feature (column) over the keys
// (rows). Local pooling keeps 80% of each key's deviation, shared pooling
// none.
func pool(keys []float64, values [][]float64, local bool) [][]float64 {
	center := kit.Mean(keys)
	out := kit.Matrix(len(values), len(values[0]))
	distinct := slices.Clone(keys)
	slices.Sort(distinct)
	kit.Assert(len(slices.Compact(distinct)) > 1, "need distinct keys")
	for j := range values[0] {
		y := kit.Column(values, j)
		w := kit.Fill(len(y), 1)
		shared, residual := make([]float64, len(y)), make([]float64, len(y))
		for range 6 {
			var n, sx, sxx, sy, sxy float64
			for i, v := range y {
				x := (keys[i] - center) / 12
				n += w[i]
				sx += w[i] * x
				sxx += w[i] * x * x
				sy += w[i] * v
				sxy += w[i] * x * v
			}
			det := n*sxx - sx*sx
			a, b := (sxx*sy-sx*sxy)/det, (n*sxy-sx*sy)/det
			for i, v := range y {
				shared[i] = a + b*(keys[i]-center)/12
				residual[i] = v - shared[i]
				// Huber threshold in natural log amplitude (about 3 dB).
				w[i] = .35 / max(.35, math.Abs(residual[i]))
			}
		}
		for i := range y {
			out[i][j] = shared[i]
			if local {
				// A ridge penalty of 1/4 on the local correction retains 80%.
				out[i][j] += .8 * residual[i]
			}
		}
	}
	return out
}

func keyNumbers(targets []keyTargets) []float64 {
	return kit.Map(targets, func(t keyTargets) float64 { return kit.Number(t.key) })
}

func pooledLevels(piano string, targets []keyTargets, local bool) [][]float64 {
	observed := kit.Map(strikeLevels(piano, targets), func(c []float64) []float64 {
		return kit.Map(anchors, func(v float64) float64 { return math.Log(c[int(v)-1]) })
	})
	y := pool(keyNumbers(targets), observed, local)
	for _, row := range y {
		// Keep the anchors strictly increasing even if the free trend crosses.
		for j := 1; j < len(row); j++ {
			row[j] = max(row[j], row[j-1]+.02)
		}
	}
	return loudness(kit.Map(y, anchored))
}

func atAnchors(x [][]float64) [][]float64 {
	return kit.Map(anchors, func(v float64) []float64 { return x[int(v)-1] })
}

// pooledTone keeps the instrument's key-specific colour and shares only its
// correction between the keys.
func pooledTone(targets []keyTargets, source, base, model string, local bool) map[string][][]float64 {
	actual := make([][][]float64, len(targets))
	delta := make([][]float64, len(targets))
	for i, t := range targets {
		actual[i] = halfLog(shares(readStage(base, "base", model, t.key, 48000), t.key))
		expected := halfLog(recordedShares(source, t))
		for j, row := range atAnchors(actual[i]) {
			delta[i] = append(delta[i], kit.Sub(expected[j], row)...)
		}
	}
	pooled := pool(keyNumbers(targets), delta, local)
	out := map[string][][]float64{}
	for i, t := range targets {
		goal := atAnchors(actual[i])
		for j := range goal {
			goal[j] = kit.Added(goal[j], pooled[i][12*j:12*(j+1)])
		}
		out[t.key] = bandGains(anchoredBands(goal), actual[i])
	}
	return out
}

// hierarchy runs one pass of the corrections shared across the six measured
// keys of an instrument.
func hierarchy(args []string) {
	kit.Args(args, 5, 5, "pnc hierarchy DIR OUT PIANO shared|local base|tone|final")
	root, out, piano, arm, stage := args[0], args[1], args[2], args[3], args[4]
	kit.Assert(arm == "shared" || arm == "local", "unknown arm %s", arm)
	source := filepath.Join(root, piano)
	targets := groupTargets(filepath.Join(source, "targets.csv"))
	correct := func(model string) map[string][][]float64 {
		return pooledTone(targets, source, filepath.Join(root, "dynamics", piano), model, arm == "local")
	}
	runStage(piano, stage, targets, pooledLevels(piano, targets, arm == "local"), correct,
		filepath.Join(out, arm, piano), filepath.Join(source, "banks"))
}

var arms = []string{"base", "independent", "shared", "local"}

// balance is the level of each solo in dB relative to their mean, which keeps
// all ratios within the chord.
func balance(solos [][]float64) []float64 {
	v := kit.Map(solos, func(x []float64) float64 { return kit.DB20(kit.RMS(x[:min(len(x), 9600)])) })
	m := kit.Mean(v)
	return kit.Map(v, func(a float64) float64 { return a - m })
}

func compareArms(root, out, piano, model, register string) (chords, singles []*kit.Object) {
	folder := filepath.Join(root, piano)
	data := triads(folder, register)
	chords = make([]*kit.Object, len(data))
	perChord := make([][]*kit.Object, len(data))
	kit.Parallel(len(data), 8, func(n int) {
		t := data[n]
		id := t.row.Text("id")
		held := piano == "Disk2" && !slices.Contains(anchorLabel, t.row.Float("velocity"))
		meta := kit.NewObject("piano", piano, "model", model, "id", id,
			"velocity", t.row.Get("velocity"), "held", int(kit.Number(held)))
		rows := kit.Map(chordNotes(piano, register), func(label string) *kit.Object {
			r := meta.Clone()
			r.Set("label", label)
			return r
		})
		prefixes := []string{
			filepath.Join(folder, "renders", model+"-"+id+"-default"),
			filepath.Join(root, "dynamics", piano, "final", model+"-"+id),
			filepath.Join(out, "shared", piano, "final", model+"-"+id),
			filepath.Join(out, "local", piano, "final", model+"-"+id),
		}
		for a, arm := range arms {
			prefixed(meta, arm+"_", shape(t.chord, Clean(loadRender(prefixes[a]+"-chord.f32"))))
			if !held {
				continue
			}
			var solos [][]float64
			for i := range 3 {
				solos = append(solos, Clean(loadRender(fmt.Sprintf("%s-solo%d.f32", prefixes[a], i+1))))
			}
			errors := kit.Sub(balance(solos), balance(t.solos))
			for i, r := range rows {
				r.Set(arm+"_balance_db", errors[i])
				prefixed(r, arm+"_", shape(t.solos[i], solos[i]))
			}
		}
		chords[n] = meta
		if held {
			perChord[n] = rows
		}
	})
	return chords, slices.Concat(perChord...)
}

func summarizeArms(rows []*kit.Object, label, metric string) {
	score := func(r *kit.Object, arm string) float64 { return math.Abs(r.Float(arm + "_" + metric)) }
	fmt.Print(label, " ", metric, " ", len(rows))
	for _, arm := range arms {
		fmt.Print(" ", kit.Decimals(kit.Median(kit.Map(rows, func(r *kit.Object) float64 { return score(r, arm) })), 4))
	}
	fmt.Print(" local wins vs base, independent, shared")
	for _, other := range arms[:3] {
		fmt.Print(" ", len(filter(rows, func(r *kit.Object) bool { return score(r, "local") < score(r, other) })))
	}
	fmt.Println()
}

// reportHierarchy measures untouched chords and intermediate velocities.
func reportHierarchy(args []string) {
	kit.Args(args, 2, 2, "pnc hierarchy-report DIR OUT")
	root, out := args[0], args[1]
	var checks, chords, singles []*kit.Object
	fmt.Println("Median absolute errors by column", arms)
	for _, piano := range Acoustic {
		for _, arm := range arms[2:] {
			checks = append(checks, assertSweeps(filepath.Join(out, arm, piano, "sweeps.csv"))...)
		}
		for _, model := range models {
			var group []*kit.Object
			for _, register := range []string{"A2", "A3"} {
				c, s := compareArms(root, out, piano, model, register)
				group = append(group, c...)
				singles = append(singles, s...)
			}
			chords = append(chords, group...)
			summarizeArms(group, piano+" "+model, "spectral")
			if piano != "Disk2" {
				continue
			}
			held := filter(group, func(r *kit.Object) bool { return r.Int("held") == 1 })
			summarizeArms(held, "intermediate "+model+" chords", "spectral")
			own := filter(singles, func(r *kit.Object) bool { return r.Text("model") == model })
			for _, metric := range []string{"spectral", "brightness_db", "balance_db"} {
				summarizeArms(own, model+" singles", metric)
			}
		}
	}
	kit.Assert(len(chords) == 80 && len(singles) == 48, "unexpected counts %d %d", len(chords), len(singles))
	kit.WriteCSV(filepath.Join(out, "chords.csv"), chords)
	kit.WriteCSV(filepath.Join(out, "singles.csv"), singles)
	column := func(k string) []float64 {
		return kit.Map(checks, func(r *kit.Object) float64 { return r.Float(k) })
	}
	fmt.Println("strikes", 127*len(checks), "min step, max err, peak",
		slices.Min(column("min_step_db")), slices.Max(column("max_error_db")), slices.Max(column("peak")))
}

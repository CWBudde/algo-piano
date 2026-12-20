// Package reports audits the archived prediction campaigns without rendering audio.
package reports

import (
	"fmt"
	"math"
	"math/big"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

var Steps = map[string]func([]string){
	"treble-body":     body,
	"measured-board":  measuredBoard,
	"plath-treble":    plath,
	"soft-treble":     softTreble,
	"multistart":      multistart,
	"fit-gap":         fitGap,
	"dense":           dense,
	"campaign-report": campaign,
	"identification":  identification,
}

func root(path string) string { return kit.Root("internal/study/prediction", path) }
func folder(args []string, name string) string {
	kit.Args(args, 0, 1, "prediction "+name+" [directory]")
	if len(args) > 0 {
		return args[0]
	}
	return root(name)
}

type row = *kit.Object
type rows []row

func read(dir, name string) rows { return kit.ReadCSV(filepath.Join(dir, name+".csv")) }
func (rs rows) where(key, value string) rows {
	var out rows
	for _, r := range rs {
		if r.Text(key) == value {
			out = append(out, r)
		}
	}
	return out
}
func (rs rows) values(field string) []float64 {
	return kit.Map(rs, func(r row) float64 { return r.Float(field) })
}
func (rs rows) mean(field string) float64 {
	check(len(rs) > 0, field)
	return kit.Mean(rs.values(field))
}
func (rs rows) labels(field string) []string {
	var out []string
	for _, r := range rs {
		v := r.Text(field)
		if !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}
func tag(r row, fields ...string) string { return strings.Join(kit.Map(fields, r.Text), "/") }
func (rs rows) index(fields ...string) map[string]row {
	out := map[string]row{}
	for _, r := range rs {
		k := tag(r, fields...)
		check(out[k] == nil, k)
		out[k] = r
	}
	return out
}
func check(ok bool, label any) { kit.Assert(ok, "inconsistent prediction archive at %v", label) }
func rounded(x float64, n int) string {
	return kit.Repr(kit.Must(strconv.ParseFloat(strconv.FormatFloat(x, 'f', n, 64), 64)))
}
func count(x []float64, fn func(float64) bool) int {
	n := 0
	for _, v := range x {
		if fn(v) {
			n++
		}
	}
	return n
}
func closeTo(a, b, t float64) bool { return math.Abs(a-b) <= t }
func (rs rows) write(dir, name string) {
	cols := rs[0].Keys()
	kit.WriteTable(filepath.Join(dir, name+".csv"), cols, kit.Map(rs, func(r row) []any { check(slices.Equal(cols, r.Keys()), name); return kit.Map(cols, r.Get) }))
}

// Round once after summing the exact binary fractions, matching the ledger.
func exactMean(x []float64) float64 {
	var sum big.Rat
	for _, v := range x {
		sum.Add(&sum, new(big.Rat).SetFloat64(v))
	}
	y, _ := sum.Quo(&sum, big.NewRat(int64(len(x)), 1)).Float64()
	return y
}
func campaign(args []string) {
	kit.Args(args, 1, 1, "prediction campaign-report work")
	work := args[0]
	var ledger, scores rows
	var ref row
	for i, file := range kit.Must(filepath.Glob(filepath.Join(work, "round-*.json"))) {
		check(filepath.Base(file) == fmt.Sprintf("round-%02d.json", i), file)
		run := kit.ReadObject(file).Object("Round")
		family := run.Text("Family")
		if i == 0 {
			ref = run
		}
		var data rows
		for _, v := range run.List("Rows") {
			r := v.(*kit.Object)
			data = append(data, r)
			scores = append(scores, kit.NewObject("Round", i, "Family", family).Update(r))
		}
		check(len(data) == 144, file)
		summary := kit.NewObject()
		for _, field := range []string{"Score", "Mono", "Power", "Attack", "Sustain"} {
			summary.Set(field, exactMean(data.values(field)))
		}
		for _, field := range []string{"Cents", "Decay"} {
			summary.Set(field, kit.Median(data.values(field)))
		}
		summary.Set("MaxExcess", slices.Max(data.values("Excess")))
		for _, field := range summary.Keys() {
			check(closeTo(summary.Float(field), run.Object("Summary").Float(field), 1e-12), field)
		}
		gain := 100 * (1 - summary.Float("Score")/ref.Object("Summary").Float("Score"))
		guards := kit.Map(run.List("GuardFailures"), kit.Text)
		decision := "reject"
		if len(guards) == 0 {
			decision = "accept"
			if i == 0 {
				decision = "baseline"
			}
		}
		entry := kit.NewObject("Round", i, "Family", family, "ComparedWith", ref.Text("Family"), "ImprovementPercent", rounded(gain, 5), "ImprovedKeys", run.Int("ImprovedKeys")).Update(summary)
		ledger = append(ledger, entry.With("TrainingRenders", run.Int("TrainingRenders"), "Seconds", rounded(run.Float("Seconds"), 2), "Decision", decision, "Reasons", strings.Join(guards, " / ")))
		if len(guards) == 0 {
			ref = run
		}
	}
	check(len(ledger) > 0, work)
	ledger.write(work, "campaign-ledger")
	scores.write(work, "campaign-scores")
}

func identification(args []string) {
	dir := folder(args, "identification")
	ledger, scores := read(dir, "campaign-ledger"), read(dir, "campaign-scores")
	early := read(dir, "early").index("family", "midi", "held", "solver")
	controls := read(root(""), "campaign-scores").where("Round", "0")
	check(len(early) == len(scores) && len(scores) == 144*len(ledger) && len(controls) == 144 && len(scores) >= 144, dir)
	for i, c := range controls {
		for _, k := range strings.Fields("Key Held Solver Score Attack Mono Power Sustain Cents Decay Excess") {
			check(c.Text(k) == scores[i].Text(k), k)
		}
	}
	for _, stage := range ledger {
		f := stage.Text("Family")
		group := scores.where("Family", f)
		var probes rows
		for _, r := range group {
			k := tag(r, "Family", "Key", "Held", "Solver")
			p := early[k]
			check(p != nil && p.Int("usable_tracks_min") > 0, k)
			probes = append(probes, p)
		}
		fmt.Println(f, "shape, brightness", rounded(probes.mean("shape"), 5), rounded(probes.mean("brightness_db"), 5))
		if f == "joint-register" {
			for _, omit := range []string{"none", "101"} {
				var a, b float64
				for i, r := range group {
					if r.Text("Key") != omit {
						a += controls[i].Float("Score")
						b += r.Float("Score")
					}
				}
				fmt.Println("omit", omit, "gain %", 100*(1-b/a))
			}
		}
	}
	bass := read(dir, "bass")
	idx := bass.index("midi", "held", "solver")
	check(len(idx) == 48, "bass")
	for _, r := range controls {
		if r.Int("Key") <= 46 {
			p := idx[tag(r, "Key", "Held", "Solver")]
			check(p != nil && closeTo(math.Abs(p.Float("h1_signed_cents")), r.Float("Cents"), 1e-8), "bass")
		}
	}
	for _, k := range strings.Fields("h1_signed_cents upper_signed_cents upper_mad_cents") {
		v := kit.Abs(bass.values(k))
		fmt.Println(k, "median", kit.Median(v), "within 3", count(v, func(x float64) bool { return x <= 3 }))
	}
	dense := read(dir, "dense").index("family", "midi", "held", "solver")
	source := read(root("dense"), "scores").where("layers", "6").index("midi", "held", "solver")
	check(len(dense) == 48 && len(source) == 24, "dense")
	for _, f := range []string{"baseline", "early"} {
		var panel rows
		for key, x := range source {
			y := dense[f+"/"+key]
			check(y != nil && y.Float("excess_j") >= 0 && y.Float("excess_j") <= 1e-10, key)
			if f == "baseline" {
				check(closeTo(y.Float("spectrum"), x.Float("spectrum"), 1e-8) && closeTo(y.Float("brightness_db"), x.Float("bright_db"), 1e-6), key)
			}
			panel = append(panel, y)
		}
		for _, h := range []string{"both", "40", "80"} {
			take := panel
			if h != "both" {
				take = panel.where("held", h)
			}
			fmt.Print("Disk2 ", f, " ", h, " shape, brightness, attack, spectrum")
			for _, k := range strings.Fields("shape brightness_db attack spectrum") {
				fmt.Print(" ", rounded(take.mean(k), 5))
			}
			fmt.Println()
		}
	}
}

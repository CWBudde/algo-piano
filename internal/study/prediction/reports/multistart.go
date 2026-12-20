package reports

import (
	"fmt"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"math"
	"path/filepath"
	"slices"
	"strings"
)

var stages = strings.Fields("baseline steps-8 steps-24 steps-56 steps-120 steps-248 steps-504 steps-1016")

func heldID(r row) string              { return tag(r, "Key", "Held", "Solver") }
func heldIndex(rs rows) map[string]row { return rs.index("Key", "Held", "Solver") }
func runIndex(rs rows) map[string]row  { return rs.index("key", "velocity", "solver", "fold") }
func gain(a, b float64) float64        { return 100 * (1 - a/b) }
func except(rs rows, k string) rows {
	var out rows
	for _, r := range rs {
		if r.Text("Key") != k {
			out = append(out, r)
		}
	}
	return out
}
func cost(rs rows) float64 { return (rs.mean("mono") + rs.mean("power")) / 2 }

type experiment struct {
	name        string
	tests, runs rows
}

func (e experiment) compare(old experiment) {
	prior := heldIndex(old.tests)
	delta := func(part rows) float64 {
		return kit.Mean(kit.Map(part, func(r row) float64 { return r.Float("Score") - prior[heldID(r)].Float("Score") }))
	}
	keys := e.tests.labels("Key")
	slices.Sort(keys)
	key := keys[kit.ArgMax(kit.Map(keys, func(k string) float64 { return delta(e.tests.where("Key", k)) }))]
	fold := velocities[kit.ArgMax(kit.Map(velocities, func(v string) float64 { return delta(e.tests.where("Key", key).where("Held", v)) }))]
	fmt.Println("Largest key increase vs incumbent", key, "held velocity", fold)
	for i, x := range []experiment{old, e} {
		fmt.Printf("%s train on other dynamics %.6f  held %.6f  remaining keys %.6f\n", []string{"prior", "current"}[i], cost(x.runs.where("key", key).where("fold", fold)), x.tests.where("Key", key).where("Held", fold).mean("Score"), except(x.tests, key).mean("Score"))
	}
}
func multistart(args []string) {
	dir := folder(args, "multistart")
	path := func(name string) string { return filepath.Join(dir, name) }
	fixed, reg := kit.Exists(path("peaks.csv")), kit.Exists(path("choices.csv"))
	names := stages[:6]
	if fixed {
		names = stages
	}
	ledger, train, held := read(dir, "campaign-ledger"), read(dir, "training"), read(dir, "campaign-scores")
	base := heldIndex(read(root(""), "campaign-scores").where("Round", "0"))
	known := runIndex(read(root("fit-gap"), "scores").where("family", "baseline"))
	check(len(ledger) == len(names) && len(base) == 144 && len(train) == 2*len(held) && len(train) == 288*len(ledger), dir)
	renders := 0
	seconds := 0.
	prev := map[string]float64{}
	var incumbent experiment
	for i, step := range ledger {
		name := step.Text("Family")
		check(name == names[i], name)
		renders += step.Int("TrainingRenders")
		seconds += step.Float("Seconds")
		e := experiment{name, held.where("Family", name), train.where("family", name)}
		runs := runIndex(e.runs)
		check(len(runs) == 288 && len(heldIndex(e.tests)) == 144, name)
		paths := map[string]int{}
		limit := 4
		if reg && i != 0 {
			limit++
		}
		for _, r := range e.tests {
			id := heldID(r)
			b := base[id]
			check(b != nil, id)
			var samples rows
			for _, fold := range velocities {
				if fold == r.Text("Held") {
					continue
				}
				key := id + "/" + fold
				x := runs[key]
				check(x != nil, key)
				win := x.Int("winning_path")
				k := r.Text("Key") + "/" + fold
				p, ok := paths[k]
				check(win >= 0 && win < limit && (!ok || p == win), k)
				paths[k] = win
				for _, metric := range []string{"Mono", "Power", "Attack", "Sustain"} {
					m := strings.ToLower(metric)
					v := x.Float(m)
					check(v >= 0 && !math.IsInf(v, 0), key)
					if i == 0 {
						check(known[key] != nil && closeTo(v, known[key].Float(m), 1e-10) && r.Float(metric) == b.Float(metric), key)
					}
				}
				samples = append(samples, x)
			}
			r.Set("train", cost(samples))
			r.Set("base", b.Float("Score"))
			r.Set("register", register(r.Int("Key")))
		}
		for _, v := range velocities {
			loss := cost(e.runs.where("fold", v))
			check(i == 0 || loss <= prev[v]+1e-10, v)
			prev[v] = loss
		}
		if i > 0 {
			check(step.Text("ComparedWith") == incumbent.name, name)
			e.compare(incumbent)
		}
		if step.Text("Decision") == "baseline" || step.Text("Decision") == "accept" {
			incumbent = e
		}
		restarts, kept := 0, 0
		for _, p := range paths {
			if p == 4 {
				kept++
			} else if p > 0 {
				restarts++
			}
		}
		fmt.Println(name, "cumulative renders", renders, "seconds", rounded(seconds, 2), "restart wins", restarts, "kept prior", kept)
		budgetSummary(e.tests)
	}
	if file := path(fmt.Sprintf("fit-%02d.json", len(names)-1)); kit.Exists(file) {
		first, last := kit.ReadObject(path("fit-00.json")).List("Best"), kit.ReadObject(file).List("Best")
		check(len(first) == len(last), file)
		for _, reg := range registers {
			var shifts []float64
			for i, x := range first {
				a := x.(*kit.Object).Object("Key")
				if register(a.Int("Key")) == reg {
					b := last[i].(*kit.Object).Object("Key")
					shifts = append(shifts, math.Abs(1200*math.Log2(b.Float("Hz")/a.Float("Hz"))))
				}
			}
			fmt.Println(reg, "median absolute tuning shift", rounded(kit.Median(shifts), 5), "at limit", count(shifts, func(x float64) bool { return x > 1.99999 }), "/", len(shifts))
		}
	}
	if fixed {
		comparePeaks(dir, reg)
	}
	if reg {
		compareChoices(dir, train, held)
	}
}
func budgetSummary(tests rows) {
	labels := []string{"all"}
	groups := map[string]rows{"all": tests}
	for _, r := range tests {
		for _, f := range []string{"Held", "register", "Solver"} {
			v := r.Text(f)
			if groups[v] == nil {
				labels = append(labels, v)
			}
			groups[v] = append(groups[v], r)
		}
	}
	keys := numericLabels(tests, "Key")
	wins := 0
	var gains []float64
	for _, k := range keys {
		part := tests.where("Key", k)
		if part.mean("Score")-part.mean("base") < -1e-10 {
			wins++
		}
		rest := except(tests, k)
		gains = append(gains, gain(rest.mean("Score"), rest.mean("base")))
	}
	fmt.Println("Keys improved vs original", wins)
	for _, label := range labels {
		rs := groups[label]
		t, h := rs.mean("train"), rs.mean("Score")
		fmt.Printf("%-8s train %.6f  held %.6f  gap %+.6f  gain %+.3f%%\n", label, t, h, h-t, gain(h, rs.mean("base")))
	}
	for _, label := range append(registers, "all") {
		rs := groups[label]
		c := rs.values("Cents")
		fmt.Println(label, "median pitch, decay", rounded(kit.Median(c), 4), rounded(kit.Median(rs.values("Decay")), 4), "within 3 cents", count(c, func(x float64) bool { return x <= 3 }), "/", len(c))
	}
	fmt.Println("Omit one key, range of gains (%)", rounded(slices.Min(gains), 4), rounded(slices.Max(gains), 4))
	for _, k := range keys {
		rs := tests.where("Key", k)
		h := rs.mean("Score")
		fmt.Printf("key %3s training %.6f held %.6f change %+.6f\n", k, rs.mean("train"), h, h-rs.mean("base"))
	}
}

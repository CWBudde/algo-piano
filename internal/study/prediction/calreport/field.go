package calreport

import (
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const fieldScores = "Name Key Held Solver TrainingPair " + measures
const fieldLedger = "Name ImprovedKeys Reasons Training Score Mono Power Attack Sustain Cents Decay MaxExcess Bass Middle Treble Soft Medium Loud SoftD7F7 Modal DWG TrainingRenders Seconds"

type field struct {
	rs             rows
	index          map[instrument]row
	summary        stats
	renders        int
	parent, digest string
	reasons        []string
}

func observations(rs rows) *field {
	f := &field{rs: rs, index: map[instrument]row{}}
	for _, r := range rs {
		i := r.instrument()
		kit.Assert(valid(i.p) &&
			(i.solver == "modal" || i.solver == "dwg") &&
			f.index[i] == nil, "duplicate or unexpected observation")
		kit.Assert(r.values(measures).min() >= 0 && r.f("Score") == .5*(r.f("Mono")+r.f("Power")), "incorrect score")
		f.index[i] = r
	}
	kit.Assert(len(rs) == 144, "missing observation")
	f.summary = summarize(rs, true)
	return f
}

func reference() *field {
	var rs rows
	for _, r := range read(root("bridge-loop"), "campaign-scores", "Round Family Key Held Solver RenderUS "+measures) {
		if r["Round"] == "43" {
			rs = append(rs, r)
		}
	}
	return observations(rs)
}

func (f *field) subset(ks, hs []int, solver string) samples {
	var v samples
	for _, r := range f.rs {
		p := r.pair()
		if (ks == nil || slices.Contains(ks, p.k)) && (hs == nil || slices.Contains(hs, p.h)) && (solver == "" || solver == r["Solver"]) {
			v = append(v, r.f("Score"))
		}
	}
	return v
}

func (f *field) decision(base *field) (int, []string) {
	reasons := guards(base.summary, f.summary)
	wins := 0
	for _, k := range keys {
		ks := []int{k}
		a, b := base.subset(ks, nil, "").total(), f.subset(ks, nil, "").total()
		if a > 0 {
			wins += flag(b < a-1e-10)
			if b-a > max(.15*a, .3) {
				reasons = append(reasons, "key "+str(k))
			}
		}
	}
	checkSubset := func(hs []int, solver string) {
		a, b := base.subset(nil, hs, solver).total(), f.subset(nil, hs, solver).total()
		if a > 0 && b > 1.03*a {
			reasons = append(reasons, "dynamic or solver")
		}
	}
	for _, h := range dynamics {
		checkSubset([]int{h}, "")
	}
	for _, solver := range []string{"modal", "dwg"} {
		checkSubset(nil, solver)
	}
	if wins < 13 {
		reasons = append(reasons, "fewer than 13 keys")
	}
	return wins, reasons
}

func (f *field) report(base *field, seconds float64) row {
	name := f.rs[0]["Name"]
	seen := map[pair]float64{}
	var train samples
	for i, r := range f.rs {
		kit.Assert(name != "" && name == r["Name"] && r.instrument() == base.rs[i].instrument(), "unpaired observations")
		p, cost := r.pair(), r.f("TrainingPair")
		old, ok := seen[p]
		kit.Assert(cost >= 0 && (!ok || old == cost), "split training cost")
		if !ok {
			seen[p] = cost
			train = append(train, cost)
		}
	}
	wins, reasons := f.decision(base)
	f.reasons = reasons
	kit.Assert(seconds >= 0 && f.renders > 0, "invalid renders")
	r := row{"Name": name, "ImprovedKeys": str(wins), "Reasons": strings.Join(reasons, " / "), "Training": str(train.total() / 72), "TrainingRenders": str(f.renders), "Seconds": str(seconds)}
	for k, v := range f.summary {
		r[k] = str(v)
	}
	mean := func(ks, hs []int, solver string) string {
		v := f.subset(ks, hs, solver)
		return str(v.total() / float64(len(v)))
	}
	r["Bass"], r["Middle"], r["Treble"] = mean(keys[:8], nil, ""), mean(keys[8:18], nil, ""), mean(keys[18:], nil, "")
	for j, k := range fields("Soft Medium Loud") {
		r[k] = mean(nil, dynamics[j:j+1], "")
	}
	r["SoftD7F7"] = mean([]int{98, 101}, []int{32}, "")
	r["Modal"], r["DWG"] = mean(nil, nil, "modal"), mean(nil, nil, "dwg")
	return r
}

type fieldSet map[string]*field

func safe(reasons []string) bool {
	for _, r := range reasons {
		if r != "gain below 1%" && r != "fewer than 13 keys" {
			return false
		}
	}
	return true
}

func (fs fieldSet) loop(base *field, export bool) string {
	var rounds, seeds, promotions []string
	for _, name := range slices.Sorted(maps.Keys(fs)) {
		if strings.HasPrefix(name, "loop-") {
			rounds = append(rounds, name)
		}
	}
	for _, n := range fields("08 12") {
		for _, mode := range fields("arc split line") {
			for _, prefix := range []string{"combined-", ""} {
				name := prefix + mode + "-" + n
				if fs[name] == nil {
					kit.Assert(len(rounds) == 0, "missing loop candidates")
					return "Loop pending"
				}
				seeds = append(seeds, name)
			}
		}
	}
	best := ""
	for _, name := range seeds {
		if safe(fs[name].reasons) && (best == "" || fs[name].summary["Score"] < fs[best].summary["Score"]) {
			best = name
		}
	}
	kit.Assert(best != "", "no safe seed")
	ref := base
	if len(fs[best].reasons) == 0 {
		ref = fs[best]
		promotions = append(promotions, best)
	}
	stale := 0
	status := func(n int) string {
		switch {
		case ref.summary.goal():
			return "goal"
		case stale >= 6:
			return "six rejections"
		case n >= 24:
			return "budget"
		}
		return "partial"
	}
	for i, name := range rounds {
		kit.Assert(status(i) == "partial", "past stop")
		n := i + 1
		arm := []string{"locked", "locked", "board", "ring"}[n%4]
		if n%4 == 3 {
			m := fs[best].summary
			if (m["Attack"] > m["Sustain"] && m["Decay"] < 2) != (n/4%2 != 0) {
				arm = "strike"
			}
		}
		kit.Assert(name == fmt.Sprintf("loop-%02d-%s", n, arm), "wrong field step")
		steps := []int{80, 48, 0, 56}[n%4]
		cost := 288 * (1 + flag(n%2 == 0) + 2*(steps+1)*flag(steps != 0))
		f := fs[name]
		kit.Assert(f.renders == cost, "wrong search budget")
		if export {
			kit.Assert(f.parent == fs[best].digest, "wrong parent")
		}
		_, reasons := f.decision(ref)
		stale++
		if safe(f.reasons) && safe(reasons) && f.summary["Score"] < fs[best].summary["Score"] {
			best = name
		}
		if len(reasons) == 0 && len(f.reasons) == 0 {
			best, ref, stale = name, f, 0
			promotions = append(promotions, name)
		}
	}
	if len(promotions) == 0 {
		promotions = append(promotions, "none")
	}
	return fmt.Sprintf("Loop %s, %d rounds, stale %d, branch %s, promotions from 43: %s", status(len(rounds)), len(rounds), stale, best, strings.Join(promotions, ", "))
}

func verifyField(dir string) {
	base := reference()
	fs := fieldSet{}
	ledger := read(dir, "field-ledger", fieldLedger)
	scores := read(dir, "field-scores", fieldScores)
	kit.Assert(len(ledger) > 0 && len(scores) == 144*len(ledger), "wrong field score count")
	last := ""
	for i, r := range ledger {
		name := r["Name"]
		kit.Assert(name > last, "unsorted ledger")
		last = name
		f := observations(scores[144*i : 144*(i+1)])
		f.renders = r.i("TrainingRenders")
		fs[name] = f
		for k, v := range f.report(base, r.f("Seconds")) {
			if k == "Name" || k == "Reasons" {
				kit.Assert(r[k] == v, "field %s", k)
			} else {
				kit.Assert(r.f(k) == (row{k: v}).f(k), "field %s", k)
			}
		}
	}
	fmt.Println(fs.loop(base, false))
	fs.diagnostics(dir, "")
	fmt.Printf("Verified %d field results and %d predictions against round 43\n", len(ledger), len(scores))
}

func (r row) ordered(header string) []string {
	var out []string
	for _, k := range fields(header) {
		out = append(out, r[k])
	}
	return out
}

func writeRows(dir, name, header string, rs rows) {
	t := newTable(header)
	for _, r := range rs {
		t.add(r.ordered(header))
	}
	kit.Check(os.WriteFile(filepath.Join(dir, name+".csv"), t.bytes(), 0644))
}

func fieldRows(state object, name string) rows {
	var rs rows
	for i, o := range state["Rows"].([]any) {
		x := o.(object)
		p := jsonPair(o)
		r := row{"Name": name, "Key": str(p.k), "Held": str(p.h), "Solver": x["Solver"].(string)}
		if name != "" {
			r["TrainingPair"] = number(state["Training"].([]any)[i/2])
		}
		for _, k := range fields(measures) {
			r[k] = number(x[k])
		}
		rs = append(rs, r)
	}
	return rs
}

func (f *field) checkSummary(state object) {
	summary := state["Summary"].(object)
	kit.Assert(len(summary) == len(f.summary), "wrong summary")
	for k, v := range f.summary {
		kit.Assert((row{k: number(summary[k])}).f(k) == v, "summary drift")
	}
}

func exportField(src, dir string) {
	seed := checkpoint(src, "round-43", "").(object)["Round"].(object)
	base := observations(fieldRows(seed, ""))
	base.checkSummary(seed)
	ref := reference()
	for i, r := range base.rs {
		kit.Assert(r.instrument() == ref.rs[i].instrument(), "wrong bridge seed")
		r.compare(ref.rs[i], measures, math.SmallestNonzeroFloat64)
	}
	var ledger, scores rows
	fs := fieldSet{}
	for _, name := range names(src, "field", ".json") {
		snapshot := checkpoint(src, "field-"+name, "").(object)
		state := snapshot["State"].(object)
		kit.Assert(name != "" && name == state["Family"] && state["Input"] == seed["Input"], "unexpected field checkpoint")
		ks := state["Keys"].([]any)
		kit.Assert(len(ks) == 72 && len(state["Training"].([]any)) == 72, "incomplete training")
		for i, k := range ks {
			kit.Assert(jsonPair(k) == base.rs[2*i].pair(), "misaligned training")
		}
		f := observations(fieldRows(state, name))
		f.checkSummary(state)
		fs[name] = f
		f.renders = (row{"n": number(state["TrainingRenders"])}).i("n")
		f.parent, _ = state["Parent"].(string)
		f.digest = snapshot["Digest"].(string)
		r := f.report(base, (row{"t": number(state["Seconds"])}).f("t"))
		failures, _ := state["GuardFailures"].([]any)
		var reasons []string
		for _, v := range failures {
			reasons = append(reasons, v.(string))
		}
		kit.Assert(r["ImprovedKeys"] == number(state["ImprovedKeys"]) &&
			r["Reasons"] == strings.Join(reasons, " / "), "decision drift")
		ledger = append(ledger, r)
		scores = append(scores, f.rs...)
	}
	kit.Assert(len(fs) > 0, "no field measurements")
	fs.loop(base, true)
	kit.Check(os.MkdirAll(dir, 0755))
	writeRows(dir, "field-ledger", fieldLedger, ledger)
	writeRows(dir, "field-scores", fieldScores, scores)
	fs.diagnostics(dir, src)
}

func fieldReport(args []string) {
	kit.Assert(len(args) == 2 &&
		args[0] == "verify" || len(args) == 3 &&
		args[0] == "export", "expected verify ARCHIVE or export SOURCE ARCHIVE")
	if args[0] == "export" {
		exportField(args[1], args[2])
	}
	verifyField(args[len(args)-1])
}

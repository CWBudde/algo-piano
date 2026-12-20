package calreport

import (
	"cmp"
	"fmt"
	"maps"
	"math"
	"regexp"
	"slices"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const measures = "Score Mono Power Attack Sustain Cents Decay Excess"
const audit = "Input Rebound Work FeltLoss FeltStored Stored Lost MaxResidual"
const variant = "(?:[0-9]{2}|lower|upper|broader|narrower|plain|smooth|repair|retry|fine|valley|simplex)"

var label = regexp.MustCompile("^[a-z][a-z0-9]*(?:-[a-z0-9]+)*-" + variant + "$")
var suffixPattern = regexp.MustCompile("-(?:(?:initial|loop|bare)-)*(?:" + variant + "|best|extended)$")
var rawColumns = map[string]string{"runs": "Trial Kind TrainingRenders HeldRenders MaxResidual", "work": "Trial Key Held " + audit, "scores": mobilityScoreHeader, "inverse": "Held Generation Coarse Start Final"}
var passes = map[string][]string{"solo": {"solo"}, "panel": {"before", "after"}, "field": {"field"}, "readout": fields("velocity acceleration direct extra")}

type trial struct{ name, phase string }

var fieldTrial = trial{"loop-07-strike", "field"}

type groups map[trial]rows
type instrument struct {
	p      pair
	solver string
}

func (r row) instrument() instrument { return instrument{r.pair(), r["Solver"]} }

func validateInverse(rs rows) {
	if len(rs) == 0 {
		return
	}
	data := frames{}
	for _, r := range rs {
		p := pair{r.i("Held"), r.i("Generation")}
		kit.Assert(dynamic(p.k) &&
			p.h >= 0 &&
			p.h < 25 &&
			data[p] == nil &&
			r.values("Coarse Start Final").min() >= 0, "inverse generation")
		data[p] = r
	}
	kit.Assert(len(data) == 75, "incomplete inverse history")
	for p, r := range data {
		b := data[pair{p.k, 0}]
		kit.Assert(r.f("Start") == b.f("Start") &&
			r.f("Final") == b.f("Final") &&
			r.f("Final") < r.f("Start"), "inverse objective mismatch")
		kit.Assert(p.h == 0 || r.f("Coarse") <= data[pair{p.k, p.h - 1}].f("Coarse"), "increasing inverse score")
	}
}

func mobilityGroups(f files) groups {
	validateInverse(decode(f["inverse"], rawColumns["inverse"]))
	runs := map[trial]row{}
	index := map[trial]map[instrument]row{}
	panels := 0
	for _, r := range decode(f["runs"], rawColumns["runs"]) {
		kind, name := r["Kind"], r["Trial"]
		n := r.i("TrainingRenders")
		kit.Assert(passes[kind] != nil &&
			((kind != "field" &&
				label.MatchString(name)) || (kind == "field" &&
				name == fieldTrial.name)), "invalid run")
		kit.Assert(r.i("HeldRenders") == 72+72*flag(kind == "field") &&
			n >= 0 &&
			(kind == "field" || n >= 144 &&
				n%2 == 0) &&
			(kind == "field" || kind == "solo" || n == 144) &&
			r.f("MaxResidual") >= 0 &&
			r.f("MaxResidual") < 1e-10, "invalid run counts or residual")
		for _, phase := range passes[kind] {
			x := trial{name, phase}
			kit.Assert(runs[x] == nil, "duplicate run")
			runs[x] = r
			index[x] = map[instrument]row{}
		}
		panels += flag(kind == "panel")
	}
	kit.Assert(len(runs) > flag(runs[fieldTrial] != nil), "empty mobility archive")
	out := groups{}
	for _, r := range decode(f["scores"], mobilityScoreHeader) {
		x := trial{r["Trial"], r["Pass"]}
		i := r.instrument()
		kit.Assert(valid(i.p) && runs[x] != nil && index[x][i] == nil, "duplicate or unexpected score")
		kit.Assert(r.values("Train "+measures).min() >= 0 &&
			r.f("Excess") < 1e-10 &&
			abs(r.f("Score")-.5*(r.f("Mono")+r.f("Power"))) < 1e-12, "invalid score or residual")
		index[x][i] = r
		out[x] = append(out[x], r)
	}
	for x, r := range runs {
		kind := r["Kind"]
		solvers := []string{kind}
		switch kind {
		case "field":
			solvers = fields("modal dwg")
		case "readout":
			kit.Assert(x.name == "plate-00", "readout")
			solvers = []string{x.phase}
		}
		kit.Assert(len(out[x]) == 72*len(solvers), "incomplete group")
		for _, p := range pairs {
			for _, solver := range solvers {
				i := instrument{p, solver}
				v := index[x][i]
				kit.Assert(v != nil, "missing solver")
				if kind != "solo" {
					kit.Assert(v.f("Excess") <= r.f("MaxResidual"), "understated work bound")
				}
				switch kind {
				case "field":
					kit.Assert(v.f("Train") == index[x][instrument{p, "modal"}].f("Train"), "inconsistent field training")
				case "readout":
					kit.Assert(v.f("Excess") == index[trial{x.name, "velocity"}][instrument{p, "velocity"}].f("Excess"), "readout changed mechanics")
				case "solo":
					base := x.name[:strings.LastIndex(x.name, "-")]
					suffix := x.name[len(base)+1:]
					if slices.Contains(fields("repair retry fine valley simplex"), suffix) || slices.Contains(fields("balance-01 balance-02 balance-03"), x.name) {
						parent := base + "-02"
						if strings.HasPrefix(x.name, "balance-") {
							parent = "balance-00"
						}
						b := index[trial{parent, "solo"}][i]
						kit.Assert(b != nil && v.f("Train") <= b.f("Train")+.020000001, "repair budget exceeded")
					}
				case "panel":
					if x.phase == "after" && slices.Contains(fields("balance-02 balance-03 transferred-00"), x.name) {
						v.compare(index[trial{x.name, "before"}][i], "Train "+measures, math.SmallestNonzeroFloat64)
					}
				}
			}
		}
	}
	seen := map[struct {
		name string
		p    pair
	}]bool{}
	for _, r := range decode(f["work"], rawColumns["work"]) {
		name, p := r["Trial"], r.pair()
		key := struct {
			name string
			p    pair
		}{name, p}
		kit.Assert(!seen[key] && valid(p) && out[trial{name, "after"}] != nil, "unexpected energy")
		seen[key] = true
		e := max(abs(r.f("Work")-r.f("Stored")-r.f("Lost")), abs(r.f("Input")-r.f("Rebound")-r.f("FeltLoss")-r.f("Work")))
		kit.Assert(r.values(audit).min() >= 0 &&
			r.f("Input") > 0 &&
			r.f("Work") > 0 &&
			r.f("FeltStored") == 0 &&
			e <= r.f("MaxResidual")+1e-14 &&
			r.f("MaxResidual") < 1e-10, "energy imbalance")
		for _, phase := range passes["panel"] {
			kit.Assert(index[trial{name, phase}][instrument{p, "panel"}].f("Excess") == r.f("MaxResidual"), "motion changed")
		}
	}
	kit.Assert(len(seen) == panels*72, "missing panel energy")
	return out
}

func (g groups) sorted() []trial {
	return slices.SortedFunc(maps.Keys(g), func(a, b trial) int {
		return cmp.Or(strings.Compare(a.name, b.name), strings.Compare(a.phase, b.phase))
	})
}

func (g groups) references(x trial) []trial {
	refs := groups{}
	phase := x.phase
	add := func(name string) {
		y := trial{name, phase}
		if y != x && g[y] != nil {
			refs[y] = g[y]
		}
	}
	if g[fieldTrial] != nil {
		refs[fieldTrial] = g[fieldTrial]
	}
	if phase == "after" {
		phase = "before"
		add(x.name)
		phase = "after"
	}
	if slices.Contains(passes["readout"], phase) {
		phase = "after"
		add(x.name)
	}
	if strings.HasPrefix(x.name, "port-") {
		add(x.name[5:])
	}
	suffix := suffixPattern.FindString(x.name)
	base := strings.TrimSuffix(x.name, suffix)
	if slices.Contains(fields("-lower -upper -broader -narrower -plain -smooth -repair -retry -fine -valley -simplex"), suffix) {
		add(base + "-02")
		if suffix == "-smooth" {
			add(base + "-plain")
		}
	}
	switch x.name {
	case "transferred-00":
		add("wire-plate-00")
	case "balance-02", "balance-03":
		for _, n := range fields("wire-plate-best fixed-best wire-fixed-best balance-00 balance-02") {
			add(n)
		}
	}
	switch suffix {
	case "-extended":
		add(base + "-best")
	case "-best":
		add(base + "-00")
	}
	endings := []string{suffix, "-00", "-02"}
	if phase == "solo" {
		endings[1], endings[2] = "-02", "-00"
	}
	for _, prefix := range fields("fixed wire-fixed") {
		for _, ending := range endings {
			if g[trial{prefix + ending, phase}] != nil {
				add(prefix + ending)
				break
			}
		}
	}
	return refs.sorted()
}

func (s samples) total() float64 {
	var sum float64
	for _, v := range s {
		sum += v
	}
	return sum
}

func (g groups) selectLoops() []byte {
	seq := map[string][]string{}
	var order []string
	for _, x := range g.sorted() {
		if i := strings.LastIndex(x.name, "-loop-"); i >= 0 && x.phase == "after" {
			b := x.name[:i]
			if seq[b] == nil {
				order = append(order, b)
			}
			seq[b] = append(seq[b], x.name)
			kit.Assert(x.name == fmt.Sprintf("%s-loop-%02d", b, len(seq[b])) &&
				g[trial{b + "-00", "after"}] != nil, "missing refinement stage")
		}
	}
	t := newTable("Trial Held Source Train Score")
	for _, b := range order {
		for i, suffix := range []string{"-best", "-extended"} {
			n := len(seq[b])
			if i == 0 {
				n = min(n, 4)
			} else if n <= 4 {
				continue
			}
			name := trial{b + suffix, "after"}
			for _, h := range dynamics {
				var chosen rows
				source := ""
				best := math.Inf(1)
				for _, stage := range append([]string{b + "-00"}, seq[b][:n]...) {
					var rs rows
					for _, r := range g[trial{stage, "after"}] {
						if r.i("Held") == h {
							rs = append(rs, r)
						}
					}
					if cost := rs.col("Train").total(); cost < best {
						best, source, chosen = cost, stage, rs
					}
				}
				g[name] = append(g[name], chosen...)
				t.add(name.name, h, source, best/24, chosen.col("Score").mean())
			}
		}
	}
	return t.bytes()
}

type stats map[string]float64

func (s stats) goal() bool {
	return s["Score"] <= .25 && s["Cents"] <= 3 && s["Decay"] <= 3 && s["MaxExcess"] <= 1e-10
}

func summarize(rs rows, field bool) stats {
	out := stats{}
	for _, k := range fields("Score Mono Power Attack Sustain") {
		v := rs.col(k)
		if field {
			out[k] = v.total() / float64(len(v))
		} else {
			out[k] = v.mean()
		}
	}
	for _, k := range fields("Cents Decay") {
		out[k] = rs.col(k).median()
	}
	out["MaxExcess"] = rs.col("Excess").max()
	if !field {
		out["Train"] = rs.col("Train").mean()
		out["Gap"] = out["Score"] - out["Train"]
		byKey, byHeld := map[int]samples{}, map[int]samples{}
		for _, r := range rs {
			p := r.pair()
			byKey[p.k] = append(byKey[p.k], r.f("Score"))
			byHeld[p.h] = append(byHeld[p.h], r.f("Score"))
		}
		for i, h := range dynamics {
			out[[]string{"Soft", "Medium", "Loud"}[i]] = byHeld[h].mean()
		}
		for k, v := range byKey {
			out[str(k)] = v.mean()
		}
	}
	return out
}

func guards(a, b stats) []string {
	var reasons []string
	if b["Score"] > .99*a["Score"] {
		reasons = append(reasons, "gain below 1%")
	}
	if b["MaxExcess"] > 1e-10 {
		reasons = append(reasons, "energy")
	}
	for _, k := range fields("Attack Sustain Mono Power") {
		if b[k] > 1.02*a[k] {
			reasons = append(reasons, "view or window")
			break
		}
	}
	if b["Cents"] > a["Cents"]+.25 || b["Decay"] > a["Decay"]+.25 {
		reasons = append(reasons, "pitch or decay")
	}
	return reasons
}

func compareTrials(a, b stats) []any {
	kit.Assert(a["Score"] > 0, "zero reference score")
	reasons := guards(a, b)
	wins := 0
	for _, k := range keys {
		v := a[str(k)]
		d := b[str(k)] - v
		wins += flag(d*3 < -1e-10)
		if d > max(.15*v, .05) {
			reasons = append(reasons, "key "+str(k))
		}
	}
	for _, k := range fields("Soft Medium Loud") {
		if b[k] > 1.03*a[k] {
			reasons = append(reasons, "dynamic")
			break
		}
	}
	if wins < 13 {
		reasons = append(reasons, "fewer than 13 keys")
	}
	if len(reasons) == 0 {
		reasons = append(reasons, "clear")
	}
	return []any{100 * (1 - b["Score"]/a["Score"]), wins, b["Train"] - a["Train"], b["Score"] - a["Score"], b["Cents"] - a["Cents"], b["Decay"] - a["Decay"], strings.Join(reasons, " / ")}
}

func deriveMobility(f files) groups {
	g := mobilityGroups(f)
	f["selection"] = g.selectLoops()
	const cols = "Train Score Gap Mono Power Attack Sustain Cents Decay MaxExcess Soft Medium Loud"
	t := newTable("Trial Pass " + cols + " Goal")
	c := newTable("Trial Pass Reference ReferencePass GainPct KeyWins DeltaTrain DeltaScore DeltaCents DeltaDecay Guards")
	summaries := map[trial]stats{}
	for x, rs := range g {
		summaries[x] = summarize(rs, false)
	}
	for _, x := range g.sorted() {
		b := summaries[x]
		var v samples
		for _, k := range fields(cols) {
			v = append(v, b[k])
		}
		t.add(x.name, x.phase, v, []string{"no", "yes"}[flag(b.goal())])
		if x != fieldTrial {
			for _, ref := range g.references(x) {
				c.add(append([]any{x.name, x.phase, ref.name, ref.phase}, compareTrials(summaries[ref], b)...)...)
			}
		}
	}
	f["summary"] = t.bytes()
	f["comparisons"] = c.bytes()
	return g
}

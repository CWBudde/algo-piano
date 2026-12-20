package calreport

import (
	"bytes"
	"math"
	"math/bits"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func matchedReport(args []string) {
	if len(args) == 3 {
		src := args[2]
		if args[0] == "--export-from" {
			src = args[1]
		}
		kit.Assert(bytes.Equal(load(src, "touch-limited-plain"), load(src, "touch-matched")) &&
			bytes.Equal(load(src, "touch-limited-projected"), load(root("combined-study"), "touch-contact")), "touch replay")
	}
	archive(matched, "Verified matched calibration")(args)
}

func shrinkChoice(paths []samples) (int, int, samples) {
	means := make(samples, 17)
	for j := range means {
		var col samples
		for _, p := range paths {
			kit.Assert(len(p) == 17, "missing step")
			col = append(col, p[j])
		}
		means[j] = col.mean()
	}
	best := slices.Index(means, means.min())
	for j := range best {
		var d samples
		for _, p := range paths {
			d = append(d, p[j]-p[best])
		}
		m := d.mean()
		for i, x := range d {
			d[i] = square(x - m)
		}
		if m <= math.Sqrt(d.mean()/float64(len(d)-1)) {
			return best, j, means
		}
	}
	return best, best, means
}

func validation(src, arm string, start, limited, full scores, t *table) {
	paths := map[pair]samples{}
	choices := map[int]pair{}
	for _, r := range read(src, "validation-"+arm, "Arm Key Held Step TargetA TargetB ErrorA ErrorB Best Selected") {
		p := r.pair()
		j := r.i("Step")
		kit.Assert(r["Arm"] == arm && valid(p) && j == len(paths[p]), "validation order")
		v, w := r.i("TargetA"), r.i("TargetB")
		kit.Assert(v > w && dynamic(v) && dynamic(w) && p.h != v && p.h != w, "dynamic leakage")
		a, b := r.f("ErrorA"), r.f("ErrorB")
		kit.Assert(min(a, b) >= 0, "invalid transfer")
		if j == 0 {
			kit.Assert(abs(a-start[strike{p.k, p.h, v}].f("Score")) < 1e-10 &&
				abs(b-start[strike{p.k, p.h, w}].f("Score")) < 1e-10, "transfer control mismatch")
		}
		paths[p] = append(paths[p], .5*(a+b))
		choice := pair{r.i("Best"), r.i("Selected")}
		old, ok := choices[p.h]
		kit.Assert(!ok || old == choice, "inconsistent choice")
		choices[p.h] = choice
	}
	for _, h := range dynamics {
		var vals []samples
		for _, k := range keys {
			vals = append(vals, paths[pair{k, h}])
		}
		best, j, m := shrinkChoice(vals)
		kit.Assert(choices[h] == (pair{best, j}), "wrong cross-dynamic selection")
		t.add(arm, h, best, j, m[0], m[1], m[8], m[16])
		for x, r := range limited {
			if x.h == h {
				kit.Assert(r.f("Residual") == start[x].f("Residual") && r.f("Residual") == full[x].f("Residual"), "changed motion")
				if j == 0 {
					r.compare(start[x], metrics, math.SmallestNonzeroFloat64)
				} else if j == 16 {
					r.compare(full[x], metrics, math.SmallestNonzeroFloat64)
				}
			}
		}
	}
}

// Average the marginal effect over all 24 orderings of the four interventions.
func attribution(v samples) samples {
	var out samples
	for _, bit := range []int{1, 2, 4, 8} {
		var terms samples
		for i, x := range v {
			if i&bit == 0 {
				terms = append(terms, (v[i|bit]-x)/[]float64{4, 12, 12, 4}[bits.OnesCount(uint(i))])
			}
		}
		out = append(out, terms.sum())
	}
	return out
}

func corners(src string, prior arms) frames {
	out := frames{}
	const cols = "Score Mono Power Attack Sustain Peak Rise AttackDB DecayDB Transfer FirstL FirstM FirstR ShareL ShareM ShareR Cancel1 Cancel2 Cancel3 Residual"
	for _, r := range read(src, "c6", "Mask Velocity "+cols) {
		m, v := r.i("Mask"), r.i("Velocity")
		x := pair{m, v}
		kit.Assert(m >= 0 && m < 16 && dynamic(v) && out[x] == nil, "wrong C6 case")
		r.values(cols)
		kit.Assert(r.f("Residual") >= 0 &&
			r.f("Residual") < 1e-10 &&
			r.f("Transfer") > 0 &&
			r.f("Transfer") <= 1 &&
			abs(r.values("ShareL ShareM ShareR").sum()-1) < 1e-10 &&
			abs(r.f("Score")-.5*(r.f("Mono")+r.f("Power"))) < 1e-12, "C6 contact audit")
		if m == 0 || m == 15 {
			r.compare(prior[map[int]string{0: "base", 15: "guard"}[m]][strike{84, 32, v}], "Score", 1e-12)
		}
		out[x] = r
	}
	kit.Assert(len(out) == 48, "missing intervention")
	parts := map[[4]int]row{}
	for _, r := range read(src, "c6-parts", "Mask Velocity View Bin Delta") {
		x := [4]int{r.i("Mask"), r.i("Velocity"), r.i("View"), r.i("Bin")}
		kit.Assert(parts[x] == nil, "repeated band")
		parts[x] = r
	}
	kit.Assert(len(parts) == 48*22, "wrong band count")
	for p, r := range out {
		for j, k := range fields("Mono Power") {
			var d samples
			for i := range 11 {
				d = append(d, parts[[4]int{p.k, p.h, j, i}].f("Delta"))
			}
			kit.Assert(abs(d.sum()-r.f(k)+out[pair{0, p.h}].f(k)) < 1e-10, "partial sum")
		}
	}
	grid := frames{}
	for _, r := range read(src, "c6-map", "Left Right Train Peak Rise Quiet Soft") {
		l, j := r.i("Left"), r.i("Right")
		p := pair{l, j}
		kit.Assert(min(l, j) >= 0 && max(l, j) <= 32 && grid[p] == nil, "wire grid")
		r.f("Rise")
		kit.Assert(r.f("Peak") > 0 &&
			r.f("Peak") < 100 &&
			r.f("Train") > 0 &&
			r.f("Soft") > 0 &&
			(r.f("Quiet") > 0) == (r.f("Peak") <= 2.85), "bad map")
		if l%32 == 0 && j%32 == 0 {
			m := 12 + l/32 + 2*(j/32)
			x := out[pair{m, 32}]
			kit.Assert(abs(x.f("Score")-r.f("Soft")) < 1e-7 &&
				abs(x.f("Peak")-r.f("Peak")) < 1e-6 &&
				abs(.5*(out[pair{m, 80}].f("Score")+out[pair{m, 127}].f("Score"))-r.f("Train")) < 1e-7, "map replay")
		}
		grid[p] = r
	}
	kit.Assert(len(grid) == 1089, "missing wire spacing")
	history := frames{}
	for _, r := range read(src, "c6-time", "Stage "+traceHeader) {
		p := pair{slices.Index(fields("base guard contact"), r["Stage"]), r.i("Frame")}
		kit.Assert(p.k >= 0 &&
			p.h >= 0 &&
			p.h < 22 &&
			history[p] == nil &&
			r.f("Interference") <= 10*math.Log10(3)+1e-10, "invalid time point")
		history[p] = r
	}
	for c := range 3 {
		var offs samples
		for j := range 22 {
			r, b := history[pair{c, j}], history[pair{0, j}]
			for _, k := range fields("VsMono VsPower") {
				kit.Assert(abs((r.f("LevelDB")-r.f(k))-(b.f("LevelDB")-b.f(k))) < 1e-8, "changed C6 target")
			}
			offs = append(offs, r.f("Interference")+r.f("SeparateDB")-r.f("LevelDB"))
		}
		kit.Assert(offs.max()-offs.min() < 1e-8, "time-varying normalization")
		if c < 2 {
			kit.Assert(abs(offs[0]-out[pair{15 * c, 32}].f("AttackDB")) < 1e-8, "attack normalization drift")
		}
	}
	return out
}

func repeated(src string, prior, data arms) []byte {
	var order []pair
	for _, r := range read(root("combined-study"), "search", searchHeader) {
		order = append(order, r.pair())
	}
	runs := map[strike]samples{}
	for a, name := range fields("matched contact") {
		for _, p := range pairs {
			runs[strike{a, p.k, p.h}] = samples{data[name][strike{p.k, p.h, p.h}].f("Score")}
		}
	}
	for run := 1; run <= 2; run++ {
		for _, r := range read(src, "repeat-"+str(run), "Run Seed Projected Key Held Before Train Score Peak StartRise Rise Scored Screened Accepted Residual") {
			p, a := r.pair(), r.i("Projected")
			x := strike{a, p.k, p.h}
			kit.Assert(len(runs[x]) == run && r.i("Run") == run && r.i("Seed") == 712300+1000*run+slices.Index(order, p), "unpaired seed")
			start := prior[[]string{"hammer", "combined"}[a]].train(p)
			kit.Assert(abs(start-r.f("Before")) < 1e-7 &&
				r.f("Train") >= 0 &&
				r.f("Train") <= start+1e-7 &&
				r.f("Residual") >= 0 &&
				r.f("Residual") < 1e-10 &&
				r.f("Peak") > 0 &&
				r.f("Peak") <= 2.85 &&
				abs(r.f("StartRise")-r.f("Rise")) <= 1.5 &&
				counts(r) &&
				r.f("Score") > 0, "repeat constraints")
			runs[x] = append(runs[x], r.f("Score"))
		}
	}
	for x, v := range runs {
		kit.Assert(len(v) == 3, "missing repeat")
		runs[x] = append(v, v.mean())
	}
	t := newTable("Run Ordinary Projected Delta MedianDelta ProjectedKeyWins Soft Medium Loud")
	for n, name := range fields("0 1 2 mean") {
		var plain, projected, changes, byDynamic samples
		split := map[int]samples{}
		wins := 0
		for _, k := range keys {
			var delta samples
			for _, h := range dynamics {
				a, b := runs[strike{0, k, h}][n], runs[strike{1, k, h}][n]
				plain = append(plain, a)
				projected = append(projected, b)
				delta = append(delta, b-a)
				split[h] = append(split[h], b-a)
			}
			changes = append(changes, delta.mean())
			wins += flag(delta.mean() < 0)
		}
		for _, h := range dynamics {
			byDynamic = append(byDynamic, split[h].mean())
		}
		t.add(name, plain.mean(), projected.mean(), changes.mean(), changes.median(), wins, byDynamic)
	}
	return t.bytes()
}

func matched(src string) files {
	f := raw(src, "matched-predictions matched-search repeat-1 repeat-2 c6 c6-parts c6-map c6-time validation-limited-plain validation-limited-projected touch-matched touch-plain-refit")
	prior := predictions(root("combined-study"))
	names := fields("matched plain-refit limited-plain contact joint limited-projected")
	data := readScores(src, "matched-predictions", names)
	for _, a := range fields("contact joint") {
		for x, r := range data[a] {
			r.compare(prior[a][x], metrics, math.SmallestNonzeroFloat64)
		}
	}
	search(src, "matched-search", prior["hammer"], data["matched"])
	choices := newTable("Arm Held Best Selected Start Sixteenth Half Full")
	for i, a := range fields("limited-plain limited-projected") {
		validation(src, a, data[names[3*i]], data[a], data[names[3*i+1]], &choices)
	}
	summary := newTable(summaryHeader)
	for _, a := range names {
		data[a].summary(&summary, a, false)
	}
	c := corners(src, prior)
	changes := newTable("Velocity Metric Delta Left Right RateLoss RateSpeed")
	for _, v := range dynamics {
		for _, k := range fields("Score Mono Power Peak") {
			var vals samples
			for i := range 16 {
				vals = append(vals, c[pair{i, v}].f(k))
			}
			changes.add(v, k, vals[15]-vals[0], attribution(vals))
		}
	}
	f["selection"] = choices.bytes()
	f["summary"] = summary.bytes()
	f["changes"] = changes.bytes()
	f["steps"] = intervals(src, names[:2], nil)
	f["paired"] = repeated(src, prior, data)
	return f
}

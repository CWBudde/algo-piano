package d7report

import (
	"cmp"
	"math"
	"slices"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const profileFields = "Frequency Frequency2 Transfer Ratio Decay Peak Spectral"

func pair(r row) [2]float64 { return [2]float64{r["Frequency"], r["Frequency2"]} }

func selectPair(g group, margin float64) row {
	best := g[0]
	for _, r := range g {
		if r["Decay"] <= g[0]["Decay"]+margin && r["Transfer"] < best["Transfer"] {
			best = r
		}
	}
	return best
}

func checkSearch(g group, seed [2]float64) {
	seen := map[[2]float64]bool{}
	for _, step := range []float64{0, 25, 6.25} {
		if step != 0 {
			seed = pair(selectPair(g[:len(seen)], 0))
		}
		axis := func(f float64) []float64 {
			if step > 0 {
				return []float64{f - 2*step, f - step, f, f + step, f + 2*step}
			}
			out := []float64{f}
			for hz := 1800.; hz <= 3000; hz += 25 {
				if math.Mod(hz, 100) == 0 || within(hz, 2300, 2450) {
					out = append(out, hz)
				}
			}
			return out
		}
		for _, a := range axis(seed[0]) {
			for _, b := range axis(seed[1]) {
				p := [2]float64{a, b}
				if seen[p] || min(a, b) < 1800 || max(a, b) > 3000 {
					continue
				}
				require(len(seen) < len(g) && pair(g[len(seen)]) == p, p, len(seen))
				seen[p] = true
			}
		}
	}
	require(len(g) == len(seen), len(g))
}

func placementData(rows, profiles group, prev data) (data, map[int]group) {
	d := prev
	require(len(rows) == 126, len(rows))
	for _, r := range rows {
		i := r.index()
		require(i.a == 7 && d[i] == nil && d[i.at(6)] != nil, i)
		d[i] = r
	}
	for _, r := range rows {
		i := r.index()
		ref := d[i.at(6)]
		require(totalResidual(r) < 1e-10 && gain(r) <= 1e-10 && min(r["Stored"], r["WireLoss"], r["BridgeLoss"]) >= 0 && r["ReceiverEnergy"] > 0 && (r["Mono"] > 0 && r["Power"] > 0) == (i.h == i.v), i)
		checkStrike(d, i, r)
		checkCosts(i, r)
		checkLevel(i, r)
		checkTail(d, i, r)
		checkBand(i, r)
		same(r, ref, frozen+" "+shapes+" Mass Mass2 Q Q2")
		for f, x := range ref {
			if strings.HasPrefix(f, "Src") {
				require(math.Abs(r[f]-x) < 1e-10, i, f)
			}
		}
		trial := 61.
		if r["Frequency"] == ref["Frequency"] {
			trial = ref["Trial"]
		}
		require(pair(r) == pair(d.fit(i.h, 7)) && trial == r["Trial"], i)
	}
	groups := map[int]group{}
	for _, r := range profiles {
		h := int(r["Held"])
		require(slices.Contains(vel, h) && int(r["Index"]) == len(groups[h]) && slices.Min(r.values(profileFields)) >= 0, h)
		groups[h] = append(groups[h], r)
	}
	for _, h := range vel {
		g := groups[h]
		checkSearch(g, pair(d.fit(h, 6)))
		for j, r := range (group{g[0], selectPair(g, 0)}) {
			a := 6 + j
			require(pair(r) == pair(d.fit(h, a)), h, a)
			for n, f := range strings.Fields("Transfer Ratio Decay Peak Spectral") {
				term := strings.Fields("FixedLevelCost RemoteLevel Sustain PeakChange Spectral")[n]
				w := []float64{.012, .012, .02, .005, 1}[n]
				require(math.Abs(r[f]-d.train(h, a, term)/w) < 1e-10, h, a, f)
			}
		}
	}
	return d, groups
}

func frontier(g group) group {
	sorted := slices.Clone(g)
	slices.SortFunc(sorted, func(a, b row) int {
		return cmp.Or(cmp.Compare(a["Decay"], b["Decay"]), cmp.Compare(a["Transfer"], b["Transfer"]))
	})
	best := math.Inf(1)
	var out group
	for _, r := range sorted {
		if r["Transfer"] < best {
			best = r["Transfer"]
			out = append(out, r)
		}
	}
	return out
}

func neighborGroups(fn func(string, []int)) {
	fn("neighbors", others)
	for _, k := range others {
		fn(names[k-95], one(k))
	}
}

func placementReport(rows, p group) {
	d, groups := placementData(rows, p, validate("level", read(root(), "level")))
	line("training only", profileFields)
	for _, h := range vel {
		g := groups[h]
		b := g[0]
		feasible, better, spectral := 0, 0, 0
		best := b
		for _, r := range g {
			if r["Decay"] < best["Decay"] {
				best = r
			}
			if r["Decay"] <= b["Decay"] {
				feasible++
				if r["Transfer"] < b["Transfer"] {
					better++
					if r["Spectral"] <= b["Spectral"] {
						spectral++
					}
				}
			}
		}
		line(h, len(g), "pairs,", feasible, "meet decay bound,", better, "also improve transfer,", len(frontier(g)), "on frontier")
		line("also preserve spectral error", spectral)
		line("lowest transfer error with extra decay allowance of 0.5, 1, 2 and 4 dB", rounded(5, kit.Map([]float64{.5, 1, 2, 4}, func(x float64) float64 { return selectPair(g, x)["Transfer"] })...))
		for j, label := range []string{"base", "selected", "best transfer", "best decay"} {
			r := group{b, selectPair(g, 0), selectPair(g, math.Inf(1)), best}[j]
			line(h, label, rounded(6, r.values(profileFields)...))
		}
	}
	line("held predictions: whole, main decay MAE, absolute peak change, absolute pitch error (cents)")
	show := func(vs, ss []int) {
		base := d.held(6, vs, keys, ss)
		for _, a := range []int{6, 7} {
			g := d.held(a, vs, keys, ss)
			line(vs, kit.Map(ss, func(s int) string { return solverName[s] }), a, rounded(6, g.whole(), g.mae("MainDecay"), g.avg(func(r row) float64 { return math.Abs(r["MainChange"]) }), g.avg(func(r row) float64 { return math.Abs(1200 * math.Log2(r["MainHz"]/r["SrcMainHz"])) })), "improved", g.wins(base), "/", len(g))
		}
	}
	for _, h := range vel {
		show(one(h), solvers)
	}
	for _, s := range solvers {
		show(vel, one(s))
	}
	show(vel, solvers)
	line("held neighbors: fixed MAE, ratio MAE, ratio bias, main change, net work, drive, D7 decay MAE, main decay MAE, whole")
	for _, h := range loud {
		neighborGroups(func(label string, ks []int) {
			if label == "neighbors" {
				label = "mean"
			}
			for _, a := range []int{6, 7} {
				g := d.rows(h, h, a, ks, solvers)
				line(h, label, a, rounded(5, g.fixedError(), g.mae("Level"), g.mean("Level")-g.mean("SrcLevel"), g.mean("MainChange"), g.level("BandWork"), g.level("BandDrive"), g.mae("Decay"), g.mae("MainDecay"), g.whole()))
			}
		})
	}
	line("held change in D7 peak relative to isolated main, change in main peak, ratio gain (dB)")
	for _, h := range loud {
		for s, label := range solverName {
			bias := func(a int) []float64 {
				g := d.rows(h, h, a, others, one(s))
				return []float64{g.avg(row.fixed), g.mean("MainChange"), g.mean("Level")}
			}
			line(h, label, rounded(5, kit.Sub(bias(7), bias(6))...))
		}
	}
	line("same fit, loud minus medium: recorded ratio, modeled ratio, net work (dB)")
	for _, h := range vel {
		for _, a := range []int{6, 7} {
			avg := func(v int) []float64 {
				g := d.rows(h, v, a, others, solvers)
				return []float64{g.mean("SrcLevel"), g.mean("Level"), g.level("BandWork")}
			}
			line(h, a, rounded(5, kit.Sub(avg(127), avg(80))...))
		}
	}
	var x, y float64
	for _, r := range rows {
		x = max(x, totalResidual(r))
		y = max(y, commonResidual(r))
	}
	line("max total and bridge energy residuals (J)", x, y)
}

func (g group) fixedError() float64 {
	return g.avg(func(r row) float64 { return math.Abs(r.fixed() - r["SrcLevel"]) })
}

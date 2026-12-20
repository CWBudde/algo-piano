package d7report

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

const (
	terms     = "Spectral Pitch Sustain PeakChange RemoteLevel RemoteDecay"
	params    = "Mass Frequency Q Mass2 Frequency2 Q2"
	shapes    = "Slope1 Curve1 Slope2 Curve2"
	wires     = "Wire1 Wire2 Wire3 Tension1 Tension2 Tension3"
	frozen    = "AxisCents BridgeRatio RadiationRatio Ratio StringHz StringLoss ShiftCents DampingScale Hz Loss " + wires
	mechanics = "Trial Mass Frequency Q StringHz StringLoss DampingScale ShiftCents Hz Loss"
)

var grid = [][3]float64{{}}

func init() {
	for _, hz := range []float64{1800, 2200, 2400, 2600, 3000} {
		for _, m := range []float64{.04, .16, .64, 2.56} {
			for _, q := range []float64{12, 120, 600} {
				grid = append(grid, [3]float64{hz, m, q})
			}
		}
	}
}

func same(r, ref row, fields string) {
	for _, f := range strings.Fields(fields) {
		require(r.field(f) == ref.field(f), r.index(), f)
	}
}

func replay(r, ref row) {
	require(ref != nil, r.index())
	for f, x := range ref {
		if f != "Stage" {
			tol := 1e-12 * max(1, math.Abs(x))
			// The NumPy archives used a different FFT. Near the noise floor
			// tiny absolute differences can reach 3e-10 dB in the D7 band.
			if f == "Level" || f == "Decay" || f == "Shape" {
				tol = max(tol, 1e-9)
			}
			require(math.Abs(r.field(f)-x) <= tol, r.index(), f, r[f], x)
		}
	}
}

func zero(r row, fields string) {
	for _, f := range strings.Fields(fields) {
		require(r.field(f) == 0, r.index(), f)
	}
}

func within(x, lo, hi float64) bool { return lo <= x && x <= hi }

func count(name string) int {
	switch name {
	case "bridge":
		return len(rates)
	case "reactive":
		return len(grid)
	}
	return len(stages[name])
}

func parameter(name string) string {
	switch name {
	case "bridge":
		return "Coupling"
	case "reactive":
		return "Trial"
	}
	return "Stage"
}

func index(name string, r row) id {
	i := r.index()
	v := r.field(parameter(name))
	if name == "bridge" {
		i.a = slices.Index(rates, v)
	} else {
		i.a = int(v)
		require(float64(i.a) == v, i)
	}
	return i
}

func panel(name string, rows group) data {
	d := data{}
	for _, r := range rows {
		i := index(name, r)
		require(d[i] == nil, i)
		d[i] = r
		require(min(r["WireLoss"], r["BridgeLoss"], r["Stored"]) >= 0 && totalResidual(r) < 1e-10 && gain(r) <= 1e-10, i)
		require((r["ReceiverEnergy"] > 0) == (i.k == 98 || i.a > 0) && (r["Mono"] > 0 && r["Power"] > 0) == (i.h == i.v), i)
	}
	n := 0
	for _, h := range vel {
		for _, k := range keys {
			for _, v := range vel {
				if (name == "bridge" || name == "reactive") && v != h && (k == 98 || v == 32) {
					continue
				}
				for _, s := range solvers {
					for a := range count(name) {
						i := id{h, k, v, s, a}
						require(d[i] != nil, i)
						n++
					}
				}
			}
		}
	}
	require(len(d) == n, name, len(d), n)
	return d
}

func totalResidual(r row) float64 {
	return math.Abs(r["Stored"] + r["WireLoss"] + r["BridgeLoss"] - r["Work"])
}

func commonResidual(r row) float64 {
	return math.Abs(r["Sent"] - r["Returned"] - r["Dissipated"] - r["FinalStorage"])
}

func gain(r row) float64 { return r["Rebound"] + r["Work"] - r["Input"] }

func checkStrike(d data, i id, r row) {
	require(r["Coupling"] == 0 && within(r["FinalStorage"], 0, min(r["PeakStorage"], r["Stored"])) && r["PeakStorage"] <= r["Input"] && within(r["Dissipated"], 0, r["BridgeLoss"]) && within(r["Returned"], 0, r["Sent"]) && commonResidual(r) < 1e-10, i)
	if _, ok := r["Stage"]; !ok {
		return
	}
	ref := d[i.at(0)]
	same(r, ref, "HammerKg UnisonKg Input Strength Cents Wires")
	require((r["TrainCost"] > 0) == (i.h != i.v) && math.Abs(r["ShiftCents"]) <= 16 && within(r["DampingScale"], .125, 1.5) && math.Abs(1200*math.Log2(r["StringHz"]/ref["StringHz"])-r["ShiftCents"]) < 1e-9 && r["StringLoss"] > 0, i)
	same(r, d[id{i.h, i.k, i.h, 0, i.a}], "StringHz StringLoss ShiftCents DampingScale")
}

func eligible(i id) bool { return i.v != 32 && i.h != i.v && i.k != 98 }

func weight(h int) float64 {
	if h == 32 {
		return 14. / 12
	}
	return 14. / 6
}

func checkCosts(i id, r row) {
	sum := 0.
	for _, x := range r.values(terms) {
		require(x >= 0, i)
		sum += x
	}
	require(math.Abs(sum-r["JointCost"]) < 1e-12 && (r["JointCost"] > 0) == (i.v != i.h) && r["ShapeCost"] >= 0, i)
	if !eligible(i) {
		zero(r, "RemoteLevel RemoteDecay")
	}
	if i.h == i.v || i.v == 32 && i.k != 98 {
		require(r["ShapeCost"] == 0, i)
	}
}

func checkTail(d data, i id, r row) {
	if i.a < 3 || !eligible(i) {
		zero(r, "TrainTail3 TargetTail3 TailCost")
		return
	}
	m, t := r["TrainTail3"], r["TargetTail3"]
	require(t > 0 && t < 1 && within(m, 0, 1) && t == d[id{i.h, 95, i.v, 0, 3}]["TargetTail3"] && m == d[id{i.h, 95, i.v, i.s, i.a}]["TrainTail3"] && math.Abs(r["TailCost"]-.125*weight(i.h)*math.Abs(m-t)) < 1e-12, i)
}

func checkLevel(i id, r row) {
	p, e := r["TrainingPeakDB"], r["TrainingRatioErrorDB"]
	require((i.v != i.h || p == 0) && math.Abs(r["PeakChange"]-.005*math.Abs(p)) < 1e-12, i)
	if !eligible(i) {
		zero(r, "TrainingRatioErrorDB FixedLevelCost RemoteLevel")
	} else {
		w := .012 * weight(i.h)
		require(math.Abs(r["RemoteLevel"]-w*math.Abs(e)) < 1e-12 && math.Abs(r["FixedLevelCost"]-w*math.Abs(e+p)) < 1e-12, i)
	}
	prev := 0.
	for _, ms := range []string{"100", "400", "800"} {
		lost, stored := r["CommonLost"+ms], r["C7Stored"+ms]
		if i.h == 127 && i.v == 127 && i.k == 96 && i.a >= 3 {
			require(lost > 0 && within(lost, prev, r["Dissipated"]) && stored > 0 && stored <= r["Work"]-lost+1e-12, i)
		} else {
			require(lost == 0 && stored == 0, i)
		}
		prev = lost
	}
}

func checkMode(r row, suffix string) {
	require(within(r["Mass"+suffix], .04, 2.56) && within(r["Frequency"+suffix], 1800, 3000) && within(r["Q"+suffix], 12, 600), r.index())
}

func checkBand(i id, r row) {
	if i.a < 3 || i.k == 98 {
		zero(r, "BandDrive BandWork")
	} else {
		require(min(r["BandDrive"], r["BandWork"]) > 0, i)
	}
	require(r["Loss2"] > 0 && r["Loss2"] < r["Dissipated"] && within(r["Storage2"], 0, r["FinalStorage"]), i)
}

func checkGrid(r row, a int) {
	require([3]float64{r["Frequency"], r["Mass"], r["Q"]} == grid[a], r.index(), a)
}

func checkSide(i id, r row) {
	require(r["SideReceiverEnergy"] > 0 && r["SideReceiverEnergy"] <= r["ReceiverEnergy"] && within(r["SideEnergy"], r["SideReceiverEnergy"], r["Stored"]+r["WireLoss"]+1e-12), i)
}

func checkRatios(r, fit row) {
	same(r, fit, "BridgeRatio RadiationRatio")
	require(slices.Contains([]float64{.05, .15, .35, .6, 1, 2}, r["BridgeRatio"]) && slices.Contains([]float64{-4, -2, -1, -.35, 0, .15, .35, .6, 1, 2, 4}, r["RadiationRatio"]), r.index())
}

func checkWires(d data, i id, r row) {
	same(r, d.fit(i.h, i.a), wires)
	n := int(r["Wires"])
	require(n == 2 || n == 3, i)
	c := r.values("Wire1 Wire2 Wire3")
	t := r.values("Tension1 Tension2 Tension3")
	require(slices.IsSorted(c[:n]) && slices.Min(t[:n]) > 0 && c[0] >= -12-1e-9 && c[n-1] <= 12+1e-9, i)
	if n == 2 {
		zero(r, "Wire3 Tension3")
	}
	if i.a < 3 {
		for _, x := range t[:n] {
			require(x == 1, i)
		}
	} else {
		same(r, d[i.at(2)], mechanics+" Ratio AxisCents")
		checkSide(i, r)
	}
}

func checkSpatial(d data, i id, r row) {
	checkBand(i, r)
	base := d[i.at(4)]
	mult := 16.
	if i.a == 4 {
		same(r, d[i.at(3)], params+" "+frozen+" Trial")
		mult = 8
	} else {
		same(r, base, frozen+" Q Q2")
		for _, suffix := range []string{"", "2"} {
			checkMode(r, suffix)
			steps := 8 * math.Log2(r["Mass"+suffix]/base["Mass"+suffix])
			require(math.Abs(steps-math.Round(steps)) < 1e-12 && math.Mod(r["Frequency"+suffix]-base["Frequency"+suffix], 12.5) == 0, i)
		}
		if r["Trial"] != 61 {
			same(r, base, "Trial Mass Frequency")
		}
	}
	same(r, d.fit(i.h, i.a), shapes+" "+params+" Trial")
	for _, x := range r.values(shapes) {
		require(math.Abs(x) <= 1.875 && math.Trunc(mult*x) == mult*x, i)
	}
}

func validate(name string, rows group) data {
	d := panel(name, rows)
	if name == "bridge" {
		return d
	}
	prevName := map[string]string{"reactive": "bridge", "refit": "reactive", "joint": "refit", "polar": "joint", "tension": "polar", "direction": "tension", "complexity": "direction", "unison": "complexity", "pair": "unison", "spatial": "pair", "spatial-joint": "spatial", "level": "spatial-joint"}[name]
	prev := panel(prevName, read(root(), prevName))
	choices := map[int]int{}
	if name == "refit" {
		for _, h := range vel {
			choices[h] = pick(prev, h, len(grid), true)
		}
	}
	energy := data{}
	if name == "pair" {
		for _, r := range read(root(), "energy") {
			energy[r.index().at(0)] = r
		}
	}
	for i, r := range d {
		checkStrike(d, i, r)
		a, h := i.a, i.h
		fit := d.fit(h, a)
		if name != "reactive" && name != "refit" {
			checkCosts(i, r)
		}
		if _, ok := r["TailCost"]; ok {
			checkTail(d, i, r)
		}
		if _, ok := r["FixedLevelCost"]; ok {
			checkLevel(i, r)
		}
		switch name {
		case "reactive":
			checkGrid(r, a)
			if a == 0 {
				zero(r, "Sent PeakStorage")
				replay(r, prev[i])
			} else {
				require(min(r["Returned"], r["PeakStorage"], r["Dissipated"]) > 0, i)
			}
		case "refit":
			trial := choices[h]
			if a == 0 {
				trial = 0
			}
			require(r["Trial"] == float64(trial), i)
			checkGrid(r, trial)
			if a < 2 {
				require(r["ShiftCents"] == 0 && r["DampingScale"] == 1, i)
				if old := prev[i.at(trial)]; old != nil {
					replay(r, old)
				}
			}
		case "joint":
			if a < 3 {
				replay(r, prev[i])
				continue
			}
			checkMode(r, "")
			require(r["Returned"] > 0 && r["Returned"] < r["Sent"] && r["Dissipated"] > 0, i)
			same(r, fit, "Frequency Mass Q Trial")
			if r["Trial"] != 61 {
				checkGrid(r, int(r["Trial"]))
			}
		case "polar":
			if a < 2 {
				zero(r, "Ratio AxisCents SideEnergy SideReceiverEnergy")
				replay(r, prev[i.at(3*a)])
				continue
			}
			require(slices.Contains([]float64{.15, .35, .6, .85}, r["Ratio"]) && slices.Contains([]float64{1.5, 3, 6, 12}, math.Abs(r["AxisCents"])), i)
			same(r, fit, "Ratio AxisCents")
			same(r, d[i.at(1)], mechanics)
			checkSide(i, r)
		case "tension", "direction", "complexity", "unison":
			checkWires(d, i, r)
			if name == "unison" && a == 5 {
				checkRatios(r, fit)
				old := d[i.at(4)]
				for j := 1; j <= int(r["Wires"]); j++ {
					w, t := fmt.Sprint("Wire", j), fmt.Sprint("Tension", j)
					ref := d[i.at(2)][w]
					before, after := math.Expm1((old[w]-ref)*math.Ln2/600), math.Expm1((r[w]-ref)*math.Ln2/600)
					require(math.Abs((old[t]-1)*after-(r[t]-1)*before) < 1e-13 && (math.Abs(after) > 1e-12 || math.Abs(r[t]-1) < 1e-12), i)
				}
				continue
			}
			if a < count(prevName) {
				old := a
				if name == "unison" && a == 4 {
					old = 9
				}
				replay(r, prev[i.at(old)])
			}
			if name == "direction" || name == "complexity" {
				if a < 4 {
					require(r["BridgeRatio"] == r["Ratio"] && r["RadiationRatio"] == r["Ratio"], i)
					continue
				}
				same(r, d[i.at(3)], wires)
				checkRatios(r, fit)
				if a == 4 || a == 7 {
					require(r["RadiationRatio"] == r["Ratio"], i)
				}
				if a == 5 || a == 8 {
					require(r["BridgeRatio"] == r["Ratio"], i)
				}
				for j := 3; j < a; j++ {
					old := d[i.at(j)]
					if r["BridgeRatio"] == old["BridgeRatio"] {
						same(r, old, "Rebound Work WireLoss BridgeLoss Stored ReceiverEnergy SideEnergy SideReceiverEnergy Sent Returned Dissipated PeakStorage FinalStorage")
					}
				}
			}
		case "pair":
			if a <= 3 {
				old := a
				if a == 3 {
					old = 5
				}
				replay(r, prev[i.at(old)])
			}
			if a < 5 {
				zero(r, "Mass2 Frequency2 Q2 Loss2 Storage2")
			} else {
				checkMode(r, "2")
				checkBand(i, r)
			}
			if a < 3 || i.k == 98 {
				zero(r, "BandDrive BandWork")
			} else {
				for _, f := range []string{"BandDrive", "BandWork"} {
					require(r[f] > 0 && (a != 3 || math.Abs(r[f]/energy[i.at(0)][f]-1) < 1e-8), i, f)
				}
			}
			if a >= 3 {
				checkMode(r, "")
				same(r, fit, params)
				same(r, d[i.at(3)], frozen)
			}
		default:
			if a == count(name)-1 {
				checkSpatial(d, i, r)
			} else {
				old := a
				if name == "spatial" {
					zero(r, shapes)
					if a == 3 {
						old = 5
					}
				}
				replay(r, prev[i.at(old)])
			}
		}
	}
	for _, h := range vel {
		le := func(a, b float64) { require(a <= b+1e-12, name, h, a, b) }
		switch name {
		case "refit":
			le(d.train(h, 2, "TrainCost"), d.train(h, 1, "TrainCost"))
		case "joint":
			le(d.train(h, 3, "JointCost"), min(d.train(h, 1, "JointCost"), d.train(h, 2, "JointCost")))
		case "tension", "direction", "complexity", "unison":
			le(d.objective(h, 3), d.objective(h, 2))
			if name == "direction" || name == "complexity" {
				le(max(d.objective(h, 4), d.objective(h, 5)), d.objective(h, 3))
				le(d.objective(h, 6), min(d.objective(h, 4), d.objective(h, 5)))
			}
			if name == "complexity" {
				for a := 4; a <= 6; a++ {
					le(d.objective(h, a), d.objective(h, a+3))
					le(d.score(h, a+3), d.score(h, a))
				}
				le(max(d.score(h, 7), d.score(h, 8)), d.score(h, 3))
				le(d.score(h, 9), min(d.score(h, 7), d.score(h, 8)))
			}
			if name == "unison" {
				le(d.score(h, 5), d.score(h, 4))
			}
		case "pair", "spatial":
			le(d.score(h, 4), d.score(h, 3))
		case "spatial-joint":
			le(d.score(h, 5), d.score(h, 4))
		case "level":
			le(d.fixed(h, 6), d.fixed(h, 4))
		}
	}
	return d
}

func checkModes(name string, d data, rows group) {
	seen := map[id]bool{}
	for _, r := range rows {
		i := index(name, r)
		require(!seen[i] && i.a > 0 && d[id{i.h, 98, i.h, i.s, i.a}] != nil, i)
		seen[i] = true
		if _, ok := r["ModelTail3"]; ok {
			require(r["Order"] == d.fit(i.h, i.a)["Wires"]*float64(min(i.a, 2)), i)
			for _, p := range []string{"Model", "Recording"} {
				require(within(r[p+"Tail5"], r[p+"Tail6"], r[p+"Tail3"]) && r[p+"Tail6"] >= 0 && r[p+"Tail3"] <= 1, i)
			}
		}
	}
	require(len(rows) == 6*(count(name)-1), len(rows))
}

func pick(d data, h, n int, joint bool) int {
	best, cost := 0, math.Inf(1)
	for a := range n {
		var g group
		for _, v := range loud {
			if v != h {
				g = append(g, d.rows(h, v, a, others, solvers)...)
			}
		}
		value := g.mae("Level")
		if joint {
			value += g.mae("Decay") + g.avg(func(r row) float64 { return math.Abs(r["MainChange"]) })
		}
		if value < cost {
			best, cost = a, value
		}
	}
	return best
}

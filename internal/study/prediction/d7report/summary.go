package d7report

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

type cohort struct {
	label      string
	vs, ks, ss []int
}

var dynamics = [][]int{{32}, {80}, {127}, loud, vel}

func summary(name string, d data, modes group) {
	if name == "level" || name == "spatial-joint" {
		levelSummary(name, d)
	}
	var x, y float64
	z := math.Inf(-1)
	for _, r := range d {
		x = max(x, totalResidual(r))
		y = max(y, commonResidual(r))
		z = max(z, gain(r))
	}
	if name == "bridge" {
		line(len(d), "strikes. Maximum energy residual and maximum hammer gain in joules")
		line(x, z)
		bridgeSummary(d, modes)
		return
	}
	line(len(d), "strikes. Maximum total and common residual, maximum contact gain (J)")
	line(x, y, z)
	switch name {
	case "reactive":
		reactiveSummary(d, modes)
	case "refit", "joint", "polar", "tension":
		earlySummary(name, d, modes)
	default:
		predictionSummary(name, d, modes)
	}
}

func levelSummary(name string, d data) {
	labels := stages[name]
	level := name == "level"
	if level {
		line("held, stage, old and fixed objective, masses frequencies Q")
	} else {
		line("held, stage, M1 f1 Q1 M2 f2 Q2")
	}
	for _, h := range vel {
		for a := 3; a < len(labels); a++ {
			v := d.fit(h, a).values(params)
			if level {
				v = append([]float64{d.score(h, a), d.fixed(h, a)}, v...)
			} else if a == 3 {
				continue
			}
			line(h, labels[a], rounded(6, v...))
		}
	}
	if level {
		line("held, keys, stage, main change, D7 over isolated main, absolute error vs target, net work vs hammer (dB)")
	} else {
		line("held, keys, stage, main peak change vs isolation, D7 peak relative to isolated main, net work vs hammer (dB)")
	}
	for _, h := range loud {
		for a := 3; a < len(labels); a++ {
			neighborGroups(func(label string, ks []int) {
				g := d.rows(h, h, a, ks, solvers)
				v := []float64{g.mean("MainChange"), g.avg(row.fixed)}
				if level {
					v = append(v, g.fixedError())
				}
				line(h, label, labels[a], rounded(6, append(v, g.level("BandWork"))...))
			})
		}
	}
	if level {
		line("C7 ff, mean whole, main decay, stored energy and bridge loss at 100/400/800 ms and total loss (% work)")
		for a := 3; a < len(labels); a++ {
			g := d.rows(127, 127, a, one(96), solvers)
			vals := []float64{g.whole(), g.mean("MainDecay")}
			for _, f := range strings.Fields("C7Stored100 C7Stored400 C7Stored800 CommonLost100 CommonLost400 CommonLost800 Dissipated") {
				vals = append(vals, 100*g.frac(f))
			}
			line(labels[a], rounded(6, vals...))
		}
		return
	}
	line("baseline, soft F7 and loud C7 shares of net change in whole-note error (%)")
	for _, a := range []int{3, 4} {
		delta := func(h, k int) float64 {
			return d.rows(h, h, 5, one(k), solvers).whole() - d.rows(h, h, a, one(k), solvers).whole()
		}
		total := 0.
		for _, h := range vel {
			for _, k := range keys {
				total += delta(h, k)
			}
		}
		if total != 0 {
			line(labels[a], rounded(4, 100*delta(32, 101)/total, 100*delta(127, 96)/total))
		}
	}
	line("held, whole vs uniform %, improvements vs uniform, improvements vs spatial")
	for _, vs := range dynamics {
		a, b, c := d.held(3, vs, keys, solvers), d.held(4, vs, keys, solvers), d.held(5, vs, keys, solvers)
		line(vs, rounded(6, change(c, a)), c.wins(a), c.wins(b))
	}
}

func change(g, b group) float64 { return 100 * (g.whole()/b.whole() - 1) }

func (d data) wholeByStage(labels []string, vs, ks, ss []int) []float64 {
	var values []float64
	for a := range labels {
		values = append(values, d.held(a, vs, ks, ss).whole())
	}
	return values
}

func (d data) trainFields(h, a int, fields string) []float64 {
	return kit.Map(strings.Fields(fields), func(f string) float64 { return d.train(h, a, f) })
}

func span(x []float64) float64 { return slices.Max(x) - slices.Min(x) }

func angles(d data, labels []string, start int, show bool) {
	for a := start; a < len(labels); a++ {
		var pairs [][]float64
		for _, h := range vel {
			pairs = append(pairs, d.fit(h, a).values("BridgeRatio RadiationRatio"))
		}
		var ranges []float64
		for _, p := range kit.Transpose(pairs) {
			ranges = append(ranges, span(kit.Map(p, math.Atan))*180/math.Pi)
		}
		if show {
			line(labels[a], pairs, rounded(3, ranges...))
		} else {
			line(labels[a], "angle ranges", rounded(3, ranges...))
		}
	}
}

func predictionSummary(name string, d data, modes group) {
	labels := stages[name]
	start, base := 3, 3
	switch name {
	case "direction":
		line("held, stage, mechanical and radiation ratios, training objective, held secondary work fraction")
		for _, h := range vel {
			for a := start; a < len(labels); a++ {
				r := d.fit(h, a)
				line(h, labels[a], r["BridgeRatio"], r["RadiationRatio"], d.objective(h, a), d.rows(h, h, a, keys, solvers).frac("SideEnergy"))
			}
		}
		line("held, mean whole-note error", strings.Join(labels, " "))
		for _, vs := range dynamics {
			line(vs, rounded(6, d.wholeByStage(labels, vs, keys, solvers)...))
		}
		line("stage, whole, change %, improvements, shape, absolute errors (D7 level and decay, main Hz and decay)")
	case "complexity":
		start = 4
		line("stage, ratios by pp/mf/ff holdout, ranges of projection angles (degrees)")
		angles(d, labels, start, true)
		line("held, stage, old objective, tail MAE, new objective, held whole-note error")
		for _, h := range vel {
			for a := start; a < len(labels); a++ {
				line(h, labels[a], rounded(6, d.objective(h, a), 8*d.train(h, a, "TailCost"), d.score(h, a), d.rows(h, h, a, keys, solvers).whole()))
			}
		}
		line("mean whole-note error", strings.Join(labels, " "))
		line(rounded(6, d.wholeByStage(labels, vel, keys, solvers)...))
		line("stage, whole, change %, improved, tied, shape, absolute errors (main Hz, main decay, D7 level, decay)")
	case "unison":
		start, base = 4, 4
		line("held, stage, offsets, spread, ratios, base cost, tail MAE, full cost, training tails")
		for _, h := range vel {
			for a := start; a < len(labels); a++ {
				r := d.fit(h, a)
				w := r.values("Wire1 Wire2 Wire3")[:int(r["Wires"])]
				tails := map[int]float64{}
				for _, v := range loud {
					if v != h {
						tails[v] = kit.Decimals(d.rows(h, v, a, one(95), solvers).mean("TrainTail3"), 6)
					}
				}
				line(h, labels[a], rounded(5, w...), rounded(5, span(w)), r["BridgeRatio"], r["RadiationRatio"], rounded(6, d.objective(h, a), 8*d.train(h, a, "TailCost"), d.score(h, a)), tails)
			}
		}
		angles(d, labels, start, false)
	default:
		base = len(labels) - 2
		spatialSummary(name, d)
	}
	cohorts := []cohort{{"all", vel, keys, solvers}, {"direct", vel, direct, solvers}, {"neighbors mf ff", loud, others, solvers}, {"modal", vel, keys, one(0)}, {"dwg", vel, keys, one(1)}}
	if name != "direction" && name != "complexity" {
		line("whole-note mean by stage", rounded(6, d.wholeByStage(labels, vel, keys, solvers)...))
		line("whole, change %, improvements, shape, absolute errors (main Hz, main decay, D7 level, decay), mean D7 level and reference")
	}
	if name != "complexity" {
		for _, h := range vel {
			if name != "direction" {
				cohorts = append(cohorts, cohort{fmt.Sprint(h, " all"), one(h), keys, solvers})
			}
			cohorts = append(cohorts, cohort{fmt.Sprint(h, " direct"), one(h), direct, solvers}, cohort{fmt.Sprint(h, " neighbors"), one(h), others, solvers})
		}
	}
	for _, c := range cohorts {
		rows := func(a int) group { return d.held(a, c.vs, c.ks, c.ss) }
		ref := rows(base)
		if name == "complexity" {
			line(c.label)
		} else {
			line(c.label, len(ref))
		}
		for a := start; a < len(labels); a++ {
			g := rows(a)
			if name == "complexity" {
				b := a
				if a >= 7 {
					b -= 3
				}
				ref = rows(b)
			}
			vals := []float64{g.mean("Shape"), g.mae("MainHz"), g.mae("MainDecay"), g.mae("Level"), g.mae("Decay")}
			switch name {
			case "direction":
				vals = []float64{vals[0], vals[3], vals[4], vals[1], vals[2]}
			case "complexity":
			default:
				vals = append(vals, g.mean("Level"), g.mean("SrcLevel"))
			}
			fmt.Print(labels[a], " ", rounded(6, g.whole(), change(g, ref)), " ", g.wins(ref), " ")
			if name == "complexity" {
				fmt.Print(len(g)-g.wins(ref)-ref.wins(g), " ")
			}
			line(rounded(5, vals...))
		}
	}
	line("held, solver, stage, span Hz, max shift Hz, total and recorded tail 3 and sixth/first")
	for _, r := range modes {
		if r["Held"] != 32 && int(r["Stage"]) >= start {
			modeLine(r, labels, false)
		}
	}
}

func modeValues(r row, f string) []float64 {
	var vals []float64
	for j := 1; j <= int(r["Order"]); j++ {
		vals = append(vals, r.field(fmt.Sprint(f, j)))
	}
	return vals
}

func modeLine(r row, labels []string, include bool) {
	hz := modeValues(r, "Hz")
	vals := append([]float64{span(hz)}, r.values("MaxShiftHz ModelTail3 ModelSixth RecordingTail3 RecordingSixth")...)
	i := r.index()
	fmt.Print(i.h, " ", solverName[i.s], " ", labels[i.a], " ")
	if include {
		fmt.Print("Hz, span, max shift, model tail 3, sixth/first, recorded tail 3, sixth/first ")
		vals = append(hz, vals...)
	}
	line(rounded(6, vals...))
}

func spatialSummary(name string, d data) {
	labels := stages[name]
	fields := shapes
	if name == "pair" {
		fields = params
		line("held, stage, M1 f1 Q1 M2 f2 Q2, train, spectral, remote level, decay, shape, complexity, percent work dissipated (both, second)")
	} else {
		line("held, stage, slopes and curves, training cost, spectral, remote level, decay, shape, complexity")
	}
	for _, h := range vel {
		for a := 3; a < len(labels); a++ {
			vals := append(d.fit(h, a).values(fields), d.score(h, a))
			vals = append(vals, d.trainFields(h, a, "Spectral RemoteLevel RemoteDecay ShapeCost TailCost")...)
			if name == "pair" {
				g := d.rows(h, h, a, keys, solvers)
				vals = append(vals, 100*g.frac("Dissipated"), 100*g.frac("Loss2"))
			}
			line(h, labels[a], rounded(6, vals...))
		}
	}
	if name == "pair" {
		line("held, stage, mean band drive and work relative to hammer work in dB")
	} else {
		line("held, stage, mean D7 band drive and net work relative to hammer work in dB")
	}
	vs := loud
	if name == "pair" {
		vs = vel
	}
	for _, h := range vs {
		for a := 3; a < len(labels); a++ {
			g := d.rows(h, h, a, others, solvers)
			line(h, labels[a], rounded(5, g.level("BandDrive"), g.level("BandWork")))
		}
	}
	if name == "pair" {
		return
	}
	line("held, key, stage, whole, main pitch MAE Hz, main decay MAE dB, D7 signed level error dB")
	for _, h := range loud {
		for _, k := range others {
			for a := 3; a < len(labels); a++ {
				g := d.rows(h, h, a, one(k), solvers)
				line(h, names[k-95], labels[a], rounded(5, g.whole(), g.mae("MainHz"), g.mae("MainDecay"), g.mean("Level")-g.mean("SrcLevel")))
			}
		}
	}
	line("soft F7, whole, second mode dissipation as % of work, pitch MAE and main decay")
	for a := 3; a < len(labels); a++ {
		g := d.rows(32, 32, a, one(101), solvers)
		line(labels[a], rounded(6, g.whole(), 100*g.frac("Loss2"), g.mae("MainHz"), g.mean("MainDecay"), g[0]["SrcMainDecay"]))
	}
}

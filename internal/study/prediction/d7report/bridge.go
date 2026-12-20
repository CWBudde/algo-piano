package d7report

import (
	"fmt"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func (g group) medianWork(f string) float64 {
	return kit.Median(kit.Map(g, func(r row) float64 { return r.work(f) }))
}

func (g group) report(label string) {
	fmt.Printf("%s level=%.6f levelMAE=%.6f decay=%.6f decayMAE=%.6f main=%.6f fixed=%.6f shape=%.6f bridge=%.6f receiver=%.6f whole=%.6f", label, g.mean("Level"), g.mae("Level"), g.mean("Decay"), g.mae("Decay"), g.mean("MainChange"), g.avg(row.fixed), g.mean("Shape"), g.frac("BridgeLoss"), g.medianWork("ReceiverEnergy"), g.whole())
	if _, ok := g[0]["MainDecay"]; ok {
		fmt.Printf(" mainDecay=%.6f mainDecayMAE=%.6f mainHzMAE=%.6f peak=%.6f damping=%.6f", g.mean("MainDecay"), g.mae("MainDecay"), g.mae("MainHz"), g.frac("PeakStorage"), g.frac("Dissipated"))
		if g[0]["Sent"] != 0 {
			fmt.Printf(" returned=%.6f", g.avg(func(r row) float64 { return r["Returned"] / r["Sent"] }))
		}
	}
	line()
}

func printMode(name string, r row) {
	var fields []string
	for _, k := range header(name + "-modes") {
		v := ""
		if x, ok := r[k]; ok {
			v = format(k, x)
		}
		fields = append(fields, fmt.Sprintf("'%s': '%s'", k, v))
	}
	line("{" + strings.Join(fields, ", ") + "}")
}

func (d data) chosen(choices map[int]int, vs, ks, ss []int) group {
	var g group
	for _, v := range vs {
		g = append(g, d.rows(v, v, choices[v], ks, ss)...)
	}
	return g
}

func bridgeSummary(d data, modes group) {
	choices := map[int]int{}
	for _, h := range vel {
		a := pick(d, h, len(rates), false)
		choices[h] = a
		line("held", h, "selected", rates[a], "D7 wires, Hz, cents, strength, loss", d.fit(h, 0).values("Wires Hz Cents Strength Loss"))
		line("rate train_dB_MAE held_dB_MAE level_dB peak_Hz decay_dB shape whole_neighbors whole_D7")
		for j, rate := range rates {
			var train group
			for _, v := range loud {
				if v != h {
					train = append(train, d.rows(h, v, j, others, solvers)...)
				}
			}
			g := d.rows(h, h, j, others, solvers)
			line(rate, rounded(5, train.mae("Level"), g.mae("Level"), g.mean("Level"), g.mean("Peak"), g.mean("Decay"), g.mean("Shape"), g.whole(), d.rows(h, h, j, direct, solvers).whole()))
		}
		line("key margin L/R peak, level source/modal/dwg, decay source/modal/dwg")
		for _, k := range others {
			g := d.rows(h, h, a, one(k), solvers)
			x, y := g[0], g[1]
			line(k, rounded(2, x["SrcMargin"], x["SrcLeft"], x["SrcRight"], x["SrcLevel"], x["Level"], y["Level"], x["SrcDecay"], x["Decay"], y["Decay"]))
		}
		for _, r := range modes {
			if int(r["Held"]) == h && r["Coupling"] == rates[a] {
				printMode("bridge", r)
			}
		}
		g := d.rows(h, h, a, others, solvers)
		line("source mean level, peak, decay", rounded(3, g.means("SrcLevel SrcPeak SrcDecay")...))
		line("mean main peak change dB", g.mean("MainChange"))
		line("median receiver energy / wire work", g.medianWork("ReceiverEnergy"))
		for _, j := range []int{0, a} {
			line(rates[j], "mean bridge loss / wire work", d.rows(h, h, j, others, solvers).frac("BridgeLoss"))
		}
	}
	for _, vs := range [][]int{loud, vel} {
		for _, ks := range [][]int{others, direct, keys} {
			b, g := d.held(0, vs, ks, solvers), d.chosen(choices, vs, ks, solvers)
			line(vs, ks, b.whole(), g.whole(), "change (%)", change(g, b))
		}
	}
}

func reactiveSummary(d data, modes group) {
	for _, v := range vel {
		line("recorded", v, "level, decay, main decay", d.rows(v, v, 0, others, solvers).means("SrcLevel SrcDecay SrcMainDecay"))
	}
	bridge := validate("bridge", read(root(), "bridge"))
	for j, label := range []string{"off", "resistive level", "reactive level", "resistive joint", "reactive joint"} {
		data, n := d, len(grid)
		if j%2 == 1 {
			data, n = bridge, len(rates)
		}
		choices := map[int]int{}
		values := map[int]float64{}
		for _, v := range vel {
			a := 0
			if j > 0 {
				a = pick(data, v, n, j >= 3)
			}
			choices[v] = a
			values[v] = float64(a)
			if j%2 == 1 {
				values[v] = rates[a]
			}
		}
		line(label, values)
		for _, h := range vel {
			var param any = values[h]
			if j%2 == 0 {
				param = grid[choices[h]]
			}
			data.rows(h, h, choices[h], others, solvers).report(fmt.Sprint(h, " ", param))
		}
		data.chosen(choices, loud, others, solvers).report("mf+ff")
		for _, c := range []cohort{{"", loud, others, solvers}, {"", loud, direct, solvers}, {"", vel, keys, solvers}} {
			g, b := data.chosen(choices, c.vs, c.ks, c.ss), data.held(0, c.vs, c.ks, c.ss)
			line(c.vs, c.ks, "whole, change %, improved, total", g.whole(), change(g, b), g.wins(b), len(g))
		}
		if j == 4 {
			for s, solver := range solverName {
				data.chosen(choices, loud, others, one(s)).report(solver + " mf+ff")
			}
			for _, r := range modes {
				if int(r["Trial"]) == choices[int(r["Held"])] {
					printMode("reactive", r)
				}
			}
		}
	}
	line("Fixed settings improving mf+ff neighbors in hindsight (trial, Hz/kg/Q, whole, level MAE)")
	base := d.held(0, loud, others, solvers).whole()
	for a := 1; a < len(grid); a++ {
		g := d.held(a, loud, others, solvers)
		if g.whole() < base {
			line(a, grid[a], g.whole(), g.mae("Level"))
		}
	}
}

func earlySummary(name string, d data, modes group) {
	labels := stages[name]
	last := len(labels) - 1
	compare := func(label string, vs, ks []int) {
		line(label)
		for a, stage := range labels {
			d.held(a, vs, ks, solvers).report(stage)
		}
		g := d.held(last, vs, ks, solvers)
		if name == "polar" {
			line("mean secondary share of wire work and of D7 energy", g.frac("SideEnergy"), g.avg(func(r row) float64 { return r["SideReceiverEnergy"] / r["ReceiverEnergy"] }))
		}
		for a, stage := range labels[:last] {
			b := d.held(a, vs, ks, solvers)
			line(name, "vs", stage, "change %, improved / total", change(g, b), g.wins(b), "/", len(b))
		}
	}
	for _, h := range vel {
		r := d.fit(h, last)
		switch name {
		case "refit":
			line("held", h, "mean training objective", d.train(h, 0, "TrainCost"), d.train(h, 1, "TrainCost"), d.train(h, 2, "TrainCost"))
			line("key cents damping, held whole error and main Hz for each stage")
		case "joint":
			line("held", h, "Hz, kg, Q", r["Frequency"], r["Mass"], r["Q"])
			line("mean training costs", terms, "total")
			for a, stage := range labels {
				line(stage, rounded(6, d.trainFields(h, a, terms+" JointCost")...))
			}
			line("key cents damping, held whole error for each stage, recorded and joint main Hz, decay, bridge loss/work")
		case "polar":
			line("held", h, "ratio, cents, joint and polar training objective", r["Ratio"], r["AxisCents"], d.train(h, 1, "JointCost"), d.train(h, 2, "JointCost"))
		case "tension":
			n := int(r["Wires"])
			values := r.values("Wire1 Wire2 Wire3")[:n]
			for _, t := range r.values("Tension1 Tension2 Tension3")[:n] {
				values = append(values, 100*(t-1))
			}
			line("held", h, "D7 center Hz, offsets, relative tension changes (%)", r["Hz"], rounded(6, values...))
			for _, a := range []int{2, 3} {
				line(labels[a], "train joint, shape, total", d.train(h, a, "JointCost"), d.train(h, a, "ShapeCost"), d.objective(h, a))
				for _, ks := range [][]int{direct, others, keys} {
					d.rows(h, h, a, ks, solvers).report(fmt.Sprint(h, " ", labels[a], " ", len(ks), " keys"))
				}
			}
		}
		if name == "refit" || name == "joint" {
			for _, k := range keys {
				g := d.rows(h, h, last, one(k), solvers)
				r := g[0]
				fmt.Print(names[k-95], " ", r["ShiftCents"], " ", r["DampingScale"], " ", rounded(5, d.wholeByStage(labels, one(h), one(k), solvers)...), " ")
				if name == "refit" {
					var hz []float64
					for a := range labels {
						hz = append(hz, d.rows(h, h, a, one(k), solvers).mean("MainHz"))
					}
					line("Hz", r["SrcMainHz"], rounded(2, hz...))
				} else {
					line(r["SrcMainHz"], rounded(3, g.means("MainHz SrcMainDecay MainDecay")...), rounded(4, g.frac("BridgeLoss")))
				}
			}
		}
		if name == "joint" || name == "polar" {
			for a, stage := range labels {
				g := d.rows(h, h, a, keys, solvers)
				line("all seven", h, stage, "whole, main decay MAE", g.whole(), g.mae("MainDecay"))
			}
			prefix := ""
			if name == "polar" {
				prefix = "held "
			}
			compare(fmt.Sprint(prefix, one(h), " ", others), one(h), others)
		}
	}
	for j, c := range []cohort{{"pp", one(32), others, nil}, {"mf", one(80), others, nil}, {"ff", one(127), others, nil}, {"mf+ff", loud, others, nil}, {"direct mf+ff", loud, direct, nil}, {"direct all", vel, direct, nil}, {"all", vel, keys, nil}} {
		if name != "refit" && j < 3 {
			continue
		}
		switch name {
		case "refit":
			compare(c.label, c.vs, c.ks)
		case "polar":
			compare(fmt.Sprint("held ", c.vs, " ", c.ks), c.vs, c.ks)
		case "tension":
			compare(fmt.Sprint("dynamics ", c.vs, " keys ", c.ks), c.vs, c.ks)
		default:
			compare(fmt.Sprint(c.vs, " ", c.ks), c.vs, c.ks)
		}
	}
	if name == "refit" {
		gap := func(vs, ks []int) float64 {
			g, b := d.held(last, vs, ks, solvers), d.held(0, vs, ks, solvers)
			return float64(len(g)) * (g.whole() - b.whole())
		}
		line("soft share of overall gap", gap(one(32), keys)/gap(vel, keys))
		line("ff Db7 share of mf+ff neighbor gap", gap(one(127), one(97))/gap(loud, others))
	}
	decays := func() {
		for a, stage := range labels {
			g := d.rows(127, 127, a, one(97), solvers)
			line("ff Db7", stage, "main decay recorded/model, bridge and shared loss/work", g[0]["SrcMainDecay"], g.mean("MainDecay"), g.frac("BridgeLoss"), g.frac("Dissipated"))
		}
	}
	if name == "refit" {
		decays()
	}
	for s, solver := range solverName {
		if name == "tension" {
			for _, ks := range [][]int{direct, keys} {
				line(solver, len(ks), "keys whole", d.wholeByStage(labels, vel, ks, one(s)))
			}
		} else {
			line(solver, loud, "whole", d.wholeByStage(labels, loud, others, one(s)))
			line(solver, vel, "whole", d.wholeByStage(labels, vel, keys, one(s)))
		}
	}
	if name == "joint" || name == "polar" {
		decays()
	}
	for _, r := range modes {
		i := r.index()
		switch name {
		case "polar":
			line(i.h, solverName[i.s], labels[i.a], "tail 3, 5, 6 and sixth/first, model then recording", rounded(7, r.values("ModelTail3 ModelTail5 ModelTail6 ModelSixth RecordingTail3 RecordingTail5 RecordingTail6 RecordingSixth")...))
			if i.a == 2 {
				line("receiver Hz, decay, maximum span shift Hz", rounded(4, modeValues(r, "Hz")...), rounded(4, modeValues(r, "Decay")...), rounded(4, r["MaxShiftHz"]))
			}
		case "tension":
			if i.a > 1 {
				modeLine(r, labels, true)
			}
		default:
			if i.a == last {
				line("receiver", i.h, solverName[i.s], r["TotalResidual"], r["RecordedMonoResidual"])
			}
		}
	}
}

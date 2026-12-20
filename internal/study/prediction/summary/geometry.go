package summary

import (
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

var (
	bass    = []int{28, 33, 39, 40, 43}
	high    = []int{81, 88, 98}
	changes = words("joint hammer- hammer+ string- string+ felt- felt+ position- position+ width- width+ stretch- stretch+")
	attacks = append([]string{"joint"}, kit.Map(kit.Range(-12, 1), func(i int) string { return fmt.Sprintf("attack%d", i) })...)
	ratios  = words("joint ratio-12 ratio-10 ratio-8 ratio-6 ratio-4 ratio-2 ratio+2 ratio+4 ratio+6 ratio+8 ratio+10 ratio+12")
)

func spacings(ref row) []string {
	out := []string{"joint"}
	for i := 0; i <= 300; i += 5 {
		if float64(i)/100 != ref.get("Cents") {
			out = append(out, fmt.Sprintf("spacing%03d", i))
		}
	}
	return out
}

func trialID(r *kit.Object) trial {
	return trial{prediction{take{r.Int("Key"), r.Int("Velocity")}, r.Text("Solver")}, r.Text("Stage")}
}

func checkTrials(rows []*kit.Object, mechanisms bool) trials {
	data := trials{}
	for _, r := range rows {
		id := trialID(r)
		x := numeric(r, "Stage", "Solver")
		require(x.get("Impulse") > 0 && math.Abs(x["Impulse"]-x.get("Mass")*(x.get("Launch")-x.get("Exit"))) < 1e-10, id)
		insert(data, id, x)
	}
	if mechanisms {
		for _, r := range archived("contact-geometry") {
			if r.Text("Stage") == "joint" {
				id := trialID(r)
				for k, v := range numeric(r, "Stage", "Solver") {
					z := data[id].get(k)
					require(math.Abs(v-z) <= max(1e-14, 1e-12*max(math.Abs(z), math.Abs(v))), id, k)
				}
			}
		}
	}
	n := 0
	for _, t := range takes(panel, vel) {
		for _, m := range models {
			p := prediction{t, m}
			ref := lookup(data, trial{p, "joint"})
			stages := changes
			if mechanisms {
				switch {
				case slices.Contains(high, t.k):
					require(ref.get("Wires") >= 2, p)
					stages = slices.Concat(attacks, spacings(ref)[1:])
				case slices.Contains(bass, t.k):
					stages = ratios
				default:
					stages = []string{"joint"}
				}
			}
			for _, s := range stages {
				n++
				id := trial{p, s}
				x := lookup(data, id)
				if !mechanisms {
					continue
				}
				equalFields(x, data[trial{prediction{t, "modal"}, s}], "Train TrainBeat TrainAttack Cents Mass Mobility MassExponentDelta")
				equalFields(x, ref, "Hz Wires StringMass Strength Base Slope Stiffness Stretch Loss Memory Position Launch Width Steps")
				delta, cents, mobility := 0., ref["Cents"], 0.
				switch {
				case strings.HasPrefix(s, "ratio"):
					delta = num(s[5:]) / 100
				case strings.HasPrefix(s, "spacing"):
					cents = num(s[7:]) / 100
				case strings.HasPrefix(s, "attack"):
					mobility = math.Exp2(num(s[6:]))
					equalFields(x, ref, "Impulse Exit ActiveMS Peak MaxMotion MaxVelocity")
				}
				require(x["MassExponentDelta"] == delta && x["Cents"] == cents && x["Mobility"] == mobility, id)
				require(math.Abs(x["Mass"]/ref["Mass"]/math.Pow(260/x["Hz"], delta)-1) <= 1e-12, id)
			}
		}
	}
	require(len(data) == n, "prediction count", len(data), n)
	return data
}

func best(stages []string, cost func(string) float64) string {
	return stages[kit.ArgMin(kit.Map(stages, cost))]
}

func (d trials) geometry() {
	groups := kit.Map(vel, func(v int) []take { return takes(panel, []int{v}) })
	groups = append(groups, []take{{98, 32}}, takes(panel[:len(panel)-1], vel[:1]))
	fmt.Println("stage pp mf ff D7pp pp-without-D7 | relative changes (%) | pp training delta (%)")
	rel := func(s string, g []take, f string) float64 { return 100 * (d.avg(s, g, f)/d.avg("joint", g, f) - 1) }
	for _, s := range changes {
		fmt.Print(s)
		for _, g := range groups {
			fmt.Print(" ", rounded(d.avg(s, g, "score"), 6))
		}
		fmt.Print(" |")
		for _, g := range groups {
			fmt.Print(" ", rounded(rel(s, g, "score"), 3))
		}
		fmt.Println(" |", rounded(rel(s, groups[0], "Train"), 3))
	}
	show := func(label string, t take, s string, fields string, n int) {
		printValues(label, kit.Map(words(fields), func(k string) float64 { return d.avg(s, []take{t}, k) }), n)
	}
	fields := "Hz Mass StringMass Position Stiffness Width ActiveMS Episodes score attack sustain early late pooled"
	fmt.Println("key velocity", fields)
	for _, t := range takes(panel, vel) {
		if t.k == 98 || t.v == 32 {
			show(fmt.Sprint(t.k, t.v), t, "joint", fields, 6)
		}
	}
	fields = "srcLow predLow srcH1 predH1 srcDrop predDrop lowResidual h1Residual bandError"
	fmt.Println("treble key velocity", fields)
	for _, t := range takes(high, vel) {
		show(fmt.Sprint(t.k, t.v), t, "joint", fields, 5)
	}
	for i, v := range vel {
		g := groups[i]
		for _, f := range words("Train score") {
			selected := mean(kit.Map(g, func(t take) float64 {
				s := best(changes, func(s string) float64 { return d.avg(s, []take{t}, "Train") })
				return d.avg(s, []take{t}, f)
			}))
			fmt.Printf("training selection %d %s %+.2f%%\n", v, f, 100*(selected/d.avg("joint", g, f)-1))
		}
		low := takes(bass, []int{v})
		for _, s := range changes[1:5] {
			fmt.Printf("bass %d %s %+.2f%% improved %d\n", v, s, rel(s, low, "score"), count(low, func(t take) bool { return rel(s, []take{t}, "score") < 0 }))
		}
	}
	fmt.Println("soft D7 stage, train, early, middle, late, tail, pooled, source rise, predicted rise, H1 error")
	for _, s := range changes {
		show(s, take{98, 32}, s, "Train early middle late tail pooled srcRise predRise bandError", 6)
	}
	a := d[trial{prediction{take{98, 32}, "modal"}, "joint"}]
	require(a.get("Wires") == 2 && a.get("Strength") == 0, "D7")
	cents := a.get("Cents") / 1200
	delta := a.get("Hz") * (kit.Exp2(cents) - kit.Exp2(-cents))
	fmt.Println("D7 wire separation Hz", delta, "first cancellation ms", 500/delta)
}

func (d trials) mechanisms() {
	fmt.Println(len(d), "predictions. Values are reference, selected, relative change in percent.")
	for _, study := range []struct {
		name   string
		kk     []int
		stages []string
		fields string
	}{
		{"attack", high, attacks, "TrainAttack attackPowerError attack lowError"},
		{"spacing", high, nil, "TrainBeat beatError bandError early middle late"},
		{"ratio", bass, ratios, "Train attack sustain"},
	} {
		name, kk, fields := study.name, study.kk, words(study.fields)
		picks := map[take]string{}
		var choices []string
		for _, v := range vel {
			var labels []string
			for _, k := range kk {
				t := take{k, v}
				group := takes(kk, []int{v})
				stages := study.stages
				if name == "spacing" {
					group = []take{t}
					stages = spacings(d[trial{prediction{t, "modal"}, "joint"}])
				}
				picks[t] = best(stages, func(s string) float64 {
					return mean(kit.Map(group, func(t take) float64 { return d[trial{prediction{t, "modal"}, s}].get(fields[0]) }))
				})
				labels = append(labels, "'"+picks[t]+"'")
			}
			choices = append(choices, fmt.Sprintf("(%d, [%s])", v, strings.Join(labels, ", ")))
		}
		fmt.Printf("%s choices [%s]\n", name, strings.Join(choices, ", "))
		avg := func(g []take, f string, selected bool, ms []string) float64 {
			var x []float64
			for _, t := range g {
				s := "joint"
				if selected {
					s = picks[t]
				}
				for _, m := range ms {
					x = append(x, d[trial{prediction{t, m}, s}].get(f))
				}
			}
			return mean(x)
		}
		pair := func(g []take, f string, ms []string) string {
			a, b := avg(g, f, false, ms), avg(g, f, true, ms)
			return fmt.Sprintf("%.6f %.6f %+.3f%%", a, b, 100*(b/a-1))
		}
		for _, v := range []int{0, 32, 80, 127} {
			vs := []int{v}
			label := fmt.Sprintf("(%d,)", v)
			if v == 0 {
				vs = vel
				label = "(32, 80, 127)"
			}
			g := takes(kk, vs)
			fmt.Println(name, label, "score", pair(g, "score", models), "improved", count(g, func(t take) bool {
				return avg([]take{t}, "score", true, models) < avg([]take{t}, "score", false, models)
			}), "/", len(g))
			for _, f := range append(fields, "pooled") {
				fmt.Println(f, pair(g, f, models))
			}
			if v == 0 {
				for _, m := range models {
					fmt.Println(m, pair(g, "score", []string{m}))
				}
				for _, k := range kk {
					fmt.Println(k, pair(takes([]int{k}, vel), "score", models))
				}
			}
		}
		if name == "ratio" {
			for _, s := range ratios {
				var vals []float64
				for _, f := range words("Train score") {
					for _, v := range vel {
						g := takes(kk, []int{v})
						vals = append(vals, 100*(d.avg(s, g, f)/d.avg("joint", g, f)-1))
					}
				}
				printValues(s+" training, held changes by dynamic (%)", vals, 3)
			}
			continue
		}
		fmt.Println("D7 pp changes")
		for _, f := range words("score early middle late pooled lowError beatError") {
			fmt.Println(f, pair([]take{{98, 32}}, f, models))
		}
		header := "Cents Mobility srcLow predLow srcPeakLow predPeakLow srcRise predRise beatError attackPowerError score"
		fmt.Println("key dynamic trial solver", header)
		for _, t := range takes(kk, vel) {
			for _, s := range slices.Compact([]string{"joint", picks[t]}) {
				for _, m := range models {
					x := d[trial{prediction{t, m}, s}]
					printValues(fmt.Sprintf("%d %d %s %s", t.k, t.v, s, m), kit.Map(words(header), x.get), 6)
				}
			}
		}
	}
}

func contactStudy(args []string, mechanisms bool) {
	pos, flags := options(args, map[string]int{"--work": 1, "--iowa": 1})
	kit.Args(pos, 0, 0, "contact study [--work DIR] [--iowa DIR]")
	if a := flags["--iowa"]; len(a) > 0 {
		inspectD7(a[0], mechanisms)
	}
	name := "geometry"
	if mechanisms {
		name = "mechanisms"
	}
	path := archive("contact-" + name + ".csv")
	if a := flags["--work"]; len(a) > 0 {
		path = filepath.Join(a[0], name+".csv")
		reduceStream(a[0], path, mechanisms)
	}
	d := checkTrials(kit.ReadCSV(path), mechanisms)
	if mechanisms {
		d.mechanisms()
	} else {
		d.geometry()
	}
}

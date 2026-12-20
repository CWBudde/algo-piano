package reports

import (
	"fmt"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"math"
	"slices"
	"strconv"
	"strings"
)

var registers = []string{"bass", "middle", "treble"}
var velocities = []string{"32", "80", "127"}

func register(k int) string {
	if k <= 46 {
		return "bass"
	}
	if k <= 76 {
		return "middle"
	}
	return "treble"
}
func numericLabels(rs rows, k string) []string {
	labels := rs.labels(k)
	slices.SortFunc(labels, func(x, y string) int { return kit.Must(strconv.Atoi(x)) - kit.Must(strconv.Atoi(y)) })
	return labels
}
func nonnegative(r row, fields []string) {
	for _, k := range fields {
		x := r.Float(k)
		check(x >= 0 && !math.IsInf(x, 0), k)
	}
}

var windows = []string{"0", "2", "5", "12"}
var weights = map[string]float64{"0": 2, "2": 3, "5": 7, "12": 10}
var bands = strings.Fields("other H1 H2 H3 H4 H5 H6 H7 H8 H9+")
var parts = strings.Fields("train held shared above energy")

type grid map[string]row

func (g grid) totals(group string, starts, selected []string) map[string]float64 {
	sums := map[string]float64{}
	var n float64
	for _, w := range starts {
		n += weights[w]
		for _, b := range selected {
			k := group + "/" + w + "/" + b
			r := g[k]
			check(r != nil, k)
			for _, f := range parts {
				sums[f] += r.Float(f) * weights[w]
			}
		}
	}
	for f := range sums {
		sums[f] /= n
	}
	return sums
}
func (g grid) audit(group string, pairs rows) float64 {
	for _, w := range windows {
		check(closeTo(g.totals(group, []string{w}, bands)["energy"], 1, 1e-9), group)
		for _, b := range bands {
			r := g[group+"/"+w+"/"+b]
			nonnegative(r, parts)
			check(r.Float("shared") <= min(r.Float("train"), r.Float("held")) && r.Float("above") <= r.Float("held"), group)
		}
	}
	s := g.totals(group, windows, bands)
	check(closeTo(pairs.mean("train"), s["train"], 1e-9) && closeTo(pairs.mean("held"), s["held"], 1e-9), group)
	return s["shared"]
}
func fitGap(args []string) {
	dir := folder(args, "fit-gap")
	data := read(dir, "scores").index("family", "key", "velocity", "solver", "fold")
	metrics := strings.Fields("mono power attack sustain balanced")
	for _, r := range data {
		nonnegative(r, metrics)
	}
	var pairs rows
	seen := map[string]row{}
	for _, src := range []string{"", "identification"} {
		for _, r := range read(root(src), "campaign-scores") {
			k := tag(r, "Family", "Key", "Held", "Solver")
			p := seen[k]
			if p == nil {
				p = kit.NewObject("family", r.Text("Family"), "key", r.Text("Key"), "velocity", r.Text("Held"), "solver", r.Text("Solver"), "register", register(r.Int("Key")))
				seen[k] = p
				pairs = append(pairs, p)
			}
			var train rows
			var held row
			for _, v := range velocities {
				x := data[k+"/"+v]
				check(x != nil, k)
				if v == r.Text("Held") {
					held = x
				} else {
					train = append(train, x)
				}
			}
			check(held != nil, k)
			for i, m := range metrics {
				if i < 4 {
					check(closeTo(held.Float(m), r.Float(strings.ToUpper(m[:1])+m[1:]), 1e-10), k)
				}
				p.Set(m, train.mean(m))
				p.Set("held_"+m, held.Float(m))
			}
			p.Set("train", (p.Float("mono")+p.Float("power"))/2)
			p.Set("held", (held.Float("mono")+held.Float("power"))/2)
		}
	}
	g := grid(read(dir, "bands").index("family", "register", "start", "band"))
	keys := grid(read(dir, "keys").index("family", "key", "start", "band"))
	check(len(data) == 11*432 && len(pairs)*3 == len(data) && len(g) == 1320 && len(keys) == 960, dir)
	fmt.Println("Family                training  withheld   gap       same-sign overlap / held")
	show := func(label string, t, h float64) { fmt.Printf("%-20s %.6f  %.6f  %+.6f", label, t, h, h-t) }
	for _, f := range pairs.labels("family") {
		rs := pairs.where("family", f)
		var shared float64
		for _, reg := range registers {
			part := rs.where("register", reg)
			shared += g.audit(f+"/"+reg, part) * float64(len(part)) / float64(len(rs))
		}
		h := rs.mean("held")
		show(f, rs.mean("train"), h)
		fmt.Printf("  %.2f%%\n", 100*shared/h)
	}
	base := pairs.where("family", "baseline")
	for _, m := range metrics {
		show(m, base.mean(m), base.mean("held_"+m))
		fmt.Println()
	}
	for _, f := range []string{"velocity", "solver", "key"} {
		labels := base.labels(f)
		if f == "solver" {
			slices.Sort(labels)
		} else {
			labels = numericLabels(base, f)
		}
		for _, v := range labels {
			rs := base.where(f, v)
			show(v, rs.mean("train"), rs.mean("held"))
			fmt.Println()
		}
	}
	for _, reg := range registers {
		group := "baseline/" + reg
		fmt.Println(reg)
		for _, w := range append([]string{"all"}, windows...) {
			starts := windows
			if w != "all" {
				starts = []string{w}
			}
			s := g.totals(group, starts, bands)
			show(w, s["train"], s["held"])
			fmt.Println()
		}
		for _, b := range bands {
			s := g.totals(group, windows, []string{b})
			fmt.Print(b)
			for _, f := range parts {
				fmt.Printf(" %s=%.6f", f, s[f])
			}
			fmt.Println()
		}
	}
	var gaps []float64
	for _, k := range numericLabels(base, "key") {
		rs := base.where("key", k)
		keys.audit("baseline/"+k, rs)
		gaps = append(gaps, rs.mean("held")-rs.mean("train"))
	}
	fmt.Println("Key gaps > 0", count(gaps, func(x float64) bool { return x > 0 }), "median", kit.Median(gaps))
	fmt.Println("Omit one key", (kit.Sum(gaps)-slices.Max(gaps))/23, (kit.Sum(gaps)-slices.Min(gaps))/23)
	for _, reg := range registers {
		members := numericLabels(base.where("register", reg), "key")
		for _, w := range windows {
			for _, b := range bands {
				var cells rows
				suffix := "/" + w + "/" + b
				for _, k := range members {
					cells = append(cells, keys["baseline/"+k+suffix])
				}
				for _, f := range parts {
					check(closeTo(cells.mean(f), g["baseline/"+reg+suffix].Float(f), 1e-9), reg+suffix)
				}
			}
		}
		for _, k := range members {
			cells := kit.Map(bands, func(b string) map[string]float64 { return keys.totals("baseline/"+k, windows, []string{b}) })
			leader := func(f string) string {
				return bands[kit.ArgMax(kit.Map(cells, func(c map[string]float64) float64 { return c[f] }))]
			}
			fmt.Println(k, "leading train/held", leader("train"), leader("held"), "other held", rounded(cells[0]["held"], 5))
		}
	}
}

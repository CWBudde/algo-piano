package reports

import (
	"fmt"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"slices"
	"strings"
)

var softBands = strings.Fields("low h1 upper high other")
var views = strings.Fields("mono power left right")
var solvers = []string{"modal", "dwg"}
var runs = []string{"fixed", "regularized"}
var softKeys = []string{"98", "101"}

type frames map[string]rows

func (f frames) window(id, w string) rows {
	bounds := map[string][2]int{"attack": {0, 2}, "early": {2, 5}, "sustain": {5, 22}, "mid": {5, 12}, "late": {12, 22}, "all": {0, 22}}[w]
	check(len(f[id]) == 22, id)
	return f[id][bounds[0]:bounds[1]]
}
func softTreble(args []string) {
	dir := folder(args, "multistart/soft-treble")
	attacks := read(dir, "attack")
	check(len(attacks.index("key", "signal")) == 8, "attack")
	fmt.Println("MIDI signal, % first 10 ms / peak 10 ms, central 90% ms, % <155 / <1200 / >=12000 Hz")
	for _, r := range attacks {
		fields := strings.Fields("first_10ms peak_10ms span90_ms below_155 below_1200 above_12000")
		nonnegative(r, fields)
		v := kit.Map(fields, r.Float)
		check(slices.Contains(softKeys, r.Text("key")) && slices.Contains([]string{"mono", "power", "modal", "dwg"}, r.Text("signal")) && v[0] <= v[1] && v[1] <= 1 && v[2] <= 200 && v[3] <= v[4] && v[4] <= 1-v[5], "attack")
		fmt.Print(r.Text("key"), " ", r.Text("signal"))
		for i, x := range v {
			if i != 2 {
				x *= 100
			}
			fmt.Print(" ", rounded(x, 3))
		}
		fmt.Println()
	}
	src, fits := frames{}, frames{}
	for _, name := range []string{"source", "scores"} {
		for _, r := range read(dir, name) {
			nonnegative(r, softBands)
			r.Set("total", kit.Sum(kit.Map(softBands, r.Float)))
			i := r.Int("frame")
			k := tag(r, "key", "view")
			if name == "source" {
				nonnegative(r, []string{"peak_bin"})
				id := k + "/" + r.Text("window")
				check(i == len(src[id]), id)
				src[id] = append(src[id], r)
				continue
			}
			nonnegative(r, strings.Fields("h1_level model_low model_h1 model_upper"))
			r.Set("shape", r.Float("h1")-r.Float("h1_level"))
			id := tag(r, "run", "steps", "key", "fold", "solver", "view")
			ref := src[k+"/strike"]
			check(i == len(fits[id]) && i < len(ref) && r.Float("shape") >= -1e-10, id)
			for _, b := range softBands[:3] {
				r.Set("ref_"+b, ref[i].Float(b))
			}
			fits[id] = append(fits[id], r)
		}
	}
	check(len(src) == 24, "source coverage")
	for _, k := range softKeys {
		for _, v := range views {
			id := k + "/" + v
			check(len(src[id+"/before"]) == 1 && len(src[id+"/strike"]) == 22 && len(src[id+"/after"]) == 22, id)
		}
	}
	verifySoft(fits)
	for _, k := range softKeys {
		softSummary(src, fits, k)
	}
}
func verifySoft(fits frames) {
	expected := map[string]bool{}
	verify := func(id string, r row, training bool) {
		for _, v := range views {
			if v != "mono" && v != "power" && (!strings.HasPrefix(id, "fixed/248/") || training) {
				continue
			}
			k := id + "/" + v
			expected[k] = true
			rs := fits[k]
			check(len(rs) == 22, k)
			match := func(field string, part rows) {
				if training {
					field = strings.ToLower(field)
				}
				check(closeTo(part.mean("total"), r.Float(field), 1e-10), k)
			}
			switch v {
			case "mono":
				match("Mono", rs)
				match("Attack", rs[:2])
				match("Sustain", rs[5:])
			case "power":
				match("Power", rs)
			}
		}
	}
	for _, run := range runs {
		for _, r := range read(root("multistart/"+run), "campaign-scores") {
			if slices.Contains(softKeys, r.Text("Key")) && r.Text("Held") == "32" && r.Int("Round") >= 5 {
				verify(run+"/"+strings.TrimPrefix(r.Text("Family"), "steps-")+"/"+heldID(r), r, false)
			}
		}
	}
	for _, r := range read(root("multistart/fixed"), "training") {
		if slices.Contains(softKeys, r.Text("key")) && r.Text("velocity") == "32" && r.Text("family") == "steps-248" {
			verify("fixed/248/"+tag(r, "key", "fold", "solver"), r, true)
		}
	}
	check(len(expected) == 72 && len(fits) == len(expected), "fit coverage")
}
func softSummary(src, fits frames, key string) {
	periods := strings.Fields("attack early mid late")
	db := func(x, y float64) string { return rounded(kit.DB10(x/y), 2) }
	fmt.Println("MIDI", key, "recording: % low/H1/upper, low dB vs before/after, H1 dB vs after")
	for _, v := range views {
		id := key + "/" + v
		bg := src[id+"/after"]
		for _, w := range periods {
			rs := src.window(id+"/strike", w)
			fmt.Print(v, " ", w)
			for _, b := range softBands[:3] {
				fmt.Print(" ", rounded(100*rs.mean(b)/rs.mean("total"), 2))
			}
			fmt.Println("", db(rs.mean("low"), src[id+"/before"][0].Float("low")), db(rs.mean("low"), bg.mean("low")), db(rs.mean("h1"), bg.mean("h1")))
		}
	}
	group := func(w, run, steps, fold string, ss, vs []string) rows {
		var out rows
		for _, s := range ss {
			for _, v := range vs {
				out = append(out, fits.window(strings.Join([]string{run, steps, key, fold, s, v}, "/"), w)...)
			}
		}
		return out
	}
	show := func(label string, rs rows) {
		fmt.Print(label)
		for _, b := range strings.Fields("total low h1 upper high other h1_level shape") {
			fmt.Print(" ", rounded(rs.mean(b), 5))
		}
		for _, b := range softBands[:3] {
			fmt.Print(" ", db(rs.mean("model_"+b), rs.mean("ref_"+b)))
		}
		fmt.Println()
	}
	fmt.Println("distance total/low/H1/upper/high/other/H1 level/H1 shape, dB model vs source low/H1/upper")
	for _, w := range strings.Fields("attack early sustain mid late all") {
		show(w, group(w, "fixed", "248", "32", solvers, views[:2]))
	}
	for _, s := range solvers {
		for _, v := range views {
			for _, w := range []string{"attack", "sustain", "all"} {
				show(s+" "+v+" "+w, group(w, "fixed", "248", "32", []string{s}, []string{v}))
			}
		}
	}
	for _, v := range velocities[1:] {
		show("training omitted "+v, group("all", "fixed", "248", v, solvers, views[:2]))
	}
	for _, run := range runs {
		for _, n := range []string{"248", "504", "1016"} {
			show(run+" "+n, group("all", run, n, "32", solvers, views[:2]))
		}
	}
	fmt.Println("H1 mean energy dB relative to own H1 attack, early / mid / late")
	for _, s := range slices.Concat(views, solvers) {
		energy := func(w string) float64 {
			if slices.Contains(views, s) {
				return src.window(key+"/"+s+"/strike", w).mean("h1")
			}
			return group(w, "fixed", "248", "32", []string{s}, views[:1]).mean("model_h1")
		}
		fmt.Print(s)
		for _, w := range periods[1:] {
			fmt.Print(" ", db(energy(w), energy("attack")))
		}
		fmt.Println()
	}
	for i, run := range runs {
		n := []string{"248", "504"}[i]
		for _, s := range solvers {
			fmt.Print(run, " ", n, " ", s, " H1 level contributions by window")
			for _, w := range periods {
				fmt.Print(" ", rounded(group(w, run, n, "32", []string{s}, views[:2]).mean("h1_level"), 5))
			}
			fmt.Println()
		}
	}
}

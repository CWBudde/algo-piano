// Package d7report audits the D7 bridge studies and reduces their waveform streams.
package d7report

import (
	"encoding/csv"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

var (
	vel        = []int{32, 80, 127}
	loud       = vel[1:]
	keys       = []int{95, 96, 97, 98, 99, 100, 101}
	others     = []int{95, 96, 97, 99, 100, 101}
	direct     = []int{98}
	names      = []string{"B6", "C7", "Db7", "D7", "Eb7", "E7", "F7"}
	solvers    = []int{0, 1}
	solverName = []string{"modal", "dwg"}
	channels   = []string{"Mono", "Power"}
	stages     = map[string][]string{
		"refit":         {"isolated", "frozen", "refit"},
		"joint":         {"isolated", "frozen", "refit", "joint"},
		"polar":         {"isolated", "joint", "polar"},
		"tension":       {"isolated", "joint", "polar", "tension"},
		"direction":     {"isolated", "joint", "polar", "tension", "coupling", "radiation", "both"},
		"complexity":    {"isolated", "joint", "polar", "tension", "coupling", "radiation", "both", "coupling+tail", "radiation+tail", "both+tail"},
		"unison":        {"isolated", "joint", "polar", "tension", "sequential", "joint unison"},
		"pair":          {"isolated", "joint", "polar", "archived", "single", "pair"},
		"spatial":       {"isolated", "joint", "polar", "pair", "spatial"},
		"spatial-joint": {"isolated", "joint", "polar", "pair", "spatial", "joint-spatial"},
		"level":         {"isolated", "joint", "polar", "pair", "spatial", "joint-spatial", "fixed"},
	}
	rates = []float64{0, .25, .5, 1, 2, 4, 8, 16, 32, 64}
	Steps = map[string]func([]string){}
)

func init() {
	for _, name := range append([]string{"modes", "bridge", "reactive", "placement", "energy", "mobility", "excitation", "c7"}, stageNames()...) {
		Steps["d7-"+name] = func(args []string) { run(name, args) }
	}
}

func stageNames() []string {
	var out []string
	for name := range stages {
		out = append(out, name)
	}
	return out
}

func root() string { return kit.Root("internal/study/prediction") }

func run(name string, args []string) {
	fs := flag.NewFlagSet("d7-"+name, flag.ContinueOnError)
	var work, iowa string
	if name != "modes" {
		fs.StringVar(&work, "work", "", "directory with runs.jsonl")
	}
	audio := name != "energy" && name != "mobility" && name != "excitation"
	if audio {
		fs.StringVar(&iowa, "iowa", "", "Iowa stereo AIFF recordings")
	}
	if err := fs.Parse(args); err == flag.ErrHelp {
		return
	} else {
		kit.Check(err)
	}
	require(fs.NArg() == 0, args)
	if name == "modes" {
		require(iowa != "", "--iowa required")
		investigate(iowa)
		return
	}
	folder := root()
	if work != "" {
		require(!audio || iowa != "", "--work needs --iowa")
		folder = work
		measure(name, work, iowa)
		if name == "c7" {
			return
		}
	}
	if name == "c7" {
		c7Report(read(folder, "level-c7"), validate("level", read(folder, "level")), iowa)
		return
	}
	rows := read(folder, name)
	switch name {
	case "energy":
		energyReport(rows, read(folder, "energy-windows"))
	case "mobility", "excitation":
		mechanicsReport(name, rows)
	case "placement":
		placementReport(rows, read(folder, "placement-grid"))
	default:
		d := validate(name, rows)
		modes := read(folder, name+"-modes")
		checkModes(name, d, modes)
		summary(name, d, modes)
	}
}

func require(ok bool, details ...any) {
	if !ok {
		kit.Assert(false, "D7 check failed %s", fmt.Sprintln(details...))
	}
}

type (
	row   map[string]float64
	group []row
	id    struct{ h, k, v, s, a int }
	data  map[id]row
)

func (i id) at(a int) id { i.a = a; return i }

func (r row) index() id {
	return id{int(r["Held"]), int(r["Key"]), int(r["Velocity"]), int(r["Solver"]), int(r["Stage"])}
}

func (r row) field(f string) float64 { x, ok := r[f]; require(ok, f); return x }

func (r row) values(fields string) []float64 {
	var vals []float64
	for _, f := range strings.Fields(fields) {
		vals = append(vals, r.field(f))
	}
	return vals
}

func (r row) whole() float64 { return (r.field("Mono") + r.field("Power")) / 2 }

func (r row) err(f string) float64 { return math.Abs(r.field(f) - r.field("Src"+f)) }

func (r row) fixed() float64 { return r["Level"] + r["MainChange"] }

func (r row) work(f string) float64 { return r.field(f) / r.field("Work") }

func (g group) avg(f func(row) float64) float64 {
	require(len(g) > 0, "empty group")
	var s float64
	for _, r := range g {
		s += f(r)
	}
	return s / float64(len(g))
}

func (g group) mean(f string) float64 { return g.avg(func(r row) float64 { return r.field(f) }) }

func (g group) mae(f string) float64 { return g.avg(func(r row) float64 { return r.err(f) }) }

func (g group) frac(f string) float64 { return g.avg(func(r row) float64 { return r.work(f) }) }

func (g group) whole() float64 { return g.avg(row.whole) }

func (g group) means(fields string) []float64 {
	var out []float64
	for _, f := range strings.Fields(fields) {
		out = append(out, g.mean(f))
	}
	return out
}

func (g group) wins(ref group) int {
	n := 0
	for i, r := range g {
		if r.whole() < ref[i].whole() {
			n++
		}
	}
	return n
}

func (d data) rows(h, v, a int, ks, ss []int) group {
	var g group
	for _, k := range ks {
		for _, s := range ss {
			i := id{h, k, v, s, a}
			require(d[i] != nil, i)
			g = append(g, d[i])
		}
	}
	return g
}

func (d data) held(a int, vs, ks, ss []int) group {
	var g group
	for _, h := range vs {
		g = append(g, d.rows(h, h, a, ks, ss)...)
	}
	return g
}

func (d data) train(h, a int, field string) float64 {
	var g group
	for _, v := range vel {
		if v != h {
			g = append(g, d.rows(h, v, a, keys, solvers)...)
		}
	}
	return g.mean(field)
}

func (d data) objective(h, a int) float64 {
	return d.train(h, a, "JointCost") + d.train(h, a, "ShapeCost")
}

func (d data) score(h, a int) float64 { return d.objective(h, a) + d.train(h, a, "TailCost") }

func (d data) fixed(h, a int) float64 {
	return d.score(h, a) - d.train(h, a, "RemoteLevel") + d.train(h, a, "FixedLevelCost")
}

func (d data) fit(h, a int) row { return d[id{h, 98, h, 0, a}] }

func filename(dir, name string) string { return filepath.Join(dir, "d7-"+name+".csv") }

func header(name string) []string {
	f, e := os.Open(filename(root(), name))
	kit.Check(e)
	defer f.Close()
	fields, e := csv.NewReader(f).Read()
	kit.Check(e)
	return fields
}

func parse(k, v string) float64 {
	switch k {
	case "Solver":
		n := slices.Index(solverName, v)
		require(n >= 0, v)
		return float64(n)
	case "Channel":
		n := slices.Index(channels, v)
		require(n >= 0, v)
		return float64(n)
	}
	x, e := strconv.ParseFloat(v, 64)
	kit.Check(e)
	require(finite(x), k, v)
	return x
}

func finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }

func read(dir, name string) group {
	f, e := os.Open(filename(dir, name))
	kit.Check(e)
	defer f.Close()
	records, e := csv.NewReader(f).ReadAll()
	kit.Check(e)
	var rows group
	for _, line := range records[1:] {
		r := row{}
		for j, v := range line {
			if v != "" {
				k := records[0][j]
				r[k] = parse(k, v)
			} else {
				require(strings.HasSuffix(name, "-modes"), name, records[0][j])
			}
		}
		rows = append(rows, r)
	}
	return rows
}

func format(k string, v float64) string {
	switch k {
	case "Solver":
		return solverName[int(v)]
	case "Channel":
		return channels[int(v)]
	}
	return strconv.FormatFloat(v, 'g', -1, 64)
}

func write(dir, name string, rows group) {
	fields := header(name)
	f, e := os.OpenFile(filename(dir, name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	kit.Check(e)
	defer f.Close()
	w := csv.NewWriter(f)
	kit.Check(w.Write(fields))
	for _, r := range rows {
		line := make([]string, len(fields))
		for j, k := range fields {
			if v, ok := r[k]; ok {
				require(finite(v), k)
				line[j] = format(k, v)
			} else {
				require(strings.HasSuffix(name, "-modes"), name, k)
			}
		}
		kit.Check(w.Write(line))
	}
	w.Flush()
	kit.Check(w.Error())
}

func db(x float64) float64 { return 10 * math.Log10(x) }

func sq(x float64) float64 { return x * x }

func rounded(n int, vals ...float64) string {
	scale := math.Pow10(n)
	out := make([]string, len(vals))
	for j, x := range vals {
		out[j] = strconv.FormatFloat(math.RoundToEven(x*scale)/scale, 'f', -1, 64)
	}
	return strings.Join(out, " ")
}

func one(x int) []int { return []int{x} }

func line(args ...any) { fmt.Println(args...) }

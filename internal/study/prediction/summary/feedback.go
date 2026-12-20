package summary

import (
	"fmt"
	"maps"
	"math"
	"os"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

type trial struct {
	prediction
	stage string
}
type trials map[trial]row

func (d trials) avg(stage string, group []take, field string) float64 {
	var x []float64
	for _, t := range group {
		for _, m := range models {
			x = append(x, d[trial{prediction{t, m}, stage}].get(field))
		}
	}
	return mean(x)
}

func feedbackSummary(args []string) {
	pos, flags := options(args, map[string]int{"--current": 0})
	kit.Args(pos, 1, 1, "feedback-summary CSV [--current]")
	archivedFit := len(flags) == 0
	stages := words("native fixed position difference relative position4 difference4 relative4")
	d := trials{}
	for _, r := range kit.ReadCSV(pos[0]) {
		id := trial{pred(r), r.Text("stage")}
		x := numeric(r, "midi", "velocity", "model", "stage")
		require(min(x.get("peak_n"), x.get("wire_mps"), x.get("motion_m"), x.get("active_ms")) > 0 && x["active_ms"] <= x.get("last_ms")+1e-6 && x.get("episodes") >= 1, id)
		require(math.Abs(x.get("impulse_ns")-x.get("mass_kg")*(x.get("launch_mps")-x.get("exit_mps"))) < 1e-9, id)
		x["objective"] = .5 * (x.get("spectrum") + x.get("stereo_error"))
		x["brightness_error"] = math.Abs(x.get("brightness_db"))
		x["rebound"] = -x["exit_mps"] / x["launch_mps"]
		insert(d, id, x)
	}
	base := controls("steinway", "combined")
	for _, r := range archived("g6-joint") {
		if r.Text("stage") == "gaps" && r.Int("held") == r.Int("velocity") {
			base[prediction{take{91, r.Int("held")}, r.Text("solver")}] = kit.NewObject("spectrum", r.Float("mono"), "stereo_error", r.Float("power"), "g6_swell_db", r.Float("board_swell_db"), "g6_ref_db", r.Float("ref_swell_db"))
		}
	}
	require(len(base) == 42 && len(d) == 42*len(stages), args)
	for p, ref := range base {
		get := func(s string) row { return lookup(d, trial{p, s}) }
		x := get("native")
		modal := prediction{p.take, "modal"}
		for _, k := range words("spectrum attack sustain stereo_error g6_swell_db g6_ref_db") {
			if archivedFit && ref.Has(k) {
				require(math.Abs(x.get(k)-ref.Float(k)) < 1e-6, p, k)
			}
		}
		for _, s := range stages {
			equalFields(get(s), d[trial{modal, "native"}], "wires width loss memory mass_kg launch_mps g6_ref_db")
		}
		equalFields(get("fixed"), d[trial{modal, "fixed"}], "impulse_ns peak_n active_ms exit_mps")
		if archivedFit && x.get("steps") == 1 {
			for _, k := range words("spectrum stereo_error peak_n impulse_ns") {
				require(math.Abs(get("difference").get(k)-x.get(k)) < 1e-7, p, k)
			}
		}
		if x.get("loss") == 0 {
			for _, s := range []string{"", "4"} {
				require(maps.Equal(get("relative"+s), get("position"+s)) && maps.Equal(get("difference"+s), get("position"+s)), p)
			}
		}
	}
	fields := words("objective spectrum stereo_error attack sustain brightness_error impulse_ns peak_n active_ms rebound motion_m wire_mps")
	csvLine("group", "stage", strings.Join(fields, ","))
	show := func(label any, group []take, solvers []string) {
		for _, s := range stages {
			var rows []row
			for _, t := range group {
				for _, m := range solvers {
					rows = append(rows, lookup(d, trial{prediction{t, m}, s}))
				}
			}
			addValues([]string{fmt.Sprint(label), s}, averages(rows, fields), 7)
		}
	}
	group := takes(keys, vel)
	show("panel", group, models)
	for _, m := range models {
		show(m, group, []string{m})
	}
	for _, v := range vel {
		show(v, takes(keys, []int{v}), models)
	}
	for _, k := range append(keys, 91) {
		show(k, takes([]int{k}, vel), models)
	}
	for _, v := range vel {
		for _, m := range models {
			p := prediction{take{91, v}, m}
			fmt.Fprintf(os.Stderr, "G6 %d %s recorded=%+.3f", v, m, d[trial{p, "native"}]["g6_ref_db"])
			for _, s := range stages {
				fmt.Fprintf(os.Stderr, " %s=%+.3f", s, d[trial{p, s}]["g6_swell_db"])
			}
			fmt.Fprintln(os.Stderr)
		}
	}
	for _, pair := range [][2]string{{"fixed", "position"}, {"difference", "relative"}, {"difference4", "relative4"}} {
		a, b := pair[0], pair[1]
		ts := selectRows(group, func(t take) bool { return a == "fixed" || d[trial{prediction{t, "modal"}, "native"}]["loss"] > 0 })
		for _, k := range words("objective attack") {
			scores := func(s string) []float64 { return kit.Map(ts, func(t take) float64 { return d.avg(s, []take{t}, k) }) }
			x, y := scores(a), scores(b)
			fmt.Fprintf(os.Stderr, "%s to %s %s %+.4f%% wins=%d/%d\n", a, b, k, 100*(mean(y)/mean(x)-1), count(kit.Range(0, len(ts)), func(i int) bool { return y[i] < x[i] }), len(ts))
		}
	}
}

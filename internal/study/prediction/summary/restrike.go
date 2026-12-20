package summary

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

var delays = []int{125, 250, 500}

type repeat struct {
	k, a, b      int
	model        string
	delay, phase int
}

func (r repeat) String() string {
	return fmt.Sprintf("(%d, %d, %d, '%s', %d, %d)", r.k, r.a, r.b, r.model, r.delay, r.phase)
}

func repeatID(r *kit.Object) repeat {
	return repeat{r.Int("midi"), r.Int("first"), r.Int("second"), r.Text("model"), r.Int("base_ms"), r.Int("phase")}
}

func schedule(panel []int) (ids []repeat) {
	for _, k := range panel {
		for _, a := range vel {
			for _, b := range vel {
				for _, m := range models {
					for _, d := range delays {
						for i := range 16 {
							ids = append(ids, repeat{k, a, b, m, d, i})
						}
					}
				}
			}
		}
	}
	return
}

type repeats map[repeat]row

func readRepeats(path, feedback string) repeats {
	ref := map[prediction]*kit.Object{}
	for _, r := range kit.ReadCSV(feedback) {
		if r.Text("stage") == "native" {
			insert(ref, pred(r), r)
		}
	}
	d := repeats{}
	for _, r := range kit.ReadCSV(path) {
		id := repeatID(r)
		x := numeric(r, "model")
		old := lookup(ref, prediction{take{id.k, id.b}, id.model})
		require(x.get("solo_ns") == old.Float("impulse_ns") && x["solo_ns"] > 0 && x.get("solo_n") == old.Float("peak_n") && x["solo_n"] > 0 && x.get("solo_episodes") == old.Float("episodes"), id)
		require(x.get("episodes") >= 1 && x.get("impulse_ns") > 0 && x.get("peak_n") > 0, id)
		require(math.Abs(x.get("delay_samples")-48*x["base_ms"]-3000*x["phase"]/x.get("hz")) < .50001, id)
		x["shift_ms"] = x.get("shift_samples") / 48
		x["impulse_pct"] = 100 * (x["impulse_ns"]/x["solo_ns"] - 1)
		x["peak_pct"] = 100 * (x["peak_n"]/x["solo_n"] - 1)
		x["rebound_ratio"] = x["impulse_ns"]/(old.Float("mass_kg")*old.Float("launch_mps")) - 1
		require(x["rebound_ratio"] > 0, id)
		insert(d, id, x)
	}
	ids := schedule(keys)
	require(len(d) == len(ids), path)
	for _, id := range ids {
		a := lookup(d, id)
		id.model = "dwg"
		equalFields(a, d[id], "hz delay_samples")
	}
	return d
}

func restrikeSummary(args []string) {
	kit.Args(args, 1, 2, "restrike-summary CSV [feedback]")
	feedback := archive("hammer-feedback.csv")
	if len(args) > 1 {
		feedback = args[1]
	}
	d := readRepeats(args[0], feedback)
	fields := words("shift_ms impulse_pct peak_pct mix_db added_db relative_rms aligned_rms")
	fmt.Println("absolute median/p90", strings.Join(fields, " "), "changed_episodes faster_rebound")
	show := func(label any, keep func(repeat) bool) {
		var data []row
		for id, x := range d {
			if keep(id) {
				data = append(data, x)
			}
		}
		fmt.Print(label, " ", len(data))
		for _, k := range fields {
			x := kit.Abs(column(data, k))
			fmt.Printf(" %.4f/%.4f", kit.Median(x), kit.Percentile(x, 90))
		}
		fmt.Println("", count(data, func(x row) bool { return x["episodes"] != x["solo_episodes"] }), count(data, func(x row) bool { return x["rebound_ratio"] > 1 }))
	}
	show("all", func(repeat) bool { return true })
	for _, k := range keys {
		show(k, func(r repeat) bool { return r.k == k })
	}
	for _, m := range models {
		show(m, func(r repeat) bool { return r.model == m })
	}
	for _, ms := range delays {
		show(ms, func(r repeat) bool { return r.delay == ms })
	}
	for _, t := range takes(vel, vel) {
		show(t, func(r repeat) bool { return r.a == t.k && r.b == t.v })
	}
	for _, m := range models {
		show(fmt.Sprintf("('%s', 127, 32)", m), func(r repeat) bool { return r.model == m && r.a == 127 && r.b == 32 })
		fmt.Println(m, "C4 loud-soft, impulse range at 125 ms")
		sweep := kit.Map(kit.Range(0, 16), func(i int) row { return d[repeat{60, 127, 32, m, 125, i}] })
		x := column(sweep, "impulse_pct")
		for _, i := range []int{kit.ArgMin(x), kit.ArgMax(x)} {
			r := sweep[i]
			fmt.Println(kit.Repr(r["delay_samples"]/48), kit.Repr(r["impulse_pct"]), kit.Repr(r["episodes"]))
		}
	}
	same := 0
	var ratios []float64
	for id, x := range d {
		ratios = append(ratios, x["rebound_ratio"])
		if id.model == "modal" {
			id.model = "dwg"
			if x["impulse_pct"]*d[id]["impulse_pct"] > 0 {
				same++
			}
		}
	}
	fmt.Println("same impulse direction", same, "of", len(d)/2)
	fmt.Println("largest rebound/launch", slices.Max(ratios))
}

func freshTimings(path string) repeats {
	offsets := map[[3]int]int{}
	for _, r := range kit.ReadCSV(path) {
		id := repeatID(r)
		if r.Int("rate") == 48000 && id.model == "modal" && id.a == vel[0] && id.delay == delays[0] {
			insert(offsets, [3]int{id.k, id.b, id.phase}, r.Int("delay_samples")-48*id.delay)
		}
	}
	require(len(offsets) == len(fresh)*len(vel)*16, path)
	out := repeats{}
	for _, id := range schedule(fresh) {
		offset := lookup(offsets, [3]int{id.k, id.b, id.phase})
		require(id.phase == 0 && offset == 0 || id.phase > 0 && offset > offsets[[3]int{id.k, id.b, id.phase - 1}], id)
		nominal := float64(id.phase*3000) / kit.PitchHz(id.k)
		tol := math.Exp2(55. / 1200)
		require(float64(offset) >= nominal/tol-.5 && float64(offset) <= nominal*tol+.5, id)
		out[id] = row{"delay_samples": float64(48*id.delay + offset)}
	}
	return out
}

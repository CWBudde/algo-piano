package summary

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"gonum.org/v1/gonum/floats"
)

const eps = 1e-10 // J, above the rounding noise in archived rows.

var rates = []int{48000, 96000, 192000}

type balance struct {
	repeats
	ids      []repeat
	residual float64
}

func readEnergy(path string, corrected bool, ref repeats) map[int]*balance {
	if ref == nil {
		ref = readRepeats(archive("restrike.csv"), archive("hammer-feedback.csv"))
	}
	data := map[int]*balance{}
	for _, fs := range rates {
		data[fs] = &balance{repeats: repeats{}}
	}
	for _, r := range kit.ReadCSV(path) {
		id := repeatID(r)
		fs := r.Int("rate")
		table := lookup(data, fs)
		x := numeric(r, "model")
		prev := lookup(ref, id)
		equalFields(x, prev, "delay_samples")
		require(min(x.get("start_j"), x.get("end_j"), x.get("in_j"), x.get("out_j")) > 0 && min(x.get("bridge_loss_j"), x.get("wire_loss_j")) >= -eps, id)
		if fs == 48000 && !corrected {
			equalFields(x, prev, "impulse_ns")
			require(math.Abs(math.Sqrt(x["out_j"]/x["in_j"])-prev["rebound_ratio"]) < 1e-7, id)
		}
		if id.model == "modal" || x.get("width") == 0 {
			require(x.get("smooth_j") == 0, id)
		}
		if x.get("loss") == 0 && x.get("memory") == 0 {
			require(x.get("felt_j") == 0, id)
		}
		x["gain"] = x["out_j"] - x["in_j"]
		x["contact"] = x["gain"] + x.get("work_j")
		x["total"] = x["gain"] + x["end_j"] - x["start_j"]
		prop := x["end_j"] - x["start_j"] - x["work_j"] + x["wire_loss_j"] + x["bridge_loss_j"] - x.get("mismatch_j")
		split := x["contact"] - x.get("elastic_j") + x.get("felt_j") - x.get("smooth_j")
		table.residual = max(table.residual, math.Abs(prop), math.Abs(split))
		require(table.residual < eps, id)
		if corrected {
			require(x["smooth_j"] == 0 && max(math.Abs(x["elastic_j"]), x["contact"], x["total"], -x["felt_j"]) < eps, id)
		}
		insert(table.repeats, id, x)
		table.ids = append(table.ids, id)
	}
	for fs, t := range data {
		require(len(t.ids) == len(ref), fs)
	}
	return data
}

func checkEnergy(path string, ref repeats) {
	data := readEnergy(path, true, ref)
	for _, fs := range rates {
		t := data[fs]
		faster := 0
		peak := -math.MaxFloat64
		for id, x := range t.repeats {
			if x["gain"] > eps {
				require(x["work_j"] < 0, id)
				faster++
			}
			peak = max(peak, x["contact"])
		}
		fmt.Println(fs, "checked", len(t.ids), "faster", faster, "max contact gain", peak, "max closure residual", t.residual)
	}
}

func (t *balance) show(label any, ids []repeat) {
	var faster, full, partial int
	var counts [4]int
	for _, id := range ids {
		x := t.repeats[id]
		if x["gain"] > eps {
			faster++
			if x["contact"] <= eps {
				full++
			} else if x["work_j"] < -eps {
				partial++
			}
		}
		for j, k := range []string{"contact", "total"} {
			if x[k] > eps {
				counts[2*j]++
			}
			if x[k] > eps+.01*x["in_j"] {
				counts[2*j+1]++
			}
		}
	}
	fmt.Println(label, len(ids), faster, full, partial, faster-full-partial, counts[0], counts[1], counts[2], counts[3])
}

func (t *balance) model(m string) []repeat {
	return selectRows(t.ids, func(id repeat) bool { return id.model == m })
}

func (t *balance) peak(ids []repeat, f string) repeat {
	return ids[kit.ArgMax(kit.Map(ids, func(id repeat) float64 { x := t.repeats[id]; return x[f] / x["in_j"] }))]
}

func milli(x row, fields string) string {
	return strings.Join(kit.Map(words(fields), func(k string) string { return kit.Repr(1000 * x[k]) }), " ")
}

func (t *balance) details() {
	var credit, total []float64
	var unfunded, negative []string
	n := 0
	for _, id := range t.ids {
		x := t.repeats[id]
		credit = append(credit, max(0, min(x["gain"], -x["work_j"])))
		total = append(total, max(0, x["gain"]))
		if x["gain"] > eps && x["work_j"] >= -eps {
			unfunded = append(unfunded, id.String())
		}
		if x["felt_j"] < -eps {
			n++
			negative = append(negative, fmt.Sprintf("(%d, %d, '%s', %s)", id.k, id.b, id.model, kit.Repr(x["width"])))
		}
	}
	slices.Sort(negative)
	fmt.Println("share of hammer gains covered by return", floats.SumCompensated(credit)/floats.SumCompensated(total))
	fmt.Printf("faster without net return [%s]\n", strings.Join(unfunded, ", "))
	fmt.Printf("negative effective felt loss %d [%s]\n", n, strings.Join(slices.Compact(negative), ", "))
	for _, m := range models {
		id := t.peak(t.model(m), "contact")
		x := t.repeats[id]
		fmt.Println("peak contact %", id, 100*x["contact"]/x["in_j"], "elastic, smoothing, felt, contact (mJ)", milli(x, "elastic_j smooth_j felt_j contact"))
	}
	fmt.Println("largest absolute closure residual (J)", t.residual)
	fmt.Println("median |elastic work| and |smoothing work| as % of launch by solver")
	for _, m := range models {
		printValues(m, kit.Map(words("elastic_j smooth_j"), func(k string) float64 {
			return kit.Median(kit.Map(t.model(m), func(id repeat) float64 { x := t.repeats[id]; return math.Abs(x[k]) / x["in_j"] * 100 }))
		}), 5)
	}
}

func options(args []string, spec map[string]int) ([]string, map[string][]string) {
	var positional []string
	flags := map[string][]string{}
	for len(args) > 0 {
		arg := args[0]
		args = args[1:]
		if !strings.HasPrefix(arg, "--") {
			positional = append(positional, arg)
			continue
		}
		n := lookup(spec, arg)
		require(len(args) >= n, arg)
		insert(flags, arg, args[:n])
		args = args[n:]
	}
	return positional, flags
}

func energySummary(args []string) {
	pos, flags := options(args, map[string]int{"--audit": 1, "--refit": 1, "--repeats": 1, "--feedback": 1})
	kit.Args(pos, 1, 1, "energy-summary rows [--audit LOG | --refit LOG | --repeats CSV --feedback CSV]")
	var ref repeats
	if len(flags["--repeats"]) > 0 {
		require(len(flags) == 2 && len(flags["--feedback"]) == 1, args)
		ref = readRepeats(flags["--repeats"][0], flags["--feedback"][0])
	} else {
		require(len(flags) <= 1 && len(flags["--feedback"]) == 0, args)
	}
	data := readEnergy(pos[0], ref == nil && len(flags) > 0, ref)
	fmt.Println("group n faster fully_funded partially_funded unfunded contact_gain >1% net_gain >1%")
	base := data[48000]
	orig := selectRows(base.ids, func(id repeat) bool { return base.repeats[id]["gain"] > eps })
	for _, fs := range rates {
		t := data[fs]
		t.show(fs, t.ids)
		for _, m := range models {
			t.show(m, t.model(m))
		}
		t.show("original faster", orig)
		t.details()
	}
	peak := base.peak(orig, "out_j")
	fmt.Println("strongest original rebound", peak, "speed ratio, launch, exit, work, contact, total (mJ)")
	for _, fs := range rates {
		x := data[fs].repeats[peak]
		fmt.Println(fs, math.Sqrt(x["out_j"]/x["in_j"]), milli(x, "in_j out_j work_j contact total"))
	}
	if log := flags["--audit"]; len(log) > 0 {
		previous := readEnergy(archive("restrike-energy.csv"), false, nil)
		for _, fs := range rates {
			var largest float64
			n := 0
			for id, x := range data[fs].repeats {
				equalFields(x, previous[fs].repeats[id], "width loss memory steps delay_samples in_j")
				largest = max(largest, math.Abs(x["elastic_j"]))
				if x["gain"] > eps && previous[48000].repeats[id]["gain"] > eps {
					n++
				}
			}
			fmt.Println("max absolute elastic work (J)", fs, largest)
			fmt.Println("previous faster rebounds retained", fs, n)
		}
		compareScores(log[0], "")
	}
	if log := flags["--refit"]; len(log) > 0 {
		compareScores(archive("contact-frozen.log.txt"), log[0])
	}
}

package summary

import (
	"fmt"
	"math"
	"math/bits"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func bb4Summary(args []string) {
	kit.Args(args, 1, 1, "bb4-summary frames.csv")
	type key struct {
		stage   string
		mask, v int
		solver  string
		j       int
	}
	d := map[key]row{}
	for _, r := range kit.ReadCSV(args[0]) {
		id := key{r.Text("stage"), r.Int("mask"), r.Int("velocity"), r.Text("solver"), r.Int("frame")}
		x := numeric(r, "stage", "solver")
		x["score"] = .5 * (x.get("mono") + x.get("power"))
		x["error"] = .5 * (x.get("mono_error") + x.get("power_error"))
		insert(d, id, x)
	}
	train := vel[:2]
	frames := kit.Range(0, 22)
	require(len(d) == 2288, args)
	for _, s := range words("final selection") {
		masks, vv := kit.Range(0, 16), vel
		if s == "selection" {
			masks = []int{0, 3}
			vv = train
		}
		for _, mask := range masks {
			for _, v := range vv {
				for _, m := range models {
					rows := kit.Map(frames, func(j int) row { return lookup(d, key{s, mask, v, m, j}) })
					require(math.Abs(mean(column(rows, "error"))-rows[0]["score"]) < 1e-8, s, mask, v, m)
				}
			}
		}
	}
	for mask, name := range map[int]string{0: "frozen", 15: "refit"} {
		tag := name
		if mask == 0 {
			tag = "strike"
		}
		ref := readLog(archive("contact-"+name+".log.txt"), keys, tag)
		for _, m := range models {
			x := d[key{"final", mask, 127, m, 0}]
			require((score{x["score"], x["mono"], x["power"], x["attack"], x["sustain"]}) == ref.scores[trial{prediction{take{70, 127}, m}, tag}], m)
		}
	}
	avg := func(s string, mask int, vv []int, f string) float64 {
		var x []float64
		for _, v := range vv {
			for _, m := range models {
				x = append(x, d[key{s, mask, v, m, 0}].get(f))
			}
		}
		return mean(x)
	}
	fmt.Println("unison selection, training mono", avg("selection", 0, train, "mono"), avg("selection", 3, train, "mono"))
	fmt.Println("mask train_balanced train_mono train_combined ff_combined ff_mono ff_power ff_attack ff_sustain")
	ff := make([]float64, 16)
	for i := range ff {
		a := kit.Map(words("balanced mono score"), func(k string) float64 { return avg("final", i, train, k) })
		b := kit.Map(words("score mono power attack sustain"), func(k string) float64 { return avg("final", i, vel[2:], k) })
		ff[i] = b[0]
		printValues(i, append(a, b...), 6)
	}
	fmt.Println("change when switched first, last, min, max and average across all 24 orders")
	var total float64
	for j, name := range words("unison bridge loss stiffness") {
		bit := 1 << j
		var changes []float64
		// A subset of size n precedes this factor in n! (3-n)! orders.
		for mask := range ff {
			if mask&bit == 0 {
				for range [4]int{6, 2, 2, 6}[bits.OnesCount(uint(mask))] {
					changes = append(changes, ff[mask|bit]-ff[mask])
				}
			}
		}
		effect := mean(changes)
		total += effect
		printValues(name, []float64{changes[0], changes[23], slices.Min(changes), slices.Max(changes), effect}, 6)
	}
	require(math.Abs(total-(ff[15]-ff[0])) < 1e-12, "effects")
	for _, w := range [][2]int{{0, 15}, {15, 22}, {0, 22}} {
		var before, after, band []float64
		for _, m := range models {
			for j := w[0]; j < w[1]; j++ {
				for _, view := range words("mono power") {
					a, b := d[key{"final", 0, 127, m, j}], d[key{"final", 15, 127, m, j}]
					ea, eb := a.get(view+"_error"), b.get(view+"_error")
					ha, hb := a.get(view+"_h1_error"), b.get(view+"_h1_error")
					before = append(before, ea)
					after = append(after, eb)
					z := 0.
					if ea+eb != 0 {
						z = (hb*hb - ha*ha) / (ea + eb)
					}
					band = append(band, z)
				}
			}
		}
		fmt.Printf("range(%d, %d) frozen, refit, change, fundamental contribution %v %v %v %v\n", w[0], w[1], mean(before), mean(after), mean(after)-mean(before), mean(band))
	}
	fmt.Println("fundamental dB relative to first frame, time_ms mono power frozen refit")
	for _, j := range frames {
		var vals []float64
		for i, f := range words("mono_h1 power_h1 model_h1 model_h1") {
			mask := 0
			if i == 3 {
				mask = 15
			}
			mag := func(j int) float64 {
				return d[key{"final", mask, 127, "modal", j}].get(f) + d[key{"final", mask, 127, "dwg", j}].get(f)
			}
			vals = append(vals, kit.DB20(mag(j)/mag(0)))
		}
		printValues(kit.Round(float64(2048*(j+1))/48), vals, 2)
	}
}

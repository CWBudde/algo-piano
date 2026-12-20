package summary

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

type wireKey struct {
	solver string
	v, j   int
}

func wireRows(path string, gaps bool) map[wireKey]row {
	data := map[wireKey]row{}
	ref := map[wireKey]*kit.Object{}
	id := func(r *kit.Object) wireKey { return wireKey{r.Text("solver"), r.Int("velocity"), r.Int("frame")} }
	if gaps {
		for _, r := range archived("g6-wires") {
			ref[id(r)] = r
		}
	}
	for _, r := range kit.ReadCSV(path) {
		insert(data, id(r), numeric(r, "solver", "velocity", "frame"))
		if gaps {
			for _, k := range words("hz1 hz2 hz3 strength recording_db") {
				require(r.Text(k) == lookup(ref, id(r)).Text(k), id(r), k)
			}
		}
	}
	require(len(data) == 132, path)
	return data
}

func wiresSummary(args []string) {
	pos, flags := options(args, map[string]int{"--gaps": 0})
	kit.Args(pos, 1, 1, "g6-wires-summary CSV [--gaps]")
	_, gaps := flags["--gaps"]
	d := wireRows(pos[0], gaps)
	base := controls("beat-envelope", "bounded", "mono")
	if gaps {
		for p, r := range controls("g6-contact", "contact") {
			base[p] = r
		}
	}
	signals := words("low_db mid_db high_db sum_power_db mean_db board_db recording_db train_mix_db pp_mix_db")
	limits := words("max_real_db max_complex_db pp_minus_take_bound_db")
	csvLine("solver", "velocity", strings.Join(signals, ","), strings.Join(limits, ","), "rmse_mean_db,rmse_train_mix_db,rmse_pp_mix_db")
	for _, m := range models {
		for _, v := range vel {
			change := func(v int, k string) float64 { return d[wireKey{m, v, 9}].get(k) - d[wireKey{m, v, 6}].get(k) }
			for k, s := range map[string]string{"recording_db": "recording", "board_db": m} {
				if s == "recording" || v == 32 {
					require(math.Abs(change(v, k)-base[prediction{take{91, v}, s}].Float("h1_swell_db")) < 1e-5, m, v, k)
				}
			}
			first := d[wireKey{m, v, 0}]
			for j := range 22 {
				r := d[wireKey{m, v, j}]
				require(r.get("strength") == 0 && r.get("max_correction") == 0 && r.get("last_contact_sample") > 0 && r["last_contact_sample"] < 2048, m, v, j)
				require(r.get("max_real_db") <= r.get("max_complex_db") && change(v, "mean_db") <= r["max_real_db"]+1e-6, m, v, j)
				equalFields(r, first, "max_real_db max_complex_db pp_minus_take_bound_db hz1 hz2 hz3")
			}
			for _, k := range signals[7:] {
				require(change(32, k)-change(v, k) <= first["pp_minus_take_bound_db"]+1e-6 && change(v, k) <= first["max_complex_db"]+1e-6, m, v, k)
			}
			values := kit.Map(signals, func(k string) float64 { return change(v, k) })
			values = append(values, kit.Map(limits, first.get)...)
			for _, k := range words("mean_db train_mix_db pp_mix_db") {
				diff := kit.Map(kit.Range(2, 22), func(i int) float64 { x := d[wireKey{m, v, i}]; return x.get(k) - x.get("recording_db") })
				center := mean(diff)
				for j := range diff {
					diff[j] -= center
				}
				values = append(values, kit.RMS(diff))
			}
			addValues([]string{m, strconv.Itoa(v)}, values, 5)
		}
	}
	if !gaps {
		return
	}
	fmt.Println("\nsolver,wire,max_phase_spread_deg,pp_at_299_deg,mf_at_299_deg,ff_at_299_deg")
	for _, m := range models {
		for _, k := range words("low_deg high_deg") {
			var spread float64
			for _, a := range vel {
				for _, b := range vel {
					for i := 2; i < 22; i++ {
						spread = max(spread, math.Abs(math.Remainder(d[wireKey{m, a, i}].get(k)-d[wireKey{m, b, i}].get(k), 360)))
					}
				}
			}
			csvLine(m, k, fixed(spread, 5), strings.Join(kit.Map(vel, func(v int) string { return kit.Repr(d[wireKey{m, v, 6}].get(k)) }), ","))
		}
	}
}

func profileSummary(args []string) {
	kit.Args(args, 1, 1, "g6-profile-summary CSV")
	type point struct {
		s string
		x float64
		v int
		m string
	}
	d := map[point]row{}
	for _, r := range kit.ReadCSV(args[0]) {
		s := r.Text("stage")
		x := numeric(r, "stage", "solver", "velocity")
		p := x.get("strength")
		require((x.get("max_correction") > 0) == (p > 0), s)
		if strings.HasPrefix(s, "pitch") {
			require(p == 0, s)
			p = x.get("low_hz")
		} else {
			require(x.get("low_hz") == 1577.201618, s)
		}
		insert(d, point{s, p, r.Int("velocity"), r.Text("solver")}, x)
	}
	require(len(d) == 492, args)
	fmt.Println("stage,point,train_score,train_env,train_lr_floor,train_mono_floor,pp_score,pp_env,pp_lr_floor,pp_mono_floor,pp_swell,mf_swell,ff_swell")
	for _, kind := range words("bridge pitch") {
		grid := []float64{0, .25, 1, 2, 4, 6, 8, 12}
		if kind == "pitch" {
			grid = kit.Linspace(1574.5, 1578.5, 33)
		}
		for _, suffix := range []string{"", "_gap"} {
			s := kind + suffix
			for _, p := range grid {
				avg := func(vv []int, f string) float64 {
					var vals []float64
					for _, v := range vv {
						for _, m := range models {
							vals = append(vals, d[point{s, p, v, m}].get(f))
						}
					}
					return mean(vals)
				}
				if p == 0 {
					old := wireRows(archive("g6"+strings.ReplaceAll(suffix, "_", "-")+"-wires.csv"), false)
					for _, v := range vel {
						for _, m := range models {
							for k, f := range map[string]string{"mean_swell_db": "mean_db", "board_swell_db": "board_db", "ref_swell_db": "recording_db"} {
								rise := old[wireKey{m, v, 9}].get(f) - old[wireKey{m, v, 6}].get(f)
								require(math.Abs(d[point{s, p, v, m}].get(k)-rise) < 1e-5, s, v, m, k)
							}
						}
					}
					require(math.Abs(avg(vel[1:], "objective")-map[string]float64{"": .495903592, "_gap": .493790490}[suffix]) < 1e-7, s)
				}
				var values []float64
				for _, vv := range [][]int{vel[1:], vel[:1]} {
					values = append(values, avg(vv, "objective"), avg(vv, "env_rmse_db"), .5*(avg(vv, "left_floor")+avg(vv, "right_floor")), avg(vv, "mono_floor"))
				}
				for _, v := range vel {
					values = append(values, avg([]int{v}, "board_swell_db"))
				}
				label := fmt.Sprint(p)
				if kind == "pitch" {
					label = kit.Repr(p)
				}
				addValues([]string{s, label}, values, 6)
			}
		}
	}
}

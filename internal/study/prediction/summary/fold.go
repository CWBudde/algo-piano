package summary

import (
	"fmt"
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

type fold struct {
	held  int
	stage string
}
type foldKey struct {
	fold
	v      int
	solver string
}
type folds map[foldKey]row

func (d folds) avg(h fold, k string, train bool) float64 {
	var x []float64
	for _, v := range vel {
		if (v != h.held) == train {
			for _, m := range models {
				x = append(x, d[foldKey{h, v, m}].get(k))
			}
		}
	}
	return mean(x)
}

func readFolds(path string, radiation bool) folds {
	d := folds{}
	for _, r := range kit.ReadCSV(path) {
		id := foldKey{fold{r.Int("held"), r.Text("stage")}, r.Int("velocity"), r.Text("solver")}
		x := numeric(r, "stage", "solver", "velocity", "held")
		require(math.Abs(x.get("objective")-.5*(x.get("mono")+x.get("power"))) < 2e-9, id)
		x["swell_error"] = math.Abs(x.get("board_swell_db") - x.get("ref_swell_db"))
		if radiation {
			x["target_error"] = math.Abs(x.get("target_relative_db") - x.get("ref_target_relative_db"))
			for _, f := range words("peak_hz ref_peak_hz") {
				require(x.get(f) == 0 || math.Abs(x[f]-1575.5) < .75, id)
			}
		} else {
			x["mic"] = .5 * (x.get("left_floor") + x.get("right_floor"))
			x["combined"] = .5 * (x["objective"] + x["mic"])
		}
		insert(d, id, x)
	}
	return d
}

func matches(text, pattern string) [][]string {
	return regexp.MustCompile("(?m)^"+pattern).FindAllStringSubmatch(text, -1)
}

func (d folds) verifyJoint(text string, stages []string) {
	baseline := controls("beat-envelope", "bounded")
	for _, v := range vel {
		for _, m := range models {
			old := lookup(baseline, prediction{take{91, v}, m})
			x := d[foldKey{fold{v, "bounded"}, v, m}]
			for k, f := range map[string]string{"mono": "spectrum", "power": "stereo_error", "board_swell_db": "h1_swell_db"} {
				require(math.Abs(x.get(k)-old.Float(f)) < 1e-5, v, m, k)
			}
		}
	}
	compared := map[foldKey]bool{}
	for _, r := range archived("g6-mechanics") {
		if !strings.HasPrefix(r.Text("stage"), "bridge") || r.Float("strength") != 0 {
			continue
		}
		s := "bounded"
		if r.Text("stage") == "bridge_gap" {
			s = "gaps"
		}
		id := foldKey{fold{32, s}, r.Int("velocity"), r.Text("solver")}
		for k, v := range lookup(d, id) {
			if r.Has(k) {
				require(math.Abs(v-r.Float(k)) < 1e-6, id, k)
			}
		}
		compared[id] = true
	}
	require(len(compared) == 12, "mechanics controls")
	centers := map[int]float64{}
	for _, a := range matches(text, `(\d+) HP=.*center=([\d.]+)`) {
		centers[integer(a[1])] = num(a[2])
	}
	fits := map[fold][]string{}
	for _, a := range matches(text, `(\d+) (\w+) offsets=\[([^\]]+)\] gaps_um=\[([^\]]+)\] spectral=([\d.]+) microphones=([\d.]+)`) {
		insert(fits, fold{integer(a[1]), a[2]}, a[3:])
	}
	for _, v := range vel {
		for _, s := range stages {
			h := fold{v, s}
			base := fold{v, "bounded"}
			sample := d[foldKey{h, v, "modal"}]
			ref := d[foldKey{base, v, "modal"}]
			for _, j := range vel {
				for _, m := range models {
					x := d[foldKey{h, j, m}]
					equalFields(x, sample, "strength low_hz mid_hz high_hz gap1_um gap2_um gap3_um")
					equalFields(x, d[foldKey{base, j, m}], "ref_swell_db")
				}
			}
			equalFields(sample, ref, "strength")
			if s == "gaps" {
				equalFields(sample, ref, "low_hz mid_hz high_hz")
			}
			a := lookup(fits, h)
			tuning, gaps := kit.Map(words(a[0]), num), kit.Map(words(a[1]), num)
			require(len(tuning) == 3 && len(gaps) == 3 && slices.Min(gaps) == 0, h)
			last := -math.MaxFloat64
			for i, k := range words("low_hz mid_hz high_hz") {
				offset := 1200 * math.Log2(sample[k]/lookup(centers, v))
				require(math.Abs(offset-tuning[i]) < 1e-5 && math.Abs(offset) <= 6.00001 && offset-last >= .24999, h, k)
				require(has(gaps[i], 0, 30, 80, 160) && gaps[i] == sample[fmt.Sprintf("gap%d_um", i+1)], h, i)
				last = offset
			}
			for i, k := range words("objective mic") {
				require(math.Abs(d.avg(h, k, true)-num(a[i+2])) < 1e-7, h, k)
			}
			for stage, k := range map[string]string{"joint": "objective", "joint_mic": "combined"} {
				require(d.avg(fold{v, stage}, k, true) <= d.avg(h, k, true)+1e-7, h, k)
			}
		}
	}
}

func (d folds) verifyRadiation(text string, stages []string) {
	controls := readFolds(archive("g6-joint.csv"), false)
	fits := map[fold][]float64{}
	for _, a := range matches(text, `(\d+) (\w+) exchange=(\S+) cents=(\S+) loss=(\S+) side=(\S+) rock=(\S+) resonant=(\w+) train=([\d.]+)`) {
		s := a[2]
		h := fold{integer(a[1]), s}
		x := kit.Map(a[3:8], num)
		insert(fits, h, x)
		require(a[8] == strconv.FormatBool(has(s, "rock", "combined")) && math.Abs(d.avg(h, "objective", true)-num(a[9])) < 2e-8, h)
		if x[0] == 0 {
			require(x[1] == 0 && x[2] == 0 && x[3] == 0, h)
		} else {
			require(has(x[0], .45, 2, 6) && has(x[1], -4, -2, 0, 2, 4) && has(x[2], .35, 1) && !has(s, "rock", "gaps"), h)
		}
		for _, z := range x[3:] {
			require(has(z, -1, -.5, 0, .5, 1), h)
		}
		require(!has(s, "axis", "gaps") || x[4] == 0, h)
	}
	require(len(fits) == 18, "radiation fits")
	for _, h := range vel {
		require(slices.Equal(fits[fold{h, "combined"}], fits[fold{h, "swap_flat"}]), h)
		for _, p := range [][2]string{{"axis", "gaps"}, {"rock", "gaps"}, {"flat", "axis"}, {"flat", "swap_flat"}, {"combined", "rock"}} {
			require(d.avg(fold{h, p[0]}, "objective", true) <= d.avg(fold{h, p[1]}, "objective", true)+1e-8, h, p)
		}
		for _, v := range vel {
			for _, m := range models {
				id := foldKey{fold{h, "gaps"}, v, m}
				base := lookup(d, id)
				for k, x := range base {
					if z, ok := controls[id][k]; ok {
						require(math.Abs(x-z) < 1e-6, id, k)
					}
				}
				for _, s := range stages {
					id.stage = s
					x := lookup(d, id)
					equalFields(x, base, "strength ref_swell_db ref_target_relative_db ref_peak_hz")
					f := lookup(fits, id.fold)
					if s == "combined" && f[3] == 0 && f[4] == 0 {
						require(maps.Equal(x, d[foldKey{fold{h, "swap_flat"}, v, m}]), id)
					}
				}
			}
		}
	}
	bounds := map[fold]bool{}
	for _, a := range matches(text, `(\d+) audit resonant=(\w+) count=(\d+) min_worst_db=\[([^\]]+)\]`) {
		h := integer(a[1])
		res := a[2]
		insert(bounds, fold{h, res}, true)
		b := kit.Map(words(a[4]), num)
		require(a[3] == "755" && has(res, "true", "false") && len(b) == 3 && min(b[0], b[1]) >= 0 && max(b[0], b[1]) <= b[2], a)
		for _, s := range stages {
			if (res == "true") != has(s, "combined", "rock") {
				continue
			}
			var worst float64
			for i, m := range models {
				w := slices.Max(kit.Map(vel, func(v int) float64 { return d[foldKey{fold{h, s}, v, m}].get("swell_error") }))
				require(b[i] <= w+1e-6, h, s)
				worst = max(worst, w)
			}
			require(b[2] <= worst+1e-6, h, s)
		}
	}
	require(len(bounds) == 6, "radiation bounds")
}

func foldSummary(args []string, radiation bool) {
	kit.Args(args, 2, 2, "G6 summary CSV log")
	d := readFolds(args[0], radiation)
	text := strings.Join(lines(args[1]), "\n")
	stages := words("bounded gaps joint joint_mic")
	train := words("objective mic combined")
	fields := words("objective mono power mic env_rmse_db board_swell_db ref_swell_db swell_error")
	header := words("held stage train_objective train_mic train_combined")
	if radiation {
		stages = words("gaps axis rock flat combined swap_flat")
		train = train[:1]
		header = words("held stage train")
		fields = words("objective mono power env_rmse_db swell_error board_swell_db ref_swell_db target_relative_db ref_target_relative_db target_error")
		d.verifyRadiation(text, stages)
	} else {
		d.verifyJoint(text, stages)
	}
	require(len(d) == 18*len(stages), args)
	csvLine(append(header, fields...)...)
	for _, h := range append(vel, 0) {
		group := []int{h}
		label := strconv.Itoa(h)
		if h == 0 {
			group = vel
			label = "all"
		}
		for _, s := range stages {
			var values []float64
			for i, k := range slices.Concat(train, fields) {
				values = append(values, mean(kit.Map(group, func(v int) float64 { return d.avg(fold{v, s}, k, i < len(train)) })))
			}
			addValues([]string{label, s}, values, 6)
		}
	}
}

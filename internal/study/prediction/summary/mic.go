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

type micKey struct {
	split string
	n     int
	prediction
}

var splits = words("velocity key_velocity")
var micFields = words("train_proxy stereo mono attack sustain power power_attack power_sustain envelope_db")

func micRows(path string, radiation bool) map[micKey]row {
	data := map[micKey]row{}
	lengths := []int{0, 2, 5, 10, 20}
	var ref map[micKey]row
	baseline := controls("beat-envelope", "bounded", "mono")
	if radiation {
		lengths = []int{1, 2}
		ref = micRows(archive("mic-fir.csv"), false)
	}
	for _, r := range kit.ReadCSV(path) {
		p := pred(r)
		id := micKey{r.Text("split"), r.Int("ms"), p}
		x := numeric(r, "midi", "velocity", "solver", "ms", "split", "inputs")
		if radiation {
			require(id.n == 10, id)
			old := lookup(ref, id)
			id.n = r.Int("inputs")
			require(len(old) == len(x), id)
			for k, v := range x {
				prev := old.get(k)
				if id.n == 1 || strings.HasPrefix(k, "ref_") {
					require(math.Abs(v-prev) <= 1.1e-8, id, k)
				}
			}
		} else {
			old := lookup(baseline, p)
			require(math.Abs(x.get("ref_swell_db")-lookup(baseline, prediction{p.take, "recording"}).Float("h1_swell_db")) < 1e-5, id)
			if id.n == 0 {
				for k, f := range map[string]string{"mono": "spectrum", "attack": "attack", "sustain": "sustain", "power": "stereo_error", "power_sustain": "stereo_tail", "swell_db": "h1_swell_db", "envelope_db": "envelope_rmse_db"} {
					require(math.Abs(x.get(k)-old.Float(f)) < 1e-5, id, k)
				}
			}
		}
		insert(data, id, x)
	}
	require(len(data) == len(splits)*len(lengths)*42, path)
	for _, split := range splits {
		for _, n := range lengths {
			for _, t := range takes(top, vel) {
				g := t
				if split == "velocity" {
					g.k = top[0]
				}
				for _, m := range models {
					a := data[micKey{split, n, prediction{t, m}}]
					b := data[micKey{split, n, prediction{g, "modal"}}]
					equalFields(a, b, "train_proxy")
				}
			}
		}
	}
	return data
}

func micSummary(args []string, radiation bool) {
	kit.Args(args, 1, 1, "mic summary CSV")
	data := micRows(args[0], radiation)
	pair := func(split string, n int, t take, f string) float64 {
		return mean(kit.Map(models, func(m string) float64 { return data[micKey{split, n, prediction{t, m}}].get(f) }))
	}
	group := takes(top, vel)
	wins := func(split string, a, b int, f string) string {
		return strconv.Itoa(count(group, func(t take) bool { return pair(split, b, t, f) < pair(split, a, t, f) }))
	}
	if !radiation {
		csvLine("split", "ms", strings.Join(micFields, ","), "stereo_wins", "mono_wins", "power_wins")
		for _, split := range splits {
			for _, n := range []int{0, 2, 5, 10, 20} {
				var rows []row
				for _, t := range group {
					for _, m := range models {
						rows = append(rows, data[micKey{split, n, prediction{t, m}}])
					}
				}
				fields := []string{split, strconv.Itoa(n)}
				for _, x := range averages(rows, micFields) {
					fields = append(fields, fixed(x, 6))
				}
				for _, f := range words("stereo mono power") {
					fields = append(fields, wins(split, 0, n, f))
				}
				csvLine(fields...)
			}
		}
		return
	}
	fmt.Println("split,metric,mean_only,mean_plus_moment,wins_of_21")
	for _, s := range splits {
		for _, f := range micFields {
			avg := func(n int) string {
				return fixed(mean(kit.Map(group, func(t take) float64 { return pair(s, n, t, f) })), 6)
			}
			w := ""
			if f != "train_proxy" {
				w = wins(s, 1, 2, f)
			}
			csvLine(s, f, avg(1), avg(2), w)
		}
	}
	fields := words("stereo mono power envelope_db ref_swell_db swell_db ref_power_swell_db power_swell_db")
	fmt.Println()
	csvLine("G6_split", "velocity", "inputs", strings.Join(fields, ","))
	for _, s := range splits {
		for _, v := range vel {
			for _, n := range []int{1, 2} {
				addValues([]string{s, strconv.Itoa(v), strconv.Itoa(n)}, kit.Map(fields, func(f string) float64 { return pair(s, n, take{91, v}, f) }), 5)
			}
		}
	}
}

type stageKey struct {
	take
	stage string
}

func beatSummary(args []string) {
	kit.Args(args, 2, 2, "beat-profile-summary scores settings")
	fits := map[stageKey]row{}
	mechanics := map[stageKey]string{}
	full := false
	pattern := regexp.MustCompile(`[0-9.]+`)
	for _, line := range lines(args[1]) {
		if !strings.Contains(line, " spectral=") {
			continue
		}
		a := strings.SplitN(line, " ", 6)
		id := stageKey{take{integer(a[0]), integer(a[1])}, a[2]}
		base := id
		base.stage, _, _ = strings.Cut(id.stage, "_")
		mech, gaps, ok := strings.Cut(a[5], " gap_um=")
		require(ok, line)
		if s, ok := mechanics[base]; ok {
			require(s == mech, line)
		}
		mechanics[base] = mech
		gap := slices.Max(kit.Map(pattern.FindAllString(gaps, -1), num))
		insert(fits, id, row{"spectrum": num(strings.TrimPrefix(a[3], "spectral=")), "penalty": num(strings.TrimPrefix(a[4], "penalty=")), "gap": gap})
		full = full || id.stage == "envelope"
	}
	fields := words("spectrum stereo_error attack sustain stereo_tail pooled rate_error_hz depth_error_db phase_error_deg beat_penalty")
	extra := []string{}
	all := kit.ReadCSV(args[0])
	src := map[take]*kit.Object{}
	var stages []string
	var data []*kit.Object
	for _, r := range all {
		stage := r.Text("stage")
		if stage == "mono" {
			src[record(r)] = r
		}
		if r.Text("solver") != "recording" {
			data = append(data, r)
			if !slices.Contains(stages, stage) {
				stages = append(stages, stage)
			}
		}
	}
	if full {
		require(len(fits) == 63 && len(mechanics) == 63 && len(data) == 126, args)
		for _, r := range fits {
			require(r["gap"] == 0, r)
		}
		fields = append(fields, "envelope_rmse_db")
		extra = words("dip_mae_ms matched missing spurious")
		old := selectRows(archived("beat-profile"), func(r *kit.Object) bool {
			return r.Text("solver") == "recording" || has(r.Text("stage"), "bounded", "beats")
		})
		for _, r := range all {
			if r.Text("stage") != "envelope" {
				ref := r.Clone()
				ref.Delete("envelope_rmse_db")
				require(len(old) > 0 && maps.Equal(cells(ref), cells(old[0])), record(r))
				old = old[1:]
			}
		}
		require(len(old) == 0, args)
	} else {
		require(len(fits) == 126 && len(mechanics) == 42 && len(data) == 252, args)
	}
	csvLine(slices.Concat(words("velocity stage train_spectrum train_penalty max_gap_count"), fields, extra)...)
	for _, v := range []string{"all", "32", "80", "127"} {
		for _, s := range stages {
			var train, selected []row
			var errors []float64
			missing, spurious := 0, 0
			for _, r := range data {
				if r.Text("stage") != s || !has(v, "all", r.Text("velocity")) {
					continue
				}
				t := record(r)
				if r.Text("solver") == "modal" {
					train = append(train, lookup(fits, stageKey{t, s}))
				}
				selected = append(selected, numeric(r, "stage", "solver"))
				if full {
					for _, f := range words("h1_dip1_ms h1_dip2_ms") {
						a, b := src[t].Text(f), r.Text(f)
						switch {
						case a != "" && b != "":
							errors = append(errors, math.Abs(num(a)-num(b)))
						case a != "":
							missing++
						case b != "":
							spurious++
						}
					}
				}
			}
			require(len(train) == 21 && v == "all" || len(train) == 7 && v != "all", s, v)
			out := []string{v, s, fixed(mean(column(train, "spectrum")), 7), fixed(mean(column(train, "penalty")), 7), strconv.Itoa(count(train, func(r row) bool { return r["gap"] == 160 }))}
			for _, x := range averages(selected, fields) {
				out = append(out, fixed(x, 7))
			}
			if full {
				mae := ""
				if len(errors) > 0 {
					mae = fixed(mean(errors), 7)
				}
				out = append(out, mae, strconv.Itoa(len(errors)), strconv.Itoa(missing), strconv.Itoa(spurious))
			}
			csvLine(out...)
		}
	}
}

func cells(r *kit.Object) map[string]string {
	m := map[string]string{}
	for _, k := range r.Keys() {
		m[k] = r.Text(k)
	}
	return m
}

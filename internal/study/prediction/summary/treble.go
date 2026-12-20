package summary

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

type feature struct {
	trial
	source string
}
type decay struct {
	params                         map[take]map[string]string
	features                       map[feature][]float64
	groups                         map[trial][]row
	order                          []trial
	stages                         map[string]bool
	original                       map[string]string
	contact, validation, secondDip bool
	controlID                      string
}

func settings(pairs []string) map[string]string {
	p := map[string]string{}
	for _, pair := range pairs {
		k, v, ok := strings.Cut(pair, "=")
		require(ok, pair)
		p[k] = v
	}
	return p
}

func readDecay(frames, log string) *decay {
	d := &decay{params: map[take]map[string]string{}, features: map[feature][]float64{}, groups: map[trial][]row{}, stages: map[string]bool{}}
	for _, line := range lines(log) {
		a := words(line)
		if len(a) < 3 {
			continue
		}
		switch {
		case a[0] == "feature":
			id := trial{prediction{take{integer(a[1]), integer(a[2])}, a[3]}, a[4]}
			require(len(a) == 9, line)
			insert(d.features, feature{id, a[5]}, kit.Map(a[6:], num))
		case strings.HasPrefix(a[2], "hz=") && strings.Trim(a[0]+a[1], "0123456789") == "":
			insert(d.params, take{integer(a[0]), integer(a[1])}, settings(a[2:]))
		case strings.HasPrefix(line, "91 32 original "):
			d.original = settings(a[3:])
		}
	}
	for _, r := range kit.ReadCSV(frames) {
		id := trial{pred(r), r.Text("stage")}
		require(r.Int("frame") == len(d.groups[id]), id)
		if len(d.groups[id]) == 0 {
			d.order = append(d.order, id)
			d.stages[id.stage] = true
		}
		d.groups[id] = append(d.groups[id], numeric(r, "midi", "velocity", "solver", "stage"))
	}
	d.verifyGrid()
	return d
}

func cross(prefix string, axes ...string) []string {
	grid := []string{prefix}
	for _, axis := range axes {
		var next []string
		for _, p := range grid {
			for _, v := range words(axis) {
				next = append(next, p+"_"+v)
			}
		}
		grid = next
	}
	return grid
}

func (d *decay) contactGrid(prefix string) []string {
	var grid []string
	variants := "zero small fit"
	switch prefix {
	case "axis":
		d.controlID = "axis_off"
		grid = append([]string{d.controlID}, cross("axis", "0.45 2 6", "-2 0 2", "0.35 1", "0 0.5 1")...)
	case "mass":
		d.controlID = "mass_1_1"
		grid = cross("mass", "0.75 1 1.25", "0.5 0.75 1 1.5 2")
	case "felt":
		d.controlID = "felt_" + d.original["exponent"] + "_" + d.original["loss"] + "_" + d.original["mix"]
		grid = cross("felt", "2 2.5 3", "0 0.25 0.5", "0 0.35")
	case "speed":
		d.controlID = "speed_4_1"
		grid = cross("speed", "3 4 5", "0.75 1 1.25")
		variants = "zero fit"
	default:
		return words("bounded contact")
	}
	require(slices.Contains(grid, d.controlID), d.controlID)
	var stages []string
	for _, s := range grid {
		stages = append(stages, cross(s, variants)...)
	}
	return stages
}

func (d *decay) verifyGrid() {
	has := d.stages
	prefix := ""
	for s := range has {
		p, _, ok := strings.Cut(s, "_")
		if ok && slices.Contains(words("axis mass felt speed"), p) {
			prefix = p
		}
	}
	d.contact = prefix != "" || has["contact"]
	d.secondDip = has["beats"] || has["impedance"] || d.contact
	_, validation := d.params[take{72, 32}]
	kk, vv := []int{60, 70, 88}, vel
	requireThree := false
	var stages []string
	switch {
	case len(d.features) > 0:
		kk = top
		requireThree = true
		stages = words("bounded beats envelope")
		if !has["envelope"] {
			stages = words("bounded bounded_spectral bounded_profile beats beats_spectral beats_profile")
		}
		require(len(d.features) == 4*len(stages)*len(d.params), "beat features")
	case d.contact:
		kk = []int{91}
		vv = vel[:1]
		requireThree = true
		stages = d.contactGrid(prefix)
	case has["impedance"]:
		kk = top
		requireThree = true
		stages = words("bounded impedance")
		if has["resonant"] || has["joint_loss"] {
			stages = append(stages, "resonant")
		}
		if has["joint_loss"] {
			stages = append(stages, "fixed_loss", "joint_loss")
		}
	case has["joint_bridge"] || has["beats"]:
		if validation {
			kk = []int{72, 76, 80, 84, 92, 96}
			requireThree = true
			d.validation = true
		}
		stages = words("combined tuning tuned_bridge")
		if has["beats"] {
			stages = append(stages, "bounded", "beats")
		} else {
			stages = append(stages, "extended", "joint_bridge")
		}
	case has["tuned_bridge"]:
		stages = words("combined tuning tuned_bridge")
	case has["interaction"]:
		stages = words("combined tuning tuned_contact interaction")
	case has["symmetric"]:
		stages = words("combined tuning symmetric")
	case has["tuning"]:
		stages = words("combined tuning excitation coupling")
	default:
		stages = words("bridge_2 combined dry flat_loss no_both no_bridge no_detune no_filter no_slope unison_3")
	}
	require(len(d.params) == len(kk)*len(vv) && len(d.groups) == len(d.params)*(3+2*len(stages)), "decay grid")
	for _, t := range takes(kk, vv) {
		params := lookup(d.params, t)
		require(!requireThree || params["wires"] == "3", t)
		check := func(s, m string) { id := trial{prediction{t, m}, s}; require(len(d.groups[id]) == 45, id) }
		for _, s := range words("mono left right") {
			check(s, "recording")
		}
		for _, s := range stages {
			for _, m := range models {
				check(s, m)
			}
		}
	}
}

func envelope(rows []row) []float64 {
	_, res := detrend(kit.Map(rows[2:22], func(r row) float64 { return max(1e-12, r.get("h1")) }))
	return res
}

func (d *decay) metrics(id trial) *kit.Object {
	frames := d.groups[id]
	tail := frames[5:22]
	params := d.params[id.take]
	floor, ratio := num(params["floor"]), num(params["mono_ratio"])
	out := kit.NewObject()
	avg := func(rows []row, k string) float64 { return mean(column(rows, k)) }
	out.Set("spectrum", avg(frames[:22], "error"))
	out.Set("attack", avg(frames[:2], "error"))
	out.Set("sustain", avg(tail, "error"))
	out.Set("stereo_error", avg(frames[:22], "stereo_error"))
	out.Set("stereo_tail", avg(tail, "stereo_error"))
	out.Set("shape", avg(tail, "shape"))
	var loss, weighted, bias, mix []float64
	for _, x := range tail {
		ref := x.get("reference")
		err := x.get("error") * max(1, ref)
		loss = append(loss, err)
		weighted = append(weighted, err/max(1, ref, 10*floor))
		bias = append(bias, db(x.get("level")/ref))
		if id.stage == "mono" {
			mix = append(mix, db(x["level"]*ratio/x.get("stereo")))
		}
	}
	refs := column(tail, "reference")
	out.Set("pooled", math.Sqrt(kit.Energy(loss)/kit.Energy(refs)))
	out.Set("floor20", nil)
	out.Set("min_snr", nil)
	if floor != 0 {
		out.Set("floor20", mean(weighted))
		out.Set("min_snr", db(slices.Min(refs)/floor))
	}
	out.Set("level_bias", mean(bias))
	out.Set("min_mix_db", nil)
	out.Set("max_mix_db", nil)
	if len(mix) > 0 {
		out.Set("min_mix_db", slices.Min(mix))
		out.Set("max_mix_db", slices.Max(mix))
	}
	for _, k := range words("level h1 h2 h3 h4 stereo stereo_h1") {
		x := column(frames, k)
		early, _ := detrend(x[2:10])
		late, _ := detrend(x[10:22])
		slope, res := detrend(x[5:22])
		out.Set(k+"_early", early)
		out.Set(k+"_late", late)
		out.Set(k+"_rate", slope)
		out.Set(k+"_ripple", kit.RMS(res))
		out.Set(k+"_drop", db(mean(x[18:22])/max(1e-15, mean(x[:2]))))
	}
	for _, k := range words("h1 stereo_h1") {
		x := column(frames, k)
		idx := dips(x, 2, 32)
		for j := range 2 {
			name := fmt.Sprintf("%s_dip%d_ms", k, j+1)
			out.Set(name, nil)
			if j < len(idx) {
				out.Set(name, float64(idx[j]+1)*2048/48)
			}
		}
		for j, suffix := range words("dip_db dip2_db") {
			if j == 1 && (!d.secondDip || k != "h1") {
				continue
			}
			name := k + "_" + suffix
			out.Set(name, nil)
			if j < len(idx) {
				out.Set(name, db(x[idx[j]]/max(1e-15, x[0])))
			}
		}
	}
	return out
}

func (d *decay) finish(id trial, out *kit.Object) {
	frames := d.groups[id]
	if d.contact || len(d.features) > 0 {
		out.Set("h1_swell_db", db(frames[9]["h1"]/frames[6]["h1"]))
	}
	if len(d.features) > 0 {
		for _, k := range words("rate_error_hz depth_error_db phase_error_deg beat_penalty") {
			out.Set(k, nil)
		}
		if id.model != "recording" {
			a, b := lookup(d.features, feature{id, "mono"}), lookup(d.features, feature{id, "model"})
			freq, depth, angle := math.Abs(a[0]-b[0]), math.Abs(a[1]-b[1]), math.Abs(math.Remainder(b[2]-a[2], 2*math.Pi))
			weight := min(1, a[1]/3, b[1]/3)
			out.Set("rate_error_hz", freq)
			out.Set("depth_error_db", depth)
			out.Set("phase_error_deg", angle*180/math.Pi)
			out.Set("beat_penalty", .05*(min(1, depth/6)+weight*(min(1, freq/2)+angle/math.Pi)))
		}
	}
	if d.stages["envelope"] {
		out.Set("envelope_rmse_db", nil)
		if id.model != "recording" {
			ref := d.groups[trial{prediction{id.take, "recording"}, "mono"}]
			out.Set("envelope_rmse_db", kit.RMS(kit.Sub(envelope(ref), envelope(frames))))
		}
	}
	err := column(frames[5:22], "error")
	out.Set("first_two_share", nil)
	if sum := kit.Sum(err); sum != 0 {
		out.Set("first_two_share", kit.Sum(err[:2])/sum)
	}
	out.Set("after_300ms", mean(err[2:]))
}

func formatted(o *kit.Object, k string) string {
	if o.Get(k) == nil {
		return ""
	}
	x := o.Float(k)
	require(!math.IsNaN(x) && !math.IsInf(x, 0), k)
	return fixed(x, 7)
}

func (d *decay) summarize() map[trial]*kit.Object {
	out := map[trial]*kit.Object{}
	saved := map[trial]*kit.Object{}
	if d.contact || len(d.features) > 0 {
		for _, name := range words("joint-loss g6-contact") {
			for _, r := range archived(name) {
				saved[trial{pred(r), r.Text("stage")}] = r
			}
		}
	}
	base := controls("steinway", "combined")
	for _, id := range d.order {
		result := d.metrics(id)
		out[id] = result
		if id.stage == "combined" && !d.validation {
			old := lookup(base, id.prediction)
			for _, k := range words("spectrum attack sustain stereo_error") {
				require(math.Abs(old.Float(k)-result.Float(k)) < 1e-7, id, k)
			}
		}
		check := func(ref trial) {
			old := lookup(saved, ref)
			for _, k := range result.Keys() {
				require(formatted(result, k) == old.Text(k), id, k)
			}
		}
		if len(saved) > 0 && (id.model == "recording" || id.stage == "bounded") {
			check(id)
		}
		d.finish(id, result)
		if d.controlID != "" && has(id.stage, d.controlID+"_zero", d.controlID+"_fit") {
			ref := id
			ref.stage = "bounded"
			if strings.HasSuffix(id.stage, "_fit") {
				ref.stage = "contact"
			}
			check(ref)
		}
	}
	return out
}

func trebleSummary(args []string) {
	kit.Args(args, 2, 2, "treble-summary frames.csv settings")
	d := readDecay(args[0], args[1])
	data := d.summarize()
	fields := data[d.order[0]].Keys()
	csvLine("midi", "velocity", "solver", "stage", strings.Join(fields, ","))
	for _, id := range d.order {
		out := []string{fmt.Sprint(id.k), fmt.Sprint(id.v), id.model, id.stage}
		for _, k := range fields {
			out = append(out, formatted(data[id], k))
		}
		csvLine(out...)
	}
}

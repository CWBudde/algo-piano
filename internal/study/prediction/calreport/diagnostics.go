package calreport

import (
	"fmt"
	"math"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const stepCols = "Below16Max MaxStep AtSpeed Over1DB Over3DB MaxDown Drops1DB MedianStep"

func stepMetrics(x samples) []any {
	low, mag := x[:16].steps(), x[15:].steps()
	var down any = 0
	worst := 0.
	drops := 0
	for i := 16; i < len(x); i++ {
		d := x[i-1] - x[i]
		drops += flag(d > 1)
		if d > worst {
			worst, down = d, d
		}
	}
	return []any{low.max(), mag.max(), 16 + slices.Index(mag, mag.max()), mag.over(1), mag.over(3), down, drops, mag.median()}
}

func validatePorts(f files) {
	seen := map[segment]bool{}
	for _, r := range decode(f["admittance"], "Body Held Band Load Magnitude Conductance Geometric") {
		x := segment{r.i("Held"), r["Body"], r["Band"], r["Load"]}
		kit.Assert(!seen[x] &&
			dynamic(x.h) &&
			slices.Contains(fields("pilot plate absolute inferred"), x.basis) &&
			slices.Contains(fields("none free muted"), x.region) &&
			slices.Contains([]int{0, 100, 200, 400, 800, 1000, 1200, 1600, 2000, 3000, 4000}, r.i("Band")), "unknown or duplicate port")
		seen[x] = true
		a, b := r.f("Conductance"), r.f("Geometric")
		kit.Assert(min(a, b) > 0 && max(a, b) <= r.f("Magnitude"), "invalid passive mean")
	}
	kit.Assert(len(seen) == 396, "missing port")
}

func diagnosticSeries(rs rows, name string, isolated bool) curves {
	data := curves{}
	for _, r := range rs {
		p, v := r.pair(), r.i("Speed")
		kit.Assert(valid(p) && v >= 1 && v <= 127 && r.f("Residual") >= 0 && r.f("Residual") < 1e-10, "bad strike")
		if isolated {
			kit.Assert(p.k >= 81 &&
				r["Body"] == name &&
				r.f("LastMS") > 0 &&
				r.f("LastMS") <= 1000 &&
				r.f("ForceH1DB") <= 1e-8 &&
				r.f("Transferred") > 0 &&
				r.f("Transferred") <= 1, "invalid contact")
		} else {
			kit.Assert(r["Trial"] == name && r.f("Input") > 0, "bad energy audit")
			r["RawReaction"] = str(r.f("Reaction") + 10*math.Log10(r.f("Input")))
		}
		if data[p] == nil {
			data[p] = make(rows, 127)
		}
		kit.Assert(data[p][v-1] == nil, "duplicate speed")
		data[p][v-1] = r
	}
	kit.Assert(len(rs) == 127*(72-54*flag(isolated)), "incomplete sweep")
	return data
}

func diagnosticFiles(src string) (files, []string) {
	f := raw(src, "admittance")
	validatePorts(f)
	conditions := fields("fixed plate")
	for _, body := range fields("wire-fixed wire-plate inferred") {
		for _, suffix := range []string{"", "-plain", "-smooth", "-repair", "-retry", "-fine", "-valley"} {
			if body == "wire-plate" && (suffix == "-fine" || suffix == "-valley") {
				continue
			}
			conditions = append(conditions, body+suffix)
		}
	}
	conditions = append(conditions, "inferred-simplex")
	steps := newTable("Body Key Held " + stepCols + " H1Range SoftH1DB MediumH1DB LoudH1DB MaxResidual")
	var logs []string
	keyboards := fields("start transfer long balance level")
	for _, name := range conditions {
		k := "touch-" + name
		f[k] = load(src, k)
		data := diagnosticSeries(decode(f[k], "Body Key Held Speed LastMS ForceH1DB ReactionH1DB Transferred Residual"), name, true)
		var peaks samples
		one, three := 0, 0
		for _, p := range pairs {
			if p.k < 81 {
				continue
			}
			rs := data[p]
			x := rs.col("ReactionH1DB")
			m := stepMetrics(x)
			peaks = append(peaks, m[1].(float64))
			one += m[3].(int)
			three += m[4].(int)
			args := append([]any{name, p.k, p.h}, m...)
			steps.add(append(args, x[15:].max()-x[15:].min(), x[31], x[79], x[126], rs.col("Residual").max())...)
		}
		logs = append(logs, fmt.Sprintf("%s median max %s max %s over 1/3 dB %d %d", name, str(round(peaks.median(), 3)), str(round(peaks.max(), 3)), one, three))
	}
	output := newTable("Trial Key Held Channel " + stepCols + " MaxResidual")
	for _, name := range keyboards {
		k := "keyboard-" + name
		f[k] = load(src, k)
		data := diagnosticSeries(decode(f[k], attackHeader), name, false)
		for _, p := range pairs {
			rs := data[p]
			for i := 1; i < len(rs); i++ {
				kit.Assert(rs[i-1].f("Input") < rs[i].f("Input"), "nonmonotone launch")
			}
			for _, ch := range fields("Reaction Fundamental Wide RawReaction") {
				args := append([]any{name, p.k, p.h, ch}, stepMetrics(rs.col(ch))...)
				output.add(append(args, rs.col("Residual").max())...)
			}
		}
	}
	f["steps"] = steps.bytes()
	f["output"] = output.bytes()
	count := len(steps) - 1
	return f, append([]string{fmt.Sprintf("%d connected attacks", 127*len(pairs)*len(keyboards)), fmt.Sprintf("%d isolated strikes, %d curves", 127*count, count)}, logs...)
}

func diagnostics(args []string) {
	kit.Assert(len(args) == 1 || len(args) == 3, "expected archive [--export-from directory]")
	if len(args) == 3 {
		if args[0] == "--export-from" {
			args = []string{args[2], args[0], args[1]}
		}
		kit.Assert(args[1] == "--export-from", "expected --export-from")
		f, _ := diagnosticFiles(args[2])
		emptyDir(args[0])
		f.save(args[0])
	}
	f, logs := diagnosticFiles(args[0])
	// Log10 differs slightly between libm and Go. Limit tolerance to the
	// four derived dB columns while checking the original bytes against SHA256SUMS.
	const header = "Trial Key Held Channel " + stepCols + " MaxResidual"
	saved := load(args[0], "output")
	actual, expected := decode(saved, header), decode(f["output"], header)
	kit.Assert(len(actual) == len(expected), "missing output")
	for i, r := range expected {
		for k, v := range r {
			if r["Channel"] == "RawReaction" && slices.Contains(fields("Below16Max MaxStep MaxDown MedianStep"), k) {
				kit.Assert(abs(actual[i].f(k)-r.f(k)) <= 5e-14, "changed reaction")
			} else {
				kit.Assert(actual[i][k] == v, "changed output")
			}
		}
	}
	f["output"] = saved
	f.verify(args[0])
	for _, line := range logs {
		fmt.Println(line)
	}
}

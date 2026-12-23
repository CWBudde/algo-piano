package calreport

import (
	"math"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const (
	heightsSearch   = "Arm Key Held Stream Stage Chain Start Exponent Tried Accepted Objective Violation Passes Bounds"
	heightsSettings = "Arm Key Held Stream Exponent Objective Violation Level32 Level80 Level127 Peak Drop Strings"
	heightsScores   = "Arm Key Held Stream Velocity Score Attack Upper SourceLateDB ModelLateDB Speed Samples Residual Error"
	heightsCurves   = "Arm Key Held Stream Velocity Frame H1 H2"
	heightsApart    = "Key Streams Splits Keys"
)

var heightsKeys = []int{64, 67, 70, 73}
var heightsSplits = []int{80, 127}
var heightsArms = []string{"even", "free", "own", "other"}

// heightsPoint is one frozen fit. Held is the command it never heard.
type heightsPoint struct {
	arm               string
	key, held, stream int
}

func (r row) heights() heightsPoint {
	return heightsPoint{r["Arm"], r.i("Key"), r.i("Held"), r.i("Stream")}
}

type heightsCheck struct {
	setting row
	score   map[int]row
	h1      map[int]samples
}

// heightsWinners walks the ledger. Selection only sees training values.
func heightsWinners(search rows) map[heightsPoint]row {
	const starts, exponents, finals = 28, 7, 3
	const size = starts + exponents + finals
	less := func(a, b row) bool {
		if a["Passes"] != b["Passes"] {
			return a["Passes"] == "1"
		}
		return a.f("Objective")+20*a.f("Violation") < b.f("Objective")+20*b.f("Violation")
	}
	best := map[heightsPoint]row{}
	kit.Assert(len(search) == 96*size, "heights coverage")
	for i := 0; i < len(search); i += size {
		rs := search[i : i+size]
		p := rs[0].heights()
		kit.Assert(best[p] == nil && slices.Contains(heightsArms, p.arm) && slices.Contains(heightsKeys, p.key) && slices.Contains(heightsSplits, p.held) && p.stream >= 0 && p.stream < 3, "heights coverage")
		order := slices.Clone(rs[starts : starts+exponents])
		slices.SortStableFunc(order, func(a, b row) int { return flag(less(b, a)) - flag(less(a, b)) })
		for j, r := range rs {
			stage, chain, from := 1, j, row(nil)
			switch {
			case j >= starts+exponents:
				stage, chain = 3, j-starts-exponents
				from = order[chain]
			case j >= starts:
				stage, chain = 2, j-starts
				from = rs[chain]
				for s := chain; s < starts; s += exponents {
					if less(rs[s], from) {
						from = rs[s]
					}
				}
			}
			kit.Assert(r.heights() == p && r.i("Stage") == stage && r.i("Chain") == chain && r.i("Tried") > 0 && r.f("Violation") >= 0, "heights order")
			kit.Assert(r["Passes"] == "0" || r.f("Violation") <= omitTol, "heights tolerance")
			if from == nil {
				kit.Assert(r.f("Exponent") == 1.5+.5*float64(chain%exponents) && r.i("Start") == chain/exponents, "heights starts")
			} else {
				kit.Assert(r["Start"] == from["Start"] && r["Exponent"] == from["Exponent"] && !less(from, r), "heights handover")
			}
			if stage == 3 && (best[p] == nil || less(r, best[p])) {
				best[p] = r
			}
		}
	}
	return best
}

// heightsTest compares arm a with b by both conditions of the rule. The
// values are means over keys and splits per stream, and over splits and
// streams per key.
func heightsTest(value func(arm string, key, held, stream int) float64, a, b string) (diff samples, spread float64, wins int, passes bool) {
	pool := func(arm string, stream int) float64 {
		var v samples
		for _, key := range heightsKeys {
			for _, held := range heightsSplits {
				v = append(v, value(arm, key, held, stream))
			}
		}
		return v.mean()
	}
	var x, y samples
	for stream := range 3 {
		x, y = append(x, pool(a, stream)), append(y, pool(b, stream))
		diff = append(diff, x[stream]-y[stream])
	}
	spread = max(x.max()-x.min(), y.max()-y.min())
	for _, key := range heightsKeys {
		var d samples
		for _, held := range heightsSplits {
			for stream := range 3 {
				d = append(d, value(a, key, held, stream)-value(b, key, held, stream))
			}
		}
		wins += flag(d.mean() < 0)
	}
	return diff, spread, wins, diff.max() < -spread && wins >= 3
}

func heights(src string) files {
	f := raw(src, "search settings scores curves apart")
	winners := heightsWinners(decode(f["search"], heightsSearch))
	data := map[heightsPoint]*heightsCheck{}
	var order []heightsPoint
	for _, r := range read(src, "settings", heightsSettings) {
		p := r.heights()
		kit.Assert(data[p] == nil && (p.arm == "existing" || winners[p] != nil), "heights setting")
		data[p] = &heightsCheck{r, map[int]row{}, map[int]samples{}}
		order = append(order, p)
	}
	kit.Assert(len(order) == 8+96, "heights settings")
	scores, curves := read(src, "scores", heightsScores), read(src, "curves", heightsCurves)
	i := 0
	for _, p := range order {
		for _, v := range dynamics {
			// The donor of own has heard the omitted strike.
			if p.arm == "own" && v == p.held {
				continue
			}
			kit.Assert(i < len(scores) && len(curves) >= 22*(i+1), "heights strikes")
			r := scores[i]
			kit.Assert(r.heights() == p && r.i("Velocity") == v, "heights strike")
			kit.Assert(r.f("Residual") >= 0 && r.f("Residual") < 1e-10 && r.f("Error") >= 0 && r.f("Error") < 1e-8 && r.i("Samples") > 0 && r.i("Samples") <= 1152, "heights replay")
			data[p].score[v] = r
			for j, c := range curves[22*i : 22*(i+1)] {
				kit.Assert(c.heights() == p && c.i("Velocity") == v && c.i("Frame") == j, "heights frame")
				if j >= 5 {
					data[p].h1[v] = append(data[p].h1[v], c.f("H1"))
				}
			}
			i++
		}
	}
	kit.Assert(i == len(scores) && 22*i == len(curves), "heights strikes")

	trained := func(c *heightsCheck, held int) float64 {
		var v samples
		for _, d := range dynamics {
			if d != held {
				v = append(v, c.score[d].f("Score"))
			}
		}
		return v.mean()
	}
	result := newTable("Arm Key Held Stream Exponent Start Hammer Strings Violation Peak Drop Passes Trained Omitted Soft OmittedH1 OmittedLate")
	for _, p := range order {
		c := data[p]
		level := samples{c.setting.f("Level32"), c.setting.f("Level80"), c.setting.f("Level127")}
		excess, objective := max(0, level.max()-level.min()-2), trained(c, p.held)
		kit.Assert(abs(excess-c.setting.f("Violation")) < 1e-9 && abs(objective-c.setting.f("Objective")) < 1e-9, "heights objective")
		passes := excess <= omitTol && c.setting.f("Peak") <= refitPeak && c.setting.f("Drop") <= refitDrop
		win := row{"Start": "0", "Bounds": ""}
		if p.arm != "existing" {
			win = winners[p]
			kit.Assert(win["Exponent"] == c.setting["Exponent"] && abs(win.f("Objective")-objective) < 1e-9 && abs(win.f("Violation")-excess) < 1e-9 && (win["Passes"] == "1") == passes, "heights selection")
		}
		omitted, h1, late := any(""), any(""), any("")
		if r := c.score[p.held]; r != nil {
			omitted, h1, late = r.f("Score"), c.h1[p.held].rms(), r.f("ModelLateDB")-r.f("SourceLateDB")
		}
		result.add(p.arm, p.key, p.held, p.stream, c.setting.f("Exponent"), win.i("Start"), win["Bounds"], c.setting["Strings"], excess, c.setting.f("Peak"), c.setting.f("Drop"), flag(passes),
			objective, omitted, c.score[32].f("Score"), h1, late)
	}
	f["result"] = result.bytes()

	omitted := func(arm string, key, held, stream int) float64 {
		return data[heightsPoint{arm, key, held, stream}].score[held].f("Score")
	}
	heard := func(arm string, key, held, stream int) float64 {
		return trained(data[heightsPoint{arm, key, held, stream}], held)
	}
	mean := func(value func(string, int, int, int) float64, arm string, key, held, stream int) any {
		var v samples
		for _, k := range heightsKeys {
			for _, h := range heightsSplits {
				if (key == 0 || k == key) && (held == 0 || h == held) {
					if arm == "existing" {
						v = append(v, value(arm, k, h, 0))
					} else {
						v = append(v, value(arm, k, h, stream))
					}
				}
			}
		}
		return v.mean()
	}
	// Key and Held of 0 pool all of them. Those rows decide.
	predict := newTable("Key Held Stream Existing Even Free Other")
	train := newTable("Key Held Stream Existing Even Free Own Other")
	for _, key := range append([]int{0}, heightsKeys...) {
		for _, held := range append([]int{0}, heightsSplits...) {
			for s := range 3 {
				predict.add(key, held, s, mean(omitted, "existing", key, held, s), mean(omitted, "even", key, held, s), mean(omitted, "free", key, held, s), mean(omitted, "other", key, held, s))
				train.add(key, held, s, mean(heard, "existing", key, held, s), mean(heard, "even", key, held, s), mean(heard, "free", key, held, s), mean(heard, "own", key, held, s), mean(heard, "other", key, held, s))
			}
		}
	}
	f["predict"], f["train"] = predict.bytes(), train.bytes()

	for i, r := range read(src, "apart", heightsApart) {
		kit.Assert(i < 4 && r.i("Key") == heightsKeys[i], "heights apart")
		for _, n := range []string{"Streams", "Splits", "Keys"} {
			kit.Assert(r.f(n) >= 0 && r.f(n) <= 1 && !math.IsNaN(r.f(n)), "heights apart")
		}
	}

	verdict := newTable("Test Stream0 Stream1 Stream2 Spread Keys Passes Decision")
	diff, spread, wins, predicts := heightsTest(omitted, "free", "even")
	decision := "even"
	if predicts {
		decision = "keep"
	}
	verdict.add("prediction", diff, spread, wins, flag(predicts), decision)
	diff, spread, wins, own := heightsTest(heard, "own", "other")
	verdict.add("identity", diff, spread, wins, flag(own), "")
	f["verdict"] = verdict.bytes()
	return f
}

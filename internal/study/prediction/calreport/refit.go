package calreport

import (
	"math"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const (
	refitClose    = .01
	refitDrop     = .05
	refitPeak     = 2.85
	refitSearch   = "Arm Goal Key Held Stream Stage Chain Start Exponent Tried Accepted Objective Violation Passes Bounds"
	refitSettings = "Arm Goal Key Held Stream Exponent Objective Violation Limit Peak Drop Strings"
	refitScores   = "Arm Goal Key Held Stream Velocity Level Efficiency Score Attack Upper Speed Samples SourceFirstDB SourceLateDB ModelLateDB Residual Error"
	refitCurves   = "Arm Goal Key Held Stream Velocity Frame H1 H2"
	refitLocal    = "Goal Key Parameter Streams Splits"
)

var refitKeys = []int{76, 81, 84, 88}
var refitSplits = []int{0, 32, 80, 127}
var refitGoals = []string{"limits", "distance"}

// refitPoint is one frozen fit. Held is 0 if it heard all three dynamics.
type refitPoint struct {
	arm, goal         string
	key, held, stream int
}

func (r row) refit() refitPoint {
	return refitPoint{r["Arm"], r["Goal"], r.i("Key"), r.i("Held"), r.i("Stream")}
}

type refitCheck struct {
	contrastSplit
	setting row
}

// limits repeats objective and limits from the direct solves. The level of
// an omitted strike is compared with the existing fit, never the recording.
func (c *refitCheck) limits(p refitPoint, base *refitCheck) (objective, level, score, h1 float64) {
	var d, dist samples
	var sum, n float64
	for l, v := range dynamics {
		a, b := c.score[l], base.score[l]
		d = append(d, a.f("Efficiency")-b.f("Level"))
		if v == p.held {
			continue
		}
		n++
		dist = append(dist, a.f("Score"))
		both := square(append(slices.Clone(c.h1[l]), c.h2[l]...).rms())
		sum += .5*both + .5*square(c.h2[l][0]-c.h1[l][0])
		for _, name := range []string{"Score", "Upper", "Attack"} {
			score += 100 * max(0, a.f(name)-b.f(name)-.005)
		}
	}
	level = max(0, d.max()-d.min()-2)
	if p.goal == "distance" {
		return dist.mean(), level, 0, 0
	}
	return math.Sqrt(sum / n), level, score, max(0, c.tail(p.held)-c.setting.f("Limit"))
}

func (c *refitCheck) smooth() bool {
	return c.setting.f("Peak") <= refitPeak && c.setting.f("Drop") <= refitDrop
}

// refitWinners walks the ledger. Selection only sees training values.
func refitWinners(search rows) map[refitPoint]row {
	const starts, exponents, finals = 28, 7, 3
	const size = starts + exponents + finals
	less := func(a, b row) bool {
		if a["Passes"] != b["Passes"] {
			return a["Passes"] == "1"
		}
		return a.f("Objective")+20*a.f("Violation") < b.f("Objective")+20*b.f("Violation")
	}
	best := map[refitPoint]row{}
	kit.Assert(len(search) == 192*size, "refit coverage")
	for i := 0; i < len(search); i += size {
		rs := search[i : i+size]
		p := rs[0].refit()
		kit.Assert(best[p] == nil && (p.arm == "even" || p.arm == "free") && slices.Contains(refitGoals, p.goal) && slices.Contains(refitKeys, p.key) && slices.Contains(refitSplits, p.held) && p.stream >= 0 && p.stream < 3, "refit coverage")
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
			kit.Assert(r.refit() == p && r.i("Stage") == stage && r.i("Chain") == chain && r.i("Tried") > 0 && r.f("Violation") >= 0, "refit order")
			kit.Assert(r["Passes"] == "0" || r.f("Violation") <= omitTol, "refit tolerance")
			if from == nil {
				kit.Assert(r.f("Exponent") == 1.5+.5*float64(chain%exponents) && r.i("Start") == chain/exponents, "refit starts")
			} else {
				kit.Assert(r["Start"] == from["Start"] && r["Exponent"] == from["Exponent"] && !less(from, r), "refit handover")
			}
			if stage == 3 && (best[p] == nil || less(r, best[p])) {
				best[p] = r
			}
		}
	}
	return best
}

// refitPool collects the omitted strikes of one arm and stream.
type refitPool struct{ score, h1, late samples }

func (q *refitPool) add(c *refitCheck, l int) {
	r := c.score[l]
	q.score = append(q.score, r.f("Score"))
	q.h1 = append(q.h1, c.h1[l][5:]...)
	q.late = append(q.late, r.f("ModelLateDB")-r.f("SourceLateDB"))
}

func refit(src string) files {
	f := raw(src, "search settings scores curves regulation")
	winners := refitWinners(decode(f["search"], refitSearch))
	data := map[refitPoint]*refitCheck{}
	var order []refitPoint
	for _, r := range read(src, "settings", refitSettings) {
		p := r.refit()
		kit.Assert(data[p] == nil, "refit setting")
		data[p] = &refitCheck{setting: r}
		order = append(order, p)
	}
	kit.Assert(len(order) == 16+192, "refit settings")
	scores, curves := read(src, "scores", refitScores), read(src, "curves", refitCurves)
	kit.Assert(len(scores) == 3*len(order) && len(curves) == 22*len(scores), "refit strikes")
	for i, r := range scores {
		p := order[i/3]
		kit.Assert(r.refit() == p && r.i("Velocity") == dynamics[i%3], "refit strike")
		kit.Assert(r.f("Residual") >= 0 && r.f("Residual") < 1e-10 && r.f("Error") >= 0 && r.f("Error") < 1e-8 && r.i("Samples") > 0 && r.i("Samples") <= 1152, "refit replay")
		data[p].score[i%3] = r
	}
	for i, r := range curves {
		p, l := order[i/66], i/22%3
		kit.Assert(r.refit() == p && r.i("Velocity") == dynamics[l] && r.i("Frame") == i%22, "refit frame")
		c := data[p]
		c.h1[l], c.h2[l] = append(c.h1[l], r.f("H1")), append(c.h2[l], r.f("H2"))
	}
	existing := func(key, held int) *refitCheck { return data[refitPoint{"existing", "limits", key, held, 0}] }

	result := newTable("Arm Goal Key Held Stream Exponent Start Hammer Strings Objective Violation LevelExcess ScoreExcess H1Excess Peak Drop Passes Score Score32 Score80 Score127 LateH1 LateH2 Late32 Late80 Late127")
	for _, p := range order {
		c := data[p]
		objective, level, score, h1 := c.limits(p, existing(p.key, p.held))
		excess := level + score + h1
		kit.Assert(abs(excess-c.setting.f("Violation")) < 1e-6*(1+excess), "refit limits")
		kit.Assert(abs(objective-c.setting.f("Objective")) < 1e-7*(1+objective), "refit objective")
		win := row{"Start": "0", "Bounds": ""}
		passes := excess <= omitTol && c.smooth()
		if p.arm != "existing" {
			win = winners[p]
			kit.Assert(win != nil && win["Exponent"] == c.setting["Exponent"] && abs(win.f("Objective")-objective) < 1e-7*(1+objective) && abs(win.f("Violation")-excess) < 1e-6*(1+excess) && (win["Passes"] == "1") == passes, "refit selection")
		}
		var h1s, h2s samples
		for l := range dynamics {
			h1s, h2s = append(h1s, c.h1[l][5:]...), append(h2s, c.h2[l][5:]...)
		}
		var q refitPool
		for l := range dynamics {
			q.add(c, l)
		}
		result.add(p.arm, p.goal, p.key, p.held, p.stream, c.setting.f("Exponent"), win.i("Start"), win["Bounds"], c.setting["Strings"], objective, excess, level, score, h1, c.setting.f("Peak"), c.setting.f("Drop"), flag(passes),
			q.score.mean(), q.score, h1s.rms(), h2s.rms(), q.late)
	}
	f["result"] = result.bytes()

	// First part of the rule: trained on all three dynamics.
	fit := newTable("Goal Key Stream Existing Even Free DScore Close")
	dispensable := true
	for _, goal := range refitGoals {
		for _, key := range refitKeys {
			for stream := range 3 {
				mean := func(c *refitCheck) float64 {
					return samples{c.score[0].f("Score"), c.score[1].f("Score"), c.score[2].f("Score")}.mean()
				}
				even, free := mean(data[refitPoint{"even", goal, key, 0, stream}]), mean(data[refitPoint{"free", goal, key, 0, stream}])
				near := even-free <= refitClose
				dispensable = dispensable && near
				fit.add(goal, key, stream, mean(existing(key, 0)), even, free, even-free, near)
			}
		}
	}
	f["fit"] = fit.bytes()

	// Second part: every strike that a fit did not hear. Key and Held of 0
	// pool all of them. Only the pooled row of the limits goal decides.
	predict := newTable("Goal Key Held Stream Existing Even Free DScore Spread DH1 DLate Better")
	describes := true
	for _, goal := range refitGoals {
		for _, key := range append([]int{0}, refitKeys...) {
			for _, held := range refitSplits {
				var pools [3][3]refitPool // existing, even, free
				var old, even, free samples
				for stream := range 3 {
					for _, k := range refitKeys {
						for l, v := range dynamics {
							if key != 0 && k != key || held != 0 && v != held {
								continue
							}
							pools[0][stream].add(existing(k, v), l)
							pools[1][stream].add(data[refitPoint{"even", goal, k, v, stream}], l)
							pools[2][stream].add(data[refitPoint{"free", goal, k, v, stream}], l)
						}
					}
					old = append(old, pools[0][stream].score.mean())
					even, free = append(even, pools[1][stream].score.mean()), append(free, pools[2][stream].score.mean())
				}
				spread := max(even.max()-even.min(), free.max()-free.min())
				for stream := range 3 {
					a, b := &pools[2][stream], &pools[1][stream]
					d, h1, late := free[stream]-even[stream], a.h1.rms()-b.h1.rms(), a.late.rms()-b.late.rms()
					better := d < -spread && h1 <= lawMargin && late < 0
					if goal == "limits" && key == 0 && held == 0 {
						describes = describes && better
					}
					predict.add(goal, key, held, stream, old[stream], even[stream], free[stream], d, spread, h1, late, better)
				}
			}
		}
	}
	f["predict"] = predict.bytes()

	local := read(src, "regulation", refitLocal)
	kit.Assert(len(local) == 2*4*4, "refit regulation")
	for i, r := range local {
		kit.Assert(r["Goal"] == refitGoals[i/16] && r.i("Key") == refitKeys[i/4%4] && r["Parameter"] == []string{"left", "right", "side", "middle"}[i%4], "refit regulation")
		for _, n := range []string{"Streams", "Splits"} {
			kit.Assert(r.f(n) >= 0 && r.f(n) <= 1, "refit regulation")
		}
	}

	decision := "unproven"
	if dispensable {
		decision = "drop"
	} else if describes {
		decision = "keep"
	}
	verdict := newTable("Dispensable Describes Decision")
	verdict.add(dispensable, describes, decision)
	f["verdict"] = verdict.bytes()
	return f
}

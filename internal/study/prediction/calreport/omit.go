package calreport

import (
	"math"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const (
	omitUseful   = .02
	omitTol      = .01
	omitSearch   = "Arm Key Stream Stage Chain Start Exponent Tried Accepted Objective Violation Passes Bounds"
	omitSettings = "Set Fold Key Stream Exponent Objective Violation Limit Peak Rise"
	omitScores   = "Set Fold Key Stream Velocity Level Efficiency Score Attack Upper Speed Samples SourceFirstDB SourceLateDB ModelLateDB Residual Error"
	omitCurves   = "Set Fold Key Stream Velocity Frame H1 H2"
)

// omitPoint is one key of one frozen hammer. Fold is the omitted key.
type omitPoint struct {
	set               string
	fold, key, stream int
}

func (r row) omit() omitPoint { return omitPoint{r["Set"], r.i("Fold"), r.i("Key"), r.i("Stream")} }

type omitCheck struct {
	contrastSplit
	setting row
}

// omitLimits repeats the limits on three strikes. Each key has one free
// level offset, so its dynamics may span 2 dB after removing the change in
// impact speed. The middle of the span is the offset.
func (c *omitCheck) limits(base *omitCheck) (offset, level, score, h1 float64) {
	var d samples
	for l := range dynamics {
		a, b := c.score[l], base.score[l]
		d = append(d, a.f("Efficiency")-b.f("Level"))
		for _, n := range []string{"Score", "Upper", "Attack"} {
			score += 100 * max(0, a.f(n)-b.f(n)-.005)
		}
	}
	return (d.max() + d.min()) / 2, max(0, d.max()-d.min()-2), score, max(0, c.tail(0)-c.setting.f("Limit"))
}

func (c *omitCheck) error() float64 {
	var sum float64
	for l := range dynamics {
		both := square(append(slices.Clone(c.h1[l]), c.h2[l]...).rms())
		sum += (.5*both + .5*square(c.h2[l][0]-c.h1[l][0])) / 3
	}
	return math.Sqrt(sum)
}

func (c *omitCheck) smooth() bool {
	return c.setting.f("Peak") <= 2.85 && abs(c.setting.f("Rise")) <= 1.5
}

func (c *omitCheck) mean(name string) float64 {
	var v samples
	for _, r := range c.score {
		v = append(v, r.f(name))
	}
	return v.mean()
}

func (c *omitCheck) late() (v samples) {
	for _, r := range c.score {
		v = append(v, r.f("ModelLateDB")-r.f("SourceLateDB"))
	}
	return v
}

type omitRunID struct {
	arm         string
	key, stream int
}

// omitWinners walks the ledger. Chains that pass every check rank first.
func omitWinners(search rows) map[omitRunID]row {
	const starts, exponents, finals = 28, 7, 3
	less := func(a, b row) bool {
		if a["Passes"] != b["Passes"] {
			return a["Passes"] == "1"
		}
		return a.f("Objective")+20*a.f("Violation") < b.f("Objective")+20*b.f("Violation")
	}
	best := map[omitRunID]row{}
	kit.Assert(len(search) == 24*(starts+exponents+finals), "omit coverage")
	for i := 0; i < len(search); i += starts + exponents + finals {
		rs := search[i : i+starts+exponents+finals]
		p := omitRunID{rs[0]["Arm"], rs[0].i("Key"), rs[0].i("Stream")}
		kit.Assert(best[p] == nil && slices.Contains([]string{"law", "own", "plain"}, p.arm), "omit coverage")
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
			kit.Assert(r["Arm"] == p.arm && r.i("Key") == p.key && r.i("Stream") == p.stream && r.i("Stage") == stage && r.i("Chain") == chain && r.i("Tried") > 0 && r.f("Violation") >= 0, "omit order")
			kit.Assert(r["Passes"] == "0" || r.f("Violation") <= omitTol, "omit tolerance")
			if from == nil {
				kit.Assert(r.f("Exponent") == 1.5+.5*float64(chain%exponents) && r.i("Start") == chain/exponents, "omit starts")
			} else {
				kit.Assert(r["Start"] == from["Start"] && r["Exponent"] == from["Exponent"] && !less(from, r), "omit handover")
			}
			if stage == 3 && (best[p] == nil || less(r, best[p])) {
				best[p] = r
			}
		}
	}
	return best
}

func omit(src string) files {
	f := raw(src, "search settings scores curves")
	winners := omitWinners(decode(f["search"], omitSearch))
	data := map[omitPoint]*omitCheck{}
	var order []omitPoint
	for _, r := range read(src, "settings", omitSettings) {
		p := r.omit()
		kit.Assert(data[p] == nil, "omit setting")
		data[p] = &omitCheck{setting: r}
		order = append(order, p)
	}
	// Five references, 12 own and 6 plain fits, 21 training and 12 predicted keys.
	kit.Assert(len(order) == 56, "omit settings")
	scores, curves := read(src, "scores", omitScores), read(src, "curves", omitCurves)
	kit.Assert(len(scores) == 3*len(order) && len(curves) == 22*len(scores), "omit strikes")
	for i, r := range scores {
		p := order[i/3]
		kit.Assert(r.omit() == p && r.i("Velocity") == dynamics[i%3], "omit strike")
		kit.Assert(r.f("Residual") >= 0 && r.f("Residual") < 1e-10 && r.f("Error") >= 0 && r.f("Error") < 1e-8 && r.i("Samples") > 0 && r.i("Samples") <= 1152, "omit replay")
		data[p].score[i%3] = r
	}
	for i, r := range curves {
		p, l := order[i/66], i/22%3
		kit.Assert(r.omit() == p && r.i("Velocity") == dynamics[l] && r.i("Frame") == i%22, "omit frame")
		c := data[p]
		c.h1[l], c.h2[l] = append(c.h1[l], r.f("H1")), append(c.h2[l], r.f("H2"))
	}
	reference := func(key int) *omitCheck { return data[omitPoint{"reference", key, key, 0}] }

	result := newTable("Set Fold Key Stream Exponent Start Bounds Objective Violation Offset LevelExcess ScoreExcess H1Excess Smooth Passes Score Score32 Score80 Score127 LateH1 LateH2 LateRatio Late32 Late80 Late127 Speed32 Speed80 Speed127")
	joint := map[omitRunID]*[2]float64{}
	size := map[omitRunID]float64{}
	for _, p := range order {
		c, base := data[p], reference(p.key)
		offset, level, score, h1 := c.limits(base)
		excess, objective := level+score+h1, c.error()
		kit.Assert(abs(excess-c.setting.f("Violation")) < 1e-6*(1+excess), "omit limits")
		kit.Assert(abs(objective-c.setting.f("Objective")) < 1e-7*(1+objective), "omit objective")
		for l, r := range c.score {
			kit.Assert(abs(r.f("Level")-r.f("Efficiency")-20*math.Log10(r.f("Speed")/base.score[l].f("Speed"))) < 1e-6, "omit speed")
		}
		arm := p.set
		if arm == "train" {
			arm = "law"
		}
		win := row{"Start": "0", "Bounds": ""}
		q := omitRunID{arm, p.fold, p.stream}
		if w := winners[q]; w != nil {
			win = w
			kit.Assert(w["Exponent"] == c.setting["Exponent"], "omit exponent")
			if p.set != "law" {
				if joint[q] == nil {
					joint[q] = new([2]float64)
				}
				joint[q][0] += square(objective)
				joint[q][1] += excess
				size[q]++
				kit.Assert(w["Passes"] == "0" || c.smooth(), "omit sweep")
			}
		}
		var h1s, h2s samples
		for l := range dynamics {
			h1s, h2s = append(h1s, c.h1[l][5:]...), append(h2s, c.h2[l][5:]...)
		}
		late, s := c.late(), c.score
		result.add(p.set, p.fold, p.key, p.stream, c.setting.f("Exponent"), win.i("Start"), win["Bounds"], objective, excess, offset, level, score, h1, flag(c.smooth()), flag(excess <= omitTol && c.smooth()),
			c.mean("Score"), s[0].f("Score"), s[1].f("Score"), s[2].f("Score"), h1s.rms(), h2s.rms(), late.rms(), late[0], late[1], late[2], s[0].f("Speed"), s[1].f("Speed"), s[2].f("Speed"))
	}
	kit.Assert(len(joint) == len(winners), "omit selection")
	for q, v := range joint {
		w := winners[q]
		kit.Assert(abs(w.f("Objective")-math.Sqrt(v[0]/size[q])) < 1e-6 && abs(w.f("Violation")-v[1]) < 1e-6*(1+v[1]), "omit selection")
	}
	f["result"] = result.bytes()

	// The preset rule. Command 80 alone was also unheard by the strings and
	// the acoustic field, but does not enter the rule separately.
	verdict := newTable("Fold Stream Reference Own Plain Neighbour Law DScore Spread DH1 DLate Beats Useful Clean")
	for _, fold := range []int{88, 84} {
		get := func(set string, stream int) *omitCheck { return data[omitPoint{set, fold, fold, stream}] }
		var law, near samples
		for stream := range 3 {
			law, near = append(law, get("law", stream).mean("Score")), append(near, get("neighbour", stream).mean("Score"))
		}
		spread := max(law.max()-law.min(), near.max()-near.min())
		for stream := range 3 {
			a, b := get("law", stream), get("neighbour", stream)
			ref := reference(fold).mean("Score")
			d, h1, late := law[stream]-near[stream], a.tail(0)-b.tail(0), a.late().rms()-b.late().rms()
			beats := d < -spread && h1 <= lawMargin && late < 0
			verdict.add(fold, stream, ref, get("own", stream).mean("Score"), get("plain", stream).mean("Score"), near[stream], law[stream], d, spread, h1, late,
				beats, beats && law[stream] <= ref+omitUseful && a.smooth(), winners[omitRunID{"law", fold, stream}]["Passes"] == "1")
		}
	}
	f["verdict"] = verdict.bytes()
	return f
}

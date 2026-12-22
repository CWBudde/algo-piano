package calreport

import (
	"math"
	"slices"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const (
	lawMargin   = .2
	lawSearch   = "Set Key Stream Held Stage Chain Start Exponent Tried Accepted Objective Violation Bounds"
	lawSettings = "Set Key Stream Held Objective Violation Limit Peak Rise Touch"
	lawScores   = "Set Key Stream Held Velocity Level Efficiency Score Attack Upper Speed Samples SourceFirstDB SourceLateDB ModelLateDB Residual Error"
	lawCurves   = "Set Key Stream Held Velocity Frame H1 H2"
	lawProfile  = "Set Key Stream Held Exponent Start Objective Violation HeldScore HeldH1 HeldLateDB"
)

var lawKeys = []int{81, 84, 88, 93}

// lawPoint is one key of one frozen setting.
type lawPoint struct {
	set               string
	key, stream, held int
}

func (r row) law() lawPoint { return lawPoint{r["Set"], r.i("Key"), r.i("Stream"), r.i("Held")} }

type lawCheck struct {
	contrastSplit
	setting row
}

// violation repeats every limit on the training strikes from the direct
// solves: level in dB, 100 times the distances, late H1 in dB. Level comparisons exclude the change in impact speed.
func (c *lawCheck) violation(base *lawCheck, held int) (level, score, h1 float64) {
	for l, x := range dynamics {
		a, b := c.score[l], base.score[l]
		level += max(0, abs(a.f("Efficiency")-b.f("Level"))-1)
		if x != held {
			for _, n := range []string{"Score", "Upper", "Attack"} {
				score += 100 * max(0, a.f(n)-b.f(n)-.005)
			}
		}
	}
	return level, score, max(0, c.tail(held)-c.setting.f("Limit"))
}

// lawWinners walks the ledger. Selection only sees training values.
func lawWinners(search rows) map[lawPoint]row {
	const starts, exponents, finals = 28, 7, 3
	best := map[lawPoint]row{}
	value := func(r row) float64 { return r.f("Objective") + 20*r.f("Violation") }
	kit.Assert(len(search) == 45*(starts+exponents+finals), "law coverage")
	for i := 0; i < len(search); i += starts + exponents + finals {
		rs := search[i : i+starts+exponents+finals]
		p := rs[0].law()
		kit.Assert(best[p] == nil && (p.set == "shared") == (p.key == 0), "law coverage")
		for j, r := range rs {
			stage, chain := 1, j
			switch {
			case j >= starts+exponents:
				stage, chain = 3, j-starts-exponents
			case j >= starts:
				stage, chain = 2, j-starts
			}
			kit.Assert(r.law() == p && r.i("Stage") == stage && r.i("Chain") == chain && r.i("Tried") > 0 && r.i("Accepted") >= 0 && r.f("Objective") > 0 && r.f("Violation") >= 0, "law order")
			switch stage {
			case 1:
				kit.Assert(r.f("Exponent") == 1.5+.5*float64(chain%exponents) && r.i("Start") == chain/exponents, "law starts")
			case 2:
				from := rs[chain]
				for s := chain; s < starts; s += exponents {
					if value(rs[s]) < value(from) {
						from = rs[s]
					}
				}
				kit.Assert(r["Start"] == from["Start"] && r["Exponent"] == from["Exponent"] && value(r) <= value(from), "law handover")
			}
			if stage == 3 && (best[p] == nil || value(r) < value(best[p])) {
				best[p] = r
			}
		}
		// The three final chains continue the three best exponents.
		order := slices.Clone(rs[starts : starts+exponents])
		slices.SortStableFunc(order, func(a, b row) int {
			if value(a) < value(b) {
				return -1
			}
			return flag(value(a) > value(b))
		})
		for j, r := range rs[starts+exponents:] {
			kit.Assert(r["Exponent"] == order[j]["Exponent"] && r["Start"] == order[j]["Start"] && value(r) <= value(order[j]), "law handover")
		}
	}
	return best
}

func lawSettingsOf(src string) ([]lawPoint, map[lawPoint]*lawCheck) {
	out := map[lawPoint]*lawCheck{}
	var order []lawPoint
	for _, r := range read(src, "settings", lawSettings) {
		p := r.law()
		kit.Assert(out[p] == nil && slices.Contains(lawKeys, p.key), "law setting")
		out[p] = &lawCheck{setting: r}
		order = append(order, p)
	}
	// Reference and contact, then three streams of both arms.
	kit.Assert(len(order) == 3*(5+3*8), "law settings")
	scores := read(src, "scores", lawScores)
	curves := read(src, "curves", lawCurves)
	kit.Assert(len(scores) == 3*len(order) && len(curves) == 22*len(scores), "law strikes")
	for i, r := range scores {
		p, l := order[i/3], i%3
		kit.Assert(r.law() == p && r.i("Velocity") == dynamics[l], "law strike")
		kit.Assert(r.f("Residual") >= 0 && r.f("Residual") < 1e-10 && r.f("Error") >= 0 && r.f("Error") < 1e-8 && r.i("Samples") > 0 && r.i("Samples") <= 1152, "law replay")
		out[p].score[l] = r
	}
	for p, c := range out {
		for l, r := range c.score {
			base := out[lawBase(p)].score[l]
			kit.Assert(abs(r.f("Level")-r.f("Efficiency")-20*math.Log10(r.f("Speed")/base.f("Speed"))) < 1e-6, "law speed")
		}
	}
	for i, r := range curves {
		p, l := order[i/66], i/22%3
		kit.Assert(r.law() == p && r.i("Velocity") == dynamics[l] && r.i("Frame") == i%22, "law frame")
		c := out[p]
		c.h1[l], c.h2[l] = append(c.h1[l], r.f("H1")), append(c.h2[l], r.f("H2"))
	}
	return order, out
}

// The limits refer to the fit from which the acoustic field was calibrated.
func lawBase(p lawPoint) lawPoint {
	if p.key == 84 {
		return lawPoint{"contact", 84, 0, p.held}
	}
	return lawPoint{"reference", p.key, 0, p.held}
}

// lawPool collects omitted strikes before taking one mean or RMS.
type lawPool struct {
	score, h1, h2, first, late, excess samples
	limits                             int
}

func (l *lawPool) add(c *lawCheck, held int, ok bool) {
	i := slices.Index(dynamics, held)
	l.score = append(l.score, c.score[i].f("Score"))
	l.h1 = append(l.h1, c.h1[i][5:]...)
	l.h2 = append(l.h2, c.h2[i][5:]...)
	l.first = append(l.first, c.h2[i][0]-c.h1[i][0])
	l.late = append(l.late, c.score[i].f("ModelLateDB")-c.score[i].f("SourceLateDB"))
	l.excess = append(l.excess, c.setting.f("Violation"))
	l.limits += flag(!ok)
}

func hammerLaw(src string) files {
	f := raw(src, "search settings scores curves profile")
	winners := lawWinners(decode(f["search"], lawSearch))
	order, data := lawSettingsOf(src)
	result := newTable("Set Key Stream Held Exponent Start Bounds Objective TrainH1 Limit Violation LevelExcess ScoreExcess H1Excess Smooth HeldScore HeldH1 HeldH2 HeldFirst HeldLate Speed32 Speed80 Speed127")
	type id struct {
		set          string
		stream, held int
	}
	pools := map[id]*lawPool{}
	shared := map[lawPoint]*[2]float64{}
	for _, p := range order {
		c := data[p]
		level, score, h1 := c.violation(data[lawBase(p)], p.held)
		excess := level + score + h1
		objective := c.objective(p.held, true)
		kit.Assert(abs(excess-c.setting.f("Violation")) < 1e-6*(1+excess), "law limits")
		kit.Assert(abs(objective-c.setting.f("Objective")) < 1e-7*(1+objective), "law objective")
		smooth := c.setting.f("Peak") <= 2.85 && abs(c.setting.f("Rise")) <= 1.5
		win := row{"Exponent": "0", "Start": "0", "Bounds": ""}
		switch p.set {
		case "shared":
			q := lawPoint{p.set, 0, p.stream, p.held}
			win = winners[q]
			if shared[q] == nil {
				shared[q] = new([2]float64)
			}
			shared[q][0] += square(objective) / 4
			shared[q][1] += excess
		case "separate":
			win = winners[p]
			kit.Assert(abs(win.f("Objective")-objective) < 1e-7*(1+objective) && abs(win.f("Violation")-excess) < 1e-6*(1+excess), "law selection")
			// The search ran the velocity sweep only at exactly zero violation.
			// A chain a hair outside a limit skipped it, so report the sweep.
			kit.Assert(win["Violation"] != "0" || smooth || win["Accepted"] == "0", "law sweep")
		}
		i := slices.Index(dynamics, p.held)
		s := c.score
		late := s[i].f("ModelLateDB") - s[i].f("SourceLateDB")
		result.add(p.set, p.key, p.stream, p.held, win.f("Exponent"), win.i("Start"), win["Bounds"], objective, c.tail(p.held), c.setting.f("Limit"), excess, level, score, h1, flag(smooth), s[i].f("Score"), c.h1[i][5:].rms(), c.h2[i][5:].rms(), c.h2[i][0]-c.h1[i][0], late, s[0].f("Speed"), s[1].f("Speed"), s[2].f("Speed"))
		if p.set == "contact" {
			continue
		}
		for _, h := range []int{p.held, 0} {
			q := id{p.set, p.stream, h}
			if pools[q] == nil {
				pools[q] = &lawPool{}
			}
			pools[q].add(c, p.held, excess < 1e-6 && smooth)
		}
	}
	for p, v := range shared {
		kit.Assert(abs(winners[p].f("Objective")-math.Sqrt(v[0])) < 1e-6 && abs(winners[p].f("Violation")-v[1]) < 1e-6*(1+v[1]), "law selection")
	}
	f["result"] = result.bytes()

	mean := newTable("Set Stream Held Score H1Late H2Late FirstRatio LateRatio LateMean Violation OutsideLimits")
	verdict := newTable("Set Held Stream DScore Spread DH1 DLate OutsideLimits Pass")
	for _, held := range []int{127, 80, 32, 0} {
		ref := pools[id{"reference", 0, held}]
		for _, set := range []string{"reference", "separate", "shared"} {
			var streams []*lawPool
			var score samples
			for stream := range 3 {
				p := pools[id{set, stream, held}]
				if p == nil {
					continue
				}
				streams, score = append(streams, p), append(score, p.score.mean())
				mean.add(set, stream, held, p.score.mean(), p.h1.rms(), p.h2.rms(), p.first.rms(), p.late.rms(), p.late.mean(), p.excess.sum(), p.limits)
			}
			if set == "reference" {
				continue
			}
			spread := score.max() - score.min()
			for stream, p := range streams {
				d, h1, late := score[stream]-ref.score.mean(), p.h1.rms()-ref.h1.rms(), p.late.rms()-ref.late.rms()
				verdict.add(set, held, stream, d, spread, h1, late, p.limits, d < -spread && h1 <= lawMargin && late < 0 && p.limits == 0)
			}
		}
	}
	f["mean"], f["verdict"] = mean.bytes(), verdict.bytes()

	// The exponent scan pools keys and streams at the original strings.
	profile := read(src, "profile", lawProfile)
	kit.Assert(len(profile) == 7*3*3*8, "law profile")
	scan := newTable("Set Held Exponent Objective Violation HeldScore HeldH1 HeldLateDB")
	for _, set := range []string{"shared", "separate"} {
		for _, held := range dynamics {
			for e := range 7 {
				x := 1.5 + .5*float64(e)
				var v [5]samples
				for _, r := range profile {
					if r["Set"] == set && r.i("Held") == held && r.f("Exponent") == x {
						for j, n := range strings.Fields("Objective Violation HeldScore HeldH1 HeldLateDB") {
							// The hammer may never rebound at the omitted speed.
							if r[n] != "NaN" {
								v[j] = append(v[j], r.f(n))
							}
						}
					}
				}
				kit.Assert(len(v[0]) == 12 && len(v[2]) > 0, "law profile")
				scan.add(set, held, x, v[0].rms(), v[1].mean(), v[2].mean(), v[3].rms(), v[4].mean())
			}
		}
	}
	f["exponents"] = scan.bytes()
	return f
}

package calreport

import (
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const (
	limitsChainsHeader = "Arm Key Held Stream Chain Start Tried Accepted Objective Violation Passes"
	limitsBodiesHeader = "Arm Key Held Stream Gains Penalty Cross0 Cross1 Cross2 Cross3 Train"
	limitsSettings     = "Arm Key Held Stream Objective Violation Level32 Level80 Level127 Peak Drop"
	limitsScores       = "Arm Key Held Stream Velocity Score Attack EarlyBelow EarlyAround EarlyAbove LateBelow LateAround LateAbove Error"
	limitsFloors       = "Key Velocity Views ViewsAttack Other OtherAttack LowMid LowLate H1Mid H1Late"
	limitsParts        = "EarlyBelow EarlyAround EarlyAbove LateBelow LateAround LateAbove"
	limitsSpans        = "Key Held Stream Chain Winner Span Skew Pitch"
	limitsGain         = .03
	limitsChains       = 8
)

var limitsTop = []int{93, 98, 101}
var limitsKeys = []int{81, 84, 88, 93, 98, 101}

// Changed gains of the soundboard, and changed strings on the top keys.
var limitsBodies = []string{"own", "slow", "rich"}
var limitsStrings = []string{"near", "global", "wide"}

func limits(src string) files {
	f := raw(src, "strings spans bodies settings scores floors")
	training, fails := map[heightsPoint]float64{}, map[string]int{}
	spans := read(src, "spans", limitsSpans)
	kit.Assert(len(spans) == 18*limitsChains, "limits coverage")
	passes := map[heightsPoint]bool{}

	// Selection sees training values only.
	chains := decode(f["strings"], limitsChainsHeader)
	kit.Assert(len(chains) == len(limitsStrings)*18*limitsChains, "limits coverage")
	for i := 0; i < len(chains); i += limitsChains {
		p := chains[i].heights()
		kit.Assert(slices.Contains(limitsStrings, p.arm) && slices.Contains(limitsTop, p.key), "limits order")
		_, seen := training[p]
		kit.Assert(!seen, "limits order")
		var win row
		for j, r := range chains[i : i+limitsChains] {
			kit.Assert(r.heights() == p && r.i("Chain") == j && r.i("Tried") > 0 && r.f("Violation") >= 0 && (r["Passes"] == "0" || r.f("Violation") <= omitTol), "limits order")
			if win == nil || boardLess(r, win) {
				win = r
			}
		}
		training[p], passes[p] = win.f("Objective"), win["Passes"] == "1"
		if p.arm == "wide" {
			for j, r := range spans[:limitsChains] {
				kit.Assert(r.i("Key") == p.key && r.i("Held") == p.held && r.i("Stream") == p.stream && r.i("Chain") == j && r.i("Winner") == flag(win.i("Chain") == j), "limits span")
				kit.Assert(r.f("Span") >= 1 && r.f("Span") <= 28 && abs(r.f("Pitch")) <= 8.001 && abs(r.f("Skew")) <= .3201, "limits span")
			}
			spans = spans[limitsChains:]
		}
	}
	for _, r := range decode(f["bodies"], limitsBodiesHeader) {
		p := r.heights()
		size := map[string]int{"own": 112, "slow": 192, "rich": 393}[p.arm]
		cross := samples{r.f("Cross0"), r.f("Cross1"), r.f("Cross2"), r.f("Cross3")}
		best := 0
		for i, v := range cross {
			if v < cross[best] {
				best = i
			}
		}
		_, seen := training[p]
		kit.Assert(!seen && size > 0 && r.i("Gains") == size && r.f("Penalty") == []float64{0, 1e-5, 1e-4, 1e-3}[best], "limits penalty")
		training[p] = r.f("Train")
	}
	kit.Assert(len(training) == 54+3*36, "limits coverage")

	scores := map[heightsPoint]map[int]row{}
	for _, r := range decode(f["scores"], limitsScores) {
		p := r.heights()
		if scores[p] == nil {
			scores[p] = map[int]row{}
		}
		var sum float64
		for _, name := range fields(limitsParts) {
			kit.Assert(r.f(name) >= 0, "limits parts")
			sum += r.f(name)
		}
		kit.Assert(abs(sum-r.f("Score")) < 1e-9 && r.f("Error") >= 0 && r.f("Error") < 1e-8, "limits parts")
		kit.Assert(scores[p][r.i("Velocity")] == nil && slices.Contains(dynamics, r.i("Velocity")), "limits strike")
		scores[p][r.i("Velocity")] = r
	}
	kit.Assert(len(scores) == 36*4+54, "limits coverage")
	heard := func(p heightsPoint, name string) float64 {
		var v samples
		for _, d := range dynamics {
			if d != p.held {
				v = append(v, scores[p][d].f(name))
			}
		}
		return v.mean()
	}
	settings := decode(f["settings"], limitsSettings)
	kit.Assert(len(settings) == 36+54, "limits coverage")
	for _, r := range settings {
		p := r.heights()
		level := samples{r.f("Level32"), r.f("Level80"), r.f("Level127")}
		ok := max(0, level.max()-level.min()-2) <= omitTol && r.f("Peak") <= refitPeak && r.f("Drop") <= refitDrop
		if p.arm == "old" {
			training[p] = r.f("Objective")
		} else {
			kit.Assert(ok == passes[p], "limits checks")
		}
		kit.Assert(abs(r.f("Objective")-training[p]) < 1e-9, "limits selection")
		fails[p.arm] += flag(!ok)
	}
	for p, v := range training {
		kit.Assert(len(scores[p]) == 3 && abs(heard(p, "Score")-v) < 1e-7, "limits objective")
	}

	// mean pools splits and streams unless one stream is given.
	mean := func(name, arm string, trained bool, keys []int, stream int) float64 {
		var v samples
		for _, k := range keys {
			for _, h := range heightsSplits {
				for s := range 3 {
					if stream >= 0 && s != stream {
						continue
					}
					p := heightsPoint{arm, k, h, s}
					if trained {
						v = append(v, heard(p, name))
					} else {
						v = append(v, scores[p][h].f(name))
					}
				}
			}
		}
		return v.mean()
	}
	arms := func(key int) []string {
		a := append([]string{"old"}, limitsBodies...)
		if slices.Contains(limitsTop, key) {
			a = append(a, limitsStrings...)
		}
		return a
	}
	result := newTable("Key Arm Trained Omitted TrainedAttack OmittedAttack Omitted0 Omitted1 Omitted2")
	where := newTable("Key Arm " + limitsParts)
	for _, k := range limitsKeys {
		for _, arm := range arms(k) {
			keys := []int{k}
			result.add(k, arm, mean("Score", arm, true, keys, -1), mean("Score", arm, false, keys, -1), mean("Attack", arm, true, keys, -1), mean("Attack", arm, false, keys, -1),
				mean("Score", arm, false, keys, 0), mean("Score", arm, false, keys, 1), mean("Score", arm, false, keys, 2))
			var v samples
			for _, name := range fields(limitsParts) {
				v = append(v, mean(name, arm, true, keys, -1))
			}
			where.add(k, arm, v)
		}
	}
	f["result"], f["where"] = result.bytes(), where.bytes()
	for i, r := range read(src, "floors", limitsFloors) {
		kit.Assert(i < 18 && r.i("Key") == limitsKeys[i/3] && r.i("Velocity") == dynamics[i%3] && r.f("Views") > 0 && r.f("Other") > 0, "limits floor")
		for _, arm := range arms(r.i("Key")) {
			for _, h := range heightsSplits {
				for s := range 3 {
					// Nothing can beat the bound of the two views.
					kit.Assert(scores[heightsPoint{arm, r.i("Key"), h, s}][r.i("Velocity")].f("Score") > r.f("Views"), "limits floor")
				}
			}
		}
	}

	verdict := newTable("Test Value0 Value1 Value2 Limit Passes")
	for _, c := range [][3]string{{"soundboard", "rich", "old"}, {"strings", "global", "near"}, {"wide strings", "wide", "near"}} {
		var diff, key samples
		for s := range 3 {
			diff = append(diff, mean("Score", c[1], false, limitsTop, s)-mean("Score", c[2], false, limitsTop, s))
		}
		for _, k := range limitsTop {
			key = append(key, mean("Score", c[1], false, []int{k}, -1)-mean("Score", c[2], false, []int{k}, -1))
		}
		verdict.add(c[0]+" streams", diff, -limitsGain, flag(diff.max() < -limitsGain))
		verdict.add(c[0]+" keys", key, 0, flag(key.max() < 0))
		verdict.add(c[0], "", "", "", "", flag(diff.max() < -limitsGain && key.max() < 0))
	}
	verdict.add("checks", fails["near"], fails["global"], fails["wide"], fails["old"], "")
	f["verdict"] = verdict.bytes()
	return f
}

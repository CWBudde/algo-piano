package calreport

import (
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const (
	searchChains   = "Arm Key Held Stream Chain Start Tried Accepted Objective Violation Passes Span Cents Tilt Decay Bridge Strike GapLeft GapRight FaceLeft FaceMiddle"
	searchSettings = limitsSettings
	searchScores   = "Arm Key Held Stream Velocity Score Attack " + limitsParts + " Around Fall Recorded Residual Error"
	searchCount    = 8 // chains per fit in the last stage
)

// searchTest is a preset rule. An arm passes if it is closer than the base in
// every stream and part and fails no more checks. The parts are the keys, or
// the omitted dynamics of a single key. If need is set, that many closer keys
// are enough.
type searchTest struct {
	name, arm, base string
	keys            []int
	need            int
}

type searchStudy struct {
	keys  []int
	arms  []string
	group string // name of the keys whose mean is shown for some arms
	mean  []int
	shown []string
	tests []searchTest
}

// stringSearch compares the string-first search with the existing fits, and two
// extensions of the strings with the same search without them.
func stringSearch(src string) files {
	return searchStudy{
		keys: []int{88, 93, 98, 101}, arms: []string{"one", "two", "uneven"},
		group: "93-101", mean: []int{93, 98, 101}, shown: []string{"old", "one"},
		tests: []searchTest{
			{"search", "one", "old", []int{93, 98, 101}, 0},
			{"second direction", "two", "one", []int{98, 101}, 0},
			{"uneven contact", "uneven", "one", []int{93}, 0},
		},
	}.report(src)
}

// middleDirection tests the second direction on the keys below 88.
func middleDirection(src string) files {
	keys := []int{60, 62, 64, 67, 70, 73, 76, 81, 84}
	return searchStudy{
		keys: keys, arms: []string{"one", "two"},
		group: "60-84", mean: keys, shown: []string{"old", "one", "two"},
		tests: []searchTest{{"second direction", "two", "one", keys, 7}},
	}.report(src)
}

func (study searchStudy) report(src string) files {
	searchKeys, searchArms := study.keys, study.arms
	f := raw(src, "chains settings scores")
	win := map[heightsPoint]row{}
	chains := decode(f["chains"], searchChains)
	kit.Assert(len(chains) == 6*len(searchKeys)*len(searchArms)*searchCount, "search coverage")
	tried := map[heightsPoint]int{}
	for i := 0; i < len(chains); i += searchCount {
		p := chains[i].heights()
		kit.Assert(win[p] == nil && slices.Contains(searchKeys, p.key) && slices.Contains(searchArms, p.arm), "search order")
		span := 28.
		if p.key <= 88 {
			span = 8
		}
		for j, r := range chains[i : i+searchCount] {
			kit.Assert(r.heights() == p && r.i("Chain") == j && r.i("Tried") > 0 && r.f("Violation") >= 0 && (r["Passes"] == "0" || r.f("Violation") <= omitTol), "search order")
			second := abs(r.f("Cents")) + abs(r.f("Tilt")) + r.f("Decay") + abs(r.f("Bridge")) + abs(r.f("Strike"))
			contact := abs(r.f("GapLeft")) + abs(r.f("GapRight")) + r.f("FaceLeft") + r.f("FaceMiddle")
			kit.Assert((second > 0) == (p.arm == "two") && (contact > 0) == (p.arm == "uneven") && r.f("Span") <= span, "search arm")
			tried[p] += r.i("Tried")
			if win[p] == nil || boardLess(r, win[p]) {
				win[p] = r
			}
		}
		// The arms of a key spend the same number of trials.
		one := p
		one.arm = "one"
		kit.Assert(tried[p] == tried[one], "search trials")
	}

	type score struct{ heard, omitted, heardAround, omittedAround, attack float64 }
	data, fails := map[heightsPoint]score{}, map[heightsPoint]int{}
	settings, scores := decode(f["settings"], searchSettings), decode(f["scores"], searchScores)
	kit.Assert(len(settings) == len(win)+6*len(searchKeys) && len(scores) == 3*len(settings), "search coverage")
	falls := map[heightsPoint][]samples{}
	for i, r := range settings {
		p := r.heights()
		_, seen := data[p]
		kit.Assert(!seen && slices.Contains(searchKeys, p.key) && slices.Contains(heightsSplits, p.held), "search setting")
		var v score
		for j, q := range scores[3*i : 3*i+3] {
			kit.Assert(q.heights() == p && q.i("Velocity") == dynamics[j], "search strike")
			kit.Assert(q.f("Residual") >= 0 && q.f("Residual") < 1e-10 && q.f("Error") >= 0 && q.f("Error") < 1e-8, "search replay")
			var sum float64
			for _, name := range fields(limitsParts) {
				kit.Assert(q.f(name) >= 0, "search parts")
				sum += q.f(name)
			}
			kit.Assert(abs(sum-q.f("Score")) < 1e-9, "search parts")
			if dynamics[j] == p.held {
				v.omitted, v.omittedAround, v.attack = q.f("Score"), q.f("Around"), q.f("Attack")
			} else {
				v.heard += q.f("Score") / 2
				v.heardAround += q.f("Around") / 2
			}
			a := heightsPoint{p.arm, p.key, 0, 0}
			if falls[a] == nil {
				falls[a] = make([]samples, 9)
			}
			n := 3 * j
			if dynamics[j] == p.held {
				n++
			}
			falls[a][n] = append(falls[a][n], q.f("Fall"))
			falls[a][3*j+2] = append(falls[a][3*j+2], q.f("Recorded"))
		}
		level := samples{r.f("Level32"), r.f("Level80"), r.f("Level127")}
		excess := max(0, level.max()-level.min()-2)
		passes := excess <= omitTol && r.f("Peak") <= refitPeak && r.f("Drop") <= refitDrop
		kit.Assert(abs(v.heard-r.f("Objective")) < 1e-7, "search objective")
		if p.arm != "old" {
			w := win[p]
			kit.Assert(w != nil && abs(w.f("Objective")-r.f("Objective")) < 1e-9 && (w["Passes"] == "1") == passes, "search selection")
		}
		data[p] = v
		fails[heightsPoint{p.arm, p.key, 0, 0}] += flag(!passes)
	}
	// Negative means all.
	mean := func(arm string, keys []int, held, stream int, value func(score) float64) float64 {
		var v samples
		for _, k := range keys {
			for _, h := range heightsSplits {
				for s := range 3 {
					if (held < 0 || h == held) && (stream < 0 || s == stream) {
						d, ok := data[heightsPoint{arm, k, h, s}]
						kit.Assert(ok, "search coverage")
						v = append(v, value(d))
					}
				}
			}
		}
		return v.mean()
	}
	heard := func(s score) float64 { return s.heard }
	omitted := func(s score) float64 { return s.omitted }

	result := newTable("Key Arm Heard Omitted Omitted80 Omitted127 Stream0 Stream1 Stream2 HeardAround OmittedAround OmittedAttack Fails")
	line := func(name any, arm string, keys []int) {
		var v samples
		for s := range 3 {
			v = append(v, mean(arm, keys, -1, s, omitted))
		}
		n := 0
		for _, k := range keys {
			n += fails[heightsPoint{arm, k, 0, 0}]
		}
		result.add(name, arm, mean(arm, keys, -1, -1, heard), mean(arm, keys, -1, -1, omitted), mean(arm, keys, 80, -1, omitted), mean(arm, keys, 127, -1, omitted), v,
			mean(arm, keys, -1, -1, func(s score) float64 { return s.heardAround }), mean(arm, keys, -1, -1, func(s score) float64 { return s.omittedAround }),
			mean(arm, keys, -1, -1, func(s score) float64 { return s.attack }), n)
	}
	for _, arm := range study.shown {
		line(study.group, arm, study.mean)
	}
	fall := newTable("Key Arm Heard32 Heard80 Omitted80 Recorded80 Heard127 Omitted127 Recorded127 Recorded32")
	for _, k := range searchKeys {
		for _, arm := range append([]string{"old"}, searchArms...) {
			line(k, arm, []int{k})
			v := falls[heightsPoint{arm, k, 0, 0}]
			fall.add(k, arm, v[0].mean(), v[3].mean(), v[4].mean(), v[5].mean(), v[6].mean(), v[7].mean(), v[8].mean(), v[2].mean())
		}
	}
	f["result"], f["falls"] = result.bytes(), fall.bytes()

	verdict := newTable("Test Value0 Value1 Value2 Limit Passes")
	change := func(arm, base string, keys []int, held, stream int) float64 {
		return mean(arm, keys, held, stream, omitted) - mean(base, keys, held, stream, omitted)
	}
	for _, c := range study.tests {
		var streams, parts samples
		var a, b int
		for s := range 3 {
			streams = append(streams, change(c.arm, c.base, c.keys, -1, s))
		}
		for _, k := range c.keys {
			parts = append(parts, change(c.arm, c.base, []int{k}, -1, -1))
			a, b = a+fails[heightsPoint{c.arm, k, 0, 0}], b+fails[heightsPoint{c.base, k, 0, 0}]
		}
		if len(c.keys) == 1 {
			parts = samples{change(c.arm, c.base, c.keys, 80, -1), change(c.arm, c.base, c.keys, 127, -1)}
		}
		verdict.add(c.name+" streams", streams, 0, flag(streams.max() < 0))
		closer := parts.max() < 0
		if c.need > 0 {
			n := 0
			for _, v := range parts {
				n += flag(v < 0)
			}
			closer = n >= c.need
			verdict.add(c.name+" keys", n, "", "", c.need, flag(closer))
		} else {
			rest := []any{c.name + " parts", parts}
			for range 3 - len(parts) {
				rest = append(rest, "")
			}
			verdict.add(append(rest, 0, flag(closer))...)
		}
		verdict.add(c.name+" checks", a, "", "", b, flag(a <= b))
		verdict.add(c.name, "", "", "", "", flag(streams.max() < 0 && closer && a <= b))
	}
	f["verdict"] = verdict.bytes()
	return f
}

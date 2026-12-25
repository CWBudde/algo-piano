package calreport

import (
	"slices"
	"strconv"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const (
	pullSearch = "Strength Held Hidden Stream Round Key Exponent Tried Objective Pull Violation Passes Distance"
	pullHidden = "Strength Key Held Hidden Stream Heard Score"
	pullRounds = 4
	pullNeeded = 8 // of the ten keys must improve
)

var pullStrengths = []float64{0, .01, .03, .1, .3}

// pull chooses the strength of the pull on hidden strikes of each split and
// compares it with no pull on the omitted strikes.
func pull(src string) files {
	f := raw(src, "search hidden settings scores")
	keys, arms := boardKeys[:10], len(pullStrengths)
	arm := func(i int) string { return strconv.FormatFloat(pullStrengths[i], 'g', -1, 64) }
	type fit struct {
		heightsPoint
		hidden int
	}
	// The winner of each fit in the last round.
	last := map[fit]row{}
	search := decode(f["search"], pullSearch)
	kit.Assert(len(search) == 18*arms*pullRounds*len(keys), "pull coverage")
	for i, r := range search {
		n := i / len(keys)
		round := n%pullRounds + 1
		n /= pullRounds
		s := n % arms
		n /= arms
		held := heightsSplits[n/3%2]
		p := fit{heightsPoint{arm(s), keys[i%len(keys)], held, n / 6}, []int{0, 32, 207 - held}[n%3]}
		kit.Assert(r["Strength"] == p.arm && r.i("Key") == p.key && r.i("Held") == held && r.i("Hidden") == p.hidden && r.i("Stream") == p.stream && r.i("Round") == round && r.i("Tried") > 0, "pull order")
		kit.Assert(r.f("Violation") >= 0 && r.f("Distance") >= 0 && (r["Passes"] == "0" || r.f("Violation") <= omitTol), "pull tolerance")
		count := 1.
		if p.hidden == 0 {
			count = 2
		}
		kit.Assert(abs(r.f("Pull")-pullStrengths[s]/count*r.f("Distance")) < 1e-8, "pull penalty")
		last[p] = r
	}
	// Choose the strength of each split without its omitted strike.
	choice := newTable("Held Strength Heard Hidden HiddenSoft HiddenLoud Chosen")
	chosen := map[int]string{}
	hidden := decode(f["hidden"], pullHidden)
	kit.Assert(len(hidden) == 12*arms*len(keys), "pull coverage")
	pool := map[fit]*[2]samples{} // heard and hidden, by split and strength
	for i, r := range hidden {
		n := i / len(keys)
		s := n % arms
		n /= arms
		held := heightsSplits[n/2%2]
		p := fit{heightsPoint{arm(s), keys[i%len(keys)], held, n / 4}, []int{32, 207 - held}[n%2]}
		kit.Assert(r["Strength"] == p.arm && r.i("Key") == p.key && r.i("Held") == held && r.i("Hidden") == p.hidden && r.i("Stream") == p.stream, "pull hidden order")
		kit.Assert(r.f("Score") > 0 && abs(r.f("Heard")-last[p].f("Objective")) < 1e-9, "pull hidden objective")
		p.key, p.stream = 0, 0
		if pool[p] == nil {
			pool[p] = new([2]samples)
		}
		pool[p][0], pool[p][1] = append(pool[p][0], r.f("Heard")), append(pool[p][1], r.f("Score"))
	}
	for _, held := range heightsSplits {
		var values, rest []samples
		best := 0
		for s := range arms {
			a, b := pool[fit{heightsPoint{arm(s), 0, held, 0}, 32}], pool[fit{heightsPoint{arm(s), 0, held, 0}, 207 - held}]
			values = append(values, samples{slices.Concat(a[1], b[1]).mean()})
			rest = append(rest, samples{slices.Concat(a[0], b[0]).mean(), a[1].mean(), b[1].mean()})
			if values[s][0] < values[best][0] {
				best = s
			}
		}
		chosen[held] = arm(best)
		for s := range arms {
			choice.add(held, pullStrengths[s], rest[s][0], values[s], rest[s][1:], flag(s == best))
		}
	}
	f["choice"] = choice.bytes()

	settings, scores := decode(f["settings"], boardSettings), decode(f["scores"], boardScores)
	kit.Assert(len(settings) == 6*arms*len(keys) && len(scores) == 3*len(settings), "pull coverage")
	type score struct{ heard, omitted float64 }
	data, fails := map[heightsPoint]score{}, map[heightsPoint]int{}
	for i, r := range settings {
		n := i / len(keys)
		p := heightsPoint{arm(n % arms), keys[i%len(keys)], heightsSplits[n/arms%2], n / arms / 2}
		win := last[fit{p, 0}]
		kit.Assert(r.heights() == p && r.f("Exponent") == win.f("Exponent"), "pull setting")
		var v score
		for j, q := range scores[3*i : 3*i+3] {
			kit.Assert(q.heights() == p && q.i("Velocity") == dynamics[j], "pull strike")
			kit.Assert(q.f("Residual") >= 0 && q.f("Residual") < 1e-10 && q.f("Error") >= 0 && q.f("Error") < 1e-8, "pull replay")
			if dynamics[j] == p.held {
				v.omitted = q.f("Score")
			} else {
				v.heard += q.f("Score") / 2
			}
		}
		level := samples{r.f("Level32"), r.f("Level80"), r.f("Level127")}
		excess := max(0, level.max()-level.min()-2)
		kit.Assert(abs(v.heard-r.f("Objective")) < 1e-9 && abs(v.heard-win.f("Objective")) < 1e-9 && abs(excess-r.f("Violation")) < 1e-9, "pull objective")
		passes := excess <= omitTol && r.f("Peak") <= refitPeak && r.f("Drop") <= refitDrop
		kit.Assert((win["Passes"] == "1") == passes, "pull selection")
		data[p] = v
		fails[heightsPoint{p.arm, 0, p.held, 0}] += flag(!passes)
	}
	// Negative means all. An empty arm is the chosen strength of each split.
	mean := func(arm string, key, held, stream int) score {
		var heard, omitted samples
		for p, v := range data {
			if p.arm == arm || arm == "" && p.arm == chosen[p.held] {
				if (key < 0 || p.key == key) && (held < 0 || p.held == held) && (stream < 0 || p.stream == stream) {
					heard, omitted = append(heard, v.heard), append(omitted, v.omitted)
				}
			}
		}
		return score{heard.mean(), omitted.mean()}
	}
	// Every strength on the omitted strikes. This decides nothing.
	curve := newTable("Strength Heard Omitted Omitted80 Omitted127 Stream0 Stream1 Stream2 Fails")
	for s := range arms {
		a := mean(arm(s), -1, -1, -1)
		v := samples{a.heard, a.omitted}
		for _, held := range heightsSplits {
			v = append(v, mean(arm(s), -1, held, -1).omitted)
		}
		for stream := range 3 {
			v = append(v, mean(arm(s), -1, -1, stream).omitted)
		}
		curve.add(pullStrengths[s], v, fails[heightsPoint{arm(s), 0, 80, 0}]+fails[heightsPoint{arm(s), 0, 127, 0}])
	}
	f["curve"] = curve.bytes()
	// Key 0 pools all keys.
	result := newTable("Key Stream HeardFree HeardPull OmittedFree OmittedPull Change")
	var streams, single samples
	for _, k := range append([]int{0}, keys...) {
		key := k
		if k == 0 {
			key = -1
		}
		for s := range 3 {
			a, b := mean("0", key, -1, s), mean("", key, -1, s)
			result.add(k, s, a.heard, b.heard, a.omitted, b.omitted, b.omitted-a.omitted)
			if k == 0 {
				streams = append(streams, b.omitted-a.omitted)
			}
		}
		if k > 0 {
			single = append(single, mean("", key, -1, -1).omitted-mean("0", key, -1, -1).omitted)
		}
	}
	f["result"] = result.bytes()
	closer, free, pulled := 0, 0, 0
	for _, d := range single {
		closer += flag(d < 0)
	}
	for _, held := range heightsSplits {
		free += fails[heightsPoint{"0", 0, held, 0}]
		pulled += fails[heightsPoint{chosen[held], 0, held, 0}]
	}
	tests := []bool{streams.max() < 0, closer >= pullNeeded, pulled <= free}
	verdict := newTable("Test Value0 Value1 Value2 Limit Passes")
	verdict.add("strength", chosen[80], chosen[127], "", "", "")
	verdict.add("streams", streams, 0, flag(tests[0]))
	verdict.add("keys", closer, "", "", pullNeeded, flag(tests[1]))
	verdict.add("checks", pulled, "", "", free, flag(tests[2]))
	verdict.add("all", "", "", "", "", flag(!slices.Contains(tests, false)))
	f["verdict"] = verdict.bytes()
	return f
}

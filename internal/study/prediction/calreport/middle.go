package calreport

import (
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const (
	middleFields = "Held Stream Round Moved"
	middleNeeded = 8 // of the ten keys must improve
)

// middle compares a field fitted to the keys up to 88 alone with the present
// one. The arm old is the one of the field refit.
func middle(src string) files {
	f := raw(src, "search fields settings scores")
	keys := boardKeys[:10]
	search := decode(f["search"], boardSearch)
	kit.Assert(len(search) == 6*boardRounds*len(keys)*3, "middle coverage")
	winners := map[heightsPoint]row{}
	for i, r := range search {
		p := r.heights()
		n := i / 3
		round := n/len(keys)%boardRounds + 1
		want := heightsPoint{"middle", keys[n%len(keys)], heightsSplits[n/(len(keys)*boardRounds)%2], n / (len(keys) * boardRounds * 2)}
		kit.Assert(p == want && r.i("Round") == round && r.i("Chain") == i%3 && r.i("Tried") > 0 && r.f("Violation") >= 0, "middle order")
		kit.Assert(r["Passes"] == "0" || r.f("Violation") <= omitTol, "middle tolerance")
		if round > 1 {
			from := search[i-3*len(keys)]
			kit.Assert(r["Start"] == from["Start"] && r["Exponent"] == from["Exponent"], "middle handover")
		}
		if round == boardRounds && (winners[p] == nil || boardLess(r, winners[p])) {
			winners[p] = r
		}
	}
	// The earlier study holds the arm old.
	before := map[string]string{}
	for _, r := range read(root("field-refit-study"), "scores", boardScores) {
		if r["Arm"] == "old" {
			before[r["Key"]+","+r["Held"]+","+r["Stream"]+","+r["Velocity"]] = r["Score"]
		}
	}
	data := map[heightsPoint]*boardCheck{}
	var order []heightsPoint
	for _, r := range read(src, "settings", boardSettings) {
		p := r.heights()
		kit.Assert(data[p] == nil && slices.Contains(keys, p.key) && slices.Contains(heightsSplits, p.held) && p.stream >= 0 && p.stream < 3 && (p.arm == "old" || winners[p] != nil), "middle setting")
		data[p] = &boardCheck{r, map[int]row{}}
		order = append(order, p)
	}
	scores := read(src, "scores", boardScores)
	kit.Assert(len(order) == 120 && len(scores) == 360, "middle coverage")
	for i, r := range scores {
		p, v := order[i/3], dynamics[i%3]
		kit.Assert(r.heights() == p && r.i("Velocity") == v, "middle strike")
		kit.Assert(r.f("Residual") >= 0 && r.f("Residual") < 1e-10 && r.f("Error") >= 0 && r.f("Error") < 1e-8, "middle replay")
		if p.arm == "old" {
			x := row{"Score": before[r["Key"]+","+r["Held"]+","+r["Stream"]+","+r["Velocity"]]}
			kit.Assert(abs(x.f("Score")-r.f("Score")) < 1e-9, "middle baseline")
		}
		data[p].score[v] = r
	}
	fails := map[string]int{}
	heard := map[heightsPoint]float64{}
	for _, p := range order {
		c := data[p]
		level := samples{c.setting.f("Level32"), c.setting.f("Level80"), c.setting.f("Level127")}
		excess := max(0, level.max()-level.min()-2)
		for _, v := range dynamics {
			if v != p.held {
				heard[p] += c.score[v].f("Score") / 2
			}
		}
		kit.Assert(abs(excess-c.setting.f("Violation")) < 1e-9 && abs(heard[p]-c.setting.f("Objective")) < 1e-9, "middle objective")
		passes := excess <= omitTol && c.setting.f("Peak") <= refitPeak && c.setting.f("Drop") <= refitDrop
		if win := winners[p]; win != nil {
			kit.Assert(abs(win.f("Objective")-heard[p]) < 1e-9 && (win["Passes"] == "1") == passes, "middle selection")
		}
		fails[p.arm] += flag(!passes)
	}
	mean := func(arm string, trained bool, keys []int, stream int) float64 {
		var v samples
		for _, k := range keys {
			for _, h := range heightsSplits {
				for s := range 3 {
					if stream >= 0 && s != stream {
						continue
					}
					p := heightsPoint{arm, k, h, s}
					kit.Assert(data[p] != nil, "middle coverage")
					if trained {
						v = append(v, heard[p])
					} else {
						v = append(v, data[p].score[h].f("Score"))
					}
				}
			}
		}
		return v.mean()
	}
	// Key 0 pools all keys.
	result := newTable("Key Stream HeardOld HeardMiddle OmittedOld OmittedMiddle Change")
	var streams, single samples
	for _, k := range append([]int{0}, keys...) {
		pool := []int{k}
		if k == 0 {
			pool = keys
		}
		for s := range 3 {
			a, b := mean("old", false, pool, s), mean("middle", false, pool, s)
			result.add(k, s, mean("old", true, pool, s), mean("middle", true, pool, s), a, b, b-a)
			if k == 0 {
				streams = append(streams, b-a)
			}
		}
		if k > 0 {
			single = append(single, mean("middle", false, pool, -1)-mean("old", false, pool, -1))
		}
	}
	f["result"] = result.bytes()
	for i, r := range read(src, "fields", middleFields) {
		kit.Assert(i < 18 && r.i("Stream") == i/6 && r.i("Held") == heightsSplits[i/3%2] && r.i("Round") == i%3+1 && r.f("Moved") > 0, "middle field")
	}
	closer := len(single) - single.over(0)
	worst := single.max()
	verdict := newTable("Test Value0 Value1 Value2 Limit Passes")
	tests := []bool{streams.max() < 0, closer >= middleNeeded, worst <= boardLoss, fails["middle"] <= fails["old"]}
	verdict.add("streams", streams, 0, flag(tests[0]))
	verdict.add("keys", closer, "", "", middleNeeded, flag(tests[1]))
	verdict.add("loss", worst, keys[slices.Index(single, worst)], "", boardLoss, flag(tests[2]))
	verdict.add("checks", fails["middle"], "", "", fails["old"], flag(tests[3]))
	verdict.add("all", "", "", "", "", flag(!slices.Contains(tests, false)))
	f["verdict"] = verdict.bytes()
	return f
}

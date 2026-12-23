package calreport

import (
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const (
	middleLawSearch = "Fold Held Stream Stage Chain Start Exponent Tried Accepted Objective Bounds"
	middleLawNeeded = 6 // of the eight omitted keys must improve
	middleUseful    = .02
)

var middleOmitted = [4][2]int{{62, 73}, {64, 76}, {67, 81}, {70, 84}}
var middleArms = []string{"law", "neighbour", "own"}

// middleLaw compares three hammers on keys between 60 and 88 that the law
// never saw.
func middleLaw(src string) files {
	f := raw(src, "search settings scores")
	search := decode(f["search"], middleLawSearch)
	const chains = 28 + 7 + 3
	kit.Assert(len(search) == 24*chains, "middle law coverage")
	train := newTable("Fold Held Stream Exponent Objective Spread Bounds")
	for i := 0; i < len(search); i += chains {
		n := i / chains
		var final rows
		for j, r := range search[i : i+chains] {
			stage, chain := 1, j
			if j >= 35 {
				stage, chain = 3, j-35
			} else if j >= 28 {
				stage, chain = 2, j-28
			}
			kit.Assert(r.i("Stream") == n/8 && r.i("Held") == heightsSplits[n/4%2] && r.i("Fold") == n%4 && r.i("Stage") == stage && r.i("Chain") == chain && r.i("Tried") == []int{300, 1500, 4000}[stage-1], "middle law order")
			if stage == 3 {
				final = append(final, r)
			}
		}
		slices.SortStableFunc(final, func(a, b row) int {
			return flag(a.f("Objective") > b.f("Objective")) - flag(a.f("Objective") < b.f("Objective"))
		})
		train.add(final[0].i("Fold"), final[0].i("Held"), final[0].i("Stream"), final[0].f("Exponent"), final[0].f("Objective"), final[2].f("Objective")-final[0].f("Objective"), final[0]["Bounds"])
	}
	f["train"] = train.bytes()

	settings, scores := decode(f["settings"], boardSettings), decode(f["scores"], boardScores)
	kit.Assert(len(settings) == 144 && len(scores) == 432, "middle law coverage")
	data := map[heightsPoint]map[int]row{}
	fails := map[string]int{}
	for i, r := range settings {
		n := i / 3
		p := r.heights()
		kit.Assert(p == heightsPoint{middleArms[i%3], middleOmitted[n/2%4][n%2], heightsSplits[n/8%2], n / 16}, "middle law order")
		data[p] = map[int]row{}
		var heard float64
		for j, q := range scores[3*i : 3*i+3] {
			kit.Assert(q.heights() == p && q.i("Velocity") == dynamics[j], "middle law strike")
			kit.Assert(q.f("Residual") >= 0 && q.f("Residual") < 1e-10 && q.f("Error") >= 0 && q.f("Error") < 1e-8, "middle law replay")
			data[p][dynamics[j]] = q
			if dynamics[j] != p.held {
				heard += q.f("Score") / 2
			}
		}
		kit.Assert(abs(heard-r.f("Objective")) < 1e-9, "middle law objective")
		level := samples{r.f("Level32"), r.f("Level80"), r.f("Level127")}
		fails[p.arm] += flag(max(0, level.max()-level.min()-2) > omitTol || r.f("Peak") > refitPeak || r.f("Drop") > refitDrop)
	}
	var omitted []int
	for _, k := range keys {
		if slices.Contains(boardKeys[1:9], k) {
			omitted = append(omitted, k)
		}
	}
	// Zero or negative means all.
	mean := func(arm string, key, stream int, omittedOnly bool) float64 {
		var v samples
		for _, k := range omitted {
			for _, h := range heightsSplits {
				for s := range 3 {
					if key > 0 && k != key || stream >= 0 && s != stream {
						continue
					}
					for _, d := range dynamics {
						if !omittedOnly || d == h {
							v = append(v, data[heightsPoint{arm, k, h, s}][d].f("Score"))
						}
					}
				}
			}
		}
		return v.mean()
	}
	result := newTable("Key Law Neighbour Own UnheardLaw UnheardNeighbour UnheardOwn")
	var single, streams samples
	for _, k := range append([]int{0}, omitted...) {
		var v samples
		for _, only := range []bool{false, true} {
			for _, arm := range middleArms {
				v = append(v, mean(arm, k, -1, only))
			}
		}
		result.add(k, v)
		if k > 0 {
			single = append(single, v[0]-v[1])
		}
	}
	for s := range 3 {
		streams = append(streams, mean("law", 0, s, false)-mean("neighbour", 0, s, false))
	}
	f["result"] = result.bytes()
	closer := len(single) - single.over(0)
	loss := mean("law", 0, -1, false) - mean("own", 0, -1, false)
	passes := streams.max() < 0 && closer >= middleLawNeeded
	verdict := newTable("Test Value0 Value1 Value2 Limit Passes")
	verdict.add("streams", streams, 0, flag(streams.max() < 0))
	verdict.add("keys", closer, "", "", middleLawNeeded, flag(closer >= middleLawNeeded))
	verdict.add("law", "", "", "", "", flag(passes))
	verdict.add("useful", loss, "", "", middleUseful, flag(passes && loss <= middleUseful))
	verdict.add("checks", fails["law"], fails["neighbour"], fails["own"], "", "")
	f["verdict"] = verdict.bytes()
	return f
}

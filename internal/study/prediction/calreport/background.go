package calreport

import (
	"slices"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const (
	backgroundLevels = "Key Velocity Band Frames Opening Before After Early Late ShareBefore ShareAfter"
	backgroundLow    = "Key Held Stream Velocity Level Miss Other Neighbour"
	backgroundShare  = .5
	backgroundFall   = .25
)

// background asks whether noise of the recordings explains the late low error
// at pp on 98 and 101.
func background(src string) files {
	f := raw(src, "levels scores low")
	type point struct{ key, velocity int }
	parts := fields(limitsParts)

	levels, share := decode(f["levels"], backgroundLevels), map[point]float64{}
	kit.Assert(len(levels) == 9*len(keys), "background coverage")
	for i, r := range levels {
		p := point{r.i("Key"), r.i("Velocity")}
		kit.Assert(p == point{keys[i/9], dynamics[i/3%3]} && r.i("Band") == i%3 && r.i("Frames") >= 0, "background order")
		for _, c := range []string{"ShareBefore", "ShareAfter"} {
			kit.Assert(r.f(c) >= 0 && r.f(c) <= 1+1e-9, "background share")
		}
		if i%3 == 0 && r.i("Frames") > 0 {
			share[p] = min(r.f("ShareBefore"), r.f("ShareAfter"))
		}
	}

	upper := []int{60, 62, 64, 67, 70, 73, 76, 81, 84, 88, 93, 98, 101}
	scores, plain, noisy := decode(f["scores"], "Arm Key Held Stream Velocity "+limitsParts+" Noisy"+strings.Join(parts, " Noisy")), map[point][]samples{}, map[point][]samples{}
	kit.Assert(len(scores) == 12*len(upper), "background coverage")
	seen := map[[4]int]bool{}
	for _, r := range scores {
		p := point{r.i("Key"), r.i("Velocity")}
		id := [4]int{p.key, r.i("Held"), r.i("Stream"), p.velocity}
		arm := "old"
		if p.key >= 88 {
			arm = "two"
		}
		kit.Assert(!seen[id] && slices.Contains(upper, p.key) && slices.Contains(heightsSplits, id[1]) && id[2] >= 0 && id[2] < 3 && slices.Contains(dynamics, p.velocity) && r["Arm"] == arm, "background strike")
		kit.Assert(p.velocity != id[1], "background omitted strike")
		seen[id] = true
		var a, b samples
		for _, c := range parts {
			kit.Assert(r.f(c) >= 0 && r.f("Noisy"+c) >= 0, "background parts")
			a, b = append(a, r.f(c)), append(b, r.f("Noisy"+c))
		}
		plain[p], noisy[p] = append(plain[p], a), append(noisy[p], b)
	}
	mean := func(rows []samples, columns ...int) float64 {
		var v samples
		for _, r := range rows {
			var sum float64
			for _, c := range columns {
				sum += r[c]
			}
			v = append(v, sum)
		}
		return v.mean()
	}
	const low = 3 // the later part below the fundamental
	fall := func(p point) float64 { return 1 - mean(noisy[p], low)/mean(plain[p], low) }
	result := newTable("Key Velocity Share Total NoisyTotal Low NoisyLow Around NoisyAround Above NoisyAbove LowFall")
	for _, k := range upper {
		for _, v := range dynamics {
			p := point{k, v}
			row := []any{k, v, share[p], mean(plain[p], 0, 1, 2, 3, 4, 5), mean(noisy[p], 0, 1, 2, 3, 4, 5)}
			for c := low; c < 6; c++ {
				row = append(row, mean(plain[p], c), mean(noisy[p], c))
			}
			result.add(append(row, fall(p))...)
		}
	}
	verdict := newTable("Test Key98 Key101 Needed Passes")
	a, b := point{98, 32}, point{101, 32}
	first := min(share[a], share[b]) >= backgroundShare
	second := min(fall(a), fall(b)) >= backgroundFall
	verdict.add("share of the low sound", share[a], share[b], backgroundShare, flag(first))
	verdict.add("fall of the low part", fall(a), fall(b), backgroundFall, flag(second))
	verdict.add("background", "", "", "", flag(first && second))

	match, count := newTable("Key Velocity Level Miss Other Neighbour"), 0
	data := decode(f["low"], backgroundLow)
	for _, k := range []int{88, 93, 98, 101} {
		for _, v := range dynamics {
			var column [4]samples
			for _, r := range data {
				kit.Assert(r.i("Velocity") != r.i("Held"), "background omitted strike")
				if r.i("Key") == k && r.i("Velocity") == v {
					count++
					for i, c := range fields("Level Miss Other Neighbour") {
						kit.Assert(i == 0 || r.f(c) >= 0 && r.f(c) <= 1, "background match")
						column[i] = append(column[i], r.f(c))
					}
				}
			}
			match.add(k, v, column[0].mean(), column[1].mean(), column[2].mean(), column[3].mean())
		}
	}
	kit.Assert(count == 48 && len(data) == 48, "background coverage")
	f["result"], f["verdict"], f["match"] = result.bytes(), verdict.bytes(), match.bytes()
	return f
}

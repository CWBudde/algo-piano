package calreport

import (
	"math"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const (
	knockGain = .02
	knockLoss = .005
)

// knockRefit asks whether strings and hammers that were fitted again with the
// new knock in place predict better than the old ones with the same knock.
func knockRefit(src string) files {
	f := raw(src, "refits refit")
	arms, top := []string{"old", "added", "plain", "knock", "fresh"}, []int{88, 93, 98, 101}
	type fit struct {
		arm               string
		key, held, stream int
	}
	read := func(r row) fit {
		id := fit{r["Arm"], r.i("Key"), r.i("Held"), r.i("Stream")}
		kit.Assert(slices.Contains(arms, id.arm) && slices.Contains(top, id.key) && slices.Contains(heightsSplits, id.held) && id.stream >= 0 && id.stream < 3, "refit fit")
		return id
	}
	sets := map[fit]row{}
	for _, r := range decode(f["refits"], "Arm Key Held Stream Start Tried Accepted Objective Violation Passes") {
		id := read(r)
		kit.Assert(sets[id] == nil && (r.i("Passes") == 0 || r.i("Passes") == 1), "refit setting")
		sets[id] = r
	}
	kit.Assert(len(sets) == 120, "refit coverage")
	type part struct {
		fit
		velocity int
	}
	parts, heard := map[part]samples{}, map[fit]float64{}
	for _, r := range decode(f["refit"], "Arm Key Held Stream Velocity "+limitsParts) {
		q := part{read(r), r.i("Velocity")}
		kit.Assert(parts[q] == nil && slices.Contains(dynamics, q.velocity), "refit strike")
		var v samples
		for _, c := range fields(limitsParts) {
			kit.Assert(r.f(c) >= 0, "refit parts")
			v = append(v, r.f(c))
		}
		parts[q] = v
		if q.velocity != q.held {
			heard[q.fit] += v.sum() / 2
		}
	}
	kit.Assert(len(parts) == 360, "refit coverage")
	for id, r := range sets {
		kit.Assert(math.Abs(heard[id]-r.f("Objective")) < 1e-6, "refit objective")
	}

	// mean averages the omitted or the heard strikes of some keys.
	mean := func(arm string, keys []int, omitted bool, stream int) float64 {
		var v samples
		for q, x := range parts {
			if q.arm == arm && slices.Contains(keys, q.key) && (q.velocity == q.held) == omitted && (stream < 0 || q.stream == stream) {
				v = append(v, x.sum())
			}
		}
		slices.Sort(v)
		return v.mean()
	}
	result, strikes, streams := newTable("Key Omitted Old Added Plain Knock Fresh"), newTable("Key Velocity Omitted Part Old Added Plain Knock Fresh"), newTable("Key Stream Old Added Plain Knock Fresh")
	for _, omitted := range []bool{true, false} {
		for _, k := range append(slices.Clone(top), 0) {
			keys, name := []int{k}, any(k)
			if k == 0 {
				keys, name = top, "mean"
			}
			row := []any{name, flag(omitted)}
			for _, arm := range arms {
				row = append(row, mean(arm, keys, omitted, -1))
			}
			result.add(row...)
			if !omitted {
				continue
			}
			for stream := range 3 {
				row := []any{name, stream}
				for _, arm := range arms {
					row = append(row, mean(arm, keys, true, stream))
				}
				streams.add(row...)
			}
		}
	}
	for _, k := range top {
		for _, omitted := range []bool{true, false} {
			for _, v := range dynamics {
				if omitted && v == 32 {
					continue
				}
				for i, name := range fields(limitsParts) {
					row := []any{k, v, flag(omitted), name}
					for _, arm := range arms {
						var x samples
						for _, h := range heightsSplits {
							for stream := range 3 {
								if (h == v) == omitted {
									x = append(x, parts[part{fit{arm, k, h, stream}, v}][i])
								}
							}
						}
						row = append(row, x.mean())
					}
					strikes.add(row...)
				}
			}
		}
	}

	fails := newTable("Arm Failed Training")
	failed := map[string]int{}
	for _, arm := range arms {
		var x samples
		for _, k := range top {
			for _, h := range heightsSplits {
				for stream := range 3 {
					r := sets[fit{arm, k, h, stream}]
					failed[arm] += 1 - r.i("Passes")
					x = append(x, r.f("Objective"))
				}
			}
		}
		fails.add(arm, failed[arm], x.mean())
	}

	verdict := newTable("Test Value Needed Passes")
	gain := func(a, b string, keys []int) float64 { return mean(a, keys, true, -1) - mean(b, keys, true, -1) }
	x := gain("added", "knock", top)
	first := x >= knockGain
	verdict.add("refit with the knock", x, knockGain, flag(first))
	y := gain("old", "plain", top)
	second := x > y
	verdict.add("ahead of the longer search", x-y, 0, flag(second))
	worst := math.Inf(-1)
	for _, k := range top {
		worst = max(worst, gain("knock", "added", []int{k}))
	}
	verdict.add("largest rise on a key", worst, knockLoss, flag(worst <= knockLoss))
	fourth := failed["knock"] <= failed["plain"]
	verdict.add("failed fits", failed["knock"], failed["plain"], flag(fourth))
	verdict.add("refit", "", "", flag(first && second && worst <= knockLoss && fourth))
	f["result"], f["streams"], f["strikes"], f["fails"], f["verdict"] = result.bytes(), streams.bytes(), strikes.bytes(), fails.bytes(), verdict.bytes()
	return f
}

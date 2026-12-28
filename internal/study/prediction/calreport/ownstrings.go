package calreport

import (
	"math"
	"slices"
	"strconv"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const (
	ownHalf = .5
	ownSame = .8
	ownKeys = 6
)

// ownStrings asks whether a second set of strings helps more at ff, as in
// threeDynamics, than at mf. It reads the first from the archive of that study.
func ownStrings(src string) files {
	f := raw(src, "own-chains own-scores own-settings")
	arms, middle := []string{"strings", "middle"}, []int{60, 62, 64, 67, 70, 73, 76, 81, 84}
	type fit struct {
		arm                string
		key, field, stream int
	}
	read := func(r row, arms ...string) fit {
		id := fit{r["Arm"], r.i("Key"), r.i("Field"), r.i("Stream")}
		kit.Assert(slices.Contains(arms, id.arm) && slices.Contains(middle, id.key) && slices.Contains(heightsSplits, id.field) && id.stream >= 0 && id.stream < 3, "own fit")
		return id
	}
	best, count, failed := map[fit]row{}, map[fit]int{}, map[string]int{}
	for _, r := range decode(f["own-chains"], "Arm Key Field Stream Chain Best Tried Accepted Objective Violation Passes Score32 Score80 Score127 Stiffness Loss Speed32 Speed127 LoudStiffness LoudLoss LoudSpeed32 LoudSpeed127 Position Mass Stretch Hz") {
		id := read(r, "middle", "soft")
		kit.Assert(math.Abs((r.f("Score32")+r.f("Score80")+r.f("Score127"))/3-r.f("Objective")) < 1e-6, "own objective")
		kit.Assert(r.i("Passes") == 0 || r.i("Passes") == 1, "own setting")
		count[id]++
		if r.i("Best") == 1 {
			kit.Assert(best[id] == nil, "own best")
			best[id] = r
			failed[id.arm] += 1 - r.i("Passes")
		}
	}
	// Soft counts only in streams in which all its fits were finished in time.
	done := map[int]bool{}
	for id := range best {
		if id.arm == "soft" {
			done[id.stream] = true
		}
	}
	fits := 54 + 18*len(done)
	kit.Assert(len(best) == fits && len(count) == fits, "own coverage")
	for _, n := range count {
		kit.Assert(n == 8, "own coverage")
	}
	type strike struct {
		fit
		velocity int
	}
	parts := map[strike]samples{}
	take := func(r row, id fit) {
		q := strike{id, r.i("Velocity")}
		kit.Assert(parts[q] == nil && slices.Contains(dynamics, q.velocity), "own strike")
		var v samples
		for _, c := range fields(limitsParts) {
			kit.Assert(r.f(c) >= 0, "own parts")
			v = append(v, r.f(c))
		}
		if b := best[id]; id.arm == "middle" || id.arm == "soft" {
			kit.Assert(b != nil, "own fit")
			kit.Assert(math.Abs(v.sum()-b.f("Score"+strconv.Itoa(q.velocity))) < 1e-6, "own score")
		}
		parts[q] = v
	}
	columns := "Arm Key Field Stream Velocity " + limitsParts + " Residual Error"
	for _, r := range decode(f["own-scores"], columns) {
		take(r, read(r, "middle", "soft"))
	}
	kit.Assert(len(parts) == 3*fits, "own coverage")
	for _, r := range decode(raw(root("three-dynamics-study"), "three-scores")["three-scores"], columns) {
		if r["Arm"] == "all" || r["Arm"] == "strings" {
			take(r, read(r, "all", "strings"))
		}
	}
	kit.Assert(len(parts) == 3*fits+324, "own coverage")

	// mean averages over some dynamics, keys, streams and parts, or all.
	mean := func(arm string, key, v, stream, part int) float64 {
		var x samples
		for _, w := range dynamics {
			for _, k := range middle {
				for _, h := range heightsSplits {
					for s := range 3 {
						if (v == 0 || w == v) && (key == 0 || k == key) && (stream < 0 || s == stream) {
							p := parts[strike{fit{arm, k, h, s}, w}]
							if part < 0 {
								x = append(x, p.sum())
							} else {
								x = append(x, p[part])
							}
						}
					}
				}
			}
		}
		return x.mean()
	}
	gain := func(arm string, key, v, stream int) float64 {
		return mean("all", key, v, stream, -1) - mean(arm, key, v, stream, -1)
	}
	result, streams, pieces := newTable("Key Velocity All Strings Middle StringsGain MiddleGain"), newTable("Stream Velocity StringsGain MiddleGain SoftGain"), newTable("Velocity Part All Strings Middle")
	for _, k := range append(slices.Clone(middle), 0) {
		for _, v := range append(slices.Clone(dynamics), 0) {
			row := []any{k, v, mean("all", k, v, -1, -1)}
			for _, arm := range arms {
				row = append(row, mean(arm, k, v, -1, -1))
			}
			for _, arm := range arms {
				row = append(row, gain(arm, k, v, -1))
			}
			result.add(row...)
		}
	}
	for s := range 3 {
		for _, v := range append(slices.Clone(dynamics), 0) {
			soft := any("")
			if done[s] {
				soft = gain("soft", 0, v, s)
			}
			streams.add(s, v, gain("strings", 0, v, s), gain("middle", 0, v, s), soft)
		}
	}
	for _, v := range dynamics {
		for i, part := range fields(limitsParts) {
			pieces.add(v, part, mean("all", 0, v, -1, i), mean("strings", 0, v, -1, i), mean("middle", 0, v, -1, i))
		}
	}
	// The same with soft, over its complete streams.
	var complete []int
	for s := range 3 {
		if done[s] {
			complete = append(complete, s)
		}
	}
	over := func(arm string, key, v, part int) float64 {
		var x samples
		for _, s := range complete {
			x = append(x, mean(arm, key, v, s, part))
		}
		return x.mean()
	}
	soft, softPieces := newTable("Key StringsGain MiddleGain SoftGain"), newTable("Velocity Part All Strings Middle Soft")
	if len(complete) > 0 {
		for _, k := range append(slices.Clone(middle), 0) {
			all := over("all", k, 0, -1)
			soft.add(k, all-over("strings", k, 0, -1), all-over("middle", k, 0, -1), all-over("soft", k, 0, -1))
		}
		for _, v := range dynamics {
			for i, part := range fields(limitsParts) {
				softPieces.add(v, part, over("all", 0, v, i), over("strings", 0, v, i), over("middle", 0, v, i), over("soft", 0, v, i))
			}
		}
	}

	// Up counts the fits of a key in which its own strings raise a number.
	type set struct {
		fit
		own int
	}
	sets := map[set]row{}
	numbers := "Cents Skew LossLeft LossMiddle LossRight Load Corner Tilt Slope"
	for _, r := range decode(f["own-settings"], "Arm Key Field Stream Own "+numbers) {
		id := set{read(r, "strings", "middle", "soft"), r.i("Own")}
		kit.Assert((id.arm != "soft" || done[id.stream]) && sets[id] == nil && (id.own == 0 || id.own == 1), "own strings")
		sets[id] = r
	}
	kit.Assert(len(sets) == 2*(54+fits), "own coverage")
	agree := newTable("Arm Key Number Up Down Change")
	for _, arm := range arms {
		for _, k := range middle {
			for _, name := range fields(numbers) {
				var change samples
				var up, down int
				for _, h := range heightsSplits {
					for s := range 3 {
						id := fit{arm, k, h, s}
						d := sets[set{id, 1}].f(name) - sets[set{id, 0}].f(name)
						up, down = up+flag(d > 0), down+flag(d < 0)
						change = append(change, d)
					}
				}
				agree.add(arm, k, name, up, down, change.mean())
			}
		}
	}

	verdict := newTable("Test Value Needed Passes")
	share := gain("middle", 0, 0, -1) / gain("strings", 0, 0, -1)
	later, ahead := 0, 0
	for s := range 3 {
		later += flag(gain("middle", 0, 0, s) < gain("strings", 0, 0, s))
	}
	for _, k := range middle {
		ahead += flag(gain("middle", k, 0, -1) < gain("strings", k, 0, -1))
	}
	verdict.add("share of the gain at ff", share, ownHalf, flag(share <= ownHalf))
	verdict.add("fits with less gain", later, 3, flag(later == 3))
	verdict.add("keys with less gain", ahead, ownKeys, flag(ahead >= ownKeys))
	verdict.add("loudness changes the strings", "", "", flag(share <= ownHalf && later == 3 && ahead >= ownKeys))
	verdict.add("only the freedom helps", share, ownSame, flag(share >= ownSame))
	var worst float64 // share of the gain if one key is left out
	for _, out := range middle {
		var own, other float64
		for _, k := range middle {
			if k != out {
				own, other = own+gain("strings", k, 0, -1), other+gain("middle", k, 0, -1)
			}
		}
		worst = max(worst, other/own)
	}
	verdict.add("highest share without one key", worst, "", "")
	verdict.add("complete streams of soft", len(complete), "", "")
	verdict.add("failed fits of middle", failed["middle"], "", "")
	f["result"], f["streams"], f["parts"], f["agree"], f["soft"], f["soft-parts"], f["verdict"] = result.bytes(), streams.bytes(), pieces.bytes(), agree.bytes(), soft.bytes(), softPieces.bytes(), verdict.bytes()
	return f
}

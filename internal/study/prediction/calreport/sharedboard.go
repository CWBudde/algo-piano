package calreport

import (
	"math"
	"slices"
	"strconv"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const shareGain = .015

// sharedBoard asks whether a soundboard that 27 other keys share suits a key
// that it has not heard better than the present one. It repeats the choice of
// the design, which the key itself must not influence.
func sharedBoard(src string) files {
	f := raw(src, "share-boards share-starts share-chains share-scores")
	fresh := []int{45, 48, 51, 55, 58, 61, 65, 68, 72, 75, 79, 82, 87}
	known := []int{43, 46, 50, 53, 57, 60, 62, 64, 67, 70, 73, 76, 81, 84, 88}
	keys := slices.Concat(fresh, known)
	slices.Sort(keys)
	arms := []string{"stored", "none", "new"}
	const designs = 48

	// The soundboards before strings and hammer follow.
	type place struct{ field, key int }
	boards := map[place][]row{}
	for _, r := range decode(f["share-boards"], "Field Key Design Nodes Smooth Penalty Stored None Own In Out") {
		p := place{r.i("Field"), r.i("Key")}
		kit.Assert(slices.Contains(heightsSplits, p.field) && slices.Contains(keys, p.key) && r.i("Design") == len(boards[p]), "share board")
		for _, c := range fields("Stored None Own In Out") {
			kit.Assert(r.f(c) > 0 && r.f(c) < 2, "share distance")
		}
		if b := boards[p]; len(b) > 0 {
			for _, c := range fields("Stored None Own") {
				kit.Assert(r[c] == b[0][c], "share board")
			}
		}
		first := boards[place{heightsSplits[0], keys[0]}]
		if n := r.i("Design"); n < len(first) {
			for _, c := range fields("Nodes Smooth Penalty") {
				kit.Assert(r[c] == first[n][c], "share design")
			}
		}
		boards[p] = append(boards[p], r)
	}
	kit.Assert(len(boards) == 2*len(keys), "share coverage")
	for _, b := range boards {
		kit.Assert(len(b) == designs, "share coverage")
	}
	average := func(field int, keys []int, design int, column string) float64 {
		var x samples
		for _, k := range keys {
			x = append(x, boards[place{field, k}][design].f(column))
		}
		return x.mean()
	}
	choice := func(field, key int) int {
		others := slices.DeleteFunc(slices.Clone(keys), func(k int) bool { return k == key })
		best := 0
		for n := range designs {
			if average(field, others, n, "Out") < average(field, others, best, "Out") {
				best = n
			}
		}
		return best
	}

	type fit struct {
		arm        string
		key, field int
	}
	ids := map[string]string{}
	for _, a := range arms {
		ids["share-"+a] = a
	}
	read := func(r row) fit {
		a, ok := ids[r["Arm"]]
		q := fit{a, r.i("Key"), r.i("Field")}
		kit.Assert(ok && slices.Contains(keys, q.key) && slices.Contains(heightsSplits, q.field) && (r["Stream"] == "" || r.i("Stream") == 0), "share fit")
		return q
	}
	start := map[fit]float64{}
	picked := map[place]int{}
	for _, r := range decode(f["share-starts"], "Arm Key Field Design Distance") {
		q := read(r)
		_, twice := start[q]
		n, column := -1, map[string]string{"stored": "Stored", "none": "None", "new": "Out"}[q.arm]
		p := place{q.field, q.key}
		if q.arm == "new" {
			n = choice(q.field, q.key)
			picked[p] = n
		}
		kit.Assert(!twice && r.i("Design") == n && math.Abs(r.f("Distance")-boards[p][max(n, 0)].f(column)) < 1e-7, "share choice")
		start[q] = r.f("Distance")
	}
	best, count := map[fit]row{}, map[fit]int{}
	for _, r := range decode(f["share-chains"], "Arm Key Field Stream Chain Best Tried Accepted Objective Violation Passes Score32 Score80 Score127 Stiffness Loss Speed32 Speed127 LoudStiffness LoudLoss LoudSpeed32 LoudSpeed127 Position Mass Stretch Hz") {
		q := read(r)
		x := samples{r.f("Score32"), r.f("Score80"), r.f("Score127")}
		kit.Assert(math.Abs(x.mean()-r.f("Objective")) < 1e-6, "share objective")
		kit.Assert(r.i("Passes") == 0 || r.i("Passes") == 1, "share setting")
		count[q]++
		if r.i("Best") == 1 {
			kit.Assert(best[q] == nil, "share best")
			best[q] = r
		}
	}
	kit.Assert(len(start) == 6*len(keys) && len(best) == len(start) && len(count) == len(start), "share coverage")
	for _, n := range count {
		kit.Assert(n == 8, "share coverage")
	}
	type strike struct {
		fit
		velocity int
	}
	parts := map[strike]samples{}
	for _, r := range decode(f["share-scores"], "Arm Key Field Stream Velocity "+limitsParts+" Residual Error") {
		q := strike{read(r), r.i("Velocity")}
		kit.Assert(parts[q] == nil && slices.Contains(dynamics, q.velocity), "share strike")
		var v samples
		for _, c := range fields(limitsParts) {
			kit.Assert(r.f(c) >= 0, "share parts")
			v = append(v, r.f(c))
		}
		kit.Assert(math.Abs(v.sum()-best[q.fit].f("Score"+strconv.Itoa(q.velocity))) < 1e-6, "share score")
		parts[q] = v
	}
	kit.Assert(len(parts) == 3*len(start), "share coverage")

	// after is the distance once strings and hammer have followed. A zero
	// field stands for both.
	after := func(arm string, keys []int, field int) float64 {
		var x samples
		for _, k := range keys {
			for _, h := range heightsSplits {
				if field == 0 || field == h {
					for _, v := range dynamics {
						x = append(x, parts[strike{fit{arm, k, h}, v}].sum())
					}
				}
			}
		}
		return x.mean()
	}
	before := func(arm string, keys []int) float64 {
		var x samples
		for _, k := range keys {
			for _, h := range heightsSplits {
				x = append(x, start[fit{arm, k, h}])
			}
		}
		return x.mean()
	}
	table := newTable("Design Field Nodes Smooth Penalty HeardFresh LeftOutFresh LeftOutKnown LeftOut Chosen")
	for _, h := range heightsSplits {
		chosen := map[int]int{}
		for _, k := range keys {
			chosen[picked[place{h, k}]]++
		}
		for n := range designs {
			r := boards[place{h, keys[0]}][n]
			table.add(n, h, r["Nodes"], r["Smooth"], r["Penalty"], average(h, fresh, n, "In"), average(h, fresh, n, "Out"), average(h, known, n, "Out"), average(h, keys, n, "Out"), chosen[n])
		}
	}
	type group struct {
		name any
		keys []int
	}
	var groups []group
	for _, k := range keys {
		groups = append(groups, group{k, []int{k}})
	}
	groups = append(groups, group{"45-55", fresh[:4]}, group{"58-87", fresh[4:]}, group{"fresh", fresh}, group{"known", known}, group{"all", keys})
	result := newTable("Key StoredBefore NoneBefore NewBefore Stored None New Failed")
	pieces := newTable("Key Board " + limitsParts)
	for _, g := range groups {
		var failed int
		for _, k := range g.keys {
			for _, h := range heightsSplits {
				failed += 1 - best[fit{"new", k, h}].i("Passes")
			}
		}
		result.add(g.name, before("stored", g.keys), before("none", g.keys), before("new", g.keys), after("stored", g.keys, 0), after("none", g.keys, 0), after("new", g.keys, 0), failed)
		for _, a := range arms {
			line := []any{g.name, a}
			for i := range fields(limitsParts) {
				var x samples
				for _, k := range g.keys {
					for _, h := range heightsSplits {
						for _, v := range dynamics {
							x = append(x, parts[strike{fit{a, k, h}, v}][i])
						}
					}
				}
				line = append(line, x.mean())
			}
			pieces.add(line...)
		}
	}
	both := newTable("Field Stored None New")
	safe := 1
	for _, h := range heightsSplits {
		both.add(h, after("stored", fresh, h), after("none", fresh, h), after("new", fresh, h))
		safe = min(safe, flag(after("new", fresh, h) < after("stored", fresh, h)))
		for _, k := range keys {
			safe = min(safe, best[fit{"new", k, h}].i("Passes"))
		}
	}
	verdict := newTable("Question Value Needed Passes")
	x, y := after("stored", fresh, 0)-after("new", fresh, 0), after("none", fresh, 0)-after("new", fresh, 0)
	verdict.add("better than the present soundboard by", x, shareGain, flag(x >= shareGain))
	verdict.add("better than none by", y, shareGain, flag(y >= shareGain))
	verdict.add("in both fits and within all limits", safe, 1, safe)
	f["designs"], f["result"], f["parts"], f["fits"], f["verdict"] = table.bytes(), result.bytes(), pieces.bytes(), both.bytes(), verdict.bytes()
	return f
}

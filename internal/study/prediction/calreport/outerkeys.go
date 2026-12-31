package calreport

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const (
	outerCost = .015
	outerGoal = .25
)

// outerKeys asks whether one setting plays pp, mf and ff on the nine plain
// development keys outside threeDynamics, and how close all eighteen are. It
// reads the other nine from the archive of that study. The first run left the
// second direction of the strings out on 88 and 93, against its own plan. The
// fits named two repeat them with it and count. First lists the first run.
func outerKeys(src string) files {
	f := raw(src, "outer-chains outer-scores")
	arms := []string{"mf", "ff", "all"}
	outer, middle := []int{43, 46, 50, 53, 57, 88, 93, 98, 101}, []int{60, 62, 64, 67, 70, 73, 76, 81, 84}
	twice := []int{88, 93}
	type fit struct {
		two                bool // repeated with the second direction
		arm                string
		key, field, stream int
	}
	read := func(r row, keys []int) fit {
		arm, two := strings.CutPrefix(r["Arm"], "two-")
		id := fit{two, arm, r.i("Key"), r.i("Field"), r.i("Stream")}
		kit.Assert((!two || slices.Contains(twice, id.key)) && (id.arm == "old" || slices.Contains(arms, id.arm)) && slices.Contains(keys, id.key) && slices.Contains(heightsSplits, id.field) && id.stream >= 0 && id.stream < 3, "outer fit")
		return id
	}
	hears := func(arm string, v int) bool { return !(arm == "mf" && v == 127 || arm == "ff" && v == 80) }

	best, count := map[fit]row{}, map[fit]int{}
	for _, r := range decode(f["outer-chains"], "Arm Key Field Stream Chain Best Tried Accepted Objective Violation Passes Score32 Score80 Score127 Stiffness Loss Speed32 Speed127 LoudStiffness LoudLoss LoudSpeed32 LoudSpeed127 Position Mass Stretch Hz") {
		id := read(r, outer)
		kit.Assert(id.arm != "old", "outer fit")
		var heard samples
		for _, v := range dynamics {
			if hears(id.arm, v) {
				heard = append(heard, r.f("Score"+strconv.Itoa(v)))
			}
		}
		kit.Assert(math.Abs(heard.mean()-r.f("Objective")) < 1e-6, "outer objective")
		kit.Assert(r.i("Passes") == 0 || r.i("Passes") == 1, "outer setting")
		count[id]++
		if r.i("Best") == 1 {
			kit.Assert(best[id] == nil, "outer best")
			best[id] = r
		}
	}
	kit.Assert(len(best) == 198 && len(count) == 198, "outer coverage")
	for _, n := range count {
		kit.Assert(n == 8, "outer coverage")
	}
	type strike struct {
		fit
		velocity int
	}
	parts := map[strike]samples{}
	take := func(r row, keys []int) {
		q := strike{read(r, keys), r.i("Velocity")}
		kit.Assert(parts[q] == nil && slices.Contains(dynamics, q.velocity), "outer strike")
		var v samples
		for _, c := range fields(limitsParts) {
			kit.Assert(r.f(c) >= 0, "outer parts")
			v = append(v, r.f(c))
		}
		if b := best[q.fit]; q.arm != "old" && slices.Contains(outer, q.key) {
			kit.Assert(math.Abs(v.sum()-b.f("Score"+strconv.Itoa(q.velocity))) < 1e-6, "outer score")
		}
		parts[q] = v
	}
	columns := "Arm Key Field Stream Velocity " + limitsParts + " Residual Error"
	for _, r := range decode(f["outer-scores"], columns) {
		take(r, outer)
	}
	kit.Assert(len(parts) == 792, "outer coverage")
	for _, r := range decode(raw(root("three-dynamics-study"), "three-scores")["three-scores"], columns) {
		if r["Arm"] == "old" || slices.Contains(arms, r["Arm"]) {
			take(r, middle)
		}
	}
	kit.Assert(len(parts) == 1440, "outer coverage")

	first := false // use the first run on 88 and 93
	two := func(k int) bool { return !first && slices.Contains(twice, k) }

	// mean averages one arm over keys, some fields and streams and parts. A
	// zero or negative argument stands for all.
	mean := func(arm string, keys []int, v, field, stream, part int) float64 {
		var x samples
		for _, k := range keys {
			for _, h := range heightsSplits {
				for s := range 3 {
					if (field == 0 || h == field) && (stream < 0 || s == stream) {
						p := parts[strike{fit{two(k), arm, k, h, s}, v}]
						if part < 0 {
							x = append(x, p.sum())
						} else {
							x = append(x, p[part])
						}
					}
				}
			}
		}
		return x.mean()
	}
	whole := func(arm string, keys []int, stream int) float64 {
		var x samples
		for _, v := range dynamics {
			x = append(x, mean(arm, keys, v, 0, stream, -1))
		}
		return x.mean()
	}
	// alone is the mean of the strikes that mf and ff heard, as in
	// threeDynamics.
	alone := func(keys []int, stream int) float64 {
		pp := (mean("mf", keys, 32, 0, stream, -1) + mean("ff", keys, 32, 0, stream, -1)) / 2
		return (pp + mean("mf", keys, 80, 0, stream, -1) + mean("ff", keys, 127, 0, stream, -1)) / 3
	}
	// unheard is the distance of the strike that neither fit nor field heard.
	unheard := func(keys []int, v int) float64 {
		return mean(map[int]string{80: "ff", 127: "mf"}[v], keys, v, v, -1, -1)
	}
	every := slices.Concat(outer[:5], middle, outer[5:])
	type group struct {
		name any
		keys []int
	}
	var each []group
	for _, k := range every {
		each = append(each, group{k, []int{k}})
	}
	means := []group{{"43-57", outer[:5]}, {"60-84", middle}, {"88-101", outer[5:]}, {"mean", every}}

	result := newTable("Key Alone All Cost Pp Mf Ff UnheardMf UnheardFf")
	streams, pieces := newTable("Keys Stream Alone All"), newTable("Key Velocity "+limitsParts)
	for _, g := range slices.Concat(each, means) {
		a, x := alone(g.keys, -1), whole("all", g.keys, -1)
		row := []any{g.name, a, x, x - a}
		for _, v := range dynamics {
			row = append(row, mean("all", g.keys, v, 0, -1, -1))
			part := []any{g.name, v}
			for i := range fields(limitsParts) {
				part = append(part, mean("all", g.keys, v, 0, -1, i))
			}
			pieces.add(part...)
		}
		result.add(append(row, unheard(g.keys, 80), unheard(g.keys, 127))...)
	}
	for _, g := range means {
		for s := range 3 {
			streams.add(g.name, s, alone(g.keys, s), whole("all", g.keys, s))
		}
	}
	// spread lists the best and worst of the six fits of a key to all three.
	spread := newTable("Key Old All Least Most Failed")
	for _, k := range outer {
		var x samples
		var failed int
		for _, h := range heightsSplits {
			for s := range 3 {
				x = append(x, best[fit{two(k), "all", k, h, s}].f("Objective"))
				for _, arm := range arms {
					failed += 1 - best[fit{two(k), arm, k, h, s}].i("Passes")
				}
			}
		}
		spread.add(k, whole("old", []int{k}, -1), x.mean(), slices.Min(x), slices.Max(x), failed)
	}

	// decide applies the rules to the counted fits or to the first run.
	decide := func() []byte {
		verdict := newTable("Question Test Value Needed Passes")
		good := 0
		for _, k := range outer {
			cost := whole("all", []int{k}, -1) - alone([]int{k}, -1)
			good += flag(cost <= outerCost)
			verdict.add("one setting", "cost of "+strconv.Itoa(k), cost, outerCost, flag(cost <= outerCost))
		}
		verdict.add("one setting", "keys", good, len(outer), flag(good == len(outer)))
		x := whole("all", every, -1)
		verdict.add("goal", "mean of eighteen keys", x, outerGoal, flag(x <= outerGoal))
		return verdict.bytes()
	}
	f["verdict"] = decide()
	first = true
	f["first"] = decide()
	before := newTable("Key Alone All Cost Pp Mf Ff UnheardMf UnheardFf")
	for _, k := range twice {
		g := []int{k}
		a, x := alone(g, -1), whole("all", g, -1)
		before.add(k, a, x, x-a, mean("all", g, 32, 0, -1, -1), mean("all", g, 80, 0, -1, -1), mean("all", g, 127, 0, -1, -1), unheard(g, 80), unheard(g, 127))
	}
	f["firstkeys"] = before.bytes()
	f["result"], f["streams"], f["parts"], f["spread"] = result.bytes(), streams.bytes(), pieces.bytes(), spread.bytes()
	return f
}

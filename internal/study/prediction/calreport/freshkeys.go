package calreport

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const freshGoal = .25

// freshKeys asks whether the search and the soundboard also work on 13 keys
// that did not shape them. It compares them with the development keys from
// 43 to 88 in the archives of threeDynamics and outerKeys, and six of these
// with their repetition from a calibration of their neighbours.
func freshKeys(src string) files {
	f := raw(src, "control-chains control-scores fresh-chains fresh-scores")
	arms := []string{"mf", "ff", "all"}
	fresh, control := []int{45, 48, 51, 55, 58, 61, 65, 68, 72, 75, 79, 82, 87}, []int{46, 53, 62, 67, 73, 81}
	known := []int{43, 46, 50, 53, 57, 60, 62, 64, 67, 70, 73, 76, 81, 84, 88}
	type fit struct {
		set, arm           string
		key, field, stream int
	}
	hears := func(arm string, v int) bool { return !(arm == "mf" && v == 127 || arm == "ff" && v == 80) }

	// Names of the arms in the files of each set.
	ids := map[string]map[string]fit{"fresh": {}, "control": {}, "known": {}}
	for _, arm := range arms {
		ids["fresh"]["fresh-"+arm] = fit{set: "fresh", arm: arm}
		ids["known"][arm] = fit{set: "known", arm: arm}
	}
	ids["control"]["control-all"] = fit{set: "control", arm: "all"}
	keys := map[string][]int{"fresh": fresh, "control": control, "known": known}
	read := func(r row, set string) fit {
		id, ok := ids[set][r["Arm"]]
		id.key, id.field, id.stream = r.i("Key"), r.i("Field"), r.i("Stream")
		streams := 3
		if set == "control" {
			streams = 1
		}
		kit.Assert(ok && slices.Contains(keys[set], id.key) && slices.Contains(heightsSplits, id.field) && id.stream >= 0 && id.stream < streams, "fresh fit")
		return id
	}

	best, count := map[fit]row{}, map[fit]int{}
	for _, set := range []string{"control", "fresh"} {
		for _, r := range decode(f[set+"-chains"], "Arm Key Field Stream Chain Best Tried Accepted Objective Violation Passes Score32 Score80 Score127 Stiffness Loss Speed32 Speed127 LoudStiffness LoudLoss LoudSpeed32 LoudSpeed127 Position Mass Stretch Hz") {
			id := read(r, set)
			var heard samples
			for _, v := range dynamics {
				if hears(id.arm, v) {
					heard = append(heard, r.f("Score"+strconv.Itoa(v)))
				}
			}
			kit.Assert(math.Abs(heard.mean()-r.f("Objective")) < 1e-6, "fresh objective")
			kit.Assert(r.i("Passes") == 0 || r.i("Passes") == 1, "fresh setting")
			count[id]++
			if r.i("Best") == 1 {
				kit.Assert(best[id] == nil, "fresh best")
				best[id] = r
			}
		}
	}
	kit.Assert(len(best) == 246 && len(count) == 246, "fresh coverage")
	for _, n := range count {
		kit.Assert(n == 8, "fresh coverage")
	}

	type strike struct {
		fit
		velocity int
	}
	parts := map[strike]samples{}
	take := func(r row, set string) {
		q := strike{read(r, set), r.i("Velocity")}
		kit.Assert(parts[q] == nil && slices.Contains(dynamics, q.velocity), "fresh strike")
		var v samples
		for _, c := range fields(limitsParts) {
			kit.Assert(r.f(c) >= 0, "fresh parts")
			v = append(v, r.f(c))
		}
		if set != "known" {
			kit.Assert(math.Abs(v.sum()-best[q.fit].f("Score"+strconv.Itoa(q.velocity))) < 1e-6, "fresh score")
		}
		parts[q] = v
	}
	columns := "Arm Key Field Stream Velocity " + limitsParts + " Residual Error"
	for _, set := range []string{"control", "fresh"} {
		for _, r := range decode(f[set+"-scores"], columns) {
			take(r, set)
		}
	}
	for _, study := range []string{"three-dynamics-study/three-scores", "outer-keys-study/outer-scores"} {
		dir, name, _ := strings.Cut(study, "/")
		for _, r := range decode(raw(root(dir), name)[name], columns) {
			// No key up to 88 counts with the second direction here, because
			// no fresh key has it.
			if _, ok := ids["known"][r["Arm"]]; ok && r.i("Key") <= 88 {
				take(r, "known")
			}
		}
	}
	kit.Assert(len(parts) == 3*(246+len(known)*18), "fresh coverage")

	// mean averages one arm over keys, some fields and streams and parts. A
	// zero field, negative stream or negative part stands for all.
	mean := func(set, arm string, keys []int, v, field, stream, part int) float64 {
		var x samples
		for _, k := range keys {
			for _, h := range heightsSplits {
				for s := range 3 {
					if (field == 0 || h == field) && (stream < 0 || s == stream) {
						p, ok := parts[strike{fit{set, arm, k, h, s}, v}]
						kit.Assert(ok, "fresh coverage")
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
	whole := func(set, arm string, keys []int, field, stream int) float64 {
		var x samples
		for _, v := range dynamics {
			x = append(x, mean(set, arm, keys, v, field, stream, -1))
		}
		return x.mean()
	}
	// alone is the mean of the strikes that mf and ff heard, and unheard the
	// distance of a strike in the field without this dynamic, as in outerKeys.
	alone := func(set string, keys []int) float64 {
		pp := (mean(set, "mf", keys, 32, 0, -1, -1) + mean(set, "ff", keys, 32, 0, -1, -1)) / 2
		return (pp + mean(set, "mf", keys, 80, 0, -1, -1) + mean(set, "ff", keys, 127, 0, -1, -1)) / 3
	}
	unheard := func(set string, keys []int, v int) float64 {
		return mean(set, map[int]string{80: "ff", 127: "mf"}[v], keys, v, v, -1, -1)
	}

	type group struct {
		set  string
		name any
		keys []int
	}
	groups := []group{}
	for _, k := range fresh {
		groups = append(groups, group{"fresh", k, []int{k}})
	}
	groups = append(groups,
		group{"fresh", "45-58", fresh[:5]}, group{"fresh", "61-87", fresh[5:]}, group{"fresh", "mean", fresh},
		group{"known", "43-57", known[:5]}, group{"known", "60-88", known[5:]}, group{"known", "46-84", known[1:14]}, group{"known", "mean", known})
	result := newTable("Set Key Alone All Cost Pp Mf Ff UnheardMf UnheardFf Field80 Field127")
	pieces := newTable("Set Key Velocity " + limitsParts)
	for _, g := range groups {
		a, x := alone(g.set, g.keys), whole(g.set, "all", g.keys, 0, -1)
		row := []any{g.set, g.name, a, x, x - a}
		for _, v := range dynamics {
			row = append(row, mean(g.set, "all", g.keys, v, 0, -1, -1))
			part := []any{g.set, g.name, v}
			for i := range fields(limitsParts) {
				part = append(part, mean(g.set, "all", g.keys, v, 0, -1, i))
			}
			pieces.add(part...)
		}
		row = append(row, unheard(g.set, g.keys, 80), unheard(g.set, g.keys, 127))
		for _, h := range heightsSplits {
			row = append(row, whole(g.set, "all", g.keys, h, -1))
		}
		result.add(row...)
	}

	// spread lists the best and worst of the six fits of a key to all three.
	spread := newTable("Key All Least Most Failed")
	for _, k := range fresh {
		var x samples
		var failed int
		for _, h := range heightsSplits {
			for s := range 3 {
				x = append(x, best[fit{"fresh", "all", k, h, s}].f("Objective"))
				for _, arm := range arms {
					failed += 1 - best[fit{"fresh", arm, k, h, s}].i("Passes")
				}
			}
		}
		spread.add(k, x.mean(), slices.Min(x), slices.Max(x), failed)
	}
	streams := newTable("Stream All")
	for s := range 3 {
		streams.add(s, whole("fresh", "all", fresh, 0, s))
	}

	// repeat compares the control with stream 0 of the earlier fits.
	repeat := newTable("Key Before Repeated Loss Passes")
	var before, after samples
	for _, k := range control {
		var x samples
		pass := 1
		for _, h := range heightsSplits {
			b := best[fit{"control", "all", k, h, 0}]
			x = append(x, b.f("Objective"))
			pass = min(pass, b.i("Passes"))
		}
		a := whole("known", "all", []int{k}, 0, 0)
		before, after = append(before, a), append(after, x.mean())
		repeat.add(k, a, x.mean(), x.mean()-a, pass)
	}
	repeat.add("mean", before.mean(), after.mean(), after.mean()-before.mean(), "")

	verdict := newTable("Question Value Needed Passes")
	x := whole("fresh", "all", fresh, 0, -1)
	verdict.add("mean of thirteen keys", x, freshGoal, flag(x <= freshGoal))
	f["result"], f["parts"], f["spread"], f["streams"], f["control"], f["verdict"] = result.bytes(), pieces.bytes(), spread.bytes(), streams.bytes(), repeat.bytes(), verdict.bytes()
	return f
}

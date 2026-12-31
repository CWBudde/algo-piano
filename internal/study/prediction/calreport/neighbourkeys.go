package calreport

import (
	"math"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const neighbourGoal = .25

// neighbourKeys asks whether a key can take strings and hammer from the
// fitted keys on both sides. Old and own settings come from the archives of
// threeDynamics and outerKeys.
func neighbourKeys(src string) files {
	f := raw(src, "neighbour-scores")
	arms := fields("own both strings hammer nearest tuning decay bridge stretch contact law")
	keys := []int{46, 50, 53, 57, 60, 62, 64, 67, 70, 73, 76, 81, 84}
	type strike struct {
		arm                          string
		key, field, stream, velocity int
	}
	parts, broken := map[strike]samples{}, map[string]samples{}
	read := func(r row) strike {
		q := strike{r["Arm"], r.i("Key"), r.i("Field"), r.i("Stream"), r.i("Velocity")}
		kit.Assert(slices.Contains(heightsSplits, q.field) && q.stream >= 0 && q.stream < 3 && slices.Contains(dynamics, q.velocity) && parts[q] == nil, "neighbour strike")
		var v samples
		for _, c := range fields(limitsParts) {
			kit.Assert(r.f(c) >= 0, "neighbour parts")
			v = append(v, r.f(c))
		}
		parts[q] = v
		return q
	}
	for _, r := range decode(f["neighbour-scores"], "Arm Key Field Stream Velocity "+limitsParts+" Excess Error") {
		q := read(r)
		kit.Assert(slices.Contains(arms, q.arm) && slices.Contains(keys, q.key), "neighbour arm")
		kit.Assert(r.f("Error") < 1e-6 && r.f("Excess") >= 0, "neighbour check")
		broken[q.arm] = append(broken[q.arm], float64(flag(r.f("Excess") > 1e-6)))
	}
	kit.Assert(len(parts) == len(arms)*len(keys)*18, "neighbour coverage")
	columns := "Arm Key Field Stream Velocity " + limitsParts + " Residual Error"
	for _, file := range [][2]string{{"three-dynamics-study", "three-scores"}, {"outer-keys-study", "outer-scores"}} {
		for _, r := range decode(raw(root(file[0]), file[1])[file[1]], columns) {
			if (r["Arm"] == "old" || r["Arm"] == "all") && slices.Contains(keys, r.i("Key")) {
				q := read(r)
				if q.arm == "all" {
					own := parts[strike{"own", q.key, q.field, q.stream, q.velocity}]
					for i, x := range parts[q] {
						kit.Assert(math.Abs(x-own[i]) < 1e-7, "neighbour own")
					}
				}
			}
		}
	}
	kit.Assert(len(parts) == (len(arms)+2)*len(keys)*18, "neighbour coverage")

	// mean averages one arm. A negative argument stands for all.
	mean := func(arm string, key, stream, velocity, part int) float64 {
		var x samples
		for _, k := range keys {
			for _, h := range heightsSplits {
				for s := range 3 {
					for _, v := range dynamics {
						if (key < 0 || k == key) && (stream < 0 || s == stream) && (velocity < 0 || v == velocity) {
							p := parts[strike{arm, k, h, s, v}]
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
	all := append([]string{"old"}, arms...)
	result := newTable("Key Old Own Both Strings Hammer Nearest Tuning Decay Bridge Stretch Contact Law")
	for _, k := range append(slices.Clone(keys), -1) {
		line := []any{k}
		if k < 0 {
			line[0] = "mean"
		}
		for _, a := range all {
			line = append(line, mean(a, k, -1, -1, -1))
		}
		result.add(line...)
	}
	summary := newTable("Arm Mean Loss Stream0 Stream1 Stream2 Pp Mf Ff " + limitsParts + " Uneven")
	for _, a := range all {
		x := mean(a, -1, -1, -1, -1)
		line := []any{a, x, x - mean("own", -1, -1, -1, -1)}
		for s := range 3 {
			line = append(line, mean(a, -1, s, -1, -1))
		}
		for _, v := range dynamics {
			line = append(line, mean(a, -1, -1, v, -1))
		}
		for i := range fields(limitsParts) {
			line = append(line, mean(a, -1, -1, -1, i))
		}
		if a == "old" {
			line = append(line, "") // not measured
		} else {
			line = append(line, broken[a].mean())
		}
		summary.add(line...)
	}
	x, before := mean("both", -1, -1, -1, -1), mean("old", -1, -1, -1, -1)
	verdict := newTable("Question Value Needed Passes")
	verdict.add("goal", x, neighbourGoal, flag(x <= neighbourGoal))
	verdict.add("closer than before", x, before, flag(x < before))
	f["result"], f["arms"], f["verdict"] = result.bytes(), summary.bytes(), verdict.bytes()
	return f
}

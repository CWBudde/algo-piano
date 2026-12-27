package calreport

import (
	"math"
	"slices"
	"strconv"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const (
	threeClosed = .7
	threeCost   = .015
	threeGain   = .02 / 3
	threeKeys   = 6
	threeFree   = .01
)

// threeDynamics asks whether one setting of a key plays pp, mf and ff, or
// whether ff needs a hammer or strings of its own.
func threeDynamics(src string) files {
	f := raw(src, "three-chains three-scores")
	arms, middle := []string{"mf", "ff", "all", "hammer", "strings"}, []int{60, 62, 64, 67, 70, 73, 76, 81, 84}
	type fit struct {
		arm                string
		key, field, stream int
	}
	read := func(r row) fit {
		id := fit{r["Arm"], r.i("Key"), r.i("Field"), r.i("Stream")}
		kit.Assert((id.arm == "old" || slices.Contains(arms, id.arm)) && slices.Contains(middle, id.key) && slices.Contains(heightsSplits, id.field) && id.stream >= 0 && id.stream < 3, "three fit")
		return id
	}
	hears := func(arm string, v int) bool { return !(arm == "mf" && v == 127 || arm == "ff" && v == 80) }

	best, count := map[fit]row{}, map[fit]int{}
	for _, r := range decode(f["three-chains"], "Arm Key Field Stream Chain Best Tried Accepted Objective Violation Passes Score32 Score80 Score127 Stiffness Loss Speed32 Speed127 LoudStiffness LoudLoss LoudSpeed32 LoudSpeed127 Position Mass Stretch Hz") {
		id := read(r)
		kit.Assert(id.arm != "old", "three fit")
		var heard samples
		for _, v := range dynamics {
			if hears(id.arm, v) {
				heard = append(heard, r.f("Score"+strconv.Itoa(v)))
			}
		}
		kit.Assert(math.Abs(heard.mean()-r.f("Objective")) < 1e-6, "three objective")
		kit.Assert(r.i("Passes") == 0 || r.i("Passes") == 1, "three setting")
		count[id]++
		if r.i("Best") == 1 {
			kit.Assert(best[id] == nil, "three best")
			best[id] = r
		}
	}
	kit.Assert(len(best) == 270 && len(count) == 270, "three coverage")
	for _, n := range count {
		kit.Assert(n == 8, "three coverage")
	}
	type strike struct {
		fit
		velocity int
	}
	parts := map[strike]samples{}
	for _, r := range decode(f["three-scores"], "Arm Key Field Stream Velocity "+limitsParts+" Residual Error") {
		q := strike{read(r), r.i("Velocity")}
		kit.Assert(parts[q] == nil && slices.Contains(dynamics, q.velocity), "three strike")
		var v samples
		for _, c := range fields(limitsParts) {
			kit.Assert(r.f(c) >= 0, "three parts")
			v = append(v, r.f(c))
		}
		kit.Assert(q.arm == "old" || math.Abs(v.sum()-best[q.fit].f("Score"+strconv.Itoa(q.velocity))) < 1e-6, "three score")
		parts[q] = v
	}
	kit.Assert(len(parts) == 972, "three coverage")

	// mean averages a dynamic over keys, both fields and some streams. A zero
	// or negative argument stands for all.
	mean := func(arm string, key, v, stream, part int) float64 {
		var x samples
		for _, k := range middle {
			for _, h := range heightsSplits {
				for s := range 3 {
					if (key == 0 || k == key) && (stream < 0 || s == stream) {
						p := parts[strike{fit{arm, k, h, s}, v}]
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
	whole := func(arm string, key, stream int) float64 {
		var x samples
		for _, v := range dynamics {
			x = append(x, mean(arm, key, v, stream, -1))
		}
		return x.mean()
	}
	// alone is the mean of the strikes that mf and ff heard.
	alone := func(key, stream int) float64 {
		pp := (mean("mf", key, 32, stream, -1) + mean("ff", key, 32, stream, -1)) / 2
		return (pp + mean("mf", key, 80, stream, -1) + mean("ff", key, 127, stream, -1)) / 3
	}
	other := map[int][2]string{80: {"ff", "mf"}, 127: {"mf", "ff"}} // omitted, heard
	// unheard is the distance of a strike that neither the strings and the
	// hammer nor the field of a fit have heard.
	unheard := func(old bool, key, held, stream int) float64 {
		arm := map[int]string{80: "ff", 127: "mf"}[held]
		if old {
			arm = "old"
		}
		return parts[strike{fit{arm, key, held, stream}, held}].sum()
	}
	free := func(old bool, key, held, stream int) float64 {
		var x samples
		for _, k := range middle {
			for _, h := range heightsSplits {
				for s := range 3 {
					if (key == 0 || k == key) && (held == 0 || h == held) && (stream < 0 || s == stream) {
						x = append(x, unheard(old, k, h, s))
					}
				}
			}
		}
		return x.mean()
	}
	name := func(key int) any {
		if key == 0 {
			return "mean"
		}
		return key
	}
	each := append(slices.Clone(middle), 0)

	prediction := newTable("Key Old80 New80 Old127 New127 Old New")
	for _, k := range each {
		prediction.add(name(k), free(true, k, 80, -1), free(false, k, 80, -1), free(true, k, 127, -1), free(false, k, 127, -1), free(true, k, 0, -1), free(false, k, 0, -1))
	}
	result := newTable("Key Alone All Hammer Strings AllCost HammerGain StringsGain")
	gaps := newTable("Key Velocity Omitted Heard All Hammer Strings Gap Closed")
	for _, k := range each {
		a := whole("all", k, -1)
		result.add(name(k), alone(k, -1), a, whole("hammer", k, -1), whole("strings", k, -1), a-alone(k, -1), a-whole("hammer", k, -1), a-whole("strings", k, -1))
		for _, v := range []int{80, 127} {
			o, h, x := mean(other[v][0], k, v, -1, -1), mean(other[v][1], k, v, -1, -1), mean("all", k, v, -1, -1)
			gaps.add(name(k), v, o, h, x, mean("hammer", k, v, -1, -1), mean("strings", k, v, -1, -1), o-h, (o-x)/(o-h))
		}
	}
	pieces := newTable("Velocity Part Mf Ff All Hammer Strings")
	for _, v := range dynamics {
		for i, part := range fields(limitsParts) {
			row := []any{v, part}
			for _, arm := range arms {
				row = append(row, mean(arm, 0, v, -1, i))
			}
			pieces.add(row...)
		}
	}
	streams, fails := newTable("Stream Alone All Hammer Strings"), newTable("Arm Failed Training")
	for s := range 3 {
		streams.add(s, alone(0, s), whole("all", 0, s), whole("hammer", 0, s), whole("strings", 0, s))
	}
	for _, arm := range arms {
		var x samples
		var failed int
		for _, k := range middle {
			for _, h := range heightsSplits {
				for s := range 3 {
					r := best[fit{arm, k, h, s}]
					failed += 1 - r.i("Passes")
					x = append(x, r.f("Objective"))
				}
			}
		}
		fails.add(arm, failed, x.mean())
	}

	verdict := newTable("Question Test Value Needed Passes")
	omitted, heard := mean("mf", 0, 127, -1, -1), mean("ff", 0, 127, -1, -1)
	closed, cost := (omitted-mean("all", 0, 127, -1, -1))/(omitted-heard), whole("all", 0, -1)-alone(0, -1)
	verdict.add("open", "gap closed at ff", closed, threeClosed, flag(closed >= threeClosed))
	verdict.add("open", "cost of all three", cost, threeCost, flag(cost <= threeCost))
	verdict.add("open", "", "", "", flag(closed >= threeClosed && cost <= threeCost))
	gain := func(arm string, key, stream int) float64 {
		return whole("all", key, stream) - whole(arm, key, stream)
	}
	for i, arm := range []string{"hammer", "strings"} {
		rival := []string{"strings", "hammer"}[i]
		g, least, ahead := gain(arm, 0, -1), math.Inf(1), 0
		for s := range 3 {
			least = min(least, gain(arm, 0, s))
		}
		for _, k := range middle {
			if gain(arm, k, -1) >= threeGain {
				ahead++
			}
		}
		more := g - gain(rival, 0, -1)
		verdict.add(arm, "gain", g, threeGain, flag(g >= threeGain))
		verdict.add(arm, "least gain of a stream", least, threeGain, flag(least >= threeGain))
		verdict.add(arm, "keys that gain", ahead, threeKeys, flag(ahead >= threeKeys))
		verdict.add(arm, "ahead of "+rival, more, 0, flag(more > 0))
		verdict.add(arm, "", "", "", flag(g >= threeGain && least >= threeGain && ahead >= threeKeys && more > 0))
	}
	nearer, least := free(true, 0, 0, -1)-free(false, 0, 0, -1), math.Inf(1)
	for s := range 3 {
		least = min(least, free(true, 0, 0, s)-free(false, 0, 0, s))
	}
	verdict.add("held back", "closer on omitted strikes", nearer, threeFree, flag(nearer >= threeFree))
	verdict.add("held back", "least gain of a stream", least, 0, flag(least > 0))
	verdict.add("held back", "", "", "", flag(nearer >= threeFree && least > 0))
	f["prediction"] = prediction.bytes()
	f["result"], f["gaps"], f["parts"], f["streams"], f["fails"], f["verdict"] = result.bytes(), gaps.bytes(), pieces.bytes(), streams.bytes(), fails.bytes(), verdict.bytes()
	return f
}

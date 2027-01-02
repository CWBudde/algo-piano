package calreport

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const plateGain = .01

// smoothPlate asks whether a plate whose resonances do not stand out suits
// the keys better than the present one with its unmeasured resonances.
func smoothPlate(src string) files {
	f := raw(src, "plate-chains plate-scores plate-fades")
	plates(f, "plate")
	fades := map[[2]int]row{}
	type column struct{ x, y samples }
	all := map[string]*column{}
	for _, r := range decode(f["plate-fades"], "Key Partial Hz Level Recorded Present Smooth Moved") {
		p := [2]int{r.i("Key"), r.i("Partial")}
		kit.Assert(slices.Contains(plateKeys(), p[0]) && p[1] >= 1 && p[1] <= 4 && fades[p] == nil, "plate fade")
		kit.Assert(math.Abs(12*math.Log2(r.f("Hz")/float64(p[1])/kit.PitchHz(p[0]))) < 1, "plate pitch")
		fades[p] = r
		if p[1] > 1 {
			continue
		}
		for _, c := range fields("Present Smooth Moved") {
			kit.Assert(r.f(c) > 0, "plate drain")
			for _, g := range []string{"43-88", "43-60"} {
				if g == "43-60" && p[0] > 60 {
					continue
				}
				if all[g+c] == nil {
					all[g+c] = &column{}
				}
				all[g+c].x, all[g+c].y = append(all[g+c].x, r.f("Recorded")), append(all[g+c].y, r.f(c))
			}
		}
	}
	kit.Assert(len(fades) == 4*len(plateKeys()), "plate coverage")
	t := newTable("Keys Present Smooth Moved")
	for _, g := range []string{"43-88", "43-60"} {
		line := []any{g}
		for _, c := range fields("Present Smooth Moved") {
			line = append(line, correlation(all[g+c].x.ranks(), all[g+c].y.ranks()))
		}
		t.add(line...)
	}
	f["ranks"] = t.bytes()
	return f
}

// barePlate repeats the comparison without a soundboard.
func barePlate(src string) files {
	f := raw(src, "bare-chains bare-scores")
	plates(f, "bare")
	return f
}

var (
	plateFresh = []int{45, 48, 51, 55, 58, 61, 65, 68, 72, 75, 79, 82, 87}
	plateKnown = []int{43, 46, 50, 53, 57, 60, 62, 64, 67, 70, 73, 76, 81, 84, 88}
)

func plateKeys() []int {
	keys := slices.Concat(plateFresh, plateKnown)
	slices.Sort(keys)
	return keys
}

// plates checks and compares the fits with three plates.
func plates(f files, study string) {
	keys, arms := plateKeys(), []string{"present", "smooth", "moved"}
	type fit struct {
		arm        string
		key, field int
	}
	read := func(r row) fit {
		a, ok := strings.CutPrefix(r["Arm"], study+"-")
		q := fit{a, r.i("Key"), r.i("Field")}
		kit.Assert(ok && slices.Contains(arms, a) && slices.Contains(keys, q.key) && slices.Contains(heightsSplits, q.field) && r.i("Stream") == 0, "plate fit")
		return q
	}
	best, count := map[fit]row{}, map[fit]int{}
	for _, r := range decode(f[study+"-chains"], "Arm Key Field Stream Chain Best Tried Accepted Objective Violation Passes Score32 Score80 Score127 Stiffness Loss Speed32 Speed127 LoudStiffness LoudLoss LoudSpeed32 LoudSpeed127 Position Mass Stretch Hz") {
		q := read(r)
		x := samples{r.f("Score32"), r.f("Score80"), r.f("Score127")}
		kit.Assert(math.Abs(x.mean()-r.f("Objective")) < 1e-6, "plate objective")
		kit.Assert(r.i("Passes") == 0 || r.i("Passes") == 1, "plate setting")
		count[q]++
		if r.i("Best") == 1 {
			kit.Assert(best[q] == nil, "plate best")
			best[q] = r
		}
	}
	kit.Assert(len(best) == 6*len(keys) && len(count) == len(best), "plate coverage")
	for _, n := range count {
		kit.Assert(n == 8, "plate coverage")
	}
	type strike struct {
		fit
		velocity int
	}
	parts := map[strike]samples{}
	for _, r := range decode(f[study+"-scores"], "Arm Key Field Stream Velocity "+limitsParts+" Residual Error") {
		q := strike{read(r), r.i("Velocity")}
		kit.Assert(parts[q] == nil && slices.Contains(dynamics, q.velocity), "plate strike")
		var v samples
		for _, c := range fields(limitsParts) {
			kit.Assert(r.f(c) >= 0, "plate parts")
			v = append(v, r.f(c))
		}
		kit.Assert(math.Abs(v.sum()-best[q.fit].f("Score"+strconv.Itoa(q.velocity))) < 1e-6, "plate score")
		parts[q] = v
	}
	kit.Assert(len(parts) == 3*len(best), "plate coverage")

	// mean is the distance over keys. A zero field stands for both.
	mean := func(arm string, keys []int, field int) float64 {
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
	type group struct {
		name any
		keys []int
	}
	var groups []group
	for _, k := range keys {
		groups = append(groups, group{k, []int{k}})
	}
	groups = append(groups, group{"fresh", plateFresh}, group{"known", plateKnown}, group{"all", keys})
	result := newTable("Key Present Smooth Moved Failed")
	pieces := newTable("Key Plate " + limitsParts)
	for _, g := range groups {
		failed := 0
		for _, k := range g.keys {
			for _, h := range heightsSplits {
				failed += 1 - best[fit{"smooth", k, h}].i("Passes")
			}
		}
		result.add(g.name, mean("present", g.keys, 0), mean("smooth", g.keys, 0), mean("moved", g.keys, 0), failed)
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
	both := newTable("Field Present Smooth Moved")
	safe := 1
	for _, h := range heightsSplits {
		both.add(h, mean("present", keys, h), mean("smooth", keys, h), mean("moved", keys, h))
		for _, k := range keys {
			safe = min(safe, best[fit{"smooth", k, h}].i("Passes"))
		}
	}
	verdict := newTable("Question Value Needed Passes")
	gain := func(name, arm string, keys []int, field int, need float64) {
		x := mean(arm, keys, field) - mean("smooth", keys, field)
		ok := x > 0
		if need > 0 {
			ok = x >= need
		}
		verdict.add(name, x, need, flag(ok))
	}
	gain("better than the present plate by", "present", keys, 0, plateGain)
	gain("better on fresh keys", "present", plateFresh, 0, 0)
	gain("better on known keys", "present", plateKnown, 0, 0)
	gain("better in the first fit", "present", keys, heightsSplits[0], 0)
	gain("better in the second fit", "present", keys, heightsSplits[1], 0)
	gain("better than the moved plate", "moved", keys, 0, 0)
	verdict.add("within all limits", safe, 1, safe)
	f["result"], f["parts"], f["fits"], f["verdict"] = result.bytes(), pieces.bytes(), both.bytes(), verdict.bytes()
}

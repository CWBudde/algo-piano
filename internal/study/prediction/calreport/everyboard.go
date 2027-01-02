package calreport

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const (
	everyGoal = .25
	everyDrop = .05 // dB by which a louder strike may be softer
)

// everyBoard checks the soundboards that were fitted to all three strikes of
// each key, and the velocities in between. It also compares how much louder the
// recordings and the model get, which no rule asked for.
func everyBoard(src string) files {
	f := raw(src, "every-boards every-chains every-scores every-between every-levels")
	keys, arms := plateKeys(), []string{"none", "own"}
	type fit struct {
		arm       string
		key, held int
	}
	check := func(q fit) fit {
		kit.Assert(slices.Contains(arms, q.arm) && slices.Contains(keys, q.key) && slices.Contains(heightsSplits, q.held), "every fit")
		return q
	}
	read := func(r row) fit {
		a, ok := strings.CutPrefix(r["Arm"], "every-")
		kit.Assert(ok, "every fit")
		return check(fit{a, r.i("Key"), r.i("Field")})
	}
	column := func(v int) string { return "Score" + strconv.Itoa(v) }
	before := map[fit]samples{}
	for _, r := range decode(f["every-boards"], "Arm Key Field Score32 Score80 Score127") {
		q := check(fit{r["Arm"], r.i("Key"), r.i("Field")})
		kit.Assert(before[q] == nil, "every board")
		before[q] = r.values("Score32 Score80 Score127")
		kit.Assert(before[q].min() > 0 && before[q].max() < 2, "every distance")
	}
	best, count := map[fit]row{}, map[fit]int{}
	for _, r := range decode(f["every-chains"], "Arm Key Field Stream Chain Best Tried Accepted Objective Violation Passes Score32 Score80 Score127 Stiffness Loss Speed32 Speed127 LoudStiffness LoudLoss LoudSpeed32 LoudSpeed127 Position Mass Stretch Hz") {
		q := read(r)
		kit.Assert(r.i("Stream") == 0 && abs(r.values("Score32 Score80 Score127").mean()-r.f("Objective")) < 1e-6, "every objective")
		kit.Assert(r.i("Passes") == 0 || r.i("Passes") == 1, "every setting")
		count[q]++
		if r.i("Best") == 1 {
			kit.Assert(best[q] == nil, "every best")
			best[q] = r
		}
	}
	total := 4 * len(keys)
	kit.Assert(len(before) == total && len(best) == total && len(count) == total, "every coverage")
	for _, n := range count {
		kit.Assert(n == 8, "every coverage")
	}
	type strike struct {
		fit
		velocity int
	}
	parts := map[strike]samples{}
	for _, r := range decode(f["every-scores"], "Arm Key Field Stream Velocity "+limitsParts+" Residual Error") {
		q := strike{read(r), r.i("Velocity")}
		kit.Assert(parts[q] == nil && slices.Contains(dynamics, q.velocity), "every strike")
		v := r.values(limitsParts)
		kit.Assert(v.min() >= 0, "every parts")
		kit.Assert(abs(v.sum()-best[q.fit].f(column(q.velocity))) < 1e-6, "every score")
		parts[q] = v
	}
	kit.Assert(len(parts) == 3*total, "every coverage")
	levels, steps := map[fit]samples{}, map[fit]samples{}
	for _, r := range decode(f["every-between"], "Arm Key Field Velocity Level Step") {
		q := read(r)
		kit.Assert(r.i("Velocity") == dynamics[0]+len(levels[q]), "every velocity")
		kit.Assert(r.f("Step") >= 0 && (len(steps[q]) > 0 || r.f("Step") == 0 && r.f("Level") == 0), "every step")
		levels[q], steps[q] = append(levels[q], r.f("Level")), append(steps[q], r.f("Step"))
	}
	kit.Assert(len(levels) == total, "every coverage")
	drop := func(q fit) (x float64) {
		top := math.Inf(-1)
		kit.Assert(len(levels[q]) == 96, "every coverage")
		for _, l := range levels[q] {
			top = max(top, l)
			x = max(x, top-l)
		}
		return x
	}
	type place struct{ key, velocity int }
	recorded := map[place]samples{}
	for _, r := range decode(f["every-levels"], "Key Velocity Recorded None Own") {
		p := place{r.i("Key"), r.i("Velocity")}
		kit.Assert(slices.Contains(keys, p.key) && slices.Contains(dynamics, p.velocity) && recorded[p] == nil, "every level")
		v := r.values("Recorded None Own")
		kit.Assert(v.min() > -3 && v.max() < 60 && (p.velocity != dynamics[0] || v.min() == 0 && v.max() == 0), "every level")
		for a, arm := range arms {
			// One of the two fits has to have this level.
			near := math.Inf(1)
			for _, h := range heightsSplits {
				near = min(near, abs(levels[fit{arm, p.key, h}][p.velocity-dynamics[0]]-v[1+a]))
			}
			kit.Assert(near < 1e-3, "every loudness")
		}
		recorded[p] = v
	}
	kit.Assert(len(recorded) == 3*len(keys), "every coverage")
	louder := newTable("Velocity Board RecordedLeast RecordedMedian RecordedMost Least Median Most MeanMiss LargestMiss")
	for _, v := range dynamics[1:] {
		for a, arm := range arms {
			var was, is, miss samples
			for _, k := range keys {
				x := recorded[place{k, v}]
				was, is, miss = append(was, x[0]), append(is, x[1+a]), append(miss, abs(x[1+a]-x[0]))
			}
			louder.add(v, arm, was.min(), was.median(), was.max(), is.min(), is.median(), is.max(), miss.mean(), miss.max())
		}
	}

	mean := func(arm string, some []int, velocities []int) float64 {
		var x samples
		for _, k := range some {
			for _, h := range heightsSplits {
				for _, v := range velocities {
					x = append(x, parts[strike{fit{arm, k, h}, v}].sum())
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
	within := func(lo, hi int) []int {
		return slices.DeleteFunc(slices.Clone(keys), func(k int) bool { return k < lo || k > hi })
	}
	groups = append(groups, group{"43-57", within(43, 57)}, group{"58-76", within(58, 76)}, group{"79-88", within(79, 88)},
		group{"fresh", plateFresh}, group{"known", plateKnown}, group{"all", keys})
	result := newTable("Key None Own None32 Own32 None80 Own80 None127 Own127 BestNone BestOwn Failed")
	pieces := newTable("Key Board " + limitsParts)
	between := newTable("Key Board Fits Drop MedianStep LargestStep")
	safe, worst := 1, 0.
	for _, g := range groups {
		line := []any{g.name}
		for _, v := range [][]int{dynamics, {32}, {80}, {127}} {
			for _, a := range arms {
				line = append(line, mean(a, g.keys, v))
			}
		}
		failed := 0
		for _, a := range arms {
			// Listening uses the better fit of each key.
			var closer, all, jumps samples
			var down float64
			for _, k := range g.keys {
				var x samples
				for _, h := range heightsSplits {
					q := fit{a, k, h}
					x = append(x, best[q].f("Objective"))
					down = max(down, drop(q))
					all, jumps = append(all, steps[q][1:]...), append(jumps, steps[q].max())
					if a == "own" {
						failed += 1 - best[q].i("Passes")
					}
				}
				closer = append(closer, x.min())
			}
			line = append(line, closer.mean())
			between.add(g.name, a, len(jumps), down, all.median(), jumps.max())
			if a == "own" {
				worst = max(worst, down)
			}
			piece := []any{g.name, a}
			for i := range fields(limitsParts) {
				var x samples
				for _, k := range g.keys {
					for _, h := range heightsSplits {
						for _, v := range dynamics {
							x = append(x, parts[strike{fit{a, k, h}, v}][i])
						}
					}
				}
				piece = append(piece, x.mean())
			}
			pieces.add(piece...)
		}
		safe = min(safe, flag(failed == 0))
		result.add(append(line, failed)...)
	}
	verdict := newTable("Question Value Needed Passes")
	x := mean("own", keys, dynamics)
	verdict.add("mean distance at most", x, everyGoal, flag(x <= everyGoal))
	for i, v := range dynamics {
		gain := mean("none", keys, []int{v}) - mean("own", keys, []int{v})
		verdict.add("better than none at "+[]string{"pp", "mf", "ff"}[i], gain, 0., flag(gain > 0))
	}
	verdict.add("within all limits", safe, 1, safe)
	verdict.add("softer than a softer strike by at most", worst, everyDrop, flag(worst <= everyDrop))
	f["result"], f["parts"], f["between"], f["louder"], f["verdict"] = result.bytes(), pieces.bytes(), between.bytes(), louder.bytes(), verdict.bytes()
	return f
}

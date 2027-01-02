package calreport

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const ownBoardGain = .015

// ownBoard asks whether a soundboard fitted to two strikes of a key helps at
// the third. It repeats the choice of the cost for loud resonances, which the
// key itself must not influence.
func ownBoard(src string) files {
	f := raw(src, "own-boards own-chains own-scores")
	keys, arms := plateKeys(), []string{"none", "own"}
	type place struct{ key, held int }
	column := func(v int) string { return "Score" + strconv.Itoa(v) }
	boards := map[place][]row{} // without a soundboard first
	for _, r := range decode(f["own-boards"], "Key Unheard Penalty Score32 Score80 Score127 Chosen") {
		p := place{r.i("Key"), r.i("Unheard")}
		kit.Assert(slices.Contains(keys, p.key) && slices.Contains(heightsSplits, p.held), "own board")
		kit.Assert((r.f("Penalty") < 0) == (len(boards[p]) == 0), "own penalty")
		for _, v := range dynamics {
			kit.Assert(r.f(column(v)) > 0 && r.f(column(v)) < 2, "own distance")
		}
		if first := boards[place{keys[0], heightsSplits[0]}]; len(boards[p]) < len(first) {
			kit.Assert(r["Penalty"] == first[len(boards[p])]["Penalty"], "own penalty")
		}
		boards[p] = append(boards[p], r)
	}
	kit.Assert(len(boards) == 2*len(keys), "own coverage")
	costs := len(boards[place{keys[0], heightsSplits[0]}])
	third := func(some []int, n int) float64 {
		var x samples
		for _, k := range some {
			for _, h := range heightsSplits {
				x = append(x, boards[place{k, h}][n].f(column(h)))
			}
		}
		return x.mean()
	}
	for p, b := range boards {
		kit.Assert(len(b) == costs && costs == 6, "own coverage")
		others := slices.DeleteFunc(slices.Clone(keys), func(k int) bool { return k == p.key })
		best := 1
		for n := 1; n < costs; n++ {
			if third(others, n) < third(others, best) {
				best = n
			}
		}
		for n, r := range b {
			kit.Assert(r.i("Chosen") == flag(n == best), "own choice")
		}
	}
	table := newTable("Penalty Heard Unheard Chosen")
	for n := range costs {
		var heard samples
		chosen := 0
		for _, k := range keys {
			for _, h := range heightsSplits {
				r := boards[place{k, h}][n]
				chosen += r.i("Chosen")
				for _, v := range dynamics {
					if v != h {
						heard = append(heard, r.f(column(v)))
					}
				}
			}
		}
		table.add(boards[place{keys[0], heightsSplits[0]}][n]["Penalty"], heard.mean(), third(keys, n), chosen)
	}

	type fit struct {
		arm string
		place
	}
	read := func(r row) fit {
		a, ok := strings.CutPrefix(r["Arm"], "own-")
		q := fit{a, place{r.i("Key"), r.i("Field")}}
		kit.Assert(ok && slices.Contains(arms, a) && slices.Contains(keys, q.key) && slices.Contains(heightsSplits, q.held) && r.i("Stream") == 0, "own fit")
		return q
	}
	best, count := map[fit]row{}, map[fit]int{}
	for _, r := range decode(f["own-chains"], "Arm Key Field Stream Chain Best Tried Accepted Objective Violation Passes Score32 Score80 Score127 Stiffness Loss Speed32 Speed127 LoudStiffness LoudLoss LoudSpeed32 LoudSpeed127 Position Mass Stretch Hz") {
		q := read(r)
		var x samples
		for _, v := range dynamics {
			if v != q.held {
				x = append(x, r.f(column(v)))
			}
		}
		kit.Assert(math.Abs(x.mean()-r.f("Objective")) < 1e-6, "own objective")
		kit.Assert(r.i("Passes") == 0 || r.i("Passes") == 1, "own setting")
		count[q]++
		if r.i("Best") == 1 {
			kit.Assert(best[q] == nil, "own best")
			best[q] = r
		}
	}
	kit.Assert(len(best) == 4*len(keys) && len(count) == len(best), "own coverage")
	for _, n := range count {
		kit.Assert(n == 8, "own coverage")
	}
	type strike struct {
		fit
		velocity int
	}
	parts := map[strike]samples{}
	for _, r := range decode(f["own-scores"], "Arm Key Field Stream Velocity "+limitsParts+" Residual Error") {
		q := strike{read(r), r.i("Velocity")}
		kit.Assert(parts[q] == nil && slices.Contains(dynamics, q.velocity), "own strike")
		var v samples
		for _, c := range fields(limitsParts) {
			kit.Assert(r.f(c) >= 0, "own parts")
			v = append(v, r.f(c))
		}
		kit.Assert(math.Abs(v.sum()-best[q.fit].f(column(q.velocity))) < 1e-6, "own score")
		parts[q] = v
	}
	kit.Assert(len(parts) == 3*len(best), "own coverage")

	// all lists the strikes that a fit has heard or not. A zero velocity
	// stands for all.
	all := func(arm string, some []int, velocity int, heard bool) (out []samples) {
		for _, k := range some {
			for _, h := range heightsSplits {
				for _, v := range dynamics {
					if (v != h) == heard && (velocity == 0 || v == velocity) {
						out = append(out, parts[strike{fit{arm, place{k, h}}, v}])
					}
				}
			}
		}
		return
	}
	mean := func(arm string, some []int, velocity int, heard bool) float64 {
		var x samples
		for _, p := range all(arm, some, velocity, heard) {
			x = append(x, p.sum())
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
	result := newTable("Key HeardNone HeardOwn UnheardNone UnheardOwn MfNone MfOwn FfNone FfOwn Failed")
	pieces := newTable("Key Board " + limitsParts)
	safe := 1
	for _, g := range groups {
		failed := 0
		for _, k := range g.keys {
			for _, h := range heightsSplits {
				failed += 1 - best[fit{"own", place{k, h}}].i("Passes")
			}
		}
		safe = min(safe, flag(failed == 0))
		line := []any{g.name}
		for _, heard := range []bool{true, false} {
			for _, a := range arms {
				line = append(line, mean(a, g.keys, 0, heard))
			}
		}
		for _, v := range heightsSplits {
			for _, a := range arms {
				line = append(line, mean(a, g.keys, v, false))
			}
		}
		result.add(append(line, failed)...)
		for _, a := range arms {
			line := []any{g.name, a}
			for i := range fields(limitsParts) {
				var x samples
				for _, p := range all(a, g.keys, 0, false) {
					x = append(x, p[i])
				}
				line = append(line, x.mean())
			}
			pieces.add(line...)
		}
	}
	verdict := newTable("Question Value Needed Passes")
	gain := func(v int) float64 { return mean("none", keys, v, false) - mean("own", keys, v, false) }
	x := gain(0)
	verdict.add("better than none at the unheard strike by", x, ownBoardGain, flag(x >= ownBoardGain))
	verdict.add("better at mf", gain(80), 0., flag(gain(80) > 0))
	verdict.add("better at ff", gain(127), 0., flag(gain(127) > 0))
	verdict.add("within all limits", safe, 1, safe)
	f["costs"], f["result"], f["parts"], f["verdict"] = table.bytes(), result.bytes(), pieces.bytes(), verdict.bytes()
	return f
}

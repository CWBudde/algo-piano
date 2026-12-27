package calreport

import (
	"math"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const (
	wideGain = .03
	wideLoss = .005
)

// wideKnock asks whether resonances of the hammer up to 2 kHz, equally
// strong on every key, predict a top key that they have not heard.
func wideKnock(src string) files {
	f := raw(src, "choose wide level thirds agreement")
	arms, scopes, top := []string{"wide", "narrow"}, []string{"all", "top"}, []int{88, 93, 98, 101}
	upper := []int{60, 62, 64, 67, 70, 73, 76, 81, 84, 88, 93, 98, 101}

	// The numbers were chosen on heard strikes of the keys left out.
	type setting struct{ arm, count, penalty string }
	sum, seen := map[setting]samples{}, map[[5]string]bool{}
	var order []setting
	for _, r := range decode(f["choose"], "Arm Held Count Penalty Omit Heard") {
		s := setting{r["Arm"], r["Count"], r["Penalty"]}
		id := [5]string{s.arm, s.count, s.penalty, r["Held"], r["Omit"]}
		kit.Assert(!seen[id] && slices.Contains(arms, s.arm) && slices.Contains(heightsSplits, r.i("Held")) && slices.Contains(top, r.i("Omit")) && r.f("Heard") > 0, "wide choice")
		seen[id] = true
		if sum[s] == nil {
			order = append(order, s)
		}
		sum[s] = append(sum[s], r.f("Heard"))
	}
	kit.Assert(len(order) == 18 && len(seen) == 144, "wide coverage")
	choice := newTable("Arm Count Penalty Heard Chosen")
	for _, arm := range arms {
		best := math.Inf(1)
		for _, s := range order {
			if s.arm == arm {
				best = min(best, sum[s].mean())
			}
		}
		for _, s := range order {
			if s.arm == arm {
				choice.add(s.arm, s.count, s.penalty, sum[s].mean(), flag(sum[s].mean() == best))
			}
		}
	}

	type point struct {
		arm, scope string
		key, held  int
		omitted    bool
	}
	type part struct {
		point
		velocity int
	}
	total, whole, low, count := map[point]samples{}, map[part]samples{}, map[part]samples{}, map[[7]any]bool{}
	for _, r := range decode(f["wide"], "Arm Scope Key Held Stream Omit Velocity "+limitsParts) {
		p := point{r["Arm"], r["Scope"], r.i("Key"), r.i("Held"), r.i("Velocity") == r.i("Held")}
		id := [7]any{p.arm, p.scope, p.key, p.held, r.i("Stream"), r.i("Omit"), r.i("Velocity")}
		upTop := p.key >= 88
		ok := slices.Contains(upper, p.key) && slices.Contains(heightsSplits, p.held) && slices.Contains(dynamics, r.i("Velocity")) && r.i("Stream") >= 0 && r.i("Stream") < 3
		if p.arm == "old" {
			ok = ok && p.scope == "all" && r.i("Omit") == 0
		} else {
			ok = ok && slices.Contains(arms, p.arm) && slices.Contains(scopes, p.scope) && slices.Contains(top, r.i("Omit")) && (upTop && r.i("Omit") == p.key || !upTop && p.scope == "all")
		}
		kit.Assert(ok && !count[id], "wide strike")
		count[id] = true
		var all samples
		for _, c := range fields(limitsParts) {
			kit.Assert(r.f(c) >= 0, "wide parts")
			all = append(all, r.f(c))
		}
		total[p] = append(total[p], all.sum())
		q := part{p, r.i("Velocity")}
		whole[q], low[q] = append(whole[q], all.sum()), append(low[q], r.f("LateBelow"))
	}
	kit.Assert(len(count) == 6*3*(13+2*(9*4+4)+2*4), "wide coverage")
	mean := func(arm, scope string, key int, omitted bool) float64 {
		var v samples
		for _, h := range heightsSplits {
			v = append(v, total[point{arm, scope, key, h, omitted}].mean())
		}
		return v.mean()
	}
	result := newTable("Key Omitted Old Wide Narrow TopWide TopNarrow")
	for _, omitted := range []bool{true, false} {
		for _, k := range upper {
			row := []any{k, flag(omitted), mean("old", "all", k, omitted)}
			for _, scope := range scopes {
				for _, arm := range arms {
					if scope == "top" && k < 88 {
						row = append(row, "")
						continue
					}
					row = append(row, mean(arm, scope, k, omitted))
				}
			}
			result.add(row...)
		}
	}
	strikes := newTable("Key Velocity Omitted Old Wide Narrow OldLow WideLow NarrowLow")
	for _, k := range top {
		for _, omitted := range []bool{true, false} {
			for _, v := range dynamics {
				var row, lows []any
				for _, arm := range []string{"old", "wide", "narrow"} {
					var a, b samples
					for _, h := range heightsSplits {
						q := part{point{arm, "all", k, h, omitted}, v}
						a, b = append(a, whole[q]...), append(b, low[q]...)
					}
					if a != nil {
						row, lows = append(row, a.mean()), append(lows, b.mean())
					}
				}
				if row != nil {
					strikes.add(append(append([]any{k, v, flag(omitted)}, row...), lows...)...)
				}
			}
		}
	}

	verdict := newTable("Test Key98 Key101 Needed Passes")
	gain := func(k int, a, b string) float64 { return mean(a, "all", k, true) - mean(b, "all", k, true) }
	x, y := gain(98, "old", "wide"), gain(101, "old", "wide")
	first := min(x, y) >= wideGain
	verdict.add("fall of the distance", x, y, wideGain, flag(first))
	worst := math.Inf(-1)
	for _, k := range upper {
		if k < 98 {
			worst = max(worst, gain(k, "wide", "old"))
		}
	}
	verdict.add("largest rise on another key", worst, "", wideLoss, flag(worst <= wideLoss))
	x, y = gain(98, "narrow", "wide"), gain(101, "narrow", "wide")
	third := min(x, y) > 0
	verdict.add("ahead of narrow", x, y, 0, flag(third))
	verdict.add("wide knock", "", "", "", flag(first && worst <= wideLoss && third))
	// Added after the verdict: other levels of the added knock, and its thirds.
	type tried struct {
		key, velocity int
		omitted       bool
		at            int
	}
	loud, deep, marks := map[tried]samples{}, map[tried]samples{}, map[[5]int]bool{}
	strike := func(r row, at int) tried {
		id := [5]int{r.i("Key"), r.i("Held"), r.i("Stream"), r.i("Velocity"), at}
		kit.Assert(!marks[id] && slices.Contains(top, id[0]) && slices.Contains(heightsSplits, id[1]) && id[2] >= 0 && id[2] < 3 && slices.Contains(dynamics, id[3]), "wide level")
		marks[id] = true
		return tried{id[0], id[3], id[1] == id[3], at}
	}
	for _, r := range decode(f["level"], "Key Held Stream Velocity DB Whole Low") {
		db := r.i("DB")
		q := strike(r, db)
		kit.Assert(db >= -12 && db <= 12 && db%3 == 0 && r.f("Low") >= 0 && r.f("Low") <= r.f("Whole"), "wide level")
		loud[q], deep[q] = append(loud[q], r.f("Whole")), append(deep[q], r.f("Low"))
	}
	kit.Assert(len(marks) == 72*9, "wide coverage")
	for q, v := range loud {
		if q.at == 0 {
			var a samples
			for _, h := range heightsSplits {
				a = append(a, whole[part{point{"wide", "all", q.key, h, q.omitted}, q.velocity}]...)
			}
			kit.Assert(math.Abs(a.mean()-v.mean()) < 1e-5, "wide level repeats")
		}
	}
	clear(marks)
	levels, bands := newTable("Key Velocity Omitted DB Whole Low"), newTable("Key Velocity Omitted From Recorded Old Wide")
	spectra := map[tried][3]samples{}
	thirds := map[int]int{88: 7, 93: 8, 98: 10, 101: 10}
	for _, r := range decode(f["thirds"], "Key Held Stream Velocity Band Recorded Old Wide") {
		q := strike(r, r.i("Band"))
		kit.Assert(q.at >= 0 && q.at < thirds[q.key], "wide band")
		v := spectra[q]
		for i, c := range fields("Recorded Old Wide") {
			v[i] = append(v[i], r.f(c))
		}
		spectra[q] = v
	}
	kit.Assert(len(marks) == 18*(7+8+10+10), "wide coverage")
	for _, k := range top {
		for _, omitted := range []bool{true, false} {
			for _, v := range dynamics {
				for db := -12; db <= 12; db += 3 {
					if q := (tried{k, v, omitted, db}); loud[q] != nil {
						levels.add(k, v, flag(omitted), db, loud[q].mean(), deep[q].mean())
					}
				}
				for b := range thirds[k] {
					if x := spectra[tried{k, v, omitted, b}]; x[0] != nil {
						bands.add(k, v, flag(omitted), 160*math.Exp2(float64(b)/3), x[0].mean(), x[1].mean(), x[2].mean())
					}
				}
			}
		}
	}

	// Also added later: do fits that differ in one respect agree?
	agree, pairs := map[string][3]samples{}, map[[6]int]bool{}
	for _, r := range decode(f["agreement"], "Held Stream Omit OtherHeld OtherStream OtherOmit Strength Detail Shuffled") {
		var id [6]int
		differs := ""
		for i, c := range fields("Held Stream Omit") {
			id[i], id[i+3] = r.i(c), r.i("Other"+c)
			if id[i] != id[i+3] {
				differs += c
			}
		}
		kit.Assert(!pairs[id] && slices.Contains(fields("Held Stream Omit"), differs), "wide pair")
		pairs[id] = true
		v := agree[differs]
		for i, c := range fields("Strength Detail Shuffled") {
			kit.Assert(math.Abs(r.f(c)) <= 1, "wide correlation")
			v[i] = append(v[i], r.f(c))
		}
		agree[differs] = v
	}
	kit.Assert(len(agree["Held"][0]) == 12 && len(agree["Stream"][0]) == 24 && len(agree["Omit"][0]) == 36, "wide coverage")
	same := newTable("Differs Pairs Strength Detail WorstDetail Shuffled")
	for _, c := range fields("Held Stream Omit") {
		v := agree[c]
		same.add(c, len(v[0]), v[0].mean(), v[1].mean(), slices.Min(v[1]), v[2].mean())
	}

	f["same"] = same.bytes()
	f["levels"], f["bands"] = levels.bytes(), bands.bytes()
	f["choice"], f["result"], f["strikes"], f["verdict"] = choice.bytes(), result.bytes(), strikes.bytes(), verdict.bytes()
	return f
}

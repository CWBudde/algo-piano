package calreport

import (
	"math"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const (
	knockShared = "Key Held Stream Velocity Low All LevelLow LevelAll LevelGain SharedLow SharedAll SharedGain SmoothLow SmoothAll SmoothGain MeanLow MeanAll MeanGain NearLow NearAll NearGain"
	knockSource = "Key Held Stream Velocity Low All OneLow OneAll OneGain CrossLow CrossAll CrossGain"
	knockGrowth = "Key Held Stream Velocity Level Speed Mass"
	knockShape  = "Key Held Stream Velocity Band Early Late ModelEarly ModelLate"
	knockFall   = 1. / 3
	knockRMS    = 3
)

// sharedKnock asks whether 88, 93, 98 and 101 share one low knock, and
// whether that acts like one source driven by the hammer.
func sharedKnock(src string) files {
	f := raw(src, "knock source growth shape")
	top := []int{88, 93, 98, 101}
	type fit struct{ key, held, stream, velocity int }
	type point struct{ key, velocity int }
	read := func(name, header string, pp bool) map[fit]row {
		out := map[fit]row{}
		for _, r := range decode(f[name], header) {
			id := fit{r.i("Key"), r.i("Held"), r.i("Stream"), r.i("Velocity")}
			_, seen := out[id]
			kit.Assert(!seen && slices.Contains(top, id.key) && slices.Contains(heightsSplits, id.held) && id.stream >= 0 && id.stream < 3 && (id.velocity == 207-id.held || pp && id.velocity == 32), "knock strike")
			out[id] = r
		}
		n := 24
		if pp {
			n = 48
		}
		kit.Assert(len(out) == n, "knock coverage")
		return out
	}
	shared, source, growth := read("knock", knockShared, true), read("source", knockSource, false), read("growth", knockGrowth, true)
	for id, r := range shared {
		for _, a := range []string{"", "Level", "Shared", "Smooth", "Mean", "Near"} {
			kit.Assert(r.f(a+"Low") >= 0 && r.f(a+"Low") <= r.f(a+"All"), "knock parts")
		}
		// A level that is free can only help.
		kit.Assert(r.f("LevelLow") <= r.f("Low")+1e-6, "knock level")
		if s, ok := source[id]; ok {
			kit.Assert(math.Abs(s.f("Low")-r.f("Low")) < 1e-9 && math.Abs(s.f("All")-r.f("All")) < 1e-9, "knock model")
		}
	}
	for _, r := range source {
		for _, a := range []string{"One", "Cross"} {
			kit.Assert(r.f(a+"Low") >= 0 && r.f(a+"Low") <= r.f(a+"All"), "knock parts")
		}
	}
	mean := func(rows map[fit]row, p point, column string) float64 {
		var v samples
		for id, r := range rows {
			if (point{id.key, id.velocity}) == p {
				v = append(v, r.f(column))
			}
		}
		slices.Sort(v) // maps have no order
		return v.mean()
	}

	result := newTable("Key Velocity Low Level Shared Smooth Mean Near One Cross Fall OneFall All SharedAll OneAll")
	verdict := newTable("Test Worst Needed Passes")
	closer, fall, detail, oneCloser, oneFall := math.Inf(1), math.Inf(1), math.Inf(1), math.Inf(1), math.Inf(1)
	for _, k := range top {
		for _, v := range dynamics {
			p := point{k, v}
			low := mean(shared, p, "Low")
			x := []any{k, v, low}
			for _, c := range []string{"LevelLow", "SharedLow", "SmoothLow", "MeanLow", "NearLow"} {
				x = append(x, mean(shared, p, c))
			}
			level, s := mean(shared, p, "LevelLow"), mean(shared, p, "SharedLow")
			if v == 32 {
				x = append(x, "", "", 1-s/low, "", mean(shared, p, "All"), mean(shared, p, "SharedAll"), "")
			} else {
				one := mean(source, p, "OneLow")
				x = append(x, one, mean(source, p, "CrossLow"), 1-s/low, 1-one/low, mean(shared, p, "All"), mean(shared, p, "SharedAll"), mean(source, p, "OneAll"))
				closer, oneCloser = min(closer, 1-s/level), min(oneCloser, 1-one/level)
				if k >= 98 {
					fall, oneFall = min(fall, 1-s/low), min(oneFall, 1-one/low)
					detail = min(detail, 1-s/mean(shared, p, "SmoothLow"))
				}
			}
			result.add(x...)
		}
	}
	first := closer > 0 && fall >= knockFall && detail > 0
	verdict.add("closer than the model with a level", closer, 0, flag(closer > 0))
	verdict.add("fall of the low part", fall, knockFall, flag(fall >= knockFall))
	verdict.add("closer than its smoothed version", detail, 0, flag(detail > 0))
	verdict.add("shared knock", "", "", flag(first))

	steps := newTable("Key Velocity Level Momentum Energy")
	var momentum, energy samples
	for _, k := range top {
		for _, v := range dynamics[1:] {
			var level, speed samples
			for s := range 3 {
				a, b := growth[fit{k, 207 - v, s, 32}], growth[fit{k, 207 - v, s, v}]
				kit.Assert(a.f("Speed") > 0 && b.f("Speed") > a.f("Speed") && a.f("Mass") == b.f("Mass"), "knock speed")
				level, speed = append(level, b.f("Level")-a.f("Level")), append(speed, kit.DB20(b.f("Speed")/a.f("Speed")))
			}
			steps.add(k, v, level.mean(), speed.mean(), 2*speed.mean())
			momentum = append(momentum, level.mean()-speed.mean())
			energy = append(energy, level.mean()-2*speed.mean())
		}
	}
	m, e := kit.RMS(momentum), kit.RMS(energy)
	pattern := oneCloser > 0 && oneFall >= knockFall
	verdict.add("one pattern closer than the model", oneCloser, 0, flag(oneCloser > 0))
	verdict.add("fall with one pattern", oneFall, knockFall, flag(oneFall >= knockFall))
	verdict.add("growth like momentum", m, knockRMS, flag(m <= knockRMS))
	verdict.add("growth like energy", e, knockRMS, flag(e <= knockRMS))
	verdict.add("one source", "", "", flag(first && pattern && min(m, e) <= knockRMS))

	// Thirds of an octave from 160 Hz that lie wholly below the note.
	bands, data := newTable("Key Velocity From Recorded Model Difference Fall ModelFall"), decode(f["shape"], knockShape)
	count, seen := map[int]int{88: 7, 93: 8, 98: 10, 101: 10}, map[[5]int]bool{}
	kit.Assert(len(data) == 12*(7+8+10+10), "knock coverage")
	for _, r := range data {
		id := fit{r.i("Key"), r.i("Held"), r.i("Stream"), r.i("Velocity")}
		_, ok := shared[id]
		at := [5]int{id.key, id.held, id.stream, id.velocity, r.i("Band")}
		kit.Assert(ok && !seen[at] && at[4] >= 0 && at[4] < count[id.key], "knock band")
		seen[at] = true
	}
	for _, k := range top {
		for _, v := range dynamics {
			for b := range count[k] {
				var a, z, model, end samples
				for _, r := range data {
					if r.i("Key") == k && r.i("Velocity") == v && r.i("Band") == b {
						a, z = append(a, r.f("Early")), append(z, r.f("Late"))
						model, end = append(model, r.f("ModelEarly")), append(end, r.f("ModelLate"))
					}
				}
				bands.add(k, v, 160*math.Exp2(float64(b)/3), a.mean(), model.mean(), model.mean()-a.mean(), a.mean()-z.mean(), model.mean()-end.mean())
			}
		}
	}
	f["bands"] = bands.bytes()
	f["result"], f["verdict"], f["steps"] = result.bytes(), verdict.bytes(), steps.bytes()
	return f
}

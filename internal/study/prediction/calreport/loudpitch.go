package calreport

import (
	"math"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const (
	pitchKeys  = 13
	pitchLeast = .25
	pitchMost  = 2.
)

// loudPitch asks whether loud notes start sharp as the tension predicts.
func loudPitch(src string) files {
	f := raw(src, "pitch-measured pitch-model pitch-partials")
	plain, middle := []int{43, 46, 50, 53, 57, 60, 62, 64, 67, 70, 73, 76, 81, 84, 88, 93, 98, 101}, []int{60, 62, 64, 67, 70, 73, 76, 81, 84}
	measured := map[int]row{}
	for _, r := range decode(f["pitch-measured"], "Key Hz Middle Loud") {
		k := r.i("Key")
		kit.Assert(slices.Contains(plain, k) && measured[k] == nil, "pitch key")
		kit.Assert(math.Abs(12*math.Log2(r.f("Hz")/440)+69-float64(k)) < .5, "pitch tuning")
		measured[k] = r
	}
	kit.Assert(len(measured) == len(plain), "pitch coverage")
	type fit struct{ key, field, stream int }
	model := map[fit]row{}
	numbers := "LinearMiddle LinearLoud StretchMiddle StretchLoud"
	for _, r := range decode(f["pitch-model"], "Key Field Stream WorkSoft WorkMiddle WorkLoud "+numbers) {
		id := fit{r.i("Key"), r.i("Field"), r.i("Stream")}
		kit.Assert(slices.Contains(middle, id.key) && slices.Contains(heightsSplits, id.field) && id.stream >= 0 && id.stream < 3 && model[id] == nil, "pitch fit")
		kit.Assert(r.f("WorkSoft") > 0 && r.f("WorkSoft") < r.f("WorkMiddle") && r.f("WorkMiddle") < r.f("WorkLoud"), "pitch work")
		model[id] = r
	}
	kit.Assert(len(model) == 54, "pitch coverage")
	mean := func(key int, name string) float64 {
		var x samples
		for _, h := range heightsSplits {
			for s := range 3 {
				x = append(x, model[fit{key, h, s}].f(name))
			}
		}
		return x.mean()
	}

	result, verdict := newTable("Key Middle Loud LinearMiddle LinearLoud StretchMiddle StretchLoud"), newTable("Test Value Needed Passes")
	var mf, ff, left, want samples
	sharp := 0
	for _, k := range plain {
		m, l := measured[k].f("Middle"), measured[k].f("Loud")
		mf, ff, sharp = append(mf, m), append(ff, l), sharp+flag(l > 0)
		row := []any{k, m, l}
		for _, name := range fields(numbers) {
			if slices.Contains(middle, k) {
				row = append(row, mean(k, name))
			} else {
				row = append(row, "")
			}
		}
		if slices.Contains(middle, k) {
			left, want = append(left, l-mean(k, "LinearLoud")), append(want, mean(k, "StretchLoud"))
		}
		result.add(row...)
	}
	size := left.median() / want.median()
	order := mf.median() > 0 && mf.median() < ff.median()
	verdict.add("keys that start sharp at ff", sharp, pitchKeys, flag(sharp >= pitchKeys))
	verdict.add("median glide at mf", mf.median(), "", flag(order))
	verdict.add("median glide at ff", ff.median(), "", "")
	verdict.add("glide left over the predicted one", size, pitchLeast, flag(size >= pitchLeast && size <= pitchMost))
	verdict.add("median glide left on nine keys", left.median(), "", "")
	verdict.add("median predicted glide", want.median(), "", "")
	verdict.add("loudness raises the tension", "", "", flag(sharp >= pitchKeys && order && size >= pitchLeast && size <= pitchMost))

	// Added after the result. It decides nothing.
	type glide struct {
		key, partial int
		side         string
	}
	glides := map[glide]row{}
	for _, r := range decode(f["pitch-partials"], "Key Partial Side Middle Loud") {
		id := glide{r.i("Key"), r.i("Partial"), r["Side"]}
		kit.Assert(measured[id.key] != nil && id.partial >= 1 && id.partial <= 4 && slices.Contains(fields("both left right"), id.side) && glides[id] == nil, "pitch partial")
		if id.partial == 1 && id.side == "both" {
			kit.Assert(math.Abs(r.f("Loud")-measured[id.key].f("Loud")) < 1e-3 && math.Abs(r.f("Middle")-measured[id.key].f("Middle")) < 1e-3, "pitch glide")
		}
		glides[id] = r
	}
	kit.Assert(len(glides) == 216, "pitch coverage")
	partials := newTable("Partial Sharp Middle Loud LikeFundamental LikeMiddle LikeMicrophones")
	for h := 1; h <= 4; h++ {
		var m, l samples
		var sharp, first, soft, sides int
		for _, k := range plain {
			at := func(h int, side, name string) float64 { return glides[glide{k, h, side}].f(name) }
			x := at(h, "both", "Loud")
			m, l = append(m, at(h, "both", "Middle")), append(l, x)
			sharp += flag(x > 0)
			first += flag(x*at(1, "both", "Loud") > 0)
			soft += flag(x*at(h, "both", "Middle") > 0)
			sides += flag(at(h, "left", "Loud")*at(h, "right", "Loud") > 0)
		}
		partials.add(h, sharp, m.median(), l.median(), first, soft, sides)
	}
	f["result"], f["partials"], f["verdict"] = result.bytes(), partials.bytes(), verdict.bytes()
	return f
}

package calreport

import (
	"math"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const (
	fadeLess  = .7
	fadeAhead = .8
)

// fasterFade asks why the fundamental of 93 fades faster the louder it is
// struck. The other keys decide nothing.
func fasterFade(src string) files {
	f := raw(src, "fade")
	models := []string{"same", "loss", "mixture"}
	type fit struct {
		key, tones int
		model, mic string
	}
	rows := map[fit]row{}
	for _, r := range decode(f["fade"], "Key Tones Model Hears Heard MissMiddle MissLoud ShiftMiddle FasterMiddle ExtraMiddle ShiftLoud FasterLoud ExtraLoud") {
		id := fit{r.i("Key"), r.i("Tones"), r["Model"], r["Hears"]}
		kit.Assert(rows[id] == nil && slices.Contains([]int{88, 93, 98, 101}, id.key) && slices.Contains([]int{3, 6}, id.tones) &&
			slices.Contains(models, id.model) && slices.Contains([]string{"left", "right"}, id.mic), "fade fit")
		kit.Assert(r.f("Heard") >= 0 && r.f("MissMiddle") >= 0 && r.f("MissLoud") >= 0, "fade error")
		for _, side := range []string{"Middle", "Loud"} {
			kit.Assert(math.Abs(r.f("Shift"+side)) <= 3 && r.f("Faster"+side) >= 0 && r.f("Extra"+side) >= 0, "fade range")
			kit.Assert(id.model == "loss" || r.f("Faster"+side) == 1 && r.f("Extra"+side) == 0, "fade model")
		}
		rows[id] = r
	}
	kit.Assert(len(rows) == 48, "fade coverage")

	// size is the root mean square of some errors over both microphones.
	size := func(key, tones int, model string, columns ...string) float64 {
		var x samples
		for _, mic := range []string{"left", "right"} {
			for _, c := range columns {
				v := rows[fit{key, tones, model, mic}].f(c)
				x = append(x, v*v)
			}
		}
		return math.Sqrt(x.mean())
	}
	result := newTable("Key Tones Model Heard Middle Loud Error OfSame")
	verdict := newTable("Answer Tones Error OfSame OfOther Passes")
	for _, key := range []int{88, 93, 98, 101} {
		for _, n := range []int{3, 6} {
			same := size(key, n, "same", "MissMiddle", "MissLoud")
			for _, m := range models {
				e := size(key, n, m, "MissMiddle", "MissLoud")
				result.add(key, n, m, size(key, n, m, "Heard"), size(key, n, m, "MissMiddle"), size(key, n, m, "MissLoud"), e, e/same)
			}
		}
	}
	for i, m := range models[1:] {
		for _, n := range []int{3, 6} {
			miss := func(m string) float64 { return size(93, n, m, "MissMiddle", "MissLoud") }
			a, b := miss(m)/miss("same"), miss(m)/miss(models[2-i])
			verdict.add(m, n, miss(m), a, b, flag(a <= fadeLess && b <= fadeAhead))
		}
	}
	f["result"], f["verdict"] = result.bytes(), verdict.bytes()
	return f
}

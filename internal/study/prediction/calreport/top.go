package calreport

import (
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const topGain = .03

// topField asks how much any acoustic field can gain on the heard strikes of
// the top keys. Own gains serve a single key, so a shared field cannot do
// better with the same strings.
func topField(src string) files {
	const columns = "Shared Own Wide Cross0 Cross1 Cross2 Cross3"
	f := raw(src, "bound")
	keys, arms := []int{88, 93, 98, 101}, []string{"old", "two"}
	data := decode(f["bound"], "Arm Key Held Stream "+columns)
	kit.Assert(len(data) == 48, "top coverage")
	for i, r := range data {
		kit.Assert(r["Arm"] == arms[i%2] && r.i("Key") == keys[i/2%4] && r.i("Held") == heightsSplits[i/8%2] && r.i("Stream") == i/16, "top order")
		for _, c := range fields(columns) {
			kit.Assert(r.f(c) > 0 && r.f(c) < 2, "top distance")
		}
		kit.Assert(r.f("Own") <= r.f("Shared")+1e-9 && r.f("Wide") <= r.f("Shared")+1e-9, "top fit")
	}
	mean := func(arm string, keys []int, column string) float64 {
		var v samples
		for _, r := range data {
			if r["Arm"] == arm && slices.Contains(keys, r.i("Key")) {
				v = append(v, r.f(column))
			}
		}
		return v.mean()
	}
	result := newTable("Key Arm " + columns)
	line := func(name any, keys []int) {
		for _, arm := range arms {
			var v samples
			for _, c := range fields(columns) {
				v = append(v, mean(arm, keys, c))
			}
			result.add(name, arm, v)
		}
	}
	top := keys[1:]
	line("93-101", top)
	for _, k := range keys {
		line(k, []int{k})
	}
	verdict := newTable("Test Gain Needed Passes")
	gain := mean("two", top, "Shared") - mean("two", top, "Own")
	verdict.add("own gains", gain, topGain, flag(gain >= topGain))
	f["result"], f["verdict"] = result.bytes(), verdict.bytes()
	return f
}

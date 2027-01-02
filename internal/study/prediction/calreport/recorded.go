package calreport

import (
	"math"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// recordedLimits puts the recordings in the place of the model at a strike
// that the fits have not heard. It has no verdict.
func recordedLimits(src string) files {
	f := raw(src, "recorded-limits")
	kinds := "Floor Shared Both Loudest Own None"
	type place struct {
		key, held int
		part      string
	}
	all := map[place]samples{}
	for _, r := range decode(f["recorded-limits"], "Key Unheard Part "+kinds) {
		p := place{r.i("Key"), r.i("Unheard"), r["Part"]}
		kit.Assert(slices.Contains(plateKeys(), p.key) && slices.Contains(heightsSplits, p.held) && (p.part == "all" || p.part == "fundamental") && all[p] == nil, "recorded strike")
		var v samples
		for _, c := range fields(kinds) {
			kit.Assert(r.f(c) >= 0 && r.f(c) < 2, "recorded distance")
			v = append(v, r.f(c))
		}
		// Nothing can beat the floor.
		kit.Assert(v[0] <= slices.Min(v[1:])+1e-6, "recorded floor")
		all[p] = v
	}
	kit.Assert(len(all) == 4*len(plateKeys()), "recorded coverage")
	t := newTable("Part Keys Unheard " + kinds)
	better := newTable("Unheard Strikes BetterThanBoth BetterThanLoudest")
	for _, part := range []string{"all", "fundamental"} {
		for _, g := range []struct {
			name     string
			low, top int
		}{{"43-57", 43, 57}, {"58-76", 58, 76}, {"79-88", 79, 88}, {"43-88", 43, 88}} {
			for _, h := range []string{"80", "127", "both"} {
				line := []any{part, g.name, h}
				for i := range fields(kinds) {
					var x samples
					for _, held := range heightsSplits {
						for _, k := range plateKeys() {
							if k >= g.low && k <= g.top && (h == "both" || (h == "80") == (held == 80)) {
								x = append(x, all[place{k, held, part}][i])
							}
						}
					}
					line = append(line, x.mean())
				}
				t.add(line...)
			}
		}
	}
	for _, h := range heightsSplits {
		var n, both, loudest int
		for _, k := range plateKeys() {
			v := all[place{k, h, "all"}]
			kit.Assert(!math.IsNaN(v.sum()), "recorded distance")
			n++
			both += flag(v[4] < v[2])
			loudest += flag(v[4] < v[3])
		}
		better.add(h, n, both, loudest)
	}
	f["result"], f["counts"] = t.bytes(), better.bytes()
	return f
}

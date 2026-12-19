package struck

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Compare the effective 0.3–2.1 s loss within keys. Pairwise slopes
// spanning at least four ranks reduce sensitivity to adjacent ties and
// give each key one vote. Rank is an ordering proxy, not a velocity.
// The A² slope is descriptive only: fitted amplitude and loss share
// measurement errors and the amplitude unit is the assumed field width.
func TestLowDampingSlopes(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" {
		t.Skip()
	}
	rows := lowReadCSV(filepath.Join(root, "identification-paired"), "forecast.csv")
	type point struct {
		rank      int
		amp, loss float64
	}
	for _, g := range []struct {
		lo, hi int
		train  bool
		count  int
	}{
		{28, 39, true, 72}, {40, 51, true, 72}, {28, 39, false, 84}, {40, 51, false, 84}, {52, 91, false, 0},
	} {
		for _, method := range []string{"physical", "fixed_inferred"} {
			groups := map[int][]point{}
			n := 0
			for _, row := range rows {
				if row[3] != method || (row[2] == "train") != g.train {
					continue
				}
				k, r := int(lowFloat(row[0])), int(lowFloat(row[1]))
				if k < g.lo || k > g.hi || r < 30 {
					continue
				}
				groups[k] = append(groups[k], point{r, lowFloat(row[10]), lowFloat(row[11])})
				n++
			}
			if g.count > 0 && n != g.count {
				t.Fatalf("%+v %s got %d strikes", g, method, n)
			}
			var rank, energy, level, amp []float64
			pos, neg := 0, 0
			for k, points := range groups {
				var byRank, byEnergy, losses, amps []float64
				for _, a := range points {
					losses = append(losses, a.loss)
					amps = append(amps, a.amp)
					for _, b := range points {
						if b.rank-a.rank < 4 {
							continue
						}
						delta := b.loss - a.loss
						byRank = append(byRank, delta/float64(b.rank-a.rank))
						if b.amp != a.amp {
							byEnergy = append(byEnergy, delta/(b.amp*b.amp-a.amp*a.amp))
						}
					}
				}
				if len(byRank) == 0 {
					t.Logf("insufficient rank spread key %d", k)
					continue
				}
				d := kit.Median(byRank)
				if d > 0 {
					pos++
				} else if d < 0 {
					neg++
				}
				rank = append(rank, d)
				if len(byEnergy) > 0 {
					energy = append(energy, kit.Median(byEnergy))
				}
				level = append(level, kit.Median(losses))
				amp = append(amp, kit.Median(amps))
			}
			if len(energy) == 0 {
				t.Fatal("no amplitude spread", g, method)
			}
			t.Logf("%d–%d train=%v %s n=%d keys=%d amp=%.3f loss=%.4f slope/rank=%.5f (+/0/− %d/%d/%d) slope/A²=%.5f (%d keys)", g.lo, g.hi, g.train, method, n, len(rank), kit.Median(amp), kit.Median(level), kit.Median(rank), pos, len(rank)-pos-neg, neg, kit.Median(energy), len(energy))
		}
	}
}

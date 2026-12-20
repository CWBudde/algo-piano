package reports

import (
	"fmt"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"math"
	"strings"
)

type peakSet struct {
	name string
	byID map[string]row
}

func peakSets(mode string, peaks, scores rows, n int) []peakSet {
	expected := scores.index("Family", "Key", "Held", "Solver")
	check(len(peaks) == 144*n && len(peaks) == len(expected), mode)
	var sets []peakSet
	for _, s := range stages[:n] {
		table := peaks.where("family", s).index("key", "held", "solver")
		check(len(table) == 144, s)
		for id, r := range table {
			ref := expected[s+"/"+id]
			check(ref != nil && closeTo(math.Abs(r.Float("h1")), ref.Float("Cents"), 1e-8), id)
			for _, m := range []string{"source_ok", "model_ok"} {
				mask := r.Text(m)
				check(len(mask) == 8 && strings.Trim(mask, "01") == "", id)
			}
			for i := range 8 {
				h := fmt.Sprintf("h%d", i+1)
				if r.Text(h) == "" {
					check(r.Text("source_ok")[i] == '0' && r.Text("model_ok")[i] == '0', id)
				} else {
					check(kit.Finite([]float64{r.Float(h)}), id)
				}
			}
		}
		sets = append(sets, peakSet{mode + " " + s, table})
	}
	return sets
}
func bassOffset(r row) float64 {
	return kit.Median(kit.Map(strings.Fields("h2 h3 h4 h5 h6 h7 h8"), r.Float))
}
func comparePeaks(dir string, reg bool) {
	fixed := root("multistart/fixed")
	mode := "fixed"
	var sets []peakSet
	if reg {
		mode = "regularized"
		sets = peakSets("fixed", read(fixed, "peaks"), read(fixed, "campaign-scores"), 8)
	} else {
		sets = peakSets("free", read(fixed, "free-peaks"), read(root("multistart"), "campaign-scores"), 6)
	}
	fresh := peakSets(mode, read(dir, "peaks"), read(dir, "campaign-scores"), 8)
	base := fresh[0].byID
	for k, r := range base {
		check(kit.Equal(r, sets[0].byID[k]), k)
	}
	sets = append(sets, fresh...)
	old := read(root("identification"), "bass")
	check(len(old) == 48, "bass")
	for _, r := range old {
		k := tag(r, "midi", "held", "solver")
		check(base[k] != nil && closeTo(bassOffset(base[k]), r.Float("upper_signed_cents"), 1e-8), k)
	}
	fmt.Println("Bass median absolute H2-H8 consensus offset and count within three cents")
	for _, s := range sets {
		var errors []float64
		for _, r := range s.byID {
			if r.Int("key") <= 46 {
				errors = append(errors, math.Abs(bassOffset(r)))
			}
		}
		check(len(errors) == 48, s.name)
		fmt.Println(s.name, rounded(kit.Median(errors), 4), count(errors, func(x float64) bool { return x <= 3 }))
	}
	// Restrict the comparison to peaks available at every budget.
	for _, reg := range registers {
		total := 0
		available := make([]int, len(sets))
		errors := make([][]float64, len(sets))
		for id, r := range base {
			if register(r.Int("key")) != reg {
				continue
			}
			for _, s := range sets {
				check(s.byID[id] != nil && s.byID[id].Text("source_ok") == r.Text("source_ok"), id)
			}
			for j := 1; j < 8; j++ {
				if r.Text("source_ok")[j] != '1' {
					continue
				}
				total++
				common := true
				for i, s := range sets {
					if s.byID[id].Text("model_ok")[j] == '1' {
						available[i]++
					} else {
						common = false
					}
				}
				if common {
					for i, s := range sets {
						errors[i] = append(errors[i], math.Abs(s.byID[id].Float(fmt.Sprintf("h%d", j+1))))
					}
				}
			}
		}
		fmt.Println(reg, "matched upper peaks", len(errors[0]), "/", total)
		for i, s := range sets {
			value := "n/a"
			if len(errors[i]) > 0 {
				value = rounded(kit.Median(errors[i]), 4)
			}
			fmt.Println(s.name, "available", available[i], "median absolute cents", value)
		}
	}
}

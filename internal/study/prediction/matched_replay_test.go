package main

import (
	"math"
	"testing"
)

// Score held recordings only after both contact and acoustic fits
// are frozen. Reuse the same motions across the acoustic comparison.
func TestMatchedReplay(t *testing.T) {
	dir, r := launchState(t)
	_, d, _ := fieldInput(t)
	var all []string
	for _, project := range []bool{false, true} {
		field, pre, full, limited, file := "hammer", "matched", "plain-refit", "limited-plain", "matched.json"
		if project {
			field, pre, full, limited, file = "combined", "contact", "joint", "limited-projected", "contacts.json"
		}
		x, searches := loadContactSearch(dir, r, file)
		views := []combinedReadout{
			{pre, combinedBanks(dir, r, field, false)},
			{full, combinedBanks(dir, r, full, false)},
			{limited, combinedBanks(dir, r, limited, false)},
		}
		rows, cost := scoreReadouts(r, d, x, views, pre)
		all = append(all, rows...)
		for i, s := range searches {
			if !(math.Abs(cost[3*i]+cost[3*i+1]+cost[3*i+2]-s.After) < 1e-7) {
				t.Fatal("direct mismatch", pre, i)
			}
		}
		if !project {
			writeSearch(dir, "matched-search", searches)
		}
		t.Log(pre, "direct replay")
	}
	feltWrite(dir, "matched-predictions", "Arm,Key,Held,Velocity,Fold,Score,Mono,Power,Attack,Sustain,Cents,Decay,Residual", all)
}

func TestMatchedTouch(t *testing.T) {
	dir, r := launchState(t)
	x, _ := loadContactSearch(dir, r, "matched.json")
	for _, name := range []string{"matched", "plain-refit", "limited-plain", "limited-projected"} {
		field := name
		if name == "matched" {
			field = "hammer"
		}
		if name == "limited-projected" {
			x = combinedContacts(dir, r)
		}
		sweepReadout(t, dir, name, combinedBanks(dir, r, field, false), x)
	}
}

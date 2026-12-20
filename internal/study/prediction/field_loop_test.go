package main

import (
	"fmt"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/prediction/radiation"
)

// Check that the body is one spatial field per training split, at every
// sampled position. No six-key panel parameters may survive.
func (r fieldState) coherent(mode string, nodes int) bool {
	if len(r.Nodes) != len(grandGrid) {
		return false
	}
	for l, v := range grandGrid {
		first := -1
		for i, k := range r.Keys {
			if k.Held != v {
				continue
			}
			if first < 0 {
				first = i
			}
			p, q := r.Keys[first], r.Bodies[first]
			b := r.Bodies[i]
			if k.Weights != p.Weights || k.Low != p.Low || k.High != p.High || k.Decay != p.Decay || k.Count != fieldScale(k, "factory").Count || !b.Reaction || !slices.Equal(b.Poles, q.Poles) || (b.Impact == nil) != (q.Impact == nil) || b.Impact != nil && *b.Impact != *q.Impact {
				return false
			}
			if !slices.Equal(b.Gains, radiation.FieldMix(fieldShape(k.Key, mode, nodes), r.Nodes[l])) {
				return false
			}
		}
	}
	return true
}

func TestFieldCombined(t *testing.T) {
	dir, d, b := fieldInput(t)
	train := d.Data.training()
	for _, nodes := range []int{8, 12} {
		for _, mode := range []string{"arc", "split", "line"} {
			parent := loadField(dir, fmt.Sprintf("%s-%02d", mode, nodes))
			if !parent.coherent(mode, nodes) {
				t.Fatal("mixed parent")
			}
			r := fieldRun(t, dir, "combined-"+parent.Family, parent, d, b, func(r *fieldState) {
				r.impactFit(train, mode, nodes, impactLaw{Compression: 0, Scale: 15}, impactBank("dual"))
			})
			if !r.coherent(mode, nodes) {
				t.Fatal("mixed combined response")
			}
		}
	}
}

// Seek an incumbent with one layout and spatial field. The initial
// comparison against the panel reference is repeated in every record.
// Subsequent promotions must also beat the last accepted field.
func safeField(guards []string) bool {
	for _, why := range guards {
		if why != "gain below 1%" && why != "fewer than 13 keys" {
			return false
		}
	}
	return true
}

type fieldCandidate struct {
	fieldState
	mode  string
	nodes int
}

func fieldEligible(x fieldCandidate, reference bridgeRound) bool {
	_, reasons := decision(reference.Rows, x.Rows)
	return safeField(x.GuardFailures) && safeField(reasons) && x.coherent(x.mode, x.nodes)
}

func TestFieldLoop(t *testing.T) {
	dir, d, b := fieldInput(t)
	train := d.Data.training()
	var best fieldCandidate
	ref := b
	for _, nodes := range []int{8, 12} {
		for _, mode := range []string{"arc", "split", "line"} {
			for _, prefix := range []string{"combined-", ""} {
				x := fieldCandidate{loadField(dir, fmt.Sprintf("%s%s-%02d", prefix, mode, nodes)), mode, nodes}
				if fieldEligible(x, b) && (best.nodes == 0 || x.Summary.Score < best.Summary.Score) {
					best = x
				}
			}
		}
	}
	if best.nodes == 0 {
		t.Fatal("no safe field")
	}
	if len(best.GuardFailures) == 0 {
		ref = best.bridgeRound
	}
	t.Log("selected", best.Family, "reference", ref.Family)
	stale := 0
	for n := 1; n <= 24 && stale < 6 && !bridgeTarget(ref.Summary); n++ {
		arm := "locked"
		budget, paths, iterations := 48, 2, 0
		switch n % 4 {
		case 2:
			arm = "board"
			budget, iterations = 0, 64
		case 3:
			arm = "ring"
			if best.Summary.Attack > best.Summary.Sustain && best.Summary.Decay < 2 {
				arm = "strike"
			}
			if (n/4)%2 == 1 {
				if arm == "ring" {
					arm = "strike"
				} else {
					arm = "ring"
				}
			}
			budget = 56
		case 0:
			budget, paths, iterations = 80, 2, 48
		}
		name := fmt.Sprintf("loop-%02d-%s", n, arm)
		r := fieldRun(t, dir, name, best.fieldState, d, b, func(r *fieldState) {
			if budget > 0 {
				r.searchBanks(train, arm, 200+n, budget, paths, r.Bodies, 1)
			}
			if iterations > 0 {
				r.fitField(b, train, best.mode, best.nodes, iterations, .00002, false)
			}
		})
		x := fieldCandidate{r, best.mode, best.nodes}
		if !x.coherent(x.mode, x.nodes) {
			t.Fatal("lost shared field", name)
		}
		wins, guards := decision(ref.Rows, r.Rows)
		stale++
		if fieldEligible(x, ref) && r.Summary.Score < best.Summary.Score {
			best = x
		}
		if len(guards) == 0 && len(r.GuardFailures) == 0 {
			ref = r.bridgeRound
			best = x
			stale = 0
		}
		t.Log("step", n, "wins", wins, "guards", guards, "branch", best.Family, "reference", ref.Family, "stale", stale)
	}
	t.Log("final", ref.Family, ref.Summary, "goal", bridgeTarget(ref.Summary), "stale", stale)
}

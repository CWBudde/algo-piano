package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Use the default piano.defaultUnisonForNote regions as a fixed control.
// Only the count is prescribed. This is not a measured Steinway scale.
func bridgeLayout(k calibration) calibration {
	count := 1
	if k.Key >= 40 {
		count++
	}
	if k.Key >= 70 {
		count++
	}
	return withWireCount(k, count)
}

func withWireCount(k calibration, count int) calibration {
	if count == k.Count {
		return k
	}
	if count == 1 {
		k.Cents, k.LossTilt, k.CouplingTilt = 0, 0, 0
	} else if k.Count == 1 {
		k.Cents = .85
	}
	k.GapLeft, k.GapRight, k.Skew = 0, 0, 0
	k.Count = count
	return k
}

func TestBridgeLocked(t *testing.T) {
	rng := rand.New(rand.NewPCG(8, 12))
	for key, want := range map[int]int{39: 1, 40: 2, 69: 2, 70: 3} {
		k := bridgeLayout(calibration{Key: key, Count: 1, Hz: 260, Position: .12, Stiffness: 4e9, Base: 1})
		for range 500 {
			k = bridgeMutate(k, rng, "locked", 1)
			if k.Count != want || k.Count == 1 && k.Cents != 0 || k.Count > 1 && k.Cents < .1 {
				t.Fatal(k)
			}
		}
	}
}

// Matched diagnostic only. Both branches keep the same board and their
// respective wire counts throughout. Never feed these results to promotion.
func TestBridgeLayout(t *testing.T) {
	dir := os.Getenv("BRIDGE_LAYOUT")
	if dir == "" {
		t.Skip("offline wire-count control")
	}
	d := readAction(dir)
	train := d.Data.training()
	base := readBridge(dir, 31)
	var out strings.Builder
	fmt.Fprintln(&out, "Layout,Steps,Key,Held,Solver,TrainingPair,Score,Attack,Sustain,Cents,Decay,Excess")
	a, b := base.copyState(), base.copyState()
	for i, c := range b.Keys {
		b.Keys[i] = bridgeLayout(c)
	}
	for stage, steps := range []int{0, 48, 96} {
		for j, r := range []*bridgeRound{&a, &b} {
			name := []string{"inherited", "fixed"}[j]
			if stage > 0 {
				r.search(train, "locked", 101+stage, steps, 2)
			}
			for i, k := range r.Keys {
				prev := base.Keys[i]
				if j == 1 {
					prev = bridgeLayout(prev)
				}
				if k.Count != prev.Count || !multiBounds(k, prev) || k.Hz != prev.Hz || k.B != prev.B {
					t.Fatal("wire-count trial drift", i)
				}
			}
			cost := r.training(train)
			rows := r.measure(d)
			if stage == 0 && j == 0 {
				actionCompare(t, base.Rows, rows)
			}
			s := summarize(rows)
			t.Log(name, r.TrainingRenders, kit.Mean(cost), s)
			if s.MaxExcess > 1e-10 || !kit.Finite(cost) {
				t.Fatal("invalid layout")
			}
			for i, x := range rows {
				fmt.Fprintf(&out, "%s,%d,%d,%d,%s,%.12g,%.12g,%.12g,%.12g,%.12g,%.12g,%.12g\n", name, []int{0, 48, 144}[stage], x.Key, x.Held, x.Solver, cost[i/2], x.Score, x.Attack, x.Sustain, x.Cents, x.Decay, x.Excess)
			}
		}
		kit.Check(os.WriteFile(filepath.Join(dir, "layout.csv"), []byte(out.String()), 0600))
	}
}

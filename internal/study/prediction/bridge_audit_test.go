package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func readBridge(dir string, n int) bridgeRound {
	var s bridgeCheckpoint
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(dir, fmt.Sprintf("round-%02d.json", n)))), &s))
	if campaignHash(s.Round) != s.Digest {
		panic("bad bridge snapshot")
	}
	return s.Round
}

// Hold the winning settings fixed, then remove each part separately.
// These diagnostic interventions never participate in promotion.
func TestBridgeAblation(t *testing.T) {
	dir := os.Getenv("BRIDGE_ABLATION")
	if dir == "" {
		t.Skip("offline wire ablation")
	}
	d := readAction(dir)
	winning := readBridge(dir, 11)
	start := readBridge(dir, 6)
	var out strings.Builder
	fmt.Fprintln(&out, "case,key,held,solver,score,attack,sustain,cents,decay,excess")
	for _, name := range []string{"parent", "wire", "no-gap", "no-skew", "no-corner", "old-unison"} {
		r := winning.copyState()
		for i, k := range r.Keys {
			switch name {
			case "parent":
				k = start.Keys[i]
			case "no-gap":
				k.GapLeft, k.GapRight = 0, 0
			case "no-skew":
				k.Skew = 0
			case "no-corner":
				k.Corner = 0
			case "old-unison":
				// Restore spacing and count as a unit including their associated
				// geometry whenever the number of active strings changed.
				old := start.Keys[i]
				if k.Count != old.Count || k.Cents != old.Cents {
					k.Count, k.Cents = old.Count, old.Cents
					k.Skew, k.GapLeft, k.GapRight = 0, 0, 0
				}
			}
			r.Keys[i] = k
		}
		rows := r.measure(d)
		if name == "parent" {
			actionCompare(t, start.Rows, rows)
		}
		if name == "wire" {
			actionCompare(t, winning.Rows, rows)
		}
		t.Log(name, summarize(rows))
		for _, x := range rows {
			fmt.Fprintf(&out, "%s,%d,%d,%s,%.12g,%.12g,%.12g,%.12g,%.12g,%.12g\n", name, x.Key, x.Held, x.Solver, x.Score, x.Attack, x.Sustain, x.Cents, x.Decay, x.Excess)
		}
	}
	kit.Check(os.WriteFile(filepath.Join(dir, "ablation.csv"), []byte(out.String()), 0600))
}

// Export only measurements. In particular, keep the calibrated string
// properties, board coefficients, training spectra and checkpoints private.
func TestBridgeReport(t *testing.T) {
	dir := os.Getenv("BRIDGE_REPORT")
	if dir == "" {
		t.Skip("offline report")
	}
	var stats, levels strings.Builder
	fmt.Fprintln(&stats, "Round,Family,Start,Training,Paths,Steps,BoardSteps,AdditionalModes")
	fmt.Fprintln(&levels, "Round,Family,Solver,Key,Signal,First10,Peak10,Span90MS,Below155,Below1200,Above12000")
	files := kit.Must(filepath.Glob(filepath.Join(dir, "round-*.json")))
	for n, f := range files {
		var s bridgeCheckpoint
		kit.Check(json.Unmarshal(kit.Must(os.ReadFile(f)), &s))
		r, p := s.Round, s.Trial
		if s.Digest != campaignHash(r) {
			t.Fatal("corrupt checkpoint", n)
		}
		fmt.Fprintf(&stats, "%d,%s,%d,%.17g,%d,%d,%d,%d\n", n, r.Family, p.Start, r.TrainingMean(), p.Paths, p.Steps, p.Iterations, len(r.Bodies[0].Gains))
		if len(r.GuardFailures) > 0 {
			continue
		}
		for i, k := range r.Keys {
			if k.Held != 32 || k.Key != 98 && k.Key != 101 {
				continue
			}
			for j, solver := range []string{"modal", "dwg"} {
				y := r.Bodies[i/6].render(k, 32, j == 1)
				fmt.Fprintf(&levels, "%d,%s,%s,", n, r.Family, solver)
				softAttack(&levels, k.Key, "output", y)
			}
		}
	}
	kit.Check(os.WriteFile(filepath.Join(dir, "training.csv"), []byte(stats.String()), 0600))
	kit.Check(os.WriteFile(filepath.Join(dir, "attack.csv"), []byte(levels.String()), 0600))
}

// An unconstrained magnitude vector y must satisfy the triangle inequality
// for the two recorded views. The larger denominator gives a common lower
// bound, attained per frame at the view with the smaller denominator.
// This is optimistic even for arbitrary synthesis because the frames overlap.
func TestBridgeFloor(t *testing.T) {
	dir := os.Getenv("BRIDGE_FLOOR")
	if dir == "" {
		t.Skip("offline reference diagnostic")
	}
	input := readAction(dir)
	var out strings.Builder
	fmt.Fprintln(&out, "Key,Held,Floor")
	var total float64
	for _, c := range input.Base {
		x := input.Data.Targets[c.Key][slices.Index(grandGrid, c.Held)]
		var floor float64
		for i, a := range x.Mono {
			b := x.Power[i]
			floor += .5 * kit.Norm(kit.Sub(a, b)) / max(1, kit.Norm(a), kit.Norm(b))
		}
		floor /= float64(len(x.Mono))
		total += floor
		fmt.Fprintf(&out, "%d,%d,%.15g\n", c.Key, c.Held, floor)
	}
	t.Log("two-view lower bound", total/float64(len(input.Base)))
	kit.Check(os.WriteFile(filepath.Join(dir, "floor.csv"), []byte(out.String()), 0600))
}

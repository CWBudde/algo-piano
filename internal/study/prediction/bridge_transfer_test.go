package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Reuse the complete observation filter from each panel in turn. Keep
// each recipient's mechanics. Across the four rows per strike, all
// donors must exclude that same velocity from calibration.
func TestBridgeTransfer(t *testing.T) {
	dir := os.Getenv("BRIDGE_TRANSFER")
	if dir == "" {
		t.Skip("offline board transfer")
	}
	d := readAction(dir)
	var out strings.Builder
	fmt.Fprintln(&out, "Round,Receiver,Donor,Key,Held,Solver,Score,Attack,Sustain,Cents,Decay")
	for _, round := range []int{0, 6, 31} {
		base := readBridge(dir, round)
		for delta := range len(campaignPanels) {
			r := base.copyState()
			for i, k := range r.Keys {
				donor := (i + delta*18) % len(r.Keys)
				src := base.Keys[donor]
				if src.Held != k.Held {
					t.Fatal("mismatched dynamics")
				}
				k.Weights, k.Low, k.High, k.Decay = src.Weights, src.Low, src.High, src.Decay
				r.Keys[i] = k
				r.Bodies[i/6] = base.Bodies[donor/6]
			}
			rows := r.measure(d)
			if delta == 0 {
				actionCompare(t, base.Rows, rows)
			}
			t.Log(round, delta, summarize(rows))
			for i, x := range rows {
				receiver := i / 36
				donor := (receiver + delta) % len(campaignPanels)
				fmt.Fprintf(&out, "%d,%d,%d,%d,%d,%s,%.12g,%.12g,%.12g,%.12g,%.12g\n", round, receiver, donor, x.Key, x.Held, x.Solver, x.Score, x.Attack, x.Sustain, x.Cents, x.Decay)
			}
		}
	}
	kit.Check(os.WriteFile(filepath.Join(dir, "transfer.csv"), []byte(out.String()), 0600))
}

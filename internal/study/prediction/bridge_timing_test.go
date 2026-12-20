package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Delay-line allpass control. The complete response preserves magnitude
// but disperses the arrival. Never changes the simulated strike. The
// benchmark still truncates after one second and renormalizes as usual.
func bridgeScatter(x []float64, delay int, g float64) []float64 {
	y := make([]float64, len(x))
	for i, v := range x {
		y[i] = -g * v
		if i >= delay {
			y[i] += x[i-delay] + g*y[i-delay]
		}
	}
	return y
}
func TestBridgeScatter(t *testing.T) {
	impulse := make([]float64, frames)
	impulse[0] = 1
	y := bridgeScatter(impulse, 576, .65)
	if math.Abs(kit.Energy(y)-1) > 1e-12 || y[0] != -.65 || math.Abs(y[576]-(1-.65*.65)) > 1e-12 || kit.Energy(y[1:576]) != 0 {
		t.Fatal("not lossless")
	}
}
func TestBridgeTimingProbe(t *testing.T) {
	dir := os.Getenv("BRIDGE_TIMING")
	if dir == "" {
		t.Skip("offline timing control")
	}
	d := readAction(dir)
	r := readBridge(dir, 19)
	var out strings.Builder
	fmt.Fprintln(&out, "DelayMS,Key,Held,Solver,Score,Attack,Sustain,Cents,Decay,Peak10")
	for _, ms := range []int{0, 6, 12, 18} {
		rows := make([]observation, len(r.Rows))
		peaks := make([]float64, len(rows))
		kit.Parallel(len(rows), runtime.GOMAXPROCS(0), func(j int) {
			i := j / 2
			k, a := r.Keys[i], d.Held[i]
			ref := d.Data.Targets[k.Key][slices.Index(grandGrid, k.Held)]
			rows[j] = observeCampaign(k, j%2, ref, a.Pitch, a.Decay, func(v int, wave bool) []float64 {
				x := r.Bodies[i/6].render(k, v, wave)
				if ms > 0 {
					x = bridgeScatter(x, 48*ms, .65)
				}
				peaks[j] = reactionPeak(x)
				return x
			})
		})
		if ms == 0 {
			actionCompare(t, r.Rows, rows)
		}
		t.Log(ms, summarize(rows))
		for j, x := range rows {
			fmt.Fprintf(&out, "%d,%d,%d,%s,%.12g,%.12g,%.12g,%.12g,%.12g,%.12g\n", ms, x.Key, x.Held, x.Solver, x.Score, x.Attack, x.Sustain, x.Cents, x.Decay, peaks[j])
		}
	}
	kit.Check(os.WriteFile(filepath.Join(dir, "timing.csv"), []byte(out.String()), 0600))
}

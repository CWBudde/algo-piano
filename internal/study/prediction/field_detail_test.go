package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Intervene on the shared field without giving the remaining modes a
// chance to compensate. These scores are diagnostic only.
func TestFieldAblate(t *testing.T) {
	dir, d, b := fieldInput(t)
	parent := loadField(dir, "loop-07-strike")
	if !parent.coherent("arc", 12) {
		t.Fatal("unexpected response")
	}
	for _, drop := range []string{"long", "short", "impact", "wire-loss", "gaps", "asymmetry", "bridge-load"} {
		fieldRun(t, dir, "drop-"+drop, parent, d, b, func(r *fieldState) {
			for i := range r.Keys {
				k := &r.Keys[i]
				switch drop {
				case "wire-loss":
					k.LossTilt = 0
				case "gaps":
					k.GapLeft, k.GapRight = 0, 0
				case "asymmetry":
					k.Skew = 0
				case "bridge-load":
					k.Strength = 0
				default:
					a := &r.Bodies[i]
					a.Gains = slices.Clone(a.Gains)
					for j, p := range a.Poles {
						if p.Action && (drop == "impact" || (drop == "long") == (p.T60 > 1)) {
							a.Gains[j] = 0
						}
					}
					r.Nodes = nil
				}
			}
		})
	}
}

func TestFieldDetail(t *testing.T) {
	dir, d, b := fieldInput(t)
	var out strings.Builder
	fmt.Fprintln(&out, "Name,Key,Held,Solver,Peak10,Power,Low,H1,AttackLowDB,MiddleLowDB,LateLowDB")
	for _, name := range []string{"start", "factory-144", "arc-12", "combined-arc-12", "loop-02-board", "loop-07-strike", "drop-short", "drop-long", "drop-impact", "delay-04", "delay-12", "delay-24", "delay-40", "support-low", "support-15"} {
		var r fieldState
		if name == "start" {
			r = fieldStart(b, "inherited")
			r.Rows = b.Rows
		} else {
			r = loadField(dir, name)
		}
		for i, k := range r.Keys {
			if k.Key < 93 {
				continue
			}
			var seed []calibration
			for _, c := range d.Data.Seed {
				if c.Key == k.Key {
					seed = append(seed, c)
				}
			}
			bins := softBins(seed)
			a := d.Data.Targets[k.Key][slices.Index(grandGrid, k.Held)].Power
			for j, solver := range []string{"modal", "dwg"} {
				x := r.Bodies[i].render(k, k.Held, j == 1)
				y := decaySpectra(x)
				var total softEnergy
				for z := range a {
					parts, _ := bins.parts(a[z], y[z])
					for p, v := range parts {
						total[p] += v / float64(len(a))
					}
				}
				band := func(lo, hi int) float64 {
					var ref, sim float64
					for z := lo; z < hi; z++ {
						ref += bins.energy(a[z])[softLow]
						sim += bins.energy(y[z])[softLow]
					}
					return kit.DB10(sim / ref)
				}
				score := r.Rows[2*i+j].Power
				if math.Abs(kit.Mean(total[:])*float64(len(total))-score) > 1e-10 {
					t.Fatal("power decomposition")
				}
				fmt.Fprintf(&out, "%s,%d,%d,%s", name, k.Key, k.Held, solver)
				for _, v := range []float64{reactionPeak(x), score, total[softLow], total[softH1], band(0, 2), band(5, 12), band(12, 22)} {
					fmt.Fprintf(&out, ",%.17g", v)
				}
				fmt.Fprintln(&out)
			}
		}
	}
	kit.Check(os.WriteFile(filepath.Join(dir, "treble.csv"), []byte(out.String()), 0600))
}

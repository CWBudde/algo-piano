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

// Reuse the treble masks for the three highest keys. Retain the signed
// level difference as well as each band's additive share of the distance.
func TestBridgeResidual(t *testing.T) {
	dir := os.Getenv("BRIDGE_RESIDUAL")
	if dir == "" {
		t.Skip("offline residual diagnosis")
	}
	d := readAction(dir)
	var out strings.Builder
	fmt.Fprintln(&out, "Round,Key,Held,Solver,Window,Low,H1,Upper,High,Other,H1Level,H1dB,LowdB")
	files := kit.Must(filepath.Glob(filepath.Join(dir, "round-*.json")))
	for n := range files {
		r := readBridge(dir, n)
		if len(r.GuardFailures) > 0 {
			continue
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
				y := decaySpectra(r.Bodies[i/6].render(k, k.Held, j == 1))
				var sum float64
				edges := [...]int{0, 2, 5, 12, 22}
				for l, name := range []string{"attack", "transition", "middle", "late"} {
					var parts, src, model softEnergy
					var level float64
					for z := edges[l]; z < edges[l+1]; z++ {
						p, e := bins.parts(a[z], y[z])
						x, m := bins.energy(a[z]), bins.energy(y[z])
						for b := range p {
							sum += p[b] / 22
							parts[b] += p[b]
							src[b] += x[b]
							model[b] += m[b]
						}
						level += e
					}
					count := float64(edges[l+1] - edges[l])
					fmt.Fprintf(&out, "%d,%d,%d,%s,%s", n, k.Key, k.Held, solver, name)
					for _, v := range parts {
						fmt.Fprintf(&out, ",%.10g", v/count)
					}
					fmt.Fprintf(&out, ",%.10g,%.10g,%.10g\n", level/count, kit.DB10(model[softH1]/src[softH1]), kit.DB10(model[softLow]/src[softLow]))
				}
				if !(math.Abs(r.Rows[2*i+j].Power-sum) < 1e-10) {
					t.Fatal(n, i, j, "incorrect residual decomposition")
				}
			}
		}
	}
	kit.Check(os.WriteFile(filepath.Join(dir, "residual.csv"), []byte(out.String()), 0600))
}

package main

import (
	"encoding/json"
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

// Cross-score frozen predictions. Only the original metric participates
// in the loop. These counterfactual losses describe objective sensitivity.
func (d actionInput) trace(r actionRound, i int, attack, losses *strings.Builder) {
	k := r.Keys[i]
	target := d.Data.Targets[k.Key][slices.Index(grandGrid, k.Held)]
	for j, solver := range []string{"modal", "dwg"} {
		dry, force := k.Driven(k.Held, j == 1)
		board := k.Radiate(dry)
		wet := r.Modes[i].mix(k, board, force)
		spec := decaySpectra(wet)
		if k.Held == 32 && (k.Key == 98 || k.Key == 101) {
			for h, x := range [][]float64{force, dry, board, wet} {
				fmt.Fprintf(attack, "%s,%s,", r.Family, solver)
				softAttack(attack, k.Key, []string{"force", "bridge", "board", "output"}[h], x)
			}
		}
		for v, x := range [][][]float64{target.Mono, target.Power} {
			noise := d.Held[i].Background[v]
			fmt.Fprintf(losses, "%s,%d,%d,%s,%s,%t,%.12g", r.Family, k.Key, k.Held, solver, softViews[v], d.Held[i].Available, kit.DB20(actionGain(x, spec)))
			for _, loss := range []actionLoss{{}, {hann: true}, {background: true}, {true, true}} {
				fmt.Fprintf(losses, ",%.12g", loss.distance(x, spec, noise))
			}
			fmt.Fprintln(losses)
		}
	}
}

// Re-render the training winners, independently checking the cached
// radiation paths and the cost of the unchanged parent in every arm.
func TestActionAudit(t *testing.T) {
	dir := os.Getenv("ACTION_AUDIT")
	if dir == "" {
		t.Skip("offline training audit")
	}
	d := readAction(dir)
	train := d.training()
	var attack, losses, summary strings.Builder
	fmt.Fprintln(&attack, "family,solver,key,signal,first_10ms,peak_10ms,span90_ms,below_155,below_1200,above_12000")
	fmt.Fprintln(&losses, "family,key,held,solver,view,background_available,hann_gain_db,original,hann,background,both")
	fmt.Fprintln(&summary, "family,training_before,training_after,changed_folds,active_panels,strikes,outputs")
	var ref actionRound
	files := kit.Must(filepath.Glob(filepath.Join(dir, "round-*.json")))
	if len(files) == 0 {
		t.Fatal("no rounds")
	}
	for n, f := range files {
		var snap actionSnapshot
		kit.Check(json.Unmarshal(kit.Must(os.ReadFile(f)), &snap))
		r := snap.Round
		if snap.Digest != campaignHash(r) || r.Parent != campaignHash(ref) || r.Family != actionStages()[n] {
			t.Fatal("inconsistent action archive", n)
		}
		if n == 0 {
			actionCompare(t, checkLedger(t, "multistart/fixed/", fixedStages).incumbent, r.Rows)
		} else {
			arm := actionArms[(n-1)%len(actionArms)]
			loss := actionLoss{arm == "hann" || arm == "both", arm == "background" || arm == "both"}
			kit.Parallel(len(r.Keys), runtime.GOMAXPROCS(0), func(i int) {
				for j, candidate := range []actionRound{ref, r} {
					var cost float64
					for _, take := range train[i] {
						for wave := range 2 {
							y := candidate.Modes[i].render(candidate.Keys[i], take.velocity, wave == 1)
							cost += loss.score(take, y) / 4
						}
					}
					if math.Abs(cost-[]float64{r.Before[i], r.After[i]}[j]) > 1e-12 {
						t.Error("wrong training cost", n, i, j)
					}
				}
			})
			changed, active, strikes := 0, 0, r.TrainingRenders
			if arm == "radiation" {
				strikes = 4 * len(r.Keys)
			}
			for i, k := range r.Keys {
				if k != ref.Keys[i] || r.Modes[i] != ref.Modes[i] {
					changed++
				}
				if i%6 == 0 && r.Modes[i].Gain != 0 {
					active++
				}
			}
			fmt.Fprintf(&summary, "%s,%.12g,%.12g,%d,%d,%d,%d\n", r.Family, kit.Mean(r.Before), kit.Mean(r.After), changed, active, strikes, r.TrainingRenders)
		}
		for i := range r.Keys {
			d.trace(r, i, &attack, &losses)
		}
		if len(r.GuardFailures) == 0 {
			ref = r
		}
		t.Log("verified", r.Family)
	}
	if !t.Failed() {
		for name, rows := range map[string]*strings.Builder{"attack": &attack, "objectives": &losses, "training": &summary} {
			kit.Check(os.WriteFile(filepath.Join(dir, name+".csv"), []byte(rows.String()), 0600))
		}
	}
}

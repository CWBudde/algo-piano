package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"runtime"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Reconstruct every proposed string system and its parent from the
// training ledger before presenting any held spectrum to the verifier.
func dualHistory(dir string, x []feltSetting, idx []int) ([]jointRow, string) {
	seeds := dualSeeds(dir, x, idx)
	var rows []jointRow
	var search strings.Builder
	for round := -1; round < dualRounds; round++ {
		var batch []jointRow
		kit.Check(json.Unmarshal(kit.Must(os.ReadFile(dualPath(dir, round))), &batch))
		kit.Assert(round >= 0 && len(batch) == 3*dualBatch || round == -1 && len(batch) == 3, "dual batch")
		for j, r := range batch {
			l := j % 3
			kit.Assert(r.Round == round && r.Point.X.K.Held == grandGrid[l], "dual order")
			parent := r.Parent
			if round < 0 {
				seed := seeds[l]
				seed.Objective = r.Objective
				kit.Assert(r == seed, "joint seed mismatch")
			} else {
				kit.Assert(parent == dualParent(rows, j), "dual parent mismatch")
				p, _ := dualStrings(rows[parent].Point, round, j)
				kit.Assert(r.Point.Loss == p.Loss && inverseFrozen(p.X, r.Point.X), "dual string mismatch")
				parent += 3
			}
			fmt.Fprintf(&search, "%d,%d,%d,%d,%d,%d,%d,%t,%g,%g,%g,%g\n", len(rows)+j+3, grandGrid[l], round, parent, r.Tried, r.Passed, r.Screened, r.OK, r.Objective, r.Peak, r.Rise, r.Point.X.K.Slope-seeds[l].Point.X.K.Slope)
		}
		rows = append(rows, batch...)
	}
	return rows, search.String()
}

func TestC6DualVerify(t *testing.T) {
	dir, s, x, idx := unisonReference(t)
	rows, search := dualHistory(dir, x, idx)
	feltWrite(dir, "search", "Id,Held,Round,Parent,Tried,Passed,Screened,Feasible,Objective,Peak,Rise,SlopeChange", []string{search})
	trials := make([]c6Trial, 9)
	for l, i := range idx {
		trials[l] = c6Trial{key: i, id: l, setting: x[i]}
		for j, id := range []int{l, jointParents(rows, grandGrid[l])[0]} {
			r := rows[id]
			trials[3*(j+1)+l] = c6Trial{key: i, id: id + 3, setting: r.Point.X, loss: r.Point.Loss, cost: r.Objective}
		}
	}
	_, d, _ := fieldInput(t)
	verifyC6Contacts(t, dir, s, d.Data, trials, dualPartials)
	starts, frames := make([]string, 18), make([]string, 18)
	kit.Parallel(18, runtime.GOMAXPROCS(0), func(j int) {
		trial := trials[3+j/3]
		starts[j], frames[j] = partialProbe(s, d.Data, trial.key, trial.id, 1+j/9, j%3, jointPoint{X: trial.setting, Loss: trial.loss})
	})
	writePartialProbes(dir, starts, frames)
}

func TestC6DualObjective(t *testing.T) {
	var a inverseScore
	a.Second[0], a.Curve[21] = 3, 4
	if math.Abs(a.dualSquared()-25./44) > 1e-14 {
		t.Fatal("unequal partial or frame weight")
	}
	var p jointPoint
	p.X.K = calibration{Key: 84, Held: 127, Hz: 1051, Cents: 1, Corner: 800}
	up, _ := dualStrings(p, 0, 3)
	down, _ := dualStrings(up, 0, 0)
	if up.X.K.Slope != .12 || down != p {
		t.Fatal("slope bracket")
	}
	p = up
	for round := range dualRounds {
		for j := range 3 * dualBatch {
			q, _ := dualStrings(p, round, j)
			k := q.X.K
			if k.Slope < 0 || k.Slope > 2 || k.Hz != 1051 || k.Held != 127 || k.Key != 84 {
				t.Fatal("slope bounds")
			}
			p = q
		}
	}
}

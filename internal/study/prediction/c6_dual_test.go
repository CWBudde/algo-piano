package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// One equal vote per frame, partial and training strike. Include the
// attack, where the previous fit already missed the velocity contrast.
func (a inverseScore) dualSquared() float64 {
	return (kit.Energy(a.Curve[:]) + kit.Energy(a.Second[:])) / float64(2*len(a.Curve))
}

const (
	dualRounds = 16
	dualBatch  = 6
	dualDraws  = 96
)

func dualPath(dir string, round int) string {
	return filepath.Join(dir, fmt.Sprintf("dual-c6-%02d.json", round))
}

// The first two proposals bracket the current slope. The others
// explore slope together with the original eight string coordinates.
// Slope is additive in the decay law, so a zero seed can move.
func dualStrings(p jointPoint, round, j int) (jointPoint, *rand.Rand) {
	return dualMove(p, round, j, rand.New(rand.NewPCG(uint64(67132+round), uint64(586+j))))
}

func dualMove(p jointPoint, round, j int, rng *rand.Rand) (jointPoint, *rand.Rand) {
	step := .12 * math.Exp2(-float64(round)/4)
	var delta float64
	switch j / 3 {
	case 0:
		delta = -step
	case 1:
		delta = step
	default:
		p = jointStrings(p, round, rng)
		if j/3 != 2 {
			delta = step * rng.NormFloat64() * math.Exp2(-float64(rng.IntN(4)))
		}
	}
	p.X.K.Slope = kit.Clip(p.X.K.Slope+delta, 0, 2)
	return p, rng
}

func dualParent(rows []jointRow, j int) int {
	ids := jointParents(rows, grandGrid[j%3])
	return ids[min(max(0, j/3-3), len(ids)-1)]
}

func dualSeeds(dir string, x []feltSetting, idx []int) []jointRow {
	prior := jointHistory(dir, x, idx)
	rows := make([]jointRow, 3)
	for l, h := range grandGrid {
		rows[l] = prior[jointParents(prior, h)[0]]
		rows[l].Parent, rows[l].Round = -1, -1
		rows[l].Tried, rows[l].Passed, rows[l].Screened = 0, 0, 0
	}
	return rows
}

func TestC6DualFit(t *testing.T) {
	dir, s, x, idx := unisonReference(t)
	_, d, _ := fieldInput(t)
	pairs := d.Data.training()
	checkIdentificationSplit(s.Keys, pairs)
	rows := dualSeeds(dir, x, idx)
	var targets [3]jointTarget
	kit.Parallel(3, 3, func(l int) {
		i := idx[l]
		target := jointC6Reference(s, i, x[i], pairs[i])
		target.both = true
		targets[l] = target
		r := &rows[l]
		p, n := feltPanel(s, s.Keys[i], r.Point.X)
		b := p.prepareLoss(n, r.Point.Loss)
		defer b.close()
		m := newInverseMeter(r.Point.X.K)
		defer m.fft.plan.Close()
		cost, v := target.evaluate(&b, &m, r.Point.X)
		kit.Assert(v == 0 && cost < 100, "invalid dual seed")
		r.Objective = cost
	})
	kit.Check(os.WriteFile(dualPath(dir, -1), kit.Must(json.Marshal(rows)), 0600))
	t.Log("initial", rows[0].Objective, rows[1].Objective, rows[2].Objective)
	for round := range dualRounds {
		batch := make([]jointRow, 3*dualBatch)
		kit.Parallel(len(batch), runtime.GOMAXPROCS(0), func(j int) {
			id := dualParent(rows, j)
			point, rng := dualStrings(rows[id].Point, round, j)
			r := targets[j%3].hammers(s, idx[j%3], point, round, dualDraws, rng)
			r.Parent = id
			batch[j] = r
		})
		rows = append(rows, batch...)
		kit.Check(os.WriteFile(dualPath(dir, round), kit.Must(json.Marshal(batch)), 0600))
		var best []float64
		for _, h := range grandGrid {
			best = append(best, rows[jointParents(rows, h)[0]].Objective)
		}
		t.Log("round", round, "training RMS", best)
	}
}

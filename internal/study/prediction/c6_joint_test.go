package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/coupling"
)

// Optimize a single hammer against both training strikes for every
// changed string system. Never pass the omitted spectrum to the search.
const (
	jointRounds = 20
	jointBatch  = 20 // per split
	jointDraws  = 128
)

type jointPoint struct {
	X      feltSetting
	Loss   coupling.WireLoss
	Second coupling.Second `json:",omitzero"` // see TestSecondDirection
}

type jointRow struct {
	Point                                  jointPoint
	Parent, Round, Tried, Passed, Screened int
	Objective, Peak, Rise                  float64
	OK                                     bool
}

type jointTarget struct {
	both            bool
	contrast        bool    // add the first-window H2/H1 error of each training strike
	tailLimit       float64 // largest pooled late H1 RMS in dB, unless zero
	pairs           [2]trainingPair
	baseline        [2]inverseScore
	heldLevel, rise float64
}

func (b *feltBench) jointRender(x feltSetting, v int) []float64 {
	speed := oldSpeed(x.K, v)
	f := b.mech.Forces(x.K, x.S, speed, launchG, letOff)
	if !inverseReversal(f, x.K.Mass, speed) {
		return nil
	}
	return b.full.render(f, 48000)
}

func jointC6Reference(s fieldState, i int, base feltSetting, pairs []trainingPair) jointTarget {
	k := base.K
	if len(pairs) != 2 || pairs[0].velocity >= pairs[1].velocity || pairs[0].velocity == k.Held || pairs[1].velocity == k.Held {
		panic("joint split")
	}
	p, n := feltPanel(s, s.Keys[i], base)
	b := p.prepare(n)
	defer b.close()
	m := newInverseMeter(k)
	defer m.fft.plan.Close()
	target := jointTarget{pairs: [2]trainingPair(pairs), heldLevel: db(b.jointRender(base, k.Held)), rise: b.combinedStep(base, 100).Range}
	for j, q := range pairs {
		target.baseline[j] = m.measure(b.jointRender(base, q.velocity), q.ref)
	}
	return target
}

// Violations can guide the local search back into the feasible region.
// Only zero-violation points can enter the ranked population.
func (t jointTarget) evaluate(b *feltBench, m *inverseMeter, x feltSetting) (cost, violation float64) {
	var tail float64
	for i, q := range t.pairs {
		y := b.jointRender(x, q.velocity)
		if y == nil {
			return 100, 100
		}
		z := m.measure(y, q.ref)
		ref := t.baseline[i]
		tail += .5 * z.Tail * z.Tail
		if t.contrast {
			cost += .5 * z.contrastSquared()
		} else if t.both {
			cost += .5 * z.dualSquared()
		} else {
			cost += .5 * z.Tail * z.Tail
		}
		violation += max(0., math.Abs(z.Level-ref.Level)-1)
		for _, d := range []float64{z.Score - ref.Score, z.Upper - ref.Upper, z.Attack - ref.Attack} {
			violation += 100 * max(0., d-.005)
		}
	}
	if t.tailLimit > 0 {
		violation += max(0., math.Sqrt(tail)-t.tailLimit)
	}
	y := b.jointRender(x, x.K.Held)
	if y == nil {
		return 100, 100
	}
	violation += max(0., math.Abs(db(y)-t.heldLevel)-1)
	return math.Sqrt(cost), violation
}

// Keep the log-frequency centre fixed. The two gaps in cents are
// Cents-3*Skew and Cents+3*Skew. Never exchange wire identities.
func jointStrings(p jointPoint, round int, rng *rand.Rand) jointPoint {
	width := math.Exp2(-float64(round)/4 - float64(rng.IntN(4)))
	if rng.IntN(5) == 0 {
		width *= .125
	}
	k := &p.X.K
	skew := k.Skew / k.Cents
	if p.Loss == (coupling.WireLoss{}) {
		p.Loss = coupling.WireLoss{1, 1, 1}
	}
	count := 1 + rng.IntN(4)
	if rng.IntN(4) == 0 {
		count = 8
	}
	for _, axis := range rng.Perm(8)[:count] {
		d := width * rng.NormFloat64()
		switch axis {
		case 0:
			k.Cents = kit.Clip(k.Cents+.4*d, .1, 4)
		case 1:
			skew = kit.Clip(skew+.16*d, -.32, .32)
		case 2, 3, 4:
			p.Loss[axis-2] = kit.Clip(p.Loss[axis-2]*math.Exp2(d), .5, 2)
		case 5:
			k.Strength = kit.Clip(k.Strength+.6*d, 0, 1.6)
		case 6:
			k.Corner = kit.Clip(k.Corner*math.Exp(d), 180, 3200)
		case 7:
			k.CouplingTilt = kit.Clip(k.CouplingTilt+.5*d, -.6, .6)
		}
	}
	k.Skew = skew * k.Cents
	return p
}

func jointParents(rows []jointRow, h int) []int {
	var ids []int
	for i, r := range rows {
		if r.OK && r.Point.X.K.Held == h {
			ids = append(ids, i)
		}
	}
	slices.SortStableFunc(ids, func(i, j int) int { return cmp.Compare(rows[i].Objective, rows[j].Objective) })
	return ids
}

func (target jointTarget) search(s fieldState, i int, parent jointPoint, round, job int) jointRow {
	rng := rand.New(rand.NewPCG(uint64(876533+round), uint64(831+job)))
	point := jointStrings(parent, round, rng)
	return target.hammers(s, i, point, round, jointDraws, rng)
}

func (target jointTarget) hammers(s fieldState, i int, point jointPoint, round, draws int, rng *rand.Rand) jointRow {
	p, n := feltPanel(s, s.Keys[i], point.X)
	b := p.prepareLoss(n, point.Loss)
	defer b.close()
	m := newInverseMeter(point.X.K)
	defer m.fft.plan.Close()
	row := jointRow{Point: point, Round: round}
	type hit struct {
		x    feltSetting
		cost float64
	}
	var hits []hit
	best, rank := point.X, math.Inf(1)
	for j := range draws {
		x := point.X
		if j > 0 {
			if rng.IntN(6) != 0 {
				x = best
			}
			x = inverseDraw(x, rng)
			if x == point.X || x == best {
				continue
			}
		}
		row.Tried++
		cost, violation := target.evaluate(&b, &m, x)
		value := cost + 20*violation
		if value < rank {
			best, rank = x, value
		}
		if violation == 0 && cost < 100 {
			hits = append(hits, hit{x, cost})
		}
	}
	row.Passed = len(hits)
	slices.SortStableFunc(hits, func(a, b hit) int { return cmp.Compare(a.cost, b.cost) })
	// Include the best acoustic fit and progressively more conservative
	// quantiles in case that fit produces a discontinuity at low speed.
	for j, h := range hits {
		if j != 0 && j != len(hits)/8 && j != len(hits)/2 && j != len(hits)-1 {
			continue
		}
		row.Screened++
		d := b.combinedStep(h.x, 2.85)
		if d.Peak <= 2.85 && math.Abs(d.Range-target.rise) <= 1.5 {
			row.Point.X, row.Objective, row.Peak, row.Rise, row.OK = h.x, h.cost, d.Peak, d.Range, true
			break
		}
	}
	return row
}

func jointSeeds(dir string, x []feltSetting, idx []int) []jointRow {
	var prev []inverseRun
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(inverseFilename(dir, 1))), &prev))
	if len(prev) != 3*inverseStarts {
		panic("missing hammer fits")
	}
	var rows []jointRow
	for j, r := range prev {
		if r.Case != 1 || r.Held != grandGrid[j%3] || r.Start != j/3 || !inverseFrozen(x[idx[j%3]], r.X) {
			panic("wrong hammer seed")
		}
		rows = append(rows, jointRow{Point: jointPoint{X: r.X}, Parent: -1, Round: -1, OK: true, Objective: r.Objective, Peak: r.Peak, Rise: r.Rise})
	}
	return rows
}

func jointPath(dir string, round int) string {
	return filepath.Join(dir, fmt.Sprintf("joint-c6-%02d.json", round))
}

func TestC6JointFit(t *testing.T) {
	dir, s, x, idx := unisonReference(t)
	_, d, _ := fieldInput(t)
	pairs := d.Data.training()
	checkIdentificationSplit(s.Keys, pairs)
	rows := jointSeeds(dir, x, idx)
	var targets [3]jointTarget
	kit.Parallel(3, 3, func(l int) {
		i := idx[l]
		targets[l] = jointC6Reference(s, i, x[i], pairs[i])
	})
	for round := range jointRounds {
		var parents [3][]int
		for l, h := range grandGrid {
			parents[l] = jointParents(rows, h)
		}
		batch := make([]jointRow, 3*jointBatch)
		kit.Parallel(len(batch), runtime.GOMAXPROCS(0), func(j int) {
			l, a := j%3, j/3
			rank := 0
			if a >= 8 {
				rank = (a - 8) % 6
			}
			if round == 0 {
				rank = a % inverseStarts
			}
			id := parents[l][rank]
			r := targets[l].search(s, idx[l], rows[id].Point, round, j)
			r.Parent = id
			batch[j] = r
		})
		rows = append(rows, batch...)
		kit.Check(os.WriteFile(jointPath(dir, round), kit.Must(json.Marshal(batch)), 0600))
		var accepted int
		for _, r := range batch {
			if r.OK {
				accepted++
			}
		}
		var best []float64
		for _, h := range grandGrid {
			best = append(best, rows[jointParents(rows, h)[0]].Objective)
		}
		t.Log("round", round, "feasible", accepted, "training RMS", best)
	}
}

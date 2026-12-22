package main

import (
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

// Fixed before the first run and before scoring any omitted strike.
//
//   - contrastMargin is the only slack on the pooled late H1 RMS of the two
//     training strikes. The reference is the incumbent of the H1 search.
//   - A winner replaces the joint fit as the C6 research baseline only if
//     its mean omitted whole-note distance does not increase, no omitted
//     late H1 RMS grows by more than the margin and the pooled omitted
//     late H2 RMS falls. Both random streams have to agree.
//   - Dips between recorded velocities are reported, never penalized.
const (
	contrastMargin  = .2
	contrastRounds  = 16
	contrastStreams = 2
	transferRounds  = 8 // for each of the two stages
	transferBatch   = 8
)

// Keep the two-partial objective and give the same total weight to the
// error in H2/H1 in the first window. Recording gain cancels in the ratio.
func (a inverseScore) contrastSquared() float64 {
	r := a.Second[0] - a.Curve[0]
	return .5*a.dualSquared() + .5*r*r
}

// contrastRun is one independent population for all three splits.
type contrastRun struct {
	Name     string // margin, contrast or transfer
	Key      int
	Stream   int
	Limits   [3]float64 // training H1 RMS limit in dB
	Rows     []jointRow // three seeds, then complete batches in split order
	StageTwo int        // first row of the final stage
	contrast bool
	idx      []int
	targets  [3]jointTarget
}

func (r *contrastRun) path(dir string) string {
	return filepath.Join(dir, fmt.Sprintf("contrast-%s-%d-%d.json", r.Name, r.Key, r.Stream))
}

func (r *contrastRun) save(dir string) {
	path := r.path(dir)
	kit.Check(os.WriteFile(path+".tmp", kit.Must(json.Marshal(r)), 0600))
	kit.Check(os.Rename(path+".tmp", path))
}

// Rescore the seeds with the target in force. They stay eligible.
func (r *contrastRun) rescore(s fieldState, rows []jointRow) []jointRow {
	out := slices.Clone(rows)
	kit.Parallel(3, 3, func(l int) {
		q := &out[l]
		p, n := feltPanel(s, s.Keys[r.idx[l]], q.Point.X)
		b := p.prepareLoss(n, q.Point.Loss)
		defer b.close()
		m := newInverseMeter(q.Point.X.K)
		defer m.fft.plan.Close()
		cost, v := r.targets[l].evaluate(&b, &m, q.Point.X)
		kit.Assert(v < 1e-9 && cost < 100, "invalid contrast seed %d %g", r.Key, v)
		q.Objective, q.Parent, q.Round = cost, -1, -1
		q.Tried, q.Passed, q.Screened = 0, 0, 0
	})
	return out
}

func (r *contrastRun) rng(round, j int) *rand.Rand {
	return rand.New(rand.NewPCG(uint64(410923+1000*r.Stream+round), uint64(77*r.Key+j)))
}

// Only rows of the current stage share an objective.
func (r *contrastRun) parents(l int) []int {
	ids := jointParents(r.Rows[r.StageTwo:], grandGrid[l])
	for i := range ids {
		ids[i] += r.StageTwo
	}
	return ids
}

type contrastJob struct {
	run      *contrastRun
	j, round int
	row      jointRow
}

// Run every population in lockstep, so a slow split cannot idle the others.
func contrastBatches(t *testing.T, dir string, s fieldState, runs []*contrastRun, rounds, batch int, first bool) {
	for round := range rounds {
		var jobs []contrastJob
		for _, r := range runs {
			for j := range 3 * batch {
				jobs = append(jobs, contrastJob{run: r, j: j, round: round})
			}
		}
		kit.Parallel(len(jobs), runtime.GOMAXPROCS(0), func(i int) {
			q := &jobs[i]
			r, l := q.run, q.j%3
			ids := r.parents(l)
			id := ids[min(max(0, q.j/3-3), len(ids)-1)]
			rng := r.rng(round, q.j)
			var point jointPoint
			if first {
				point = jointStrings(r.Rows[id].Point, round, rng)
			} else {
				rng = rand.New(rand.NewPCG(rng.Uint64(), 1))
				point, rng = dualMove(r.Rows[id].Point, round, q.j, rng)
			}
			q.row = r.targets[l].hammers(s, r.idx[l], point, round, dualDraws, rng)
			q.row.Parent = id
		})
		for i := range jobs {
			jobs[i].run.Rows = append(jobs[i].run.Rows, jobs[i].row)
		}
		for _, r := range runs {
			r.save(dir)
			var best [3]float64
			for l := range best {
				best[l] = r.Rows[r.parents(l)[0]].Objective
			}
			t.Log(r.Name, r.Key, r.Stream, "H1 stage", first, "round", round, "training", best)
		}
	}
}

func keyIndices(s fieldState, key int) []int {
	var idx []int
	for _, v := range grandGrid {
		i := slices.IndexFunc(s.Keys, func(k calibration) bool { return k.Key == key && k.Held == v })
		kit.Assert(i >= 0 && s.Keys[i].Count == 3, "needs three wires")
		idx = append(idx, i)
	}
	return idx
}

func TestC6ContrastFit(t *testing.T) {
	dir, s, x, idx := unisonReference(t)
	_, d, _ := fieldInput(t)
	pairs := d.Data.training()
	checkIdentificationSplit(s.Keys, pairs)
	seeds := dualSeeds(dir, x, idx)
	var base [3]jointTarget
	kit.Parallel(3, 3, func(l int) { base[l] = jointC6Reference(s, idx[l], x[idx[l]], pairs[idx[l]]) })
	var runs []*contrastRun
	for stream := range contrastStreams {
		for _, name := range []string{"margin", "contrast"} {
			r := &contrastRun{Name: name, Key: 84, Stream: stream, idx: idx, targets: base, contrast: name == "contrast"}
			for l := range r.targets {
				// The seed objective is exactly its pooled late H1 RMS.
				r.Limits[l] = seeds[l].Objective + contrastMargin
				r.targets[l].both, r.targets[l].contrast, r.targets[l].tailLimit = true, r.contrast, r.Limits[l]
			}
			r.Rows = r.rescore(s, seeds)
			runs = append(runs, r)
		}
	}
	contrastBatches(t, dir, s, runs, contrastRounds, dualBatch, false)
}

// Give C6 and two development neighbours the same short procedure from
// their contact checkpoints. Fit late H1 first, then the contrast target.
func TestC6ContrastTransfer(t *testing.T) {
	dir, s, x, _ := unisonReference(t)
	_, d, _ := fieldInput(t)
	pairs := d.Data.training()
	checkIdentificationSplit(s.Keys, pairs)
	var runs []*contrastRun
	for _, key := range []int{81, 84, 88} {
		r := &contrastRun{Name: "transfer", Key: key, contrast: true, idx: keyIndices(s, key)}
		rows := make([]jointRow, 3)
		kit.Parallel(3, 3, func(l int) {
			i := r.idx[l]
			r.targets[l] = jointC6Reference(s, i, x[i], pairs[i])
			rows[l] = jointRow{Point: jointPoint{X: x[i], Loss: coupling.WireLoss{1, 1, 1}}, OK: true}
		})
		r.Rows = r.rescore(s, rows)
		runs = append(runs, r)
	}
	contrastBatches(t, dir, s, runs, transferRounds, transferBatch, true)
	for _, r := range runs {
		best := make([]jointRow, 3)
		for l := range best {
			best[l] = r.Rows[r.parents(l)[0]]
			r.Limits[l] = best[l].Objective + contrastMargin
			r.targets[l].both, r.targets[l].contrast, r.targets[l].tailLimit = true, true, r.Limits[l]
		}
		r.StageTwo = len(r.Rows)
		r.Rows = append(r.Rows, r.rescore(s, best)...)
	}
	contrastBatches(t, dir, s, runs, transferRounds, dualBatch, false)
}

func TestC6ContrastObjective(t *testing.T) {
	var a inverseScore
	a.Curve[0], a.Second[0] = 1, 4
	if want := .5*17/44 + .5*9; math.Abs(a.contrastSquared()-want) > 1e-14 {
		t.Fatal("contrast weight")
	}
	// A common level error in both partials leaves the ratio alone.
	a.Curve[0], a.Second[0] = 3, 3
	if want := .5 * 18 / 44; math.Abs(a.contrastSquared()-want) > 1e-14 {
		t.Fatal("level entered the ratio")
	}
}

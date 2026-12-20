package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"runtime"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

type actionMode struct{ Hz, T60, Gain float64 }

func (m actionMode) render(k calibration, v int, wave bool) []float64 {
	if m.Gain == 0 {
		return k.Render(v, wave)
	}
	dry, force := k.Driven(v, wave)
	return m.mix(k, k.Radiate(dry), force)
}
func (m actionMode) mix(k calibration, wet, force []float64) []float64 {
	if m.Gain == 0 {
		return wet
	}
	y := k.ActionMode(force, m.Hz, m.T60)
	for i := range y {
		y[i] = wet[i] + m.Gain*y[i]
	}
	return y
}

type actionTake struct {
	trainingPair
	noise [2]float64
}

func (d actionInput) training() [][]actionTake {
	type id struct{ key, velocity int }
	levels := map[id][2]float64{}
	for i, k := range d.Base {
		levels[id{k.Key, k.Held}] = d.Held[i].Background
	}
	out := make([][]actionTake, len(d.Base))
	for i, pair := range d.Data.training() {
		for _, x := range pair {
			noise, ok := levels[id{d.Base[i].Key, x.velocity}]
			if !ok || x.velocity == d.Base[i].Held {
				panic("invalid training split")
			}
			out[i] = append(out[i], actionTake{x, noise})
		}
	}
	return out
}

type actionLoss struct{ hann, background bool }

// The first three overlapping frames lie entirely within the original
// 200 ms normalization window. Match energy in these scored bins instead.
func actionGain(a, y [][]float64) float64 {
	var ref, pred float64
	for i := range 3 {
		ref += kit.Energy(a[i])
		pred += kit.Energy(y[i])
	}
	return math.Sqrt(ref / pred)
}

func (loss actionLoss) distance(a, y [][]float64, noise float64) float64 {
	if !loss.hann && !loss.background {
		s, _, _ := distance(a, y)
		return s
	}
	gain := 1.
	if loss.hann {
		gain = actionGain(a, y)
	}
	var sum float64
	for i, x := range a {
		var lo, hi float64
		for j, v := range x {
			delta := v - gain*y[i][j]
			if j < actionBins {
				lo += delta * delta
			} else {
				hi += delta * delta
			}
		}
		// Estimate the reliable fraction of low-band power only in late
		// frames. This can include the fundamental on lower keys.
		if loss.background && i >= 12 && noise > 0 {
			lo *= max(0, 1-noise/max(noise, kit.Energy(x[:actionBins])))
		}
		sum += math.Sqrt(lo+hi) / max(1, kit.Norm(x))
	}
	return sum / float64(len(a))
}
func (loss actionLoss) score(t actionTake, x []float64) float64 {
	y := decaySpectra(x)
	return .5 * (loss.distance(t.ref.mono, y, t.noise[0]) + loss.distance(t.ref.power, y, t.noise[1]))
}

var actionArms = []string{"hammer-bridge", "radiation", "hann", "background", "both"}

func actionStages() []string {
	names := []string{"baseline"}
	for i := range maxRounds {
		names = append(names, fmt.Sprintf("%s-%d", actionArms[i%len(actionArms)], 1+i/len(actionArms)))
	}
	return names
}

type actionRound struct {
	campaignRound
	Modes         []actionMode
	Before, After []float64 // training scores in this round's objective
}

// Same deterministic proposal set for the four mechanical comparisons
// whenever their accepted parent is identical. Never tune Hz, B or decay.
const actionTrials = 192

func actionProposals(k calibration, cycle int) []calibration {
	r := rand.New(rand.NewPCG(uint64(k.Key*1000+k.Held), uint64(3000+cycle)))
	axes := [...]int{0, 1, 2, 5, 10, 11}
	seen := map[calibration]bool{k: true}
	options := []calibration{k}
	for i := 0; len(options) <= actionTrials; i++ {
		if i > 100*actionTrials {
			panic("insufficient mechanical proposals")
		}
		x := k
		scale := math.Exp2(-3 * r.Float64())
		for range 1 + r.IntN(4) {
			x = multiChange(x, k, r, axes[r.IntN(len(axes))], scale)
		}
		if !seen[x] {
			options = append(options, x)
			seen[x] = true
		}
	}
	return options
}

func (r *actionRound) mechanical(train [][]actionTake, cycle int, loss actionLoss) {
	n := len(r.Keys)
	options := make([][]calibration, n)
	costs := make([][]float64, n)
	for i, k := range r.Keys {
		options[i] = actionProposals(k, cycle)
		costs[i] = make([]float64, len(options[i]))
	}
	kit.Parallel(n*(actionTrials+1), runtime.GOMAXPROCS(0), func(j int) {
		i, p := j%n, j/n
		k := options[i][p]
		var cost float64
		for _, t := range train[i] {
			for wave := range 2 {
				cost += loss.score(t, r.Modes[i].render(k, t.velocity, wave == 1))
			}
		}
		costs[i][p] = cost / 4
	})
	for i, row := range costs {
		r.Before[i], r.After[i] = row[0], slices.Min(row)
		r.Keys[i] = options[i][slices.Index(row, r.After[i])]
	}
	r.TrainingRenders = 4 * n * (actionTrials + 1)
}

// The bypass and accepted pole are always available. Search on a log
// grid independent of any individual note's recorded peak.
func actionGrid(parent actionMode, cycle int) []actionMode {
	out := []actionMode{parent}
	if parent.Gain != 0 {
		out = append(out, actionMode{})
	}
	for h := range 9 {
		hz := 200 * math.Exp2((float64(h)+float64(cycle)/4)/4)
		for _, t := range []float64{.08, .16, .32} {
			for j := -12; j <= -2; j += 2 {
				for _, sign := range []float64{1, -1} {
					out = append(out, actionMode{hz, t, sign * math.Exp2(float64(j))})
				}
			}
		}
	}
	return out
}

func (r *actionRound) radiation(train [][]actionTake, cycle int) {
	n := len(r.Keys)
	costs := make([][]float64, n)
	kit.Parallel(n, runtime.GOMAXPROCS(0), func(i int) {
		k := r.Keys[i]
		grid := actionGrid(r.Modes[i], cycle)
		costs[i] = make([]float64, len(grid))
		for _, t := range train[i] {
			for wave := range 2 {
				dry, force := k.Driven(t.velocity, wave == 1)
				wet := k.Radiate(dry)
				for j, m := range grid {
					costs[i][j] += .25 * (actionLoss{}).score(t, m.mix(k, wet, force))
				}
			}
		}
	})
	// Select one response jointly across the six keys of each training
	// panel, including both dynamics and both solvers for every key.
	for start := 0; start < n; start += 6 {
		grid := actionGrid(r.Modes[start], cycle)
		sums := make([]float64, len(grid))
		for _, row := range costs[start : start+6] {
			for j, cost := range row {
				sums[j] += cost
			}
		}
		win := slices.Index(sums, slices.Min(sums))
		for i := start; i < start+6; i++ {
			r.Modes[i] = grid[win]
			r.Before[i], r.After[i] = costs[i][0], costs[i][win]
		}
		r.TrainingRenders += 4 * 6 * len(grid)
	}
}

func (r *actionRound) fit(parent actionRound, train [][]actionTake, n int) {
	r.Keys = slices.Clone(parent.Keys)
	r.Modes = slices.Clone(parent.Modes)
	r.Before, r.After = make([]float64, len(r.Keys)), make([]float64, len(r.Keys))
	cycle, arm := (n-1)/len(actionArms), actionArms[(n-1)%len(actionArms)]
	if arm == "radiation" {
		r.radiation(train, cycle)
		return
	}
	loss := actionLoss{arm == "hann" || arm == "both", arm == "background" || arm == "both"}
	r.mechanical(train, cycle, loss)
}

package main

import (
	"math"
	"math/rand/v2"
	"runtime"

	algofft "github.com/cwbudde/algo-fft"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// The board stays fixed within a mechanical search. Convolve with the
// *simulated* impulse response, zero padded for exact linear convolution.
// All saved scores use the direct time-domain rendering again.
const bridgeFFT = 131072

type bridgeFilter struct {
	b         bridgeBody
	dry, load []complex128
	plan      *algofft.PlanReal[float64, complex128]
}

func (b bridgeBody) filter(k calibration) bridgeFilter {
	impulse := make([]float64, frames)
	impulse[0] = 1
	y, h := k.Radiate(impulse), make([]float64, frames)
	action := false
	for j, p := range b.Poles {
		x := y
		if p.Action {
			x = h
			action = true
		}
		for i, v := range k.ActionMode(impulse, p.Hz, p.T60) {
			x[i] += b.Gains[j] * v
		}
	}
	f := bridgeFilter{b: b, plan: kit.Must(algofft.NewPlanReal64(bridgeFFT)), dry: kit.RFFT(y, bridgeFFT)}
	if action {
		f.load = kit.RFFT(h, bridgeFFT)
	}
	return f
}
func (f bridgeFilter) render(k calibration, v int, wave bool) []float64 {
	x, h := f.b.drives(k, v, wave)
	return f.apply(x, h)
}

func (f bridgeFilter) apply(x, h []float64) []float64 {
	y := kit.RFFT(x, bridgeFFT)
	for i, a := range f.dry {
		y[i] *= a
	}
	if f.load != nil {
		load := kit.RFFT(h, bridgeFFT)
		for i, a := range f.load {
			y[i] += load[i] * a
		}
	}
	z := make([]float64, bridgeFFT)
	kit.Check(f.plan.Inverse(z, y))
	return z[:frames]
}

func (f bridgeFilter) loss(k calibration, pair []trainingPair, ref *[2]float64) float64 {
	var total float64
	var sub [2]float64
	for i, take := range pair {
		if take.velocity == k.Held {
			panic("held strike in search")
		}
		for j := range 2 {
			v := .25 * (actionLoss{}).score(actionTake{trainingPair: take}, f.render(k, take.velocity, j == 1))
			total += v
			sub[i] += 2 * v
		}
	}
	if ref != nil {
		if *ref == [2]float64{} {
			*ref = sub
		}
		total += .5 * max(0., sub[0]-ref[0], sub[1]-ref[1])
	}
	return total
}

func bridgeMutate(k calibration, r *rand.Rand, arm string, scale float64) calibration {
	for range 64 {
		c := k
		for range 1 + r.IntN(3) {
			axis := r.IntN(15)
			switch arm {
			case "balance", "loss-tilt", "coupling":
				axis = []int{7, 8, 9, 10, 12, 15, 16}[r.IntN(7)]
				if arm == "coupling" && axis == 15 {
					axis = 16
				}
				if arm == "loss-tilt" && axis == 16 {
					axis = 15
				}
			case "locked":
				axis = r.IntN(16)
				if axis >= 11 {
					axis++
				} // exclude wire count
			case "full", "robust":
				axis = r.IntN(17)
			case "ring":
				axis = []int{3, 4, 5, 6, 7, 10, 12, 15, 16}[r.IntN(9)]
			case "strike":
				axis = []int{0, 1, 2, 8, 9, 13, 14, 16}[r.IntN(8)]
			case "wire":
				axis = 8 + r.IntN(5)
			case "decay":
				axis = []int{3, 4, 5, 6, 7, 12}[r.IntN(6)]
			case "contact":
				axis = []int{0, 1, 2, 8, 9, 13, 14}[r.IntN(7)]
			}
			d := scale * (2*r.Float64() - 1)
			switch axis {
			case 15:
				c.LossTilt = kit.Clip(c.LossTilt+.6*d, -.6, .6)
			case 16:
				c.CouplingTilt = kit.Clip(c.CouplingTilt+.6*d, -.6, .6)
			case 8, 9:
				if c.Count > 1 {
					g := &c.GapLeft
					if axis == 9 {
						g = &c.GapRight
					}
					*g = kit.Clip(*g+.00012*d, -.00015, .00015)
				}
			case 10:
				if c.Count == 3 {
					c.Skew += d * .3
				}
			case 11:
				c = multiChange(c, k, r, 12, scale)
			case 12:
				if c.Corner == 0 {
					c.Corner = 1200
				}
				c.Corner = kit.Clip(c.Corner*math.Exp2(2*d), 180, 5200)
			case 13, 14:
				c = multiChange(c, k, r, axis-3, scale)
			default:
				c = multiChange(c, k, r, axis, scale)
			}
			c.Skew = kit.Clip(c.Skew, -.32*c.Cents, .32*c.Cents)
			if c.Count < 3 {
				c.Skew = 0
			}
			if c.Count < 2 {
				c.GapLeft, c.GapRight = 0, 0
				c.CouplingTilt, c.LossTilt = 0, 0
			}
		}
		if c != k {
			return c
		}
	}
	// Single-wire keys have no differential degrees of freedom.
	// If every sampled coordinate was inapplicable or clamped, keep
	// the parent rather than drawing from another hypothesis.
	return k
}

// Independent paths train with a single set of physical parameters for
// both velocities and both solvers. Minimize over starts within a fold.
func (r *bridgeRound) search(train [][]trainingPair, arm string, round, steps, paths int) {
	checkIdentificationSplit(r.Keys, train)
	if !bridgeGroups(r.Keys) {
		panic("mixed board filters")
	}
	r.searchBanks(train, arm, round, steps, paths, r.Bodies, 6)
}

// A spatial bridge has a distinct filter at each key location.
func (r *bridgeRound) searchBanks(train [][]trainingPair, arm string, round, steps, paths int, banks []bridgeBody, group int) {
	n := len(r.Keys)
	if len(banks)*group != n {
		panic("incomplete board map")
	}
	filters := make([]bridgeFilter, len(banks))
	kit.Parallel(len(filters), runtime.GOMAXPROCS(0), func(i int) {
		filters[i] = banks[i].filter(r.Keys[i*group])
	})
	trials := make([]multiChoice, n*paths)
	kit.Parallel(len(trials), runtime.GOMAXPROCS(0), func(i int) {
		j := i % n
		rng := rand.New(rand.NewPCG(uint64(round+10000), uint64(i)))
		start := r.Keys[j]
		f := filters[j/group]
		var control *[2]float64
		if arm == "robust" {
			control = new([2]float64)
		}
		best := multiChoice{start, f.loss(start, train[j], control)}
		for h := range steps {
			scale := math.Exp2(-3 * float64(h) / float64(steps))
			if h%7 == 0 {
				scale = 1
			}
			k := bridgeMutate(best.Key, rng, arm, scale)
			if v := f.loss(k, train[j], control); v < best.Cost {
				best = multiChoice{k, v}
			}
		}
		trials[i] = best
	})
	for j := range n {
		best := trials[j]
		for p := 1; p < paths; p++ {
			if x := trials[j+p*n]; x.Cost < best.Cost {
				best = x
			}
		}
		r.Keys[j] = best.Key
	}
	r.TrainingRenders += 4 * len(trials) * (steps + 1)
	for _, f := range filters {
		f.plan.Close()
	}
}

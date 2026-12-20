package main

import (
	"math"
	"math/rand/v2"
	"runtime"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

type multiSearch string

const multiProtocol multiSearch = "steinway-multistart-1"
const fixedProtocol multiSearch = "steinway-multistart-fixed-1"
const multiStarts = 4

// Each block restarts three paths around the preceding training winner.
// Path zero starts at that winner, so more work cannot raise the training mean.
var multiSteps = [...]int{8, 16, 32, 64, 128, 256, 512}
var multiStages = []string{"baseline", "steps-8", "steps-24", "steps-56", "steps-120", "steps-248"}

var fixedStages = append(slices.Clone(multiStages), "steps-504", "steps-1016")

func (m multiSearch) locked() bool {
	return m == fixedProtocol || m == regularizedProtocol
}

func (m multiSearch) stages() []string {
	if m.locked() {
		return fixedStages
	}
	return multiStages
}

type multiChoice struct {
	Key  calibration
	Cost float64
}

func multiChange(c, seed calibration, r *rand.Rand, axis int, scale float64) calibration {
	d := scale * (.4 + 1.2*r.Float64())
	if r.IntN(2) == 0 {
		d = -d
	}
	switch axis {
	case 0:
		c.Stiffness = kit.Clip(c.Stiffness*math.Exp2(d), 1e9, 64e9)
	case 1:
		mass := .008 * math.Pow(260/seed.Hz, .15)
		if c.Mass == 0 {
			c.Mass = mass
		}
		c.Mass = kit.Clip(c.Mass*math.Pow(1.15, d), .8*mass, 1.25*mass)
	case 2:
		c.Position = kit.Clip(c.Position+.012*d, .09, .165)
	case 3:
		c.Base = kit.Clip(c.Base+.55*d, .15, 12)
	case 4:
		c.Slope = kit.Clip(c.Slope+.1*d, 0, 2)
	case 5:
		c.Strength = kit.Clip(c.Strength+.55*d, 0, 2)
	case 6:
		if c.Lag > 0 {
			c.Weight = kit.Clip(c.Weight+.6*d, -4, 4)
		}
	case 7:
		if c.Count > 1 {
			c.Cents = kit.Clip(c.Cents+.6*d, .1, 4)
		}
	case 8:
		c.Hz = kit.Clip(c.Hz*math.Exp2(d/1200), seed.Hz*math.Exp2(-2./1200), seed.Hz*math.Exp2(2./1200))
	case 9:
		c.B = kit.Clip(c.B*math.Exp2(.15*d), max(1e-5, seed.B*math.Exp2(-.25)), min(.01, seed.B*math.Exp2(.25)))
	case 10:
		c.Hammer = r.IntN(5)
	case 11:
		c.HalfSteps = r.IntN(3) - 1
		c.RateLoss = .25 * float64(1+r.IntN(2))
	case 12:
		c.Count = 1 + r.IntN(3)
		c.Cents = 0
		if c.Count > 1 {
			c.Cents = []float64{.35, .85, 1.65, 3}[r.IntN(4)]
		}
	}
	return c
}

func (m multiSearch) trial(c, seed calibration, r *rand.Rand, scale float64, count int) calibration {
	for range 32 {
		t := c
		for range count {
			// Draw uniformly over the allowed axes. Skip nominal Hz
			// and stretch (8 and 9) even for restart perturbations.
			var axis int
			if m.locked() {
				axis = r.IntN(11)
				if axis >= 8 {
					axis += 2
				}
			} else {
				axis = r.IntN(13)
			}
			t = multiChange(t, seed, r, axis, scale)
		}
		if t != c {
			return t
		}
	}
	panic("no distinct proposal")
}

func (m multiSearch) path(start multiChoice, seed calibration, train []trainingPair, stage, path int) multiChoice {
	r := rand.New(rand.NewPCG(uint64(seed.Key*1000+seed.Held), uint64(stage*multiStarts+path)))
	best := start
	if path > 0 {
		best.Key = m.trial(start.Key, seed, r, 1, 2*path)
		best.Cost = campaignCost(best.Key, train)
	}
	for i := range multiSteps[stage] {
		// Alternate coordinate and joint moves. Anneal within each block
		// while keeping a coarse probe every eighth trial.
		scale := math.Exp2(-3 * float64(i) / float64(multiSteps[stage]))
		if i%8 == 0 {
			scale = 1
		}
		count := 1
		if i%2 == 0 {
			count = 2 + r.IntN(3)
		}
		c := m.trial(best.Key, seed, r, scale, count)
		if v := campaignCost(c, train); v < best.Cost {
			best = multiChoice{c, v}
		}
	}
	return best
}

// The launch law is shared over the whole fold. The causal board is shared
// over six keys in that fold. Always score the same option index together.
func multiOptions(c calibration, speed bool, stage int) []calibration {
	if speed {
		x := c
		x.Top, x.Exponent = 0, 0
		return variants(x, "launch")
	}
	board := boardOptions(c)
	options := board[1:]
	for _, f := range []float64{.75, 4. / 3} {
		t := c
		t.Decay = kit.Clip(t.Decay*f, .25, 1.5)
		options = append(options, t)
	}
	for _, d := range []float64{-.75, .75} {
		t := c
		for j := range t.Weights {
			if j%4 == stage%4 {
				t.Weights[j] = kit.Clip(c.Weights[j]+d, 0, 4)
			}
		}
		options = append(options, t)
	}
	return options
}

func multiShared(best []multiChoice, train [][]trainingPair, speed bool, stage int) int {
	type job struct{ i, j int }
	var jobs []job
	groups := map[int][]int{}
	rows := make([][]multiChoice, len(best))
	for i, x := range best {
		group := i / 6
		if speed {
			group = x.Key.Held
		}
		groups[group] = append(groups[group], i)
		rows[i] = []multiChoice{x}
		for _, c := range multiOptions(x.Key, speed, stage) {
			j := len(rows[i])
			rows[i] = append(rows[i], multiChoice{c, x.Cost})
			if c != x.Key {
				jobs = append(jobs, job{i, j})
			}
		}
	}
	kit.Parallel(len(jobs), runtime.GOMAXPROCS(0), func(n int) {
		p := jobs[n]
		x := &rows[p.i][p.j]
		x.Cost = campaignCost(x.Key, train[p.i])
	})
	for _, idx := range groups {
		win := 0
		sums := make([]float64, len(rows[idx[0]]))
		for _, i := range idx {
			for j, x := range rows[i] {
				sums[j] += x.Cost
			}
		}
		for j, v := range sums {
			if v < sums[win] {
				win = j
			}
		}
		for _, i := range idx {
			best[i] = rows[i][win]
		}
	}
	return 4 * len(jobs)
}

func (m multiSearch) block(seed []calibration, train [][]trainingPair, parent []multiChoice, stage int) ([]multiChoice, []int, int, []localPaths) {
	n := len(seed)
	trials := make([]localPaths, n)
	kit.Parallel(n*multiStarts, runtime.GOMAXPROCS(0), func(i int) {
		k := i % n
		trials[k][i/n] = m.path(parent[k], seed[k], train[k], stage, i/n)
	})
	wins := make([]int, n)
	best := make([]multiChoice, n)
	for i, paths := range trials {
		if m == regularizedProtocol {
			best[i], wins[i] = paths.closest(parent[i])
		} else {
			wins[i] = paths.minimum()
			best[i] = paths[wins[i]]
		}
	}
	if m != regularizedProtocol {
		trials = nil
	}
	count := 4 * n * (multiStarts*multiSteps[stage] + multiStarts - 1)
	count += multiShared(best, train, true, stage)
	count += multiShared(best, train, false, stage)
	return best, wins, count, trials
}

package main

import (
	"math"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// The first two 4096-sample frames span 128 ms including onset padding.
// Fit spectral shape without borrowing the subsequent level trajectory.
const attackSamples = 6144

type attackTarget struct {
	shape  []float64
	bright float64
}

func attackView(s [][]float64) attackTarget {
	x := slices.Concat(s[0], s[1])
	return attackTarget{kit.Scaled(x, 1/kit.Norm(x)), max(-60., highShare(s[:2]))}
}
func attackDistance(x, y attackTarget) float64 {
	return kit.Norm(kit.Sub(x.shape, y.shape)) + .01*math.Abs(x.bright-y.bright)
}

// Quadratic Bernstein coefficients, shared over all keys in one fold.
// Fix the top speed and compression exponent to avoid an unconstrained
// tradeoff between stiffness, curvature and launch speed.
type registerLaw struct {
	first, last            int
	stiffness, speed, loss [3]float64
}

func (l registerLaw) apply(c calibration) calibration {
	x := kit.Clip(float64(c.Key-l.first)/float64(l.last-l.first), 0, 1)
	eval := func(a [3]float64) float64 {
		return a[0]*(1-x)*(1-x) + 2*a[1]*x*(1-x) + a[2]*x*x
	}
	c.Stiffness = 1e9 * math.Exp2(eval(l.stiffness))
	c.Top, c.Exponent = 4, eval(l.speed)
	c.HalfSteps, c.RateLoss = 0, eval(l.loss)
	return c
}

func identifyAttack(seed []calibration, train [][]trainingPair) ([]calibration, int) {
	checkIdentificationSplit(seed, train)
	out := slices.Clone(seed)
	targets := make([][][2]attackTarget, len(seed))
	var folds []int
	for i, c := range seed {
		if !slices.Contains(folds, c.Held) {
			folds = append(folds, c.Held)
		}
		for _, x := range train[i] {
			targets[i] = append(targets[i], [2]attackTarget{attackView(x.ref.mono), attackView(x.ref.power)})
		}
	}
	renders := 0
	for _, held := range folds {
		var idx []int
		law := registerLaw{first: 128, speed: [3]float64{1, 1, 1}, loss: [3]float64{.25, .25, .25}}
		var logs []float64
		for i, c := range seed {
			if c.Held == held {
				idx = append(idx, i)
				law.first = min(law.first, c.Key)
				law.last = max(law.last, c.Key)
				logs = append(logs, math.Log2(c.Stiffness/1e9))
			}
		}
		if law.first >= law.last {
			panic("expected multiple keys")
		}
		for j := range law.stiffness {
			law.stiffness[j] = kit.Median(logs)
		}
		score := func(l registerLaw) float64 {
			costs := make([]float64, len(idx))
			kit.Parallel(len(idx), 8, func(j int) {
				i := idx[j]
				c := l.apply(seed[i])
				for n, t := range train[i] {
					for _, wave := range []bool{false, true} {
						y := c.Radiate(c.Drive(t.velocity, wave, attackSamples))
						a := attackView(globalfit.FrameSpectra(y))
						for _, r := range targets[i][n] {
							costs[j] += attackDistance(a, r)
						}
					}
				}
			})
			for _, i := range idx {
				renders += 2 * len(train[i])
			}
			return kit.Sum(costs)
		}
		best := score(law)
		for _, step := range []float64{1, .5} {
			for axis := range 3 {
				for j := range 3 {
					center := law
					for _, sign := range []float64{-1, 1} {
						trial := center
						d := step * sign
						switch axis {
						case 0:
							trial.stiffness[j] = kit.Clip(center.stiffness[j]+d, 0, 6)
						case 1:
							trial.speed[j] = kit.Clip(center.speed[j]+.25*d, .625, 1.375)
						case 2:
							trial.loss[j] = kit.Clip(center.loss[j]+.2*d, 0, .5)
						}
						if trial != center {
							if v := score(trial); v < best {
								best, law = v, trial
							}
						}
					}
				}
			}
		}
		for _, i := range idx {
			out[i] = law.apply(seed[i])
		}
	}
	return out, renders
}

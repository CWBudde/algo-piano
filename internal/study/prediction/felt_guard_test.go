package main

import (
	"encoding/json"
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

// Retain the predicted spectra of the reference mechanics as closely as
// possible at all three anchors. None of these synthetic anchors is taken
// from a recording. Only the two training references enter the data cap.
func (b *feltBench) anchor(x feltSetting, v int) [][]float64 {
	f := b.mech.Forces(x.K, x.S, oldSpeed(x.K, v), launchG, letOff)
	if f == nil {
		return nil
	}
	return decaySpectra(b.full.render(f, 48000))
}

func (b *feltBench) guard(base, start feltTrial, train []trainingPair, seed uint64, budget int, fine bool) feltTrial {
	var ref [3][][]float64
	for l, v := range grandGrid {
		ref[l] = b.anchor(base.X, v)
	}
	best := start
	rng := rand.New(rand.NewPCG(seed, 831))
	value, peak := math.Inf(1), 100.
	scored := 0
	for i := -2; i < budget; i++ {
		x := start.X
		switch i {
		case -2:
		case -1:
			x = base.X
		default:
			x = feltProposal(base.X, best.X, i, "depth", rng)
			if rng.IntN(2) == 0 {
				x = best.X
				if rng.IntN(3) == 0 {
					x = base.X
				}
			}
			if rng.IntN(4) > 0 {
				x.S.RateSpeed = math.Exp(-4.6 + 4.6*rng.Float64())
				x.S.Gradient = math.Exp(5 + 4*rng.Float64())
			}
			// Shrink a change in contact properties toward the unmodified
			// mechanism. Do not mix the rendered sounds.
			if rng.IntN(2) == 0 {
				a := rng.Float64()
				x.K.RateLoss += a * (base.X.K.RateLoss - x.K.RateLoss)
				x.K.GapLeft += a * (base.X.K.GapLeft - x.K.GapLeft)
				x.K.GapRight += a * (base.X.K.GapRight - x.K.GapRight)
				x.K.Stiffness += a * (base.X.K.Stiffness - x.K.Stiffness)
				x.S.Depth *= 1 - a
			}
		}
		if fine && i >= 0 && rng.IntN(4) > 0 {
			// Concentrate the new budget near the current feasible solution.
			x = best.X
			scale := math.Exp2(-float64(rng.IntN(7)))
			switch rng.IntN(6) {
			case 0:
				x.K.GapLeft = kit.Clip(x.K.GapLeft+scale*30e-6*rng.NormFloat64(), -.00015, .00015)
			case 1:
				x.K.GapRight = kit.Clip(x.K.GapRight+scale*30e-6*rng.NormFloat64(), -.00015, .00015)
			case 2:
				x.K.Stiffness = kit.Clip(x.K.Stiffness*math.Exp(scale*.15*rng.NormFloat64()), 1e9, 64e9)
			case 3:
				x.K.RateLoss = kit.Clip(x.K.RateLoss+scale*.12*rng.NormFloat64(), 0, .75)
			case 4:
				x.S.Gradient = kit.Clip(x.S.Gradient+scale*1200*rng.NormFloat64(), 0, 12000)
			case 5:
				z := x.S.RateSpeed
				if z == 0 {
					z = 1
				}
				x.S.RateSpeed = kit.Clip(z*math.Exp(scale*rng.NormFloat64()), .01, 1)
			}
			if rng.IntN(3) == 0 {
				a := rng.Float64() * scale
				x.K.GapLeft += a * (base.X.K.GapLeft - x.K.GapLeft)
				x.K.GapRight += a * (base.X.K.GapRight - x.K.GapRight)
			}
			if x == best.X {
				continue
			}
		}
		limit := max(2.85, peak) + .01
		d := b.sweep(x, 32, limit)
		if d.Peak > limit || d.Range < base.Step.Range-3 {
			continue
		}
		worst := d.Peak
		for _, gap := range []float64{.0254 / 16, letOff, .0254 / 32} {
			if worst > limit {
				break
			}
			var prev, wide float64
			for v := 1; v <= 32; v++ {
				u := coupling.ReleaseSpeed(launchCurve(x.K, v, .25, .6), letOff, launchG)
				f := b.mech.Forces(x.K, x.S, coupling.Flight(u, gap, launchG).Speed, launchG, gap)
				if f == nil {
					worst = 100
					break
				}
				y := b.attack.render(f, 4800)
				z, w := reactionH1(x.K, y, 1), kit.DB20(kit.RMS(y))
				if v > 1 {
					worst = max(worst, math.Abs(z-prev), math.Abs(w-wide))
				}
				if worst > limit {
					break
				}
				prev, wide = z, w
			}
		}
		if worst > limit {
			continue
		}
		cost := b.train(x, train)
		scored++
		if cost > base.Cost+.01 {
			continue
		}
		score := .5*max(0., worst-2.85) + .2*max(0., d.Peak-2.75)
		for l, v := range grandGrid {
			y := b.anchor(x, v)
			if y == nil {
				score = 100
				break
			}
			q, _, _ := distance(ref[l], y)
			score += q / 3
		}
		if score >= value {
			continue
		}
		full := b.sweep(x, 127, limit)
		if full.Peak > limit {
			continue
		}
		score += .5*(max(0., max(worst, full.Peak)-2.85)-max(0., worst-2.85)) + .2*(max(0., full.Peak-2.75)-max(0., d.Peak-2.75))
		if score < value {
			best = feltTrial{X: x, Cost: cost, Step: full}
			value, peak = score, max(worst, full.Peak)
			if score == 0 {
				break
			}
		}
	}
	best.Tries = budget
	best.Scored = scored
	return best
}

func TestFeltGuard(t *testing.T)  { fitAnchors(t, "final", "guard", 512, false) }
func TestFeltRefine(t *testing.T) { fitAnchors(t, "guard", "refine", 1024, true) }
func fitAnchors(t *testing.T, from, to string, steps int, fine bool) {
	dir, r := launchState(t)
	_, d, _ := fieldInput(t)
	pairs := d.Data.training()
	checkIdentificationSplit(r.Keys, pairs)
	base, seed := loadTrials(dir, "base"), loadTrials(dir, from)
	rows := slices.Clone(seed)
	kit.Parallel(len(rows), runtime.GOMAXPROCS(0), func(j int) {
		k := base[j].X.K
		i := slices.Index(r.Keys, k)
		p := launchPanel(r, k.Held)
		b := p.prepare(slices.Index(p.keys, k))
		defer b.close()
		rows[j] = b.guard(base[j], seed[j], pairs[i], uint64(52650+i), steps, fine)
		t.Log(k.Key, k.Held, rows[j].Step.Peak, rows[j].Cost-base[j].Cost)
	})
	path := filepath.Join(dir, "felt-"+to+".json")
	kit.Check(os.WriteFile(path+".tmp", kit.Must(json.Marshal(rows)), 0600))
	kit.Check(os.Rename(path+".tmp", path))
}

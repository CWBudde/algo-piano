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

type feltTrial struct {
	X             feltSetting
	Step          feltStep
	Cost          float64
	Tries, Scored int
}

func (r feltTrial) value() float64 {
	// Prioritize crossing the engineering threshold, then training fit.
	return r.Cost + .2*math.Max(0, r.Step.Peak-2.75) + .0001*r.Step.Penalty
}

func feltProposal(start, best feltSetting, i int, arm string, r *rand.Rand) feltSetting {
	x := best
	if i < 16 || r.IntN(5) == 0 {
		x = start
	}
	scale := math.Exp2(-float64(r.IntN(6)))
	if i < 16 {
		scale = 1
	}
	if arm != "material" {
		if i%4 != 0 {
			x.K.GapLeft = kit.Clip(x.K.GapLeft+.00015*scale*r.NormFloat64(), -.00015, .00015)
		}
		if i%4 != 1 {
			x.K.GapRight = kit.Clip(x.K.GapRight+.00015*scale*r.NormFloat64(), -.00015, .00015)
		}
	}
	if arm != "geometry" {
		if i < 8 {
			x.S = coupling.Surface{RateSpeed: []float64{.1, .05, .03, .2, .3, .5, .75, .015}[i]}
		} else {
			if r.IntN(3) != 0 {
				rate := x.S.RateSpeed
				if rate == 0 {
					rate = 1
				}
				if r.IntN(6) == 0 {
					rate = math.Exp(-4 * r.Float64())
				}
				x.S.RateSpeed = kit.Clip(rate*math.Exp(scale*r.NormFloat64()), .015, 1)
			}
			if r.IntN(2) == 0 {
				x.K.RateLoss = kit.Clip(x.K.RateLoss+.3*scale*r.NormFloat64(), 0, .75)
			}
			if r.IntN(2) == 0 {
				x.K.Stiffness = kit.Clip(x.K.Stiffness*math.Exp(.3*scale*r.NormFloat64()), 1e9, 64e9)
			}
			if r.IntN(7) == 0 {
				x.S.Depth = .00025 * r.Float64()
				x.S.Rounded = r.IntN(2) == 0
			}
			if r.IntN(5) == 0 {
				x.S.Depth = 0
			}
		}
	}
	return x
}

func (b *feltBench) search(base, seed feltTrial, pairs []trainingPair, arm string, steps int, stream uint64) feltTrial {
	best := seed
	rng := rand.New(rand.NewPCG(stream, 137))
	scored := 0
	for i := range steps {
		x := feltProposal(base.X, best.X, i, arm, rng)
		if arm == "depth" || arm == "repeat" {
			// Use matching random draws on both arms before the choice of gradient.
			gradient := x.S.Gradient
			if i < 32 || rng.IntN(5) == 0 {
				gradient = math.Exp(5 + 4*rng.Float64())
				x.S.RateSpeed = math.Exp(-4.6 + 3*rng.Float64())
			} else if rng.IntN(2) == 0 {
				gradient = kit.Clip(gradient*math.Exp(.5*rng.NormFloat64()), 0, 12000)
			}
			if arm == "depth" {
				x.S.Gradient = gradient
			}
		}
		if x == best.X {
			continue
		}
		// Reject on a partial sweep only if the peak is already too high.
		limit := max(2.75, best.Step.Peak) + .12
		d := b.sweep(x, 32, limit)
		if d.Peak > limit || d.Range < base.Step.Range-3 {
			continue
		}
		cost := b.train(x, pairs)
		scored++
		if cost > base.Cost+.01 {
			continue
		}
		y := feltTrial{X: x, Cost: cost, Step: d}
		if y.value() >= best.value() {
			continue
		}
		y.Step = b.sweep(x, 127, limit)
		if y.Step.Peak <= limit && y.value() < best.value() {
			best = y
		}
	}
	best.Tries = steps
	best.Scored = scored
	return best
}

func TestFeltFit(t *testing.T) {
	dir, r := launchState(t)
	_, d, _ := fieldInput(t)
	pairs := d.Data.training()
	checkIdentificationSplit(r.Keys, pairs)
	var idx []int
	for i, k := range r.Keys {
		if k.Key >= 73 {
			idx = append(idx, i)
		}
	}
	for _, i := range idx {
		for _, v := range pairs[i] {
			if v.velocity == r.Keys[i].Held {
				t.Fatal("split")
			}
		}
	}
	// Cache the linear part once per key and fold. Damped neighbours do
	// not depend on their hammer settings, so this decomposition is exact.
	benches := make([]feltBench, len(idx))
	kit.Parallel(len(idx), runtime.GOMAXPROCS(0), func(j int) {
		k := r.Keys[idx[j]]
		p := launchPanel(r, k.Held)
		benches[j] = p.prepare(slices.Index(p.keys, k))
	})
	defer func() {
		for i := range benches {
			benches[i].close()
		}
	}()
	trials := map[string][]feltTrial{}
	for _, arm := range []string{"base", "material", "geometry", "joint"} {
		rows := make([]feltTrial, len(idx))
		kit.Parallel(len(idx), runtime.GOMAXPROCS(0), func(j int) {
			i, b := idx[j], &benches[j]
			if arm == "base" {
				x := feltSetting{K: r.Keys[i]}
				rows[j] = feltTrial{X: x, Cost: b.train(x, pairs[i]), Step: b.sweep(x, 127, 100)}
				return
			}
			base := trials["base"][j]
			seed := base
			steps := 96
			if arm == "joint" {
				for _, a := range []string{"material", "geometry"} {
					if y := trials[a][j]; y.value() < seed.value() {
						seed = y
					}
				}
				steps = 240
			}
			rows[j] = b.search(base, seed, pairs[i], arm, steps, uint64(i+1+int(arm[0])*100))
		})
		trials[arm] = rows
		var peak, train float64
		var bad, scored int
		for _, y := range rows {
			peak = max(peak, y.Step.Peak)
			train += y.Cost
			scored += y.Scored
			if y.Step.Peak > 3 {
				bad++
			}
		}
		path := filepath.Join(dir, fmt.Sprintf("felt-%s.json", arm))
		kit.Check(os.WriteFile(path+".tmp", kit.Must(json.Marshal(rows)), 0600))
		kit.Check(os.Rename(path+".tmp", path))
		t.Log(arm, peak, train/float64(len(idx)), bad, scored)
	}
}

func loadTrials(dir, name string) []feltTrial {
	var rows []feltTrial
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(dir, "felt-"+name+".json"))), &rows))
	if len(rows) != 24 {
		panic("incomplete felt fit")
	}
	return rows
}

func TestFeltLong(t *testing.T) {
	dir, r := launchState(t)
	_, d, _ := fieldInput(t)
	pairs := d.Data.training()
	checkIdentificationSplit(r.Keys, pairs)
	base, seed := loadTrials(dir, "base"), loadTrials(dir, "joint")
	rows := make([]feltTrial, len(seed))
	kit.Parallel(len(rows), runtime.GOMAXPROCS(0), func(j int) {
		k := base[j].X.K
		i := slices.Index(r.Keys, k)
		p := launchPanel(r, k.Held)
		b := p.prepare(slices.Index(p.keys, k))
		defer b.close()
		rows[j] = b.search(base[j], seed[j], pairs[i], "joint", 1536, uint64(173500+i))
		t.Log(k.Key, k.Held, seed[j].Step.Peak, rows[j].Step.Peak, rows[j].Cost-base[j].Cost)
	})
	path := filepath.Join(dir, "felt-long.json")
	kit.Check(os.WriteFile(path+".tmp", kit.Must(json.Marshal(rows)), 0600))
	kit.Check(os.Rename(path+".tmp", path))
}

// Start independent searches at the old, the improved, and intermediate
// settings. Keep the same data and the same two hard constraints. Seek a
// more gradual change of dissipation with compression, or vary just the
// existing parameters with the same search budget as a matched control.
func TestFeltDepth(t *testing.T) {
	dir, r := launchState(t)
	_, d, _ := fieldInput(t)
	pairs := d.Data.training()
	checkIdentificationSplit(r.Keys, pairs)
	base, seed := loadTrials(dir, "base"), loadTrials(dir, "long")
	var idx []int
	for j, row := range seed {
		if row.Step.Peak > 2.75 {
			idx = append(idx, j)
		}
	}
	t.Log("failures", idx)
	for _, arm := range []string{"depth", "repeat"} {
		rows := slices.Clone(seed)
		for j := range rows {
			rows[j].Scored, rows[j].Tries = 0, 0
		}
		const paths = 4
		trials := make([]feltTrial, paths*len(idx))
		kit.Parallel(len(trials), runtime.GOMAXPROCS(0), func(m int) {
			j, path := idx[m/paths], m%paths
			k := base[j].X.K
			i := slices.Index(r.Keys, k)
			p := launchPanel(r, k.Held)
			b := p.prepare(slices.Index(p.keys, k))
			defer b.close()
			start := seed[j]
			if path >= 2 {
				start = base[j]
			}
			trials[m] = b.search(base[j], start, pairs[i], arm, 768, uint64(1234000+m))
			t.Log(arm, k.Key, k.Held, path, trials[m].Step.Peak, trials[m].Cost-base[j].Cost)
		})
		for m, y := range trials {
			j := idx[m/paths]
			tries, scored := rows[j].Tries+y.Tries, rows[j].Scored+y.Scored
			if y.value() < rows[j].value() {
				rows[j] = y
			}
			rows[j].Tries, rows[j].Scored = tries, scored
		}
		path := filepath.Join(dir, "felt-"+arm+".json")
		kit.Check(os.WriteFile(path+".tmp", kit.Must(json.Marshal(rows)), 0600))
		kit.Check(os.Rename(path+".tmp", path))
	}
}

// Resolve the last failures without changing the training cap or launch
// curve. Different starts test whether the same mechanism can do better.
func TestFeltFinish(t *testing.T) {
	dir, r := launchState(t)
	_, d, _ := fieldInput(t)
	pairs := d.Data.training()
	checkIdentificationSplit(r.Keys, pairs)
	base, seed := loadTrials(dir, "base"), loadTrials(dir, "depth")
	rows := slices.Clone(seed)
	for j, row := range seed {
		rows[j].Tries, rows[j].Scored = 0, 0
		if row.Step.Peak <= 2.75 {
			continue
		}
		k := base[j].X.K
		i := slices.Index(r.Keys, k)
		trials := make([]feltTrial, 6)
		kit.Parallel(len(trials), runtime.GOMAXPROCS(0), func(m int) {
			p := launchPanel(r, k.Held)
			b := p.prepare(slices.Index(p.keys, k))
			defer b.close()
			start := row
			if m%2 != 0 {
				start = base[j]
			}
			trials[m] = b.search(base[j], start, pairs[i], "depth", 2048, uint64(2345000+100*j+m))
			t.Log(k.Key, k.Held, m, trials[m].Step.Peak, trials[m].Cost-base[j].Cost)
		})
		for _, y := range trials {
			tries, scored := rows[j].Tries+y.Tries, rows[j].Scored+y.Scored
			if y.value() < rows[j].value() {
				rows[j] = y
			}
			rows[j].Tries, rows[j].Scored = tries, scored
		}
	}
	path := filepath.Join(dir, "felt-final.json")
	kit.Check(os.WriteFile(path+".tmp", kit.Must(json.Marshal(rows)), 0600))
	kit.Check(os.Rename(path+".tmp", path))
}

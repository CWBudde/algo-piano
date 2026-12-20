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

// Bits 0,1,2 enable the common passive load, independent intrinsic
// losses and the transverse stiffness profile of one hammer.
type unisonPoint struct {
	Strength, Corner, Tilt float64
	Loss                   coupling.WireLoss
	Face                   [3]float64
}

func (u unisonPoint) apply(x feltSetting) feltSetting {
	x.K.Strength, x.K.Corner, x.K.CouplingTilt = u.Strength, u.Corner, u.Tilt
	x.S.Face = u.Face
	return x
}

func unisonStart(x feltSetting) unisonPoint {
	return unisonPoint{Strength: x.K.Strength, Corner: x.K.Corner, Tilt: x.K.CouplingTilt}
}

// The two shape contrasts change which wires yield more readily while
// preserving total stiffness for uniform indentation.
func unisonFace(a, b float64) [3]float64 {
	return [3]float64{1 + a + b, 1 - 2*b, 1 - a + b}
}

type unisonTrial struct {
	Point            unisonPoint
	Cost, Peak, Rise float64
}
type unisonCase struct {
	Held, Mask, Round, Index int
	Trial                    unisonTrial
}
type unisonJob struct {
	Index, Mask, Round, Key int
	Start                   unisonPoint
}

func (j unisonJob) draw(rng *rand.Rand) unisonPoint {
	p := j.Start
	if j.Mask == 0 {
		return p
	}
	if j.Round == 0 {
		if j.Mask&1 != 0 {
			p.Strength = 1.6 * math.Pow(rng.Float64(), 2)
			p.Corner = 180 * math.Pow(3000./180, rng.Float64())
			p.Tilt = 1.2*rng.Float64() - .6
			if j.Index == 0 {
				p.Strength = 0
			}
		}
		if j.Mask&2 != 0 {
			for i := range p.Loss {
				p.Loss[i] = math.Exp2(2*rng.Float64() - 1)
			}
		}
		return p
	}
	scale := .2 / float64(j.Round)
	if j.Mask&1 != 0 {
		p.Strength = kit.Clip(p.Strength+scale*rng.NormFloat64(), 0, 1.6)
		p.Corner = kit.Clip(p.Corner*math.Exp(scale*2*rng.NormFloat64()), 180, 3000)
		p.Tilt = kit.Clip(p.Tilt+scale*rng.NormFloat64(), -.6, .6)
	}
	if j.Mask&2 != 0 {
		for i, v := range p.Loss {
			if v == 0 {
				v = 1
			}
			p.Loss[i] = kit.Clip(v*math.Exp(1.5*scale*rng.NormFloat64()), .5, 2)
		}
	}
	return p
}

func (j unisonJob) run(r fieldState, x feltSetting, pairs []trainingPair, initial unisonTrial) []unisonCase {
	rng := rand.New(rand.NewPCG(uint64(76200+j.Round*1000+j.Index), uint64(x.K.Held)))
	u := j.draw(rng)
	p, n := feltPanel(r, r.Keys[j.Key], u.apply(x))
	b := p.prepareLoss(n, u.Loss)
	defer b.close()
	var rows []unisonCase
	// First evaluate the uniform hammer on every linear system. Include
	// its result in the search with variable compliance as a nested control.
	faces := [][3]float64{{}}
	if u.Face != ([3]float64{}) {
		faces = append(faces, u.Face)
	}
	for l := -2; l <= 2; l++ {
		for m := -2; m <= 2; m++ {
			if l != 0 || m != 0 {
				faces = append(faces, unisonFace(.10*float64(l), .06*float64(m)))
			}
		}
	}
	best := initial.Cost
	if j.Mask == 0 {
		best = 100
	}
	for q, face := range faces {
		u.Face = face
		y := u.apply(x)
		cost := b.train(y, pairs)
		if !(cost >= 0 && cost < 100) {
			panic("missing unison training trace")
		}
		if q != 0 && cost >= best {
			continue
		}
		d := b.combinedStep(y, 2.85)
		if j.Mask == 0 && q == 0 {
			if !(d.Peak <= 2.85) {
				panic("infeasible unison control")
			}
			initial.Rise = d.Range
		}
		if !(d.Peak <= 2.85 && math.Abs(d.Range-initial.Rise) <= 1.5) {
			continue
		}
		mask := j.Mask
		if q != 0 {
			mask += 4
		}
		rows = append(rows, unisonCase{x.K.Held, mask, j.Round, j.Index, unisonTrial{u, cost, d.Peak, d.Range}})
		if cost < best {
			best = cost
		}
	}
	return rows
}

func unisonReference(t *testing.T) (string, fieldState, []feltSetting, []int) {
	dir, r := launchState(t)
	x := combinedContacts(dir, r)
	s := combinedBanks(dir, r, "combined", false)
	var idx []int
	for _, v := range grandGrid {
		i := slices.IndexFunc(r.Keys, func(k calibration) bool { return k.Key == 84 && k.Held == v })
		if i < 0 || x[i].K.Count != 3 || x[i].S.Face != ([3]float64{}) {
			t.Fatal("C6 reference")
		}
		idx = append(idx, i)
	}
	return dir, s, x, idx
}

func unisonBest(rows []unisonCase, held, mask int) unisonCase {
	best := unisonCase{Trial: unisonTrial{Cost: 100}}
	for _, r := range rows {
		if r.Held == held && r.Mask & ^mask == 0 && r.Trial.Cost < best.Trial.Cost {
			best = r
		}
	}
	if best.Trial.Cost == 100 {
		panic("missing feasible baseline")
	}
	return best
}

func TestUnisonFit(t *testing.T) {
	dir, r, x, idx := unisonReference(t)
	_, d, _ := fieldInput(t)
	pairs := d.Data.training()
	checkIdentificationSplit(r.Keys, pairs)
	var rows []unisonCase
	for rnd, count := range []int{1, 48, 24, 24} {
		var jobs []unisonJob
		for _, i := range idx {
			for mask := 0; mask <= 3; mask++ {
				if (mask == 0) != (rnd == 0) {
					continue
				}
				for l := range count {
					u := unisonStart(x[i])
					if rnd > 1 {
						m := mask
						if l%2 != 0 {
							m += 4
						}
						u = unisonBest(rows, x[i].K.Held, m).Trial.Point
					}
					jobs = append(jobs, unisonJob{l, mask, rnd - 1, i, u})
				}
			}
		}
		results := make([][]unisonCase, len(jobs))
		kit.Parallel(len(jobs), runtime.GOMAXPROCS(0), func(j int) {
			job := jobs[j]
			i := job.Key
			var ref unisonTrial
			if rnd > 0 {
				ref = unisonBest(rows, x[i].K.Held, 0).Trial
			}
			results[j] = job.run(r, x[i], pairs[i], ref)
			if j%24 == 0 {
				t.Log("completed", rnd, j, len(jobs))
			}
		})
		for _, batch := range results {
			rows = append(rows, batch...)
		}
		for _, i := range idx {
			c := unisonBest(rows, x[i].K.Held, 7)
			t.Log("round", rnd, "held", c.Held, "cost", c.Trial.Cost, "step", c.Trial.Peak)
		}
		path := filepath.Join(dir, fmt.Sprintf("unison-%d.json", rnd))
		kit.Check(os.WriteFile(path, kit.Must(json.Marshal(rows)), 0600))
	}
}

func readUnison(dir string, round int) []unisonCase {
	var rows []unisonCase
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(dir, fmt.Sprintf("unison-%d.json", round)))), &rows))
	return rows
}

// Resolve narrow feasible intervals between coarse hammer profiles.
// Keep the best six distinct linear systems per family, including
// the uniform control when it is the better starting point.
func TestUnisonPolish(t *testing.T) {
	dir, r, x, idx := unisonReference(t)
	_, d, _ := fieldInput(t)
	pairs := d.Data.training()
	checkIdentificationSplit(r.Keys, pairs)
	rows := readUnison(dir, 3)
	var jobs []unisonCase
	for _, i := range idx {
		for mask := 0; mask <= 3; mask++ {
			var seeds []unisonCase
			for _, c := range rows {
				if c.Held == x[i].K.Held && c.Mask&3 == mask {
					seeds = append(seeds, c)
				}
			}
			slices.SortStableFunc(seeds, func(a, b unisonCase) int { return cmp.Compare(a.Trial.Cost, b.Trial.Cost) })
			used := map[unisonPoint]bool{}
			for _, c := range seeds {
				key := c.Trial.Point
				key.Face = [3]float64{}
				if used[key] {
					continue
				}
				used[key] = true
				jobs = append(jobs, c)
				if len(used) == 6 {
					break
				}
			}
		}
	}
	results := make([][]unisonCase, len(jobs))
	kit.Parallel(len(jobs), runtime.GOMAXPROCS(0), func(j int) {
		seed := jobs[j]
		i := idx[slices.Index(grandGrid, seed.Held)]
		ref := unisonBest(rows, seed.Held, 0).Trial
		u := seed.Trial.Point
		p, n := feltPanel(r, r.Keys[i], u.apply(x[i]))
		b := p.prepareLoss(n, u.Loss)
		defer b.close()
		best := seed.Trial
		for step := range 5 {
			f := best.Point.Face
			a0, b0 := 0., 0.
			if f != ([3]float64{}) {
				a0, b0 = (f[0]-f[2])/2, (1-f[1])/2
			}
			scale := math.Exp2(-float64(step + 1))
			for l := -2; l <= 2; l++ {
				for m := -2; m <= 2; m++ {
					if l == 0 && m == 0 {
						continue
					}
					a := kit.Clip(a0+float64(l)*scale*.1, -.2, .2)
					h := kit.Clip(b0+float64(m)*scale*.06, -.12, .12)
					u.Face = unisonFace(a, h)
					if u.Face == best.Point.Face {
						continue
					}
					y := u.apply(x[i])
					cost := b.train(y, pairs[i])
					if cost >= best.Cost {
						continue
					}
					check := b.combinedStep(y, 2.85)
					if check.Peak > 2.85 || math.Abs(check.Range-ref.Rise) > 1.5 {
						continue
					}
					best = unisonTrial{u, cost, check.Peak, check.Range}
					results[j] = append(results[j], unisonCase{seed.Held, seed.Mask | 4, 3 + step, j, best})
				}
			}
		}
	})
	for _, a := range results {
		rows = append(rows, a...)
	}
	for _, v := range grandGrid {
		for mask := range 8 {
			z := unisonBest(rows, v, mask)
			t.Log(v, mask, z.Mask, z.Trial.Cost, z.Trial.Peak)
		}
	}
	kit.Check(os.WriteFile(filepath.Join(dir, "unison-4.json"), kit.Must(json.Marshal(rows)), 0600))
}

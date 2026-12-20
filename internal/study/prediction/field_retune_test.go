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
	"time"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/coupling"
)

// A moving endpoint shifts the common string resonance. Estimate the
// opposite shift from the real part of the uncoupled board compliance.
// This is a first-order hypothesis, never a measurement of the recording.
func compensation(k calibration, modes []coupling.Mode, shape []float64) float64 {
	var sum float64
	for j, m := range modes {
		d := math.Pow(m.Hz/k.Hz, 2) - 1
		loss := m.Loss / (math.Pi * k.Hz)
		sum += shape[j] * shape[j] * d / (m.Mass * (d*d + loss*loss))
	}
	groupMass := .012 * math.Pow(260/k.Hz, .65)
	return kit.Clip(1200/math.Ln2*groupMass/(math.Pi*math.Pi)*sum, -12, 12)
}

func fundamentalShift(k calibration, cents float64) calibration {
	ratio := math.Exp2(cents / 1200)
	tension := ratio*ratio*(1+k.B) - k.B
	k.B /= tension
	k.Hz *= ratio
	return k
}

func TestFundamentalShift(t *testing.T) {
	k := calibration{Hz: 440, B: .003}
	for _, f := range []float64{220, 440, 880} {
		x := compensation(k, []coupling.Mode{{Hz: f, Mass: 2, Loss: 10}}, []float64{.7})
		if math.Abs(x) > 12 || x*(f-k.Hz) < 0 || (x == 0) != (f == k.Hz) {
			t.Fatal(f, x)
		}
		p := fundamentalShift(k, x)
		if math.Abs(p.B*p.Hz*p.Hz/(1+p.B)-k.B*k.Hz*k.Hz/(1+k.B)) > 1e-10 {
			t.Fatal("bending term changed")
		}
	}
}

// Use the full nonlinear hammer, loaded moving support and source unison
// during search. Freeze the radiation field. Test the complete set of
// receivers only after collecting every key in the same velocity fold.
func loadedCost(k calibration, b bridgeBody, train []trainingPair, mass float64) float64 {
	var cost float64
	var modes []coupling.Mode
	if mass > 0 {
		modes = coupling.Pilot(mass)
	}
	for _, x := range train {
		if x.velocity == k.Held {
			panic("held dynamic in loaded fit")
		}
		_, h, f, a := coupling.StrikeLoaded([]calibration{k}, 0, x.velocity, modes, [][]float64{bodyShape(k.Key, len(modes))}, 0)
		if !(a.MaxResidual < 1e-10 && a.FeltStored == 0) {
			panic("invalid work balance")
		}
		if b.Impact != nil {
			b.Impact.apply(k, x.velocity, h, f)
		}
		y := b.mix(k, f, h)
		cost += .5 * (actionLoss{}).score(actionTake{trainingPair: x}, y)
	}
	if !(cost >= 0 && cost < math.Inf(1)) {
		panic("invalid moving loss")
	}
	return cost
}

type bodyCalibration struct {
	Input, Parent, Stage string
	Mass                 float64
	Steps                int
	Keys                 []calibration
	Costs                []float64
}

// The bounds stay anchored to the original note when tension changes.
func nominalMass(x, seed calibration) calibration {
	if x.Mass != 0 {
		m := .008 * math.Pow(260/seed.Hz, .15)
		x.Mass = kit.Clip(x.Mass, .8*m, 1.25*m)
	}
	return x
}

func fitLoaded(t *testing.T, dir string, base fieldState, train [][]trainingPair, mass float64, stage string, steps int) fieldState {
	t.Helper()
	checkIdentificationSplit(base.Keys, train)
	start := time.Now()
	path := filepath.Join(dir, "tension-"+stage+".json")
	file, err := os.ReadFile(path)
	k := bodyCalibration{base.Input, campaignHash(base), stage, mass, steps, slices.Clone(base.Keys), make([]float64, len(base.Keys))}
	if err == nil {
		var saved bodyCalibration
		kit.Check(json.Unmarshal(file, &saved))
		if saved.Parent != k.Parent || saved.Input != k.Input || saved.Steps != steps || saved.Stage != stage || saved.Mass != mass || len(saved.Keys) != 72 || len(saved.Costs) != 72 {
			t.Fatal("stale moving fit")
		}
		if !kit.Finite(saved.Costs) {
			t.Fatal("invalid moving costs")
		}
		kit.Parallel(len(saved.Keys), runtime.GOMAXPROCS(0), func(i int) {
			if saved.Costs[i] != loadedCost(saved.Keys[i], base.Bodies[i], train[i], mass) {
				panic("moving training drift")
			}
		})
		k = saved
	} else {
		if !os.IsNotExist(err) {
			t.Fatal(err)
		}
		kit.Parallel(len(k.Keys), runtime.GOMAXPROCS(0), func(i int) {
			rng := rand.New(rand.NewPCG(uint64(i), 11863))
			seed := base.Keys[i]
			best := seed
			cost := func(x calibration) float64 { return loadedCost(x, base.Bodies[i], train[i], mass) }
			score := cost(seed)
			// Grid over possible detuning of the unloaded fundamental, followed
			// by a bounded search of the mechanics including smaller tune changes.
			for n := range steps {
				var x calibration
				switch {
				case n < 8:
					x = fundamentalShift(seed, []float64{-2, 2, -5, 5, -10, 10, -.75, .75}[n])
				case n%6 == 2:
					offset := 1200 * math.Log2(best.Hz/seed.Hz)
					next := kit.Clip(offset+(2*rng.Float64()-1)*2, -12, 12)
					x = fundamentalShift(best, next-offset)
				default:
					x = bridgeMutate(best, rng, "locked", math.Exp2(-3*float64(n-8)/float64(steps-8)))
				}
				x = nominalMass(x, seed)
				if v := cost(x); v < score {
					best, score = x, v
				}
			}
			k.Keys[i], k.Costs[i] = best, score
		})

	}
	for j, x := range k.Keys {
		seed := base.Keys[j]
		if x.Count != seed.Count || math.Abs(1200*math.Log2(x.Hz/seed.Hz)) > 12+1e-8 || math.Abs(x.B*x.Hz*x.Hz/(1+x.B)-seed.B*seed.Hz*seed.Hz/(1+seed.B)) > 1e-8 {
			t.Fatal("moving fit drift")
		}
		x.Hz, x.B = seed.Hz, seed.B
		if !multiBounds(x, seed) {
			t.Fatal("moving bounds", j, x)
		}
	}
	if err != nil {
		kit.Check(os.WriteFile(path+".tmp", kit.Must(json.Marshal(k)), 0600))
		kit.Check(os.Rename(path+".tmp", path))
	}
	t.Log("moving fit", stage, steps, kit.Mean(k.Costs), time.Since(start))
	r := base.fork()
	r.Keys = k.Keys
	return r
}

func TestFieldRetune(t *testing.T) {
	dir, d, _ := fieldInput(t)
	parent := loadField(dir, "loop-02-board")
	for j, mass := range []float64{10.24, 2.56} {
		tag := fmt.Sprintf("moving-%d", j)
		// Direct comparison before and after the analytic estimate.
		seed := parent.fork()
		modes := coupling.Pilot(mass)
		for i, k := range seed.Keys {
			seed.Keys[i] = fundamentalShift(k, compensation(k, modes, bodyShape(k.Key, len(modes))))
		}
		measureBodies(t, dir, d, parent, []bodyTrial{{tag + "-start", mass, 0, true, true}})
		measureBodies(t, dir, d, seed, []bodyTrial{{tag + "-physical", mass, 0, true, true}})
		for _, steps := range []int{8, 48} {
			name := fmt.Sprintf("%s-%02d", tag, steps)
			r := fitLoaded(t, dir, parent, d.Data.training(), mass, name, steps)
			test := []bodyTrial{{name, mass, 0, true, true}}
			if steps == 48 {
				test = append(test, bodyTrial{name + "-muted", mass, 120, false, true}, bodyTrial{name + "-free", mass, 0, false, true})
			}
			measureBodies(t, dir, d, r, test)
		}
	}
}

// Distinguish the effect of the moving support from that of the extra
// tuning budget. Keep the same search stream and contact integrator.
func TestFieldMatched(t *testing.T) {
	dir, d, _ := fieldInput(t)
	parent := loadField(dir, "loop-02-board")
	for j, mass := range []float64{0, 40.96} {
		tag := []string{"matched-rigid", "matched-stiff"}[j]
		measureBodies(t, dir, d, parent, []bodyTrial{{tag + "-start", mass, 0, true, true}})
		r := fitLoaded(t, dir, parent, d.Data.training(), mass, tag, 48)
		trials := []bodyTrial{{tag + "-48", mass, 0, true, true}}
		if mass > 0 {
			trials = append(trials, bodyTrial{tag + "-muted", mass, 120, false, true}, bodyTrial{tag + "-free", mass, 0, false, true})
		}
		measureBodies(t, dir, d, r, trials)
	}
}

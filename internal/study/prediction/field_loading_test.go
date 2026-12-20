package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/coupling"
	"github.com/cwbudde/algo-piano/internal/study/prediction/radiation"
)

type bodyTrial struct {
	name       string
	mass, loss float64
	solo       bool
	loaded     bool
}

var bodyTrials = []bodyTrial{
	{"rigid", 0, 0, true, false},
	{"isolated", 2.56, 0, true, false},
	{"free", 2.56, 0, false, false},
	{"muted", 2.56, 120, false, false},
	{"light", .64, 120, false, false},
	{"heavy", 10.24, 120, false, false},
}

func bodyShape(key, n int) []float64 {
	x := .1 + .8*float64(key-25)/76
	s := make([]float64, n)
	for j := range s {
		s[j] = math.Sin(math.Pi * x * float64(j+1))
	}
	return s
}

type bodyTrace struct {
	modes         [][]float64
	force, impact []float64
	audit         coupling.Audit
}

func (c bodyTrial) motion(keys []calibration, i, v int, b bridgeBody) bodyTrace {
	k := keys[i]
	var modes []coupling.Mode
	if c.mass > 0 {
		modes = coupling.Pilot(c.mass)
	}
	if c.solo {
		keys = keys[i : i+1]
		i = 0
	}
	shape := make([][]float64, len(keys))
	for j, x := range keys {
		if x.Held != k.Held {
			panic("mixed velocity folds")
		}
		shape[j] = bodyShape(x.Key, len(modes))
	}
	solve := coupling.Strike
	if c.loaded {
		solve = coupling.StrikeLoaded
	}
	body, h, f, a := solve(keys, i, v, modes, shape, c.loss)
	if !(a.MaxResidual < 1e-10 && a.Input > 0 && a.Work > 0 && a.FeltStored == 0 && a.Lost >= 0 && a.FeltLoss >= 0) {
		panic(fmt.Sprintf("energy failure %+v", a))
	}
	if b.Impact != nil {
		b.Impact.apply(k, v, h, f)
	}
	trace := bodyTrace{force: f, impact: h, audit: a}
	// Use a fixed velocity-to-output scale proportional to the assumed
	// mass, allowing the same order of gain over the modal mass sweep.
	for _, y := range body {
		trace.modes = append(trace.modes, kit.Scaled(y, 1000*c.mass))
	}
	return trace
}

func (x bodyTrace) mix(k calibration, b bridgeBody) radiation.Strike {
	return radiation.Strike{Base: b.mix(k, x.force, x.impact), Modes: x.modes}
}

func (c bodyTrial) strike(keys []calibration, i, v int, b bridgeBody) (radiation.Strike, coupling.Audit) {
	x := c.motion(keys, i, v, b)
	return x.mix(keys[i], b), x.audit
}

func bodyPrediction(s radiation.Strike, g []float64) []float64 {
	y := slices.Clone(s.Base)
	for j, a := range g {
		for i, x := range s.Modes[j] {
			y[i] += a * x
		}
	}
	return y
}

func TestBodyControl(t *testing.T) {
	k := calibration{Key: 84, Held: 32, Count: 3, Cents: .6, Hz: 1048, B: .0004, Stiffness: 4e9, Position: .11, Low: 55, High: 6000, Decay: 1, Base: 1}
	c := bodyTrials[1]
	b := bridgeBody{Reaction: true}
	a, u := c.strike([]calibration{k}, 0, 32, b)
	c.solo = false
	x, v := c.strike([]calibration{k}, 0, 32, b)
	if !slices.Equal(a.Base, x.Base) || u != v || !slices.Equal(bodyPrediction(a, make([]float64, 8)), a.Base) {
		t.Fatal("unloaded body mismatch")
	}
}

// This is one new physical solver. It has no paired DWG predictions
// and is never eligible for the two-solver campaign promotion.
func TestFieldLoading(t *testing.T) {
	dir, d, _ := fieldInput(t)
	measureBodies(t, dir, d, loadField(dir, "split-08"), bodyTrials)
}

func TestFieldDamping(t *testing.T) {
	dir, d, _ := fieldInput(t)
	var tests []bodyTrial
	for _, c := range bodyTrials {
		if c.name == "light" {
			continue
		}
		c.name = "port-" + c.name
		c.loaded = true
		tests = append(tests, c)
	}
	tests = append(tests, bodyTrial{"port-stiff", 40.96, 120, false, true})
	measureBodies(t, dir, d, loadField(dir, "split-08"), tests)
}

func measureBodies(t *testing.T, dir string, d actionInput, parent fieldState, trials []bodyTrial) {
	bodyStudy(t, dir, d, parent, trials, false)
}

func bodyStudy(t *testing.T, dir string, d actionInput, seed fieldState, trials []bodyTrial, adapt bool) {

	train := d.Data.training()
	checkIdentificationSplit(seed.Keys, train)
	for _, c := range trials {
		parent := seed.fork()
		start := time.Now()
		var out strings.Builder
		fmt.Fprintln(&out, "Body,Readout,Key,Held,Score,Mono,Power,Attack,Sustain,Cents,Decay,Input,Work,Stored,Lost,Rebound,FeltLoss,Residual,MaxTrainingResidual")
		by := map[string][]observation{}
		for l, held := range grandGrid {
			var idx []int
			var keys []calibration
			for i, k := range parent.Keys {
				if k.Held == held {
					idx = append(idx, i)
					keys = append(keys, k)
				}
			}
			if len(keys) != 24 {
				t.Fatal("incomplete body")
			}
			strikes := make([]radiation.Strike, 48)
			checks := make([]coupling.Audit, 48)
			if c.mass > 0 || adapt {
				traces := make([]bodyTrace, 48)
				kit.Parallel(48, runtime.GOMAXPROCS(0), func(j int) {
					i := idx[j/2]
					x := train[i][j%2]
					if x.velocity == held {
						panic("held dynamic in body fit")
					}
					traces[j] = c.motion(keys, j/2, x.velocity, parent.Bodies[i])
					checks[j] = traces[j].audit
				})
				if adapt {
					parent.adaptRadiation(l, idx, traces, train)
				}
				kit.Parallel(48, runtime.GOMAXPROCS(0), func(j int) {
					i := idx[j/2]
					x := train[i][j%2]
					s := traces[j].mix(keys[j/2], parent.Bodies[i])
					s.Mono, s.Power = x.ref.mono, x.ref.power
					strikes[j] = s
				})
			}
			var gains []float64
			var maxTrain float64
			if c.mass > 0 {
				gains = radiation.Fit(strikes, make([]float64, 8), 3, .00002, 80)
			}
			for _, a := range checks {
				maxTrain = max(maxTrain, a.MaxResidual)
			}
			test := make([]radiation.Strike, 24)
			audit := make([]coupling.Audit, 24)
			kit.Parallel(24, runtime.GOMAXPROCS(0), func(j int) { test[j], audit[j] = c.strike(keys, j, held, parent.Bodies[idx[j]]) })
			for j, k := range keys {
				i := idx[j]
				ref := d.Data.Targets[k.Key][l]
				a := audit[j]
				for _, path := range []string{"support", "velocity"} {
					y := test[j].Base
					if path == "velocity" {
						if c.mass == 0 {
							continue
						}
						y = bodyPrediction(test[j], gains)
					}
					spectra := decaySpectra(y)
					m, att, sus := distance(ref.Mono, spectra)
					p, _, _ := distance(ref.Power, spectra)
					r := observation{Key: k.Key, Held: held, Solver: "coupled", Score: .5 * (m + p), Mono: m, Power: p, Attack: att, Sustain: sus, Cents: math.Abs(campaignPitch(y, k.Key) - d.Held[i].Pitch), Decay: math.Abs(campaignDecay(y) - d.Held[i].Decay), Excess: a.MaxResidual}
					by[path] = append(by[path], r)
					fmt.Fprintf(&out, "%s,%s,%d,%d", c.name, path, k.Key, held)
					vals := []float64{r.Score, m, p, att, sus, r.Cents, r.Decay, a.Input, a.Work, a.Stored, a.Lost, a.Rebound, a.FeltLoss, a.MaxResidual, maxTrain}
					if !kit.Finite(vals) {
						t.Fatal("nonfinite body")
					}
					for _, v := range vals {
						fmt.Fprintf(&out, ",%.17g", v)
					}
					fmt.Fprintln(&out)
				}
			}
		}
		file := filepath.Join(dir, "body-"+c.name+".csv")
		kit.Check(os.WriteFile(file+".tmp", []byte(out.String()), 0600))
		kit.Check(os.Rename(file+".tmp", file))
		for _, path := range []string{"support", "velocity"} {
			if len(by[path]) > 0 {
				t.Log(c.name, path, summarize(by[path]), time.Since(start))
			}
		}
	}
}

// Refit the entire acoustic response with the nonlinear moving system
// connected for both training strikes. Keep its input mechanics fixed.
func (r *fieldState) adaptRadiation(l int, idx []int, traces []bodyTrace, train [][]trainingPair) {
	shapes := make([][]float64, len(traces))
	for j := range shapes {
		shapes[j] = fieldShape(r.Keys[idx[j/2]].Key, "arc", 12)
	}
	strike := func(j int) radiation.Strike {
		i := idx[j/2]
		k := r.Keys[i]
		x := train[i][j%2]
		trace := traces[j]
		s := radiation.Strike{Base: k.Radiate(trace.force), Mono: x.ref.mono, Power: x.ref.power}
		for _, p := range r.Bodies[i].Poles {
			s.Modes = append(s.Modes, p.response(k, trace.force, trace.impact))
		}
		return s
	}
	w := radiation.FitField(shapes, strike, r.Nodes[l], 3, .00002, 64)
	r.Nodes = slices.Clone(r.Nodes)
	r.Nodes[l] = w
	for j, i := range idx {
		r.Bodies[i].Gains = radiation.FieldMix(shapes[j*2], w)
	}
	if !r.coherent("arc", 12) {
		panic("inconsistent radiation")
	}
}

func TestFieldRadiation(t *testing.T) {
	dir, d, _ := fieldInput(t)
	parent := loadField(dir, "loop-02-board")
	for _, spec := range []struct {
		name, stage string
		mass        float64
	}{
		{"rigid", "matched-rigid", 0}, {"medium", "moving-0-48", 10.24}, {"light", "moving-1-48", 2.56}, {"stiff", "matched-stiff", 40.96},
	} {
		r := fitLoaded(t, dir, parent, d.Data.training(), spec.mass, spec.stage, 48)
		c := bodyTrial{"refit-" + spec.name, spec.mass, 120, spec.mass == 0, true}
		bodyStudy(t, dir, d, r, []bodyTrial{c}, true)
	}
}

package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/coupling"
)

type panelCalibration struct {
	Parent        string
	State         fieldState
	Before, After []observation
	Old, Train    []float64
	Work          []coupling.Audit
	MaxWork       float64
}

// Strike all three velocities with identical mechanics and damping state.
// Only the two training traces reach the acoustic solver. Compare scores
// at identical motions before and after the spatial radiation adjustment.
func (b mobilityBoard) panel(t *testing.T, dir, name string, d actionInput, parent fieldState, loss float64, adapt bool) panelCalibration {
	t.Helper()
	train := d.Data.training()
	checkIdentificationSplit(parent.Keys, train)
	hash := campaignHash([]any{"connected-1", parent, b, loss, adapt})
	path := filepath.Join(dir, "panel-"+name+".json")
	start := time.Now()
	p := panelCalibration{Parent: hash, State: parent.fork(), Before: make([]observation, 72), After: make([]observation, 72), Old: make([]float64, 72), Train: make([]float64, 72), Work: make([]coupling.Audit, 72)}
	type record struct {
		Panel  panelCalibration
		Digest string
	}
	var archived record
	file, err := os.ReadFile(path)
	if err == nil {
		kit.Check(json.Unmarshal(file, &archived))
		if archived.Panel.Parent != hash || archived.Digest != campaignHash(archived.Panel) {
			t.Fatal("stale panel", name)
		}
		p.State = archived.Panel.State
	} else if !os.IsNotExist(err) || os.Getenv("MOBILITY_REPLAY") == "1" {
		t.Fatal(err)
	}
	if err != nil || os.Getenv("MOBILITY_REPLAY") == "1" {
		for l, held := range grandGrid {
			var keys []calibration
			var idx []int
			for i, k := range parent.Keys {
				if k.Held == held {
					idx = append(idx, i)
					keys = append(keys, k)
				}
			}
			if len(idx) != 24 {
				t.Fatal("incomplete panel")
			}
			traces := make([]bodyTrace, 72)
			kit.Parallel(72, runtime.GOMAXPROCS(0), func(j int) {
				n := j % 24
				i := idx[n]
				v := held
				if j < 48 {
					v = train[i][j/24].velocity
					if v == held {
						panic("training split")
					}
				}
				tr := b.motion(keys, n, v, loss, parent.Bodies[i])
				if j < 48 {
					traces[n*2+j/24] = tr
				} else {
					traces[j] = tr
				}
			})
			for _, tr := range traces {
				p.MaxWork = max(p.MaxWork, tr.audit.MaxResidual)
			}
			if err != nil && adapt {
				p.State.adaptRadiation(l, idx, traces[:48], train)
			}
			kit.Parallel(len(keys), runtime.GOMAXPROCS(0), func(j int) {
				k, i := keys[j], idx[j]
				tr := traces[j+48]
				p.Work[i] = tr.audit
				for m, bank := range []bridgeBody{parent.Bodies[i], p.State.Bodies[i]} {
					var cost float64
					for q, x := range train[i] {
						z := traces[2*j+q]
						cost += .5 * (actionLoss{}).score(actionTake{trainingPair: x}, bank.mix(k, z.force, z.impact))
					}
					y := bank.mix(k, tr.force, tr.impact)
					ref := d.Data.Targets[k.Key][l]
					spectra := decaySpectra(y)
					mono, a, s := distance(ref.Mono, spectra)
					power, _, _ := distance(ref.Power, spectra)
					row := observation{Key: k.Key, Held: k.Held, Solver: "panel", Score: .5 * (mono + power), Mono: mono, Power: power, Attack: a, Sustain: s, Cents: math.Abs(campaignPitch(y, k.Key) - d.Held[i].Pitch), Decay: math.Abs(campaignDecay(y) - d.Held[i].Decay), Excess: tr.audit.MaxResidual}
					if m == 0 {
						p.Old[i], p.Before[i] = cost, row
					} else {
						p.Train[i], p.After[i] = cost, row
					}
				}
			})
		}
		if err == nil && campaignHash(p) != archived.Digest {
			t.Fatal("connected replay drift", name)
		}
	} else {
		p = archived.Panel
	}
	if !p.State.coherent("arc", 12) || !slices.Equal(p.State.Keys, parent.Keys) || !kit.Finite(p.Train) || !kit.Finite(p.Old) || len(p.After) != 72 || len(p.Before) != 72 || !(p.MaxWork < 1e-10) {
		t.Fatal("panel verification", name)
	}
	if err != nil {
		kit.Check(os.WriteFile(path+".tmp", kit.Must(json.Marshal(record{p, campaignHash(p)})), 0600))
		kit.Check(os.Rename(path+".tmp", path))
	}
	t.Log(name, kit.Mean(p.Old), kit.Mean(p.Train), summarize(p.Before).Score, summarize(p.After), p.MaxWork, time.Since(start))
	return p
}

func (b mobilityBoard) trained(t *testing.T, dir string, d actionInput, stages []mobilityStage) fieldState {
	seed := loadField(dir, "loop-07-strike")
	r := seed
	train := d.Data.training()
	for j, s := range stages {
		name := fmt.Sprintf("%s-%02d", b.Name, j)
		r = b.fit(t, dir, name, seed, r, train, s, j).State
	}
	return r
}

// Once the acoustic field is updated, repeat mechanical optimization.
// Use a fixed schedule. Each fold chooses its own training incumbent
// so a target present in another fold cannot influence this path.
func (b mobilityBoard) refine(t *testing.T, dir string, d actionInput, r fieldState, rounds int, noLoad bool) fieldState {
	seed := loadField(dir, "loop-07-strike")
	train := d.Data.training()
	p := b.panel(t, dir, b.Name+"-00", d, r, 120, true)
	p.State.Nodes = slices.Clone(p.State.Nodes)

	for n := 1; n <= rounds; n++ {
		arm := []string{"locked", "ring", "strike", "locked"}[(n-1)%4]
		name := fmt.Sprintf("%s-loop-%02d", b.Name, n)
		fit := b.fit(t, dir, name, seed, p.State, train, mobilityStage{128, 1, arm, noLoad}, n+2)
		b.check(t, dir, name, d, fit)
		q := b.panel(t, dir, name, d, fit.State, 120, true)
		for l, v := range grandGrid {
			if betterFold(p, q, v) {
				p.State.Nodes[l] = q.State.Nodes[l]
				for i, k := range q.State.Keys {
					if k.Held == v {
						p.State.Keys[i], p.State.Bodies[i], p.Train[i] = k, q.State.Bodies[i], q.Train[i]
					}
				}
				t.Log("advance", n, v)
			}
		}
		if !p.State.coherent("arc", 12) {
			t.Fatal("mixed refinement")
		}
	}
	return p.State
}

func betterFold(p, q panelCalibration, held int) bool {
	var a, b float64
	count := 0
	for i, k := range p.State.Keys {
		if k.Held == held {
			if q.State.Keys[i].Key != k.Key || q.State.Keys[i].Held != held {
				panic("unpaired calibration")
			}
			a += p.Train[i]
			b += q.Train[i]
			count++
		}
	}
	if count != 24 {
		panic("partial fold")
	}
	return b < a
}

func TestRefineIsolation(t *testing.T) {
	var p, q panelCalibration
	for _, v := range grandGrid {
		for _, k := range slices.Concat(campaignPanels...) {
			p.State.Keys = append(p.State.Keys, calibration{Held: v, Key: k})
			p.Train = append(p.Train, 1)
			if v == 80 {
				q.Train = append(q.Train, 1.1)
			} else {
				q.Train = append(q.Train, .1)
			}
		}
	}
	q.State.Keys = p.State.Keys
	if betterFold(p, q, 80) || !betterFold(p, q, 32) || !betterFold(p, q, 127) {
		t.Fatal("cross-fold selection")
	}
}

func TestMobilityConnected(t *testing.T) {
	dir, d, _ := fieldInput(t)
	plate := mobilityPlates[0].board()
	fixed := pilotBoard(0)
	for _, b := range []mobilityBoard{fixed, pilotBoard(40.96), plate, gaugeBoard(fixed), gaugeBoard(plate)} {
		t.Run(b.Name, func(t *testing.T) {
			r := b.trained(t, dir, d, longSchedule())
			b.panel(t, dir, b.Name+"-00", d, r, 120, true)
		})
	}
}

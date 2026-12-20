package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/coupling"
)

func TestPanelPrefix(t *testing.T) {
	b := pilotBoard(40.96)
	keys := []calibration{{Key: 60, Count: 3, Hz: 262, B: .0003, Base: 1, Position: .12, Stiffness: 16e9, Hammer: 4, RateLoss: .5}, {Key: 88, Count: 3, Hz: 1318, B: .002, Position: .14, Base: 2, Stiffness: 8e9, Strength: .7, Cents: .6}}
	shape := [][]float64{b.Shapes[60], b.Shapes[88]}
	mass := []float64{coupling.ScaleMass(60), coupling.ScaleMass(88)}
	h, z, _ := coupling.StrikeMass(keys, 1, 80, b.Modes, shape, 120, mass)
	a, r, w := coupling.AttackPanel(keys, 1, 80, b.Modes, shape, 120, mass)
	if !slices.Equal(a, h[:4800]) || !slices.Equal(r, z[:4800]) || !(w.MaxResidual < 1e-10) {
		t.Fatal("connected attack drift")
	}
}

// Raw pressure proxy and force response are kept separate. An abrupt
// change in one harmonic need not dominate the summed observation.
func (b mobilityBoard) keyboard(t *testing.T, dir, name string, r fieldState) {
	if b.Name != "wire-plate" || !r.coherent("arc", 12) {
		t.Fatal("grid")
	}
	var out strings.Builder
	fmt.Fprintln(&out, "Trial,Key,Held,Speed,Input,Reaction,Fundamental,Wide,Residual")
	for _, held := range grandGrid {
		var keys []calibration
		var banks []bridgeBody
		var shape [][]float64
		var masses []float64
		for i, k := range r.Keys {
			if k.Held != held {
				continue
			}
			keys = append(keys, k)
			banks = append(banks, r.Bodies[i])
			shape = append(shape, b.Shapes[k.Key])
			masses = append(masses, coupling.ScaleMass(k.Key))
		}
		if len(keys) != 24 {
			t.Fatal("incomplete panel")
		}
		rows := make([]string, 127*24)
		kit.Parallel(len(rows), runtime.GOMAXPROCS(0), func(j int) {
			n, v := j/127, 1+j%127
			k, bank := keys[n], banks[n]
			h, z, a := coupling.AttackPanel(keys, n, v, b.Modes, shape, 120, masses)
			if !(a.MaxResidual < 1e-10 && a.Input > 0 && a.FeltStored == 0) {
				panic("connected attack audit")
			}
			bank.Impact.apply(k, v, h, z)
			y := bank.mix(k, z, h)
			rows[j] = fmt.Sprintf("%s,%d,%d,%d,%.12g,%.12g,%.12g,%.12g,%.12g\n", name, k.Key, held, v, a.Input, reactionH1(k, z, a.Input), reactionH1(k, y, 1), kit.DB20(kit.RMS(y)), a.MaxResidual)
		})
		out.WriteString(strings.Join(rows, ""))
		t.Log(name, held)
	}
	path := filepath.Join(dir, "keyboard-"+name+".csv")
	kit.Check(os.WriteFile(path+".tmp", []byte(out.String()), 0600))
	kit.Check(os.Rename(path+".tmp", path))
}

func TestMobilityKeyboard(t *testing.T) {
	dir, d, _ := fieldInput(t)
	b := namedSupport(t, dir, "wire-plate")
	r := b.trained(t, dir, d, longSchedule())
	t.Run("start", func(t *testing.T) {
		p := b.panel(t, dir, b.Name+"-00", d, r, 120, true)
		b.keyboard(t, dir, "start", p.State)
		fit := b.repaired(t, dir, d, loadField(dir, "loop-07-strike"), false)
		state := p.State.fork()
		state.Keys = fit.State.Keys
		b.panel(t, dir, "transferred-00", d, state, 120, false)
		b.keyboard(t, dir, "transfer", state)
	})
	t.Run("long", func(t *testing.T) {
		state := b.refine(t, dir, d, r, 4, false)
		b.keyboard(t, dir, "long", state)
	})
}

// Apply the two effective interventions to the independently selected
// 960-proposal state. Keep its radiation fixed throughout. Only the
// unison objective enforces the training cap. Check transfer separately.
func TestMobilityBalance(t *testing.T) { balancePanel(t, false) }

// A rising launch energy can make even a passing shape step exceed
// 3 dB at the output. Screen both raw and normalized reaction.
func TestMobilityLevel(t *testing.T) { balancePanel(t, true) }

func balancePanel(t *testing.T, raw bool) {
	dir, d, _ := fieldInput(t)
	b := namedSupport(t, dir, "wire-plate")
	r := b.trained(t, dir, d, longSchedule())
	state := b.refine(t, dir, d, r, 4, false)
	seed := loadField(dir, "loop-07-strike")
	train := d.Data.training()
	var capScore []float64
	stages := []mobilityStage{{0, 1, "locked", false}, {192, 3, "repair", false}, {320, 12, "valley", false}}
	sweep := "balance"
	if raw {
		stages = append(stages, mobilityStage{256, 12, "level", false})
		sweep = "level"
	}
	for j, stage := range stages {
		label := fmt.Sprintf("balance-%02d", j)
		fit := b.fit(t, dir, label, seed, state, train, stage, 17+j)
		if j == 0 {
			capScore = fit.Train
		}
		for i, c := range fit.Train {
			if c > capScore[i]+.020000001 {
				t.Fatal("budget", i)
			}
		}
		b.check(t, dir, label, d, fit)
		state = fit.State
		state.Training = capScore
	}
	b.panel(t, dir, fmt.Sprintf("balance-%02d", len(stages)-1), d, state, 120, false)
	b.keyboard(t, dir, sweep, state)
}

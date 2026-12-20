package main

import (
	"fmt"
	"math"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/coupling"
)

// Cases 8-11 are interventions at the all-mechanism optimum. They
// test how much each change contributes without another optimization.
func unisonReplay(rows []unisonCase, x feltSetting, mask int) unisonCase {
	c := unisonBest(rows, x.K.Held, min(mask, 7))
	u := &c.Trial.Point
	switch mask {
	case 8:
		if u.Loss != (coupling.WireLoss{}) {
			avg := kit.Mean(u.Loss[:])
			u.Loss = coupling.WireLoss{avg, avg, avg}
		}
	case 9:
		u.Strength, u.Corner, u.Tilt = x.K.Strength, x.K.Corner, x.K.CouplingTilt
	case 10:
		u.Face = [3]float64{}
	case 11:
		u.Loss = coupling.WireLoss{}
	}
	return c
}

func TestUnisonVerify(t *testing.T) {
	dir, s, x, idx := unisonReference(t)
	rows := readUnison(dir, 4)
	var search strings.Builder
	for i, r := range rows {
		fmt.Fprintf(&search, "%d,%d,%d,%d,%d,%g,%g,%g\n", i, r.Held, r.Mask, r.Round, r.Index, r.Trial.Cost, r.Trial.Peak, r.Trial.Rise)
	}
	feltWrite(dir, "selection", "Id,Held,Mask,Round,Index,Train,Peak,Rise", []string{search.String()})
	trials := make([]c6Trial, 12*3)
	for j := range trials {
		i, mask := idx[j%3], j/3
		choice := unisonReplay(rows, x[i], mask)
		id := slices.Index(rows, unisonBest(rows, x[i].K.Held, min(mask, 7)))
		u := choice.Trial.Point
		trials[j] = c6Trial{i, id, u.apply(x[i]), u.Loss, choice.Trial.Cost, mask < 8}
	}
	verifyC6(t, dir, s, trials)
}

type c6Trial struct {
	key, id   int
	setting   feltSetting
	loss      coupling.WireLoss
	cost      float64
	checkCost bool
}

// Each block holds one setting per split in grandGrid order. Return the
// two training renders for independent measurements of the radiated sound.
func verifyC6(t *testing.T, dir string, s fieldState, trials []c6Trial) [][][]float64 {
	t.Helper()
	_, d, _ := fieldInput(t)
	signals := make([][][]float64, len(trials))
	scores, sweeps, history := make([]string, len(trials)), make([]string, len(trials)), make([]string, len(trials))
	kit.Parallel(len(scores), runtime.GOMAXPROCS(0), func(j int) {
		tr := trials[j]
		i, id, z, mask := tr.key, tr.id, tr.setting, j/3
		k := z.K
		if k.Held != grandGrid[j%3] || k.Key != 84 {
			panic("C6 trial order")
		}
		p, n := feltPanel(s, s.Keys[i], z)
		b := p.prepareLoss(n, tr.loss)
		defer b.close()
		var cost float64
		var out, time strings.Builder
		for l, v := range grandGrid {
			speed := oldSpeed(k, v)
			f := b.mech.Forces(k, z.S, speed, launchG, letOff)
			h, r, a := tr.loss.Impact(z.S, p.keys, n, speed, launchG, letOff, p.b.Modes, p.shape, 120, p.mass, false)
			if !(len(f) == 3 && a.MaxResidual < 1e-10 && a.Work > 0 && a.FeltLoss >= 0 && a.FeltStored == 0 && slices.Min(h) >= 0) {
				panic("contact energy")
			}
			bank := s.Bodies[i]
			bank.Impact.apply(k, v, h, r)
			y := bank.mix(k, r, h)
			err := kit.Norm(kit.Sub(y, b.full.render(f, 48000))) / kit.Norm(y)
			if !(err < 1e-8) {
				panic("full response disagrees")
			}
			ref := d.Data.Targets[84][l]
			spec := decaySpectra(y)
			mono, attack, sustain := distance(ref.Mono, spec)
			power, _, _ := distance(ref.Power, spec)
			score := .5 * (mono + power)
			var pitch, decay float64
			if v == k.Held {
				pitch = math.Abs(campaignPitch(y, 84) - d.Held[i].Pitch)
				decay = math.Abs(campaignDecay(y) - d.Held[i].Decay)
				if v == 32 {
					b.c6Trace(&time, strconv.Itoa(mask), k, ref, f, y)
				}
			} else {
				cost += .5 * score
				signals[j] = append(signals[j], y)
			}
			fmt.Fprintf(&out, "%d,%d,%d,%d,%g,%g,%g,%g,%g,%g,%g,%g,%g\n", mask, id, k.Held, v, score, mono, power, attack, sustain, pitch, decay, a.MaxResidual, err)
		}
		if tr.checkCost && !(math.Abs(cost-tr.cost) < 1e-7) {
			panic("training replay")
		}
		scores[j], history[j] = out.String(), time.String()
		raw := b.sweepKey("C6", p, n, k, z.S, tr.loss)
		tag := strconv.Itoa(mask) + ","
		sweeps[j] = tag + strings.ReplaceAll(strings.TrimSuffix(raw, "\n"), "\n", "\n"+tag) + "\n"
		t.Log(mask, k.Held, "checked")
	})
	feltWrite(dir, "scores", "Case,Id,Held,Velocity,Score,Mono,Power,Attack,Sustain,Cents,Decay,Residual,Error", scores)
	feltWrite(dir, "time", "Case,Frame,VsMono,VsPower,Interference,SeparateDB,LevelDB", history)
	feltWrite(dir, "touch", "Case,Key,Held,Gap,Velocity,PitchBand,Wide,ReplayResidual", sweeps)
	return signals
}

// Replay the retained soft-split points only after selection. The dip is
// an outcome, never an input to optimization or the continuity screen.
func TestUnisonSensitivity(t *testing.T) {
	dir, s, x, idx := unisonReference(t)
	i := idx[slices.Index(grandGrid, 32)]
	rows := readUnison(dir, 4)
	trials := make([]c6Trial, len(rows))
	for j := range rows {
		if rows[j].Held != 32 {
			continue
		}
		u := rows[j].Trial.Point
		trials[j] = c6Trial{key: i, id: j, setting: u.apply(x[i]), loss: u.Loss}
	}
	sensitivityC6(t, dir, s, trials)
}

func sensitivityC6(t *testing.T, dir string, s fieldState, trials []c6Trial) {
	t.Helper()
	_, d, _ := fieldInput(t)
	history := make([]string, len(trials))
	kit.Parallel(len(trials), runtime.GOMAXPROCS(0), func(j int) {
		tr := trials[j]
		z := tr.setting
		if z.K.Held != 32 {
			return
		}
		p, n := feltPanel(s, s.Keys[tr.key], z)
		b := p.prepareLoss(n, tr.loss)
		defer b.close()
		f := b.mech.Forces(z.K, z.S, oldSpeed(z.K, 32), launchG, letOff)
		if len(f) != 3 {
			panic("missing soft contact")
		}
		y := slices.Clone(b.full.render(f, 48000))
		ref := d.Data.Targets[84][0]
		spec := decaySpectra(y)
		mono, _, _ := distance(ref.Mono, spec)
		power, _, _ := distance(ref.Power, spec)
		var out strings.Builder
		b.c6Trace(&out, fmt.Sprintf("%d,%g", tr.id, .5*(mono+power)), z.K, ref, f, y)
		history[j] = out.String()
	})
	feltWrite(dir, "sensitivity", "Id,Soft,Frame,VsMono,VsPower,Interference,SeparateDB,LevelDB", history)
}

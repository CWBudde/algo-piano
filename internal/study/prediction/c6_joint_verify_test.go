package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/coupling"
)

// Transfer only the five common load / spacing coordinates and the
// three independent loss multipliers, preserving the receiving hammer.
func (p jointPoint) stringsOn(x feltSetting) jointPoint {
	k := p.X.K
	x.K.Cents, x.K.Skew = k.Cents, k.Skew
	x.K.Strength, x.K.Corner, x.K.CouplingTilt = k.Strength, k.Corner, k.CouplingTilt
	return jointPoint{X: x, Loss: p.Loss}
}

func jointHistory(dir string, x []feltSetting, idx []int) []jointRow {
	rows := jointSeeds(dir, x, idx)
	for round := range jointRounds {
		var batch []jointRow
		kit.Check(json.Unmarshal(kit.Must(os.ReadFile(jointPath(dir, round))), &batch))
		if len(batch) != 3*jointBatch {
			panic("incomplete joint round")
		}
		for j, r := range batch {
			p := r.Point
			parent := rows[r.Parent]
			if r.Round != round || p.X.K.Held != grandGrid[j%3] || !parent.OK || parent.Point.X.K.Held != p.X.K.Held ||
				!inverseFrozen(p.stringsOn(x[idx[j%3]]).X, p.X) {
				panic("joint checkpoint drift")
			}
			rng := rand.New(rand.NewPCG(uint64(876533+round), uint64(831+j)))
			if jointStrings(parent.Point, round, rng) != p.stringsOn(parent.Point.X) {
				panic("wrong string system")
			}
		}
		rows = append(rows, batch...)
	}
	return rows
}

type jointProbe struct {
	round, id, key int
	point          jointPoint
}

// Decompose the result only after selecting the joint fit. Re-solve
// contact on each receiving system. Never transplant a force history.
func (job jointProbe) measure(s fieldState, d multiInput) string {
	z := job.point.X
	k := z.K
	p, n := feltPanel(s, s.Keys[job.key], z)
	b := p.prepareLoss(n, job.point.Loss)
	defer b.close()
	m := newInverseMeter(k)
	defer m.fft.plan.Close()
	var out strings.Builder
	for l, v := range grandGrid {
		ref := d.Targets[84][l]
		a := m.measure(b.jointRender(z, v), view{ref.Mono, ref.Power})
		fmt.Fprintf(&out, "%d,%d,%d,%d,%g,%g,%g,%g,%g,%g\n", job.round, job.id, k.Held, v, a.Level, a.Score, a.Attack, a.Upper, a.Tail, a.Curve[9])
	}
	return out.String()
}

func TestC6JointVerify(t *testing.T) {
	dir, s, x, idx := unisonReference(t)
	rows := jointHistory(dir, x, idx)
	var search strings.Builder
	for j, r := range rows {
		parent := r.Parent
		if parent >= 0 {
			parent += 3
		}
		fmt.Fprintf(&search, "%d,%d,%d,%d,%d,%d,%d,%t,%g,%g,%g\n", j+3, r.Point.X.K.Held, r.Round, parent, r.Tried, r.Passed, r.Screened, r.OK, r.Objective, r.Peak, r.Rise)
	}
	feltWrite(dir, "search", "Id,Held,Round,Parent,Tried,Passed,Screened,Feasible,Objective,Peak,Rise", []string{search.String()})
	trials := make([]c6Trial, 9)
	var jobs []jointProbe
	for l, i := range idx {
		h := grandGrid[l]
		trials[l] = c6Trial{key: i, id: l, setting: x[i]}
		for round := -1; round < jointRounds; round++ {
			end := 3 * (inverseStarts + (round+1)*jointBatch)
			id := jointParents(rows[:end], h)[0]
			r := rows[id]
			jobs = append(jobs, jointProbe{round, id + 3, i, r.Point})
			if round == -1 || round == jointRounds-1 {
				mode := 1
				if round >= 0 {
					mode = 2
				}
				trials[3*mode+l] = c6Trial{key: i, id: id + 3, setting: r.Point.X, loss: r.Point.Loss, cost: r.Objective}
			}
		}
		old, newFit := trials[3+l], trials[6+l]
		stringsFit := jointPoint{X: newFit.setting, Loss: newFit.loss}
		jobs = append(jobs,
			jointProbe{-2, newFit.id, i, stringsFit.stringsOn(old.setting)},
			jointProbe{-3, newFit.id, i, jointPoint{X: old.setting}.stringsOn(newFit.setting)})
	}
	_, d, _ := fieldInput(t)
	verifyC6Contacts(t, dir, s, d.Data, trials, jointFundamental)
	probes := make([]string, len(jobs))
	kit.Parallel(len(jobs), runtime.GOMAXPROCS(0), func(j int) {
		probes[j] = jobs[j].measure(s, d.Data)
	})
	feltWrite(dir, "path", "Round,Id,Held,Velocity,Level,Score,AttackBoth,Upper,Tail,At427DB", probes)
}

func TestC6JointConstraints(t *testing.T) {
	seed := jointPoint{X: feltSetting{K: calibration{Key: 84, Held: 32, Hz: 1051, Cents: 1.5, Skew: -.3, Mass: .008, Stiffness: 1e9, Corner: 1200}, S: coupling.Surface{RateSpeed: .3}}}
	p := seed
	rng := rand.New(rand.NewPCG(1234, 17))
	for j := range 1000 {
		p = jointStrings(p, j%jointRounds, rng)
		p.X = inverseDraw(p.X, rng)
		k := p.X.K
		if k.Cents < .1 || k.Cents > 4 || math.Abs(k.Skew) > .32*k.Cents || slices.Min(p.Loss[:]) < .5 || slices.Max(p.Loss[:]) > 2 ||
			k.Strength < 0 || k.Strength > 1.6 || k.Corner < 180 || k.Corner > 3200 || math.Abs(k.CouplingTilt) > .6 ||
			!inverseFrozen(seed.X, seed.stringsOn(p.X).X) || p.stringsOn(seed.stringsOn(p.X).X) != p {
			t.Fatal("joint bounds", p)
		}
	}
	rows := []jointRow{{Point: seed, OK: true, Objective: 2}, {Point: seed, OK: false, Objective: .1}, {Point: seed, OK: true, Objective: 1}, {Point: seed, OK: true, Objective: 1}}
	rows = append(rows, jointRow{Point: seed, OK: true, Objective: .2})
	rows[4].Point.X.K.Held = 80
	if !slices.Equal(jointParents(rows, 32), []int{2, 3, 0}) {
		t.Fatal("feasible order")
	}
}

// Attribute the held whole-note distance change to frequency bins and
// time ranges. Replay the two frozen fits at the same launch and gain.
func TestC6JointBreakdown(t *testing.T) {
	dir, s, x, idx := unisonReference(t)
	rows := jointHistory(dir, x, idx)
	_, d, _ := fieldInput(t)
	kit.Parallel(3, 3, func(l int) {
		i, h := idx[l], grandGrid[l]
		ref := d.Data.Targets[84][l]
		render := func(pool []jointRow, v int) [][]float64 {
			z := pool[jointParents(pool, h)[0]].Point
			p, n := feltPanel(s, s.Keys[i], z.X)
			k := z.X.K
			hammer, r, a := z.Loss.Impact(z.X.S, p.keys, n, oldSpeed(k, v), launchG, letOff, p.b.Modes, p.shape, 120, p.mass, false)
			if !(a.MaxResidual < 1e-10 && a.Work > 0) {
				panic("contact energy")
			}
			bank := s.Bodies[i]
			bank.Impact.apply(k, v, hammer, r)
			return decaySpectra(bank.mix(k, r, hammer))
		}
		before, after := render(rows[:3*inverseStarts], h), render(rows, h)
		// Track signed level changes as well as the unsigned spectral
		// distance. A low total error can hide a displaced beat minimum.
		level := func(frame []float64, band int) float64 {
			var power float64
			for j, v := range frame {
				if c6Bin(x[i].K, float64(j)*48000/4096) == band {
					power += v * v
				}
			}
			return kit.DB10(power)
		}
		for band := 1; band <= 2; band++ {
			var oldDB, newDB []float64
			for j := 5; j < len(before); j++ {
				refDB := level(ref.Power[j], band)
				oldDB = append(oldDB, level(before[j], band)-refDB)
				newDB = append(newDB, level(after[j], band)-refDB)
			}
			t.Logf("held %d H%d stereo RMS %.4f -> %.4f dB, frames 5-21 %.2f -> %.2f", h, band, kit.RMS(oldDB), kit.RMS(newDB), oldDB, newDB)
		}
		// Is the loud second partial also missing when the loud strike
		// belongs to training? Use the same frozen settings in each fold.
		loud := after
		if h != 127 {
			loud = render(rows, 127)
		}
		var errorDB []float64
		for j, frame := range loud {
			target := d.Data.Targets[84][slices.Index(grandGrid, 127)]
			errorDB = append(errorDB, level(frame, 2)-level(target.Power[j], 2))
		}
		t.Logf("held %d loud H2 tail RMS %.4f, all frames %.2f", h, kit.RMS(errorDB[5:]), errorDB)
		var total [11]float64
		for _, span := range [][2]int{{0, 2}, {2, 5}, {5, 22}} {
			lo, hi := span[0], span[1]
			var parts [11]float64
			for _, v := range [][][]float64{ref.Mono, ref.Power} {
				bins := c6Split(x[i].K, v[lo:hi], before[lo:hi], after[lo:hi])
				for j, val := range bins {
					parts[j] += val * float64(hi-lo) / 44
				}
			}
			for j, val := range parts {
				total[j] += val
			}
			t.Logf("held %d frames %d..%d delta %.8f rest and H1-H10 %.7f", h, lo, hi-1, kit.Sum(parts[:]), parts)
		}
		var delta float64
		for _, v := range [][][]float64{ref.Mono, ref.Power} {
			a, _, _ := distance(v, before)
			b, _, _ := distance(v, after)
			delta += .5 * (b - a)
		}
		if !(math.Abs(delta-kit.Sum(total[:])) < 1e-10) {
			panic("distance decomposition")
		}
		t.Logf("held %d total delta %.8f rest and H1-H10 %.7f", h, delta, total)
	})
}

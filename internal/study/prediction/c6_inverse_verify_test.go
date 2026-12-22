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

// Independently integrate hammer momentum until the return to let-off.
// Keep velocity signed. Kinetic energy alone cannot establish rebound.
func inverseAudit(out *strings.Builder, key string, b *feltBench, k calibration, speed float64, f [][]float64, h []float64, a coupling.Audit) {
	if !inverseReversal(f, k.Mass, speed) || len(h) != 48000 || slices.Min(h) < 0 {
		panic("reversal")
	}
	end := len(f[0])
	var height, departure, forceError float64
	v := speed
	steps := 0
	for i, total := range h {
		if i >= end {
			if total != 0 {
				panic("late recontact")
			}
		} else {
			forceError = max(forceError, math.Abs(total-f[0][i]-f[1][i]-f[2][i]))
		}
		next := v - (launchG+total/k.Mass)/48000
		height += (v + next) / 96000
		v = next
		if i+1 == end {
			departure = v
		}
		if height <= -letOff && v < 0 {
			steps = i + 1
			break
		}
	}
	impulse := kit.Sum(h) / 48000
	balance := math.Abs(k.Mass*(speed+math.Sqrt(2*a.Rebound/k.Mass)-launchG*float64(steps)/48000) - impulse)
	work := b.mech.InputWork(f)
	if !(steps > end && departure < 0 && v < 0 && balance < 1e-11 && forceError < 1e-8 && a.MaxResidual < 1e-10 && a.Work > 0 && math.Abs(work-a.Work) < 1e-9*a.Work && a.FeltLoss >= 0 && a.FeltStored == 0 && math.Abs(a.Potential-k.Mass*launchG*height) < 1e-11 && math.Abs(.5*k.Mass*v*v-a.Rebound) < 1e-11 && slices.Max(h[end:]) == 0) {
		panic("hammer balance")
	}
	first, share, _ := c6Forces(f, k.Hz)
	fmt.Fprintf(out, "%s,%d,%d,%g,%g,%g,%g,%g,%g,%g,%g,%g,%g,%g,%g,%g,%g,%g,%d,%d,%d,%g,%g,%g\n", key, end, steps, k.Mass, speed, impulse, departure, v, a.Input, a.Rebound, a.Potential, a.FeltLoss, a.Work, work, a.MaxResidual, balance, forceError, slices.Max(h), first[0], first[1], first[2], share[0], share[1], share[2])
}

func inverseFrozen(seed, x feltSetting) bool {
	k := x.K
	k.Stiffness, k.HalfSteps, k.RateLoss, k.GapLeft, k.GapRight = seed.K.Stiffness, seed.K.HalfSteps, seed.K.RateLoss, seed.K.GapLeft, seed.K.GapRight
	return k == seed.K && x.S.Relax == seed.S.Relax
}

func TestC6InverseVerify(t *testing.T) {
	dir, s, x, idx := unisonReference(t)
	_, d, _ := fieldInput(t)
	var search strings.Builder
	trials := make([]c6Trial, 9)
	for l, i := range idx {
		trials[l] = c6Trial{key: i, id: l, setting: x[i]}
	}
	for mode := 1; mode <= 2; mode++ {
		var rows []inverseRun
		kit.Check(json.Unmarshal(kit.Must(os.ReadFile(inverseFilename(dir, mode))), &rows))
		if len(rows) != 3*inverseStarts {
			t.Fatal("missing starts")
		}
		for j, r := range rows {
			l := j % 3
			i := idx[l]
			if r.Case != mode || r.Held != grandGrid[l] || r.Start != j/3 || !inverseFrozen(x[i], r.X) {
				t.Fatal("inverse checkpoint")
			}
			fmt.Fprintf(&search, "%d,%d,%d,%d,%d,%d,%g,%g,%g\n", mode, r.Held, r.Start, r.Tried, r.Passed, r.Improved, r.Objective, r.Peak, r.Rise)
			tr := &trials[3*mode+l]
			if j < 3 || r.Objective < tr.cost {
				*tr = c6Trial{key: i, id: 3 + (mode-1)*len(rows) + j, setting: r.X, cost: r.Objective}
			}
		}
	}
	feltWrite(dir, "search", "Case,Held,Start,Tried,Passed,Improved,Objective,Peak,Rise", []string{search.String()})
	verifyC6Contacts(t, dir, s, d.Data, trials, inverseHindsight)
}

type c6Objective int

const (
	inverseHindsight c6Objective = iota
	jointFundamental
	dualPartials
)

// The inverse study uses case 2 for a hindsight fit. The joint study
// evaluates both fitted cases on exactly the two training strikes.
func verifyC6Contacts(t *testing.T, dir string, s fieldState, data multiInput, trials []c6Trial, objective c6Objective) {
	t.Helper()
	verifyC6(t, dir, s, trials)
	physical, metrics, curves := make([]string, 9), make([]string, 9), make([]string, 9)
	kit.Parallel(9, runtime.GOMAXPROCS(0), func(j int) {
		tr := trials[j]
		i, mode, z := tr.key, j/3, tr.setting
		k := z.K
		p, n := feltPanel(s, s.Keys[i], z)
		if len(p.keys) != 24 || len(p.b.Modes) != 104 {
			panic("panel")
		}
		b := p.prepareLoss(n, tr.loss)
		defer b.close()
		m := newInverseMeter(k)
		defer m.fft.plan.Close()
		var audit, measure, curve strings.Builder
		var fit []float64
		for l, v := range grandGrid {
			key := fmt.Sprintf("%d,%d,%d", mode, k.Held, v)
			speed := oldSpeed(k, v)
			f := b.mech.Forces(k, z.S, speed, launchG, letOff)
			h, r, a := tr.loss.Impact(z.S, p.keys, n, speed, launchG, letOff, p.b.Modes, p.shape, 120, p.mass, false)
			inverseAudit(&audit, key, &b, k, speed, f, h, a)
			bank := s.Bodies[i]
			bank.Impact.apply(k, v, h, r)
			y := bank.mix(k, r, h)
			ref := data.Targets[84][l]
			score := m.measure(y, view{ref.Mono, ref.Power})
			specs := decaySpectra(y)
			for frame, values := range specs {
				err := kit.DB10(c6BandPower(k, values) / c6BandPower(k, ref.Power[frame]))
				if !(math.Abs(err-score.Curve[frame]) < 1e-8) {
					panic("level replay")
				}
				fmt.Fprintf(&curve, "%s,%d,%g\n", key, frame, err)
			}
			if (v == k.Held) == (objective == inverseHindsight && mode == 2) {
				if objective == dualPartials {
					fit = append(fit, score.Curve[:]...)
					fit = append(fit, score.Second[:]...)
				} else {
					fit = append(fit, score.Tail)
				}
			}
			fmt.Fprintf(&measure, "%s,%g,%g,%g,%g,%g\n", key, score.Level, score.Score, score.Attack, score.Upper, score.Tail)
		}
		if mode > 0 && !(math.Abs(kit.RMS(fit)-tr.cost) < 1e-7) {
			panic("inverse objective")
		}
		physical[j], metrics[j], curves[j] = audit.String(), measure.String(), curve.String()
	})
	const prefix = "Case,Held,Velocity,"
	feltWrite(dir, "mechanics", prefix+"Samples,Return,Mass,Speed,Impulse,Departure,Coast,Input,Rebound,Potential,Felt,Work,Kernel,Residual,Momentum,ForceError,Peak,FirstL,FirstM,FirstR,ShareL,ShareM,ShareR", physical)
	feltWrite(dir, "measure", prefix+"Level,Score,AttackBoth,Upper,Tail", metrics)
	feltWrite(dir, "curve", prefix+"Frame,ErrorDB", curves)
}

func TestC6InverseMetrics(t *testing.T) {
	k := calibration{Key: 84, Hz: 1051, B: .0028, Mass: .008, Stiffness: 1e9, HalfSteps: -1}
	rng := rand.New(rand.NewPCG(1234, 56))
	seed := feltSetting{K: k, S: coupling.Surface{RateSpeed: .3}}
	x := seed
	for range 500 {
		x = inverseDraw(x, rng)
		if !inverseFrozen(seed, x) {
			t.Fatal("linear drift")
		}
	}
	f := [][]float64{{80}, {80}, {80}}
	if inverseReversal(f, k.Mass, 1) {
		t.Fatal("insufficient impulse")
	}
	f[0][0] = 300
	if !inverseReversal(f, k.Mass, 1) {
		t.Fatal("missed rebound")
	}
	f[1][0] = -1
	if inverseReversal(f, k.Mass, 1) {
		t.Fatal("negative force")
	}
	y := make([]float64, 48000)
	for i := range y {
		y[i] = rng.NormFloat64()
	}
	spec := decaySpectra(y)
	other := slices.Clone(y)
	for i := range other {
		other[i] += .45 * math.Sin(float64(i)*2*math.Pi*2108/48000)
	}
	ref := decaySpectra(other)
	m := newInverseMeter(k)
	defer m.fft.plan.Close()
	a := m.measure(y, view{spec, ref})
	score, attack, _ := distance(ref, spec)
	var upper float64
	for i, r := range ref {
		second := kit.DB10(partialBand(k, 1, spec[i]) / partialBand(k, 1, r))
		if !(math.Abs(a.Second[i]-second) < 1e-8) {
			t.Fatal("second partial", i, a.Second[i], second)
		}
		var e float64
		for j, u := range r {
			if c6Bin(k, float64(j)*48000/4096) >= 2 {
				diff := u - spec[i][j]
				e += diff * diff
			}
		}
		upper += math.Sqrt(e) / max(1, kit.Norm(r)) / 44
	}
	if !(math.Abs(a.Score-score/2) < 1e-10 && math.Abs(a.Attack-attack/2) < 1e-10 && math.Abs(a.Upper-upper) < 1e-10 && a.Tail > 0 && a.allowed(a)) {
		t.Fatal(a)
	}
	for _, field := range []*float64{&a.Level, &a.Attack, &a.Upper, &a.Score} {
		base := a
		*field += 1.01
		if a.allowed(base) {
			t.Fatal("guard")
		}
	}
}

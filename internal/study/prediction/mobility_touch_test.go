package main

import (
	"fmt"
	"math"
	"math/cmplx"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/coupling"
)

// The Fourier component of the summed contact load at the fundamental
// relative to its impulse. A deep minimum is a cancellation, even when
// the peak force and total mechanical energy vary smoothly.
func contactH1(force []float64, hz float64) (db, ms float64) {
	var impulse float64
	var total complex128
	for i, x := range force {
		if x > 0 {
			impulse += x
			total += complex(x, 0) * cmplx.Exp(complex(0, -2*math.Pi*hz*float64(i)/48000))
			ms = float64(i+1) / 48
		}
	}
	return kit.DB20(cmplx.Abs(total) / impulse), ms
}

func TestContactH1(t *testing.T) {
	f := make([]float64, 49)
	f[0], f[48] = 1, 1
	a, ms := contactH1(f, 500)
	b, _ := contactH1(f, 1000)
	if !(a < -100 && ms == 49./48 && math.Abs(b) < 1e-10) {
		t.Fatal(a, b, ms)
	}
}

// Sweep the unison on its own support before fitting the radiation.
// No reference audio or target features enter these simulated sweeps.
func (b mobilityBoard) sweep(t *testing.T, dir string, r fieldState) {
	var idx []int
	for i, k := range r.Keys {
		if k.Key >= 81 {
			idx = append(idx, i)
		}
	}
	if len(idx) != 18 {
		t.Fatal("treble grid")
	}
	rows := make([]string, len(idx)*127)
	kit.Parallel(len(rows), runtime.GOMAXPROCS(0), func(j int) {
		i, v := idx[j/127], j%127+1
		k, bank := r.Keys[i], r.Bodies[i]
		if bank.Impact.Support || bank.Impact.Lag != 0 || bank.Impact.Compression != 0 {
			panic("unexpected impact law")
		}
		tr := b.motion([]calibration{k}, 0, v, 0, bank)
		db, ms := contactH1(tr.impact, k.Hz)
		// At velocity 1 the amplitude may be very small. No recording
		// levels enter this within-instrument consistency diagnostic.

		values := []float64{ms, db, reactionH1(k, tr.force[:4800], tr.audit.Input), tr.audit.Work / tr.audit.Input, tr.audit.MaxResidual}
		if !kit.Finite(values) {
			panic("invalid contact")
		}
		rows[j] = fmt.Sprintf("%s,%d,%d,%d,%.9g,%.9g,%.9g,%.9g,%.9g\n", b.Name, k.Key, k.Held, v, values[0], values[1], values[2], values[3], values[4])
	})
	path := filepath.Join(dir, "touch-"+b.Name+".csv")
	kit.Check(os.WriteFile(path+".tmp", []byte("Body,Key,Held,Speed,LastMS,ForceH1DB,ReactionH1DB,Transferred,Residual\n"+strings.Join(rows, "")), 0600))
	kit.Check(os.Rename(path+".tmp", path))
}

func TestMobilityTouch(t *testing.T) {
	dir, d, _ := fieldInput(t)
	for _, name := range []string{"fixed", "wire-fixed", "plate", "wire-plate", "inferred"} {
		t.Run(name, func(t *testing.T) {
			b := namedSupport(t, dir, name)
			b.sweep(t, dir, b.trained(t, dir, d, longSchedule()))
		})
	}
}

func TestAttackMass(t *testing.T) {
	b := pilotBoard(40.96)
	k := calibration{Key: 88, Count: 3, Held: 32, Hz: 1318, B: .002, Position: .14, Base: 2, Stiffness: 8e9, Strength: .7, Cents: .6}
	mass := coupling.ScaleMass(k.Key)
	_, r, _ := coupling.StrikeMass([]calibration{k}, 0, 80, b.Modes, [][]float64{b.Shapes[k.Key]}, 0, []float64{mass})
	z, a := coupling.AttackMass(k, 80, b.Modes, b.Shapes[k.Key], mass)
	if len(z) != 4800 || !slices.Equal(z, r[:4800]) || !(a.MaxResidual < 1e-10) {
		t.Fatal("attack replay")
	}
}

func touchLevel(k calibration, r []float64) float64 {
	var total complex128
	w := cmplx.Exp(complex(0, -2*math.Pi*k.Hz/48000))
	z := complex(1, 0)
	for i, x := range r {
		total += complex(x*(.5-.5*math.Cos(2*math.Pi*float64(i)/4799)), 0) * z
		z *= w
	}
	return kit.DB20(cmplx.Abs(total))
}

// The partial should usually grow as the hammer moves faster. A deep
// cancellation or a rapid change in that growth is penalized. These
// simulated probes are distinct from all three target dynamics.
func (b mobilityBoard) roughness(k calibration) (float64, float64) {
	if b.Split != nil {
		b = b.Split[k.Held]
	}
	if !b.Gauge || b.Port {
		panic("unexpected continuity arm")
	}
	var cost, prev, slope, work float64
	for i, v := range []int{22, 27, 33, 40, 47, 55, 64, 74, 85, 97, 110, 124} {
		r, a := coupling.AttackMass(k, v, b.Modes, b.Shapes[k.Key], coupling.ScaleMass(k.Key))
		if !(a.MaxResidual < 1e-10 && a.FeltStored == 0) {
			panic("attack energy")
		}
		work = max(work, a.MaxResidual)
		y := touchLevel(k, r)
		delta := y - prev
		if i >= 1 {
			cost += math.Pow(min(0, delta), 2)
		}
		if i >= 2 {
			bend := slope - delta
			cost += .25 * (bend * bend)
		}
		prev, slope = y, delta
	}
	return math.Sqrt(cost / 11), work
}

func TestMobilityContinuity(t *testing.T) {
	dir, d, _ := fieldInput(t)
	for _, name := range []string{"wire-fixed", "wire-plate", "inferred"} {
		t.Run(name, func(t *testing.T) {
			b := namedSupport(t, dir, name)
			seed := loadField(dir, "loop-07-strike")
			r := b.trained(t, dir, d, longSchedule())
			for _, arm := range []string{"plain", "smooth"} {
				label := name + "-" + arm
				spec := mobilityStage{192, 2, arm, false}
				fit := b.fit(t, dir, label, seed, r, d.Data.training(), spec, 12)
				b.check(t, dir, label, d, fit)
				c := b
				c.Name = label
				c.sweep(t, dir, fit.State)
			}
		})
	}
}

func reactionH1(k calibration, x []float64, energy float64) float64 {
	h1 := kit.PaddedSpectrum(x, kit.Hann(4800), 8192)
	var sum float64
	for n, x := range h1 {
		if math.Abs(float64(n)*48000/8192-k.Hz) < 50 {
			sum += x
		}
	}
	return kit.DB10(sum / energy)
}

// An early exit is legal only for a rejected proposal. A selected
// mechanism must have passed every adjacent step from 16 to 127.
func (b mobilityBoard) jump(k calibration, limit float64, work *float64) float64 {
	peak, _ := b.profile(k, limit, work, 127, false)
	return peak
}

func stepMagnitude(delta, inputRatio float64, raw bool) float64 {
	step := math.Abs(delta)
	if raw {
		step = max(step, math.Abs(delta+kit.DB10(inputRatio)))
	}
	return step
}

func TestStepMagnitude(t *testing.T) {
	for _, x := range []float64{-2, 0, 2} {
		if stepMagnitude(x, 10, false) != math.Abs(x) || stepMagnitude(x, 10, true) != x+10 {
			t.Fatal("input normalization", x)
		}
	}
}

func (b mobilityBoard) profile(k calibration, limit float64, work *float64, end int, raw bool) (float64, float64) {
	if b.Split != nil {
		b = b.Split[k.Held]
	}
	if !b.Gauge || b.Port {
		panic("unsupported repair")
	}
	var prevInput float64
	var prev, peak, sum float64
	for v := 16; v <= end; v++ {
		r, a := coupling.AttackMass(k, v, b.Modes, b.Shapes[k.Key], coupling.ScaleMass(k.Key))
		if !(a.MaxResidual < 1e-10 && a.FeltStored == 0) {
			panic("repair energy")
		}
		*work = max(*work, a.MaxResidual)
		y := reactionH1(k, r, a.Input)
		if v > 16 {
			step := stepMagnitude(y-prev, a.Input/prevInput, raw)
			d := max(0, step-1.75)
			sum += d * d
			peak = max(peak, step)
			if peak >= limit {
				return peak, sum
			}
		}
		prev, prevInput = y, a.Input
	}
	return peak, sum
}

func TestMobilityRepair(t *testing.T) {
	dir, d, _ := fieldInput(t)
	seed := loadField(dir, "loop-07-strike")
	for _, name := range []string{"wire-fixed", "wire-plate", "inferred"} {
		t.Run(name, func(t *testing.T) {
			b := namedSupport(t, dir, name)
			r := b.trained(t, dir, d, longSchedule())
			label := name + "-repair"
			fit := b.fit(t, dir, label, seed, r, d.Data.training(), mobilityStage{256, 1, "repair", false}, 13)
			b.check(t, dir, label, d, fit)
			b.Name = label
			b.sweep(t, dir, fit.State)
		})
	}
}

// A failed hard constraint receives three additional searches of the
// full mechanics. Retain the original 448-step score as the budget.
func TestMobilityRetry(t *testing.T) { runRepair(t, false) }

func TestMobilityFinish(t *testing.T) { runRepair(t, true) }

func runRepair(t *testing.T, fine bool) {
	dir, d, _ := fieldInput(t)
	seed := loadField(dir, "loop-07-strike")
	for _, name := range []string{"wire-fixed", "wire-plate", "inferred"} {
		t.Run(name, func(t *testing.T) {
			b := namedSupport(t, dir, name)
			if fine && name == "wire-plate" {
				t.Skip("passed on retry")
			}
			fit := b.repaired(t, dir, d, seed, fine)
			label := name + "-retry"
			if fine {
				label = name + "-fine"
			}
			b.check(t, dir, label, d, fit)
			b.Name = label
			b.sweep(t, dir, fit.State)
		})
	}
}

func (b mobilityBoard) repaired(t *testing.T, dir string, d actionInput, seed fieldState, fine bool) mobilityFit {
	name := b.Name
	train := d.Data.training()
	r := b.trained(t, dir, d, longSchedule())
	first := b.fit(t, dir, name+"-repair", seed, r, train, mobilityStage{256, 1, "repair", false}, 13)
	parent := first.State
	parent.Training = make([]float64, 72)
	kit.Parallel(72, runtime.GOMAXPROCS(0), func(i int) {
		k := r.Keys[i]
		bank := r.Bodies[i]
		for _, x := range train[i] {
			z := b.motion([]calibration{k}, 0, x.velocity, 0, bank)
			parent.Training[i] += .5 * (actionLoss{}).score(actionTake{trainingPair: x}, bank.mix(k, z.force, z.impact))
		}
	})
	label := name + "-retry"
	fit := b.fit(t, dir, label, seed, parent, train, mobilityStage{320, 3, "retry", false}, 14)
	if fine {
		parent.Keys = fit.State.Keys
		label = name + "-fine"
		fit = b.fit(t, dir, label, seed, parent, train, mobilityStage{384, 8, "fine", false}, 15)
	}
	for i, c := range fit.Train {
		if c > parent.Training[i]+.020000001 {
			t.Fatal("budget", i)
		}
	}
	return fit
}

// Vary rate loss continuously within the original range and explore
// correlated moves missed by the discrete hammer mutations.
func contactMove(x calibration, rng *rand.Rand, scale float64) calibration {
	d := scale * (2*rng.Float64() - 1)
	switch rng.IntN(4) {
	case 0:
		x.RateLoss = kit.Clip(x.RateLoss+.25*d, 0, .5)
	case 1:
		// Keep the stiffness/mass ratio approximately constant.
		ratio := math.Exp2(.3 * d)
		if x.Mass == 0 {
			x.Mass = .008 * math.Pow(260/x.Hz, .15)
		}
		x.Mass *= ratio
		x.Stiffness = kit.Clip(x.Stiffness*ratio, 1e9, 64e9)
	case 2:
		// Move both outer wires relative to the centre.
		if x.Count == 3 {
			x.GapLeft = kit.Clip(x.GapLeft+.00005*d, -.00015, .00015)
			x.GapRight = kit.Clip(x.GapRight+.00005*d, -.00015, .00015)
		}
	case 3:
		x.RateLoss = kit.Clip(x.RateLoss+.25*d, 0, .5)
		x.Stiffness = kit.Clip(x.Stiffness*math.Exp2(-.35*d), 1e9, 64e9)
	}
	return x
}

// A greedy maximum gets stuck when two flanks of a cancellation
// compete. Look for an escape with a smooth penalty on both sides.
// The search may cross the training budget but the result may not.
func (b mobilityBoard) valley(start, seed calibration, j, steps int, limit float64, cost func(calibration) float64, work *float64, raw bool) (calibration, float64, float64) {
	score := cost(start)
	if score > limit+1e-12 {
		panic("invalid parent")
	}
	if start.Key < 81 {
		return start, score, 0
	}
	peak, _ := b.profile(start, math.Inf(1), work, 127, raw)
	if peak <= 2.75 {
		return start, score, peak
	}
	rng := rand.New(rand.NewPCG(uint64(j), 70412))
	path := j / 72
	best := start
	current, currentCost := start, score
	_, excess := b.profile(start, math.Inf(1), work, 40, raw)
	for n := range steps {
		t := float64(n) / float64(steps)
		scale := math.Exp2(-5 * t)
		x := current
		switch n % 5 {
		case 0, 1:
			x = contactMove(x, rng, scale)
		case 2:
			x = bridgeMutate(x, rng, "strike", scale)
		default:
			x = bridgeMutate(x, rng, "locked", scale)
		}
		x = nominalMass(x, seed)
		if x == current {
			continue
		}
		c := cost(x)
		if c > limit+.05*(1-t) {
			continue
		}
		// The unresolved dips are in 16–40. Use this shorter window only
		// to steer the search. Check every accepted improvement to 127.
		m, q := b.profile(x, math.Max(peak, 5), work, 40, raw)
		if m < peak && c <= limit {
			if y, _ := b.profile(x, peak, work, 127, raw); y < peak {
				best, score, peak = x, c, y
				if peak <= 2.75 {
					break
				}
			}
		}
		if m >= math.Max(peak, 5) {
			continue
		}
		penalty := float64(1+path%4) * math.Exp2(5+8*t)
		delta := q - excess + penalty*(math.Max(c-limit, 0)-math.Max(currentCost-limit, 0)) + 10*(c-currentCost)
		temperature := float64(path/4) * .1 * scale
		if delta < 0 || (temperature > 0 && rng.Float64() < math.Exp(-delta/temperature)) {
			current, currentCost, excess = x, c, q
		}
	}
	return best, score, peak
}

func TestMobilityValley(t *testing.T) {
	dir, d, _ := fieldInput(t)
	seed := loadField(dir, "loop-07-strike")
	for _, name := range []string{"wire-fixed", "inferred"} {
		t.Run(name, func(t *testing.T) {
			b := namedSupport(t, dir, name)
			fit, baseline := b.valleyFit(t, dir, d, seed)
			label := name + "-valley"
			for i, x := range fit.Train {
				if x > baseline[i]+.020000001 {
					t.Fatal("budget", i)
				}
			}
			b.check(t, dir, label, d, fit)
			b.Name = label
			b.sweep(t, dir, fit.State)
		})
	}
}

func (b mobilityBoard) valleyFit(t *testing.T, dir string, d actionInput, seed fieldState) (mobilityFit, []float64) {
	name := b.Name
	first := b.repaired(t, dir, d, seed, true)
	parent := first.State
	r := b.trained(t, dir, d, longSchedule()[:2])
	base := b.fit(t, dir, name+"-02", seed, r, d.Data.training(), longSchedule()[2], 2)
	parent.Training = base.Train
	label := name + "-valley"
	fit := b.fit(t, dir, label, seed, parent, d.Data.training(), mobilityStage{384, 16, "valley", false}, 16)
	return fit, base.Train
}

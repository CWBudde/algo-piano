package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestMultiLimits(t *testing.T) {
	steps := 0
	for i, n := range multiSteps {
		steps += n
		if fixedStages[i+1] != fmt.Sprintf("steps-%d", steps) {
			t.Fatal("budget label", i)
		}
	}
	seed := calibration{Key: 69, Held: 80, Count: 1, Lag: 3, Hz: 440, B: .0002, Base: 1, Slope: .08, Stiffness: 4e9, Position: .115, Low: 100, High: 6000, Decay: 1}
	for _, mode := range []multiSearch{multiProtocol, fixedProtocol, regularizedProtocol} {
		r := rand.New(rand.NewPCG(1234, 11))
		c := seed
		for i := range 10000 {
			next := mode.trial(c, seed, r, 1, 1+i%6)
			if next == c || !multiBounds(next, seed) || (mode.locked() && (next.Hz != seed.Hz || next.B != seed.B)) {
				t.Fatal("invalid mechanical step", i, next)
			}
			c = next
			options := multiOptions(c, i%2 == 0, i%5)
			c = options[r.IntN(len(options))]
			if !multiBounds(c, seed) {
				t.Fatal("invalid shared step", i, c)
			}
		}
		if mode.locked() && (c.Hz != seed.Hz || c.B != seed.B) {
			t.Fatal("tuning changed", c)
		}
	}
}

func TestMultiTrainingSplit(t *testing.T) {
	for l, held := range grandGrid {
		d := multiInput{Seed: []calibration{{Key: 60, Held: held}}, Targets: map[int][]multiTarget{60: make([]multiTarget, 3)}}
		for j := range grandGrid {
			d.Targets[60][j] = multiTarget{[][]float64{{float64(j)}}, [][]float64{{float64(j)}}}
		}
		for _, x := range d.training()[0] {
			idx := slices.Index(grandGrid, x.velocity)
			if idx == l || int(x.ref.mono[0][0]) != idx || int(x.ref.power[0][0]) != idx {
				t.Fatal("wrong training view", held, x)
			}
		}
	}
}

func TestMultiArchive(t *testing.T) {
	checkLedger(t, "multistart/", multiStages)
}

func TestMultiPartialShift(t *testing.T) {
	seed := calibration{Key: 33}
	x := make([]float64, frames)
	for i := range x {
		phase := 2 * math.Pi * 55 * float64(i) / frames
		x[i] = math.Sin(phase) + .1*math.Sin(phase*2*math.Exp2(4./1200)) + .001*math.Sin(phase*3)
	}
	spec := multiSpectrum(seed, x)
	if spec.count != 8 || !spec.usable[0] || !spec.usable[1] || spec.usable[2] || math.Abs(spec.offset[1]-4) > .03 {
		t.Fatal(spec)
	}
	if top := multiSpectrum(calibration{Key: 101, B: .007}, x); top.count != 3 {
		t.Fatal("expected only H1-H3 below the analysis limit", top)
	}
}

func TestMultiFixedArchive(t *testing.T) {
	checkLedger(t, "multistart/fixed/", fixedStages)
}

func TestMultiRegularizedArchive(t *testing.T) {
	// A promotion inside the new run is separate from replacing the
	// established reference. Replay both checks from the public scores.
	ref := checkLedger(t, "multistart/fixed/", fixedStages).incumbent
	run := checkLedger(t, "multistart/regularized/", fixedStages)
	if len(run.rounds) != len(fixedStages) {
		t.Fatal("incomplete regularization run")
	}
	for i, rows := range run.rounds {
		wins, guards := decision(ref, rows)
		t.Logf("%s vs fixed reference: %d keys improved, guards %v", fixedStages[i], wins, guards)
		if !slices.Contains(guards, "gain below 1%") || wins >= 13 {
			t.Fatalf("unexpected result for %s", fixedStages[i])
		}
	}
}

func TestRegularizedNearTie(t *testing.T) {
	parent := multiChoice{calibration{Hz: 440, Stiffness: 4e9, Position: .12}, .41}
	point := func(position, cost float64) multiChoice {
		x := parent
		x.Key.Position = position
		x.Cost = cost
		return x
	}
	paths := localPaths{point(.09, .4), point(.115, .4008), point(.119, .4011), point(.14, .43)}
	// Path 2 is closer, but outside the window from the global minimum.
	if got, id := paths.closest(parent); id != 1 || got != paths[1] {
		t.Fatal(id, got)
	}
	parent.Cost = paths[0].Cost * (1 + nearTie)
	if got, id := paths.closest(parent); id != multiStarts || got != parent {
		t.Fatal("inclusive parent tie", id, got)
	}
	parent.Cost = math.Nextafter(parent.Cost, math.Inf(1))
	if _, id := paths.closest(parent); id != 1 {
		t.Fatal("outside tie", id)
	}
	paths[0].Cost = .35
	if got, id := paths.closest(parent); id != 0 || got != paths[0] {
		t.Fatal("clear improvement", id, got)
	}
	// A tied pair of movements must be resolved by training cost, even
	// when a more distant path has the absolute lowest training cost.
	paths = localPaths{point(.09, .35), point(.118, .3507), point(.122, .3501), point(.119, .351)}
	if got, id := paths.closest(parent); id != 2 || got != paths[2] {
		t.Fatal("equal movement", id, got)
	}
}

func TestMechanicalMove(t *testing.T) {
	a := calibration{Hz: 220, Stiffness: 1e9}
	b := a
	b.Mass = .008 * math.Pow(260/a.Hz, .15)
	if mechanicalMove(a, b) != 0 {
		t.Fatal("implicit mass")
	}
	b.Hammer = 4
	b.Stiffness *= 2
	b.Mass *= 1.15
	if d := mechanicalMove(a, b); math.Abs(d-.5) > 1e-12 || math.Abs(d-mechanicalMove(b, a)) > 1e-12 {
		t.Fatal(d)
	}
}

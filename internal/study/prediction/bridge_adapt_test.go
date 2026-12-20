package main

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Between promotion attempts, allow small gains to accumulate on an
// experimental branch. Pick ONE whole round, never winners from individual
// withheld keys or folds. Never build on an energy or outlier failure.
func bridgeBranch(history []bridgeRound, ref, from int) int {
	best := ref
	for n := max(ref+1, from); n < len(history); n++ {
		r := history[n]
		if r.Summary.Score >= history[best].Summary.Score {
			continue
		}
		safe := true
		for _, why := range r.GuardFailures {
			if why != "gain below 1%" && why != "fewer than 13 keys" {
				safe = false
			}
		}
		if safe {
			best = n
		}
	}
	return best
}

// Every cycle tests a fresh shared board, differential unison losses,
// an attack- or decay-focused search, a joint fit, then a consolidation
// pass. The comparator always remains the last accepted calibration.
func bridgeAdaptive(history []bridgeRound, ref int) bridgeTrial {
	n := len(history)
	cycle, step := (n-20)/5, (n-20)%5
	first := 20 + cycle*5
	branch := bridgeBranch(history, ref, first-5)
	m := history[branch].Summary
	p := bridgeTrial{Start: branch, Iterations: 48, Penalty: .00002}
	switch step {
	case 0:
		// After five or more misses, restart at the incumbent with a
		// different frequency spacing rather than continuing the same path.
		if n-ref > 5 {
			p.Start = ref
		}
		p.Modes = []int{80, 72, 64, 80}[cycle%4]
		p.T60 = []float64{.075, .125, .23, .09}[cycle%4]
		p.Offset = math.Mod(.38196601125*float64(cycle+1), 1)
		p.Arm = "mixed"
		if cycle%2 != 0 {
			p.Arm = "grid"
		}
		p.Iterations = 92
		p.Action = cycle%3 == 2
	case 1:
		p.Arm = []string{"balance", "coupling", "loss-tilt"}[cycle%3]
		p.Steps, p.Paths = 64, 3
	case 2:
		// Follow the weaker window. Alternate with an independent control
		// to re-evaluate that choice when the same window stays dominant.
		attack := m.Attack > m.Sustain && m.Decay <= 2
		if cycle%2 == 1 {
			attack = !attack
		}
		p.Arm = "ring"
		if attack {
			p.Arm = "strike"
		}
		p.Steps, p.Paths = 80, 3
	case 3:
		p.Arm = "full"
		p.Steps, p.Paths = 96+16*min(cycle, 4), 4
	case 4:
		// If the previous fit generalizes poorly, constrain subsequent moves
		// by the worse absolute increase on the two training dynamics.
		last := history[n-1]
		p.Arm = "robust"
		if last.Summary.Score < last.TrainingMean()+.04 && last.Summary.Score <= history[ref].Summary.Score {
			p.Arm = "full"
		}
		p.Steps, p.Paths = 112, 3
		p.Iterations = 80
		p.Penalty = .00005
	}
	p.Family = fmt.Sprintf("%s-%02d", p.Arm, cycle+1)
	if step == 4 {
		p.Family = "confirm-" + p.Family
	}
	return p
}
func (r bridgeRound) TrainingMean() float64 { return kit.Mean(r.Training) }

func TestBridgeAdaptive(t *testing.T) {
	history := make([]bridgeRound, 60)
	for i := range history {
		history[i].Summary = metrics{Score: .43, Attack: .5, Sustain: .4, Decay: 1.2}
		history[i].Training = []float64{.36}
	}
	history[16].Summary.Score = .42
	history[16].GuardFailures = []string{"gain below 1%"}
	history[17].Summary.Score = .4
	history[17].GuardFailures = []string{"energy"}
	if bridgeBranch(history[:20], 11, 15) != 16 {
		t.Fatal("unsafe research branch")
	}
	names := []string{}
	for n := 20; n < len(history); n++ {
		p := bridgeNext(history[:n], 11)
		if p.Start >= n || p.Start == 17 || slices.Contains(names, p.Family) {
			t.Fatal("bad branch", n, p)
		}
		names = append(names, p.Family)
		if (n-20)%5 == 0 && p.Start != 11 {
			t.Fatal("missed restart")
		}
	}
	if bridgeNext(history[:22], 11).Arm != "strike" || bridgeNext(history[:27], 11).Arm != "ring" {
		t.Fatal("window order")
	}
	history[20].Summary = metrics{Score: .39, Attack: .36, Sustain: .41}
	if p := bridgeNext(history[:22], 11); p.Arm != "ring" || p.Start != 20 {
		t.Fatal(p)
	}
	if bridgeTarget(metrics{Score: .2501}) || bridgeTarget(metrics{Score: .24, Decay: 3.01}) || !bridgeTarget(metrics{Score: .25, Decay: 3, Cents: 3, MaxExcess: 1e-10}) {
		t.Fatal("goal")
	}
}

func bridgeGroups(keys []calibration) bool {
	if len(keys)%6 != 0 {
		return false
	}
	for i, k := range keys {
		p := keys[i-i%6]
		if k.Held != p.Held || k.Weights != p.Weights || k.Low != p.Low || k.High != p.High || k.Decay != p.Decay {
			return false
		}
	}
	return true
}

func TestBridgeGroups(t *testing.T) {
	a := make([]calibration, 12)
	a[6].Low = 155
	if bridgeGroups(a) {
		t.Fatal("different filter")
	}
	for i := 6; i < 12; i++ {
		a[i].Low = 155
	}
	if !bridgeGroups(a) {
		t.Fatal("separate groups")
	}
	a[4].Held = 32
	if bridgeGroups(a) {
		t.Fatal("mixed folds")
	}
}

// Allow an extra margin over observed seconds per training render.
// A separate process timeout protects the cleanup window.
func bridgeReserve(p bridgeTrial, history []bridgeRound) time.Duration {
	per := .0016
	for _, r := range history {
		if r.TrainingRenders > 10000 {
			per = max(per, r.Seconds/float64(r.TrainingRenders))
		}
	}
	return time.Second * time.Duration(45+1.25*per*float64(288*p.Paths*(p.Steps+1)))
}

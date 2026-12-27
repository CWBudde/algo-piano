package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// The strings and hammers of 88 to 101 were fitted without the knock of the
// study in wide_knock_test.go and may have made up for the missing sound.
// Refit them with this knock in place. Each key uses the one that has not
// heard it, with its strengths unchanged.
//
//	old    the present fits
//	added  the same and the new knock
//	plain  old, searched on without the knock, as a control
//	knock  added, searched on with the knock
//	fresh  the whole search of second_direction_test.go again from random
//	       strings, with the knock and the same random numbers
//
// Plain and knock start from the same eight chains and get the same number
// of trials and the same random numbers. The refit helps if all points hold
// on the omitted strikes, averaged over both splits and three streams.
//
//  1. Knock is at least knockGain closer than added, as a mean of the keys.
//  2. It gains more on added than plain does on old.
//  3. On no key is it more than knockLoss worse than added.
//  4. No more of its fits fail the level or velocity check than of plain.
//
// Fresh decides nothing. It shows whether the other two stay close to
// the old strings. The rule was fixed before the first fit.
const (
	knockGain = .02
	knockLoss = .005
)

var knockStages = []struct{ chains, rounds int }{{16, 1000}, {8, 2000}}

// withKnock adds a knock to the filter from the hammer to the microphone.
func (b *secondBody) withKnock(k calibration, impact *impactLaw, p []bridgePole, g []float64) *secondBody {
	pulse, none := make([]float64, len(b.force)), make([]float64, len(b.force))
	pulse[0] = 1
	impact.apply(k, 127, pulse, none)
	c := *b
	c.force = slices.Clone(b.force)
	for i, a := range g {
		for n, x := range p[i].response(k, nil, pulse) {
			c.force[n] += a * x
		}
	}
	return &c
}

// knockSource is the added knock of a fit. It has not heard this key.
func knockSource(dir string, f *secondFit) wideJob {
	best := wideBest(dir)["wide"]
	j := limitsRead[wideJob](wideJob{Stage: "fit", Arm: "wide", Scope: "all", Held: f.run.Held, Stream: f.run.Stream, Omit: f.run.Key, Count: best.Count, Penalty: best.Penalty}.path(dir))
	kit.Assert(j.Omit == f.run.Key && j.Held == f.run.Held && j.Stream == f.run.Stream, "knock source")
	return j
}

func (f *secondFit) knocked(j wideJob) *secondFit {
	g, r := *f, &f.run
	g.body = f.body.withKnock(r.panel.keys[r.index], r.panel.banks[r.index].Impact, widePoles(j.Arm, j.Count), j.Gains)
	return &g
}

func (f *secondFit) knockPath(dir, arm string) string {
	return filepath.Join(dir, fmt.Sprintf("knockfit-%s-%d-%d-%d.json", arm, f.run.Key, f.run.Held, f.run.Stream))
}

// rescore gives a chain the score of this fit.
func (f *secondFit) rescore(c lawChain) lawChain {
	c = c.clone()
	w := f.worker(c.Keys[0])
	defer w.close()
	x := c.Keys[0].X
	c.Cost[0], c.Violation[0] = f.run.target.score(w.bench, &w.meter, x, nil)
	c.Touch[0] = c.Violation[0] <= omitTol && refitSmooth(w.bench.refitSweep(x, false))
	return c
}

func (f *secondFit) stored(dir string) []lawChain {
	s := limitsRead[secondState](f.path(dir))
	kit.Assert(s.Stage == len(secondStages) && len(s.Chains) == 8, "knock start")
	return s.Chains
}

// knockSearch runs one arm. Finished stages are kept.
func (f *secondFit) knockSearch(t *testing.T, dir, arm string, start []lawChain) {
	var s secondState
	path := f.knockPath(dir, arm)
	stages := knockStages
	if arm == "fresh" {
		stages = secondStages
	}
	if kit.Exists(path) {
		s = limitsRead[secondState](path)
	} else if arm == "fresh" {
		s.Chains = make([]lawChain, secondDraws)
		kit.Parallel(len(s.Chains), runtime.GOMAXPROCS(0), func(i int) { s.Chains[i] = f.draw(i) })
	} else {
		s.Chains = start
	}
	for ; s.Stage < len(stages); s.Stage++ {
		p := stages[s.Stage]
		next := make([]lawChain, p.chains)
		order := omitBest(s.Chains)
		kit.Parallel(p.chains, runtime.GOMAXPROCS(0), func(j int) {
			rng := f.rng(1+s.Stage, j)
			if arm != "fresh" {
				rng = rand.New(rand.NewPCG(uint64(918273+1000*f.run.Stream+f.run.Key), uint64(f.run.Held+1000*(s.Stage+4*j))))
			}
			next[j] = f.climb(rng, p.rounds, s.Chains[order[j%len(order)]])
		})
		s.Chains = next
		limitsSave(path, secondState{s.Stage + 1, next})
		best := &next[omitBest(next)[0]]
		t.Logf("%s %d %d %d stage %d: training %.5f, passes %v", arm, f.run.Key, f.run.Held, f.run.Stream, s.Stage+1, best.objective(), omitPasses(best))
	}
}

// TestKnockRefitFit runs plain and knock of all fits of a process and then
// fresh. REFIT_SHARD=i/n assigns every nth fit to one process.
func TestKnockRefitFit(t *testing.T) {
	in, d := lawData(t)
	shard, shards := 0, 1
	if v := os.Getenv("REFIT_SHARD"); v != "" {
		kit.Must(fmt.Sscanf(v, "%d/%d", &shard, &shards))
	}
	fits := secondLoad(in, d, secondKeys, []string{"two"}, func(n int) bool { return n%shards == shard })
	for _, arms := range [][]string{{"plain", "knock"}, {"fresh"}} {
		for _, f := range fits {
			for _, arm := range arms {
				g := f
				start := f.stored(in.dir)
				old := start[omitBest(start)[0]].objective()
				if arm != "plain" {
					j := knockSource(in.dir, f)
					g, old = f.knocked(j), j.Heard
				}
				// The fast bench has to repeat the scores of both studies.
				first := g.rescore(start[omitBest(start)[0]])
				kit.Assert(math.Abs(first.objective()-old) < 1e-6, "knock objective")
				for i := range start {
					start[i] = g.rescore(start[i])
				}
				t.Logf("%s %d %d %d start: training %.5f, passes %v", arm, f.run.Key, f.run.Held, f.run.Stream, first.objective(), omitPasses(&first))
				g.knockSearch(t, in.dir, arm, start)
			}
		}
	}
}

// TestKnockRefitVerify is the only step that reads an omitted strike. It
// solves all strikes directly.
func TestKnockRefitVerify(t *testing.T) {
	in, d := lawData(t)
	fits := secondLoad(in, d, secondKeys, []string{"two"}, func(int) bool { return true })
	arms := []string{"old", "added", "plain", "knock", "fresh"}
	sets, scores := make([]string, len(fits)*len(arms)), make([]string, len(fits)*len(arms))
	kit.Parallel(len(sets), runtime.GOMAXPROCS(0), func(n int) {
		f, arm := fits[n/len(arms)], arms[n%len(arms)]
		chains := f.stored(in.dir)
		if arm != "old" && arm != "added" {
			s := limitsRead[secondState](f.knockPath(in.dir, arm))
			kit.Assert(len(s.Chains) == 8 && (arm == "fresh" && s.Stage == len(secondStages) || arm != "fresh" && s.Stage == len(knockStages)), "knock stage")
			chains = s.Chains
		}
		c := chains[omitBest(chains)[0]]
		f.check(&c)
		j := knockSource(in.dir, f)
		poles, gains := widePoles(j.Arm, j.Count), j.Gains
		g := f
		if arm == "old" || arm == "plain" {
			poles, gains = nil, nil
		} else {
			g = f.knocked(j)
		}
		again := g.rescore(c)
		kit.Assert(arm == "added" || math.Abs(again.objective()-c.objective()) < 1e-7 && omitPasses(&again) == omitPasses(&c), "knock repeats")
		tag := fmt.Sprintf("%s,%d,%d,%d", arm, f.run.Key, f.run.Held, f.run.Stream)
		var row strings.Builder
		var heard float64
		for _, s := range f.strikes(in, d, &c, true) {
			part := s.parts(s.render(poles, gains))
			if s.v != f.run.Held {
				heard += kit.Sum(part[:]) / 2
			}
			fmt.Fprintf(&row, "%s,%d", tag, s.v)
			for _, x := range part {
				fmt.Fprintf(&row, ",%.9g", x)
			}
			row.WriteString("\n")
		}
		kit.Assert(math.Abs(heard-again.objective()) < 1e-6, "knock objective")
		scores[n] = row.String()
		sets[n] = fmt.Sprintf("%s,%d,%d,%d,%.9g,%.9g,%d\n", tag, c.Start, c.Tried, c.Accepted, again.objective(), again.excess(), b2i(omitPasses(&again)))
	})
	feltWrite(in.dir, "refits", "Arm,Key,Held,Stream,Start,Tried,Accepted,Objective,Violation,Passes", sets)
	feltWrite(in.dir, "refit", "Arm,Key,Held,Stream,Velocity,EarlyBelow,EarlyAround,EarlyAbove,LateBelow,LateAround,LateAbove", scores)
}

// Adding a knock to the filter equals a body with these resonances.
func TestKnockRefit(t *testing.T) {
	k := calibration{Key: 98, Hz: 2350, Low: 55, High: 8900, Decay: 1}
	bank := bridgeBody{Reaction: true, Poles: append(bridgeBank(80, .4, 0, false), impactModes(true)...), Impact: &impactLaw{Scale: 11, Lag: 7}}
	for i := range bank.Poles {
		bank.Gains = append(bank.Gains, math.Sin(float64(i)))
	}
	filter := func(b bridgeBody) []float64 {
		pulse, none := make([]float64, 48000), make([]float64, 48000)
		pulse[0] = 1
		b.Impact.apply(k, 127, pulse, none)
		return b.mix(k, none, pulse)
	}
	more, p := bank, widePoles("wide", 12)
	var g []float64
	for i := range p {
		g = append(g, math.Cos(float64(3*i)))
	}
	more.Poles, more.Gains = append(slices.Clone(bank.Poles), p...), append(slices.Clone(bank.Gains), g...)
	old, want := filter(bank), filter(more)
	b := &secondBody{force: old}
	got := b.withKnock(k, bank.Impact, p, g).force
	if e := kit.Norm(kit.Sub(got, want)) / kit.Norm(want); !(e < 1e-9) || kit.Norm(kit.Sub(old, want)) < .1*kit.Norm(want) || kit.Norm(kit.Sub(b.force, old)) != 0 {
		t.Fatal(e)
	}
}

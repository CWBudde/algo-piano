package main

import (
	"fmt"
	"math"
	"runtime"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// check confirms that a fit is complete and that only strings and hammer
// differ from the seed.
func (f *pullFit) check() {
	kit.Assert(len(f.Laws) == pullRounds && len(f.Chains) == pullRounds, "pull rounds")
	for round, keys := range f.Chains {
		kit.Assert(f.Laws[round] == f.law(round), "pull law")
		kit.Assert(len(keys) == len(f.runs), "pull keys")
		for i, chains := range keys {
			kit.Assert(len(chains) == pullChains(round), "pull chains")
			r := f.with(f.Laws[round], i)
			for _, c := range chains {
				kit.Assert(len(c.Keys) == 1, "pull chain")
				p, y := c.Keys[0], r.seed.X
				y.K.Cents, y.K.Skew, y.K.Strength, y.K.Corner, y.K.CouplingTilt, y.K.Slope = p.X.K.Cents, p.X.K.Skew, p.X.K.Strength, p.X.K.Corner, p.X.K.CouplingTilt, p.X.K.Slope
				kit.Assert(r.apply(c.Law, y) == p.X && p.X == omitPlain(p.X), "pull setting")
				kit.Assert(math.Abs(c.Pull-r.pull(p.X)) <= 1e-12*(1+c.Pull), "pull penalty")
			}
		}
	}
}

// The strikes that were hidden from a fit but belong to its split. This
// decides the strength and never reads the omitted strike of a split.
func TestHammerPullChoose(t *testing.T) {
	in, d := lawData(t)
	type job struct {
		f   *pullFit
		key int
	}
	var jobs []job
	var search []string
	for _, f := range pullFits(in, d) {
		f.check()
		for round := range f.Chains {
			for i, c := range f.winners(round + 1) {
				tried := 0
				for _, q := range f.Chains[round][i] {
					tried += q.Tried
				}
				search = append(search, fmt.Sprintf("%g,%d,%d,%d,%d,%d,%g,%d,%.12g,%.12g,%.12g,%d,%.9g\n", f.Strength, f.Held, f.Skip, f.Stream, round+1, f.runs[i].Key, 2.5+.5*float64(c.Law.HalfSteps), tried, c.objective(), c.Pull, c.excess(), b2i(omitPasses(c)), f.Laws[round].distance(c.Keys[0].X)))
			}
		}
		if f.Skip != 0 {
			for i := range f.runs {
				jobs = append(jobs, job{f, i})
			}
		}
	}
	rows := make([]string, len(jobs))
	kit.Parallel(len(jobs), runtime.GOMAXPROCS(0), func(j int) {
		f, r := jobs[j].f, jobs[j].f.runs[jobs[j].key]
		c := f.winners(pullRounds)[jobs[j].key]
		p := c.Keys[0]
		w := r.worker(p)
		defer w.close()
		cost, violation := r.target.score(w.bench, &w.meter, p.X, nil)
		kit.Assert(math.Abs(cost-c.Cost[0]) < 1e-9*c.Cost[0] && math.Abs(violation-c.Violation[0]) < 1e-9*(1+violation), "pull objective")
		kit.Assert(f.Skip != f.Held && r.target.refs[slices.Index(grandGrid, f.Skip)] == nil, "pull hidden strike")
		take := d.Targets[r.Key][slices.Index(grandGrid, f.Skip)]
		z := w.meter.measure(w.bench.render(p.X, f.Skip), view{take.Mono, take.Power})
		rows[j] = fmt.Sprintf("%g,%d,%d,%d,%d,%.12g,%.12g\n", f.Strength, r.Key, f.Held, f.Skip, f.Stream, math.Sqrt(cost), z.Score)
	})
	feltWrite(in.dir, "search", "Strength,Held,Hidden,Stream,Round,Key,Exponent,Tried,Objective,Pull,Violation,Passes,Distance", search)
	feltWrite(in.dir, "hidden", "Strength,Key,Held,Hidden,Stream,Heard,Score", rows)
}

// The only step that reads an omitted strike. The arms are the strengths.
func TestHammerPullVerify(t *testing.T) {
	in, d := lawData(t)
	boards := map[[2]int]*boardFit{}
	for stream := range lawStreams {
		for _, held := range heightsSplits {
			b := boardLoad(in, d, held, stream)
			b.runs = b.runs[:slices.Index(boardKeys, middleTop)+1]
			boards[[2]int{held, stream}] = b
		}
	}
	var cases []boardCase
	for _, f := range pullFits(in, d) {
		if f.Skip != 0 {
			continue
		}
		f.check()
		b := boards[[2]int{f.Held, f.Stream}]
		for i, c := range f.winners(pullRounds) {
			cases = append(cases, boardCase{fmt.Sprint(f.Strength), b, i, b.old, c.Keys[0], c.Cost[0], c.Violation[0]})
		}
	}
	scores, sets := boardMeasure(in, d, cases)
	feltWrite(in.dir, "settings", "Arm,Key,Held,Stream,Exponent,Objective,Violation,Level32,Level80,Level127,Peak,Drop,Strings", sets)
	feltWrite(in.dir, "scores", "Arm,Key,Held,Stream,Velocity,Score,Attack,Upper,Tail,Below,Around,Above,SourceBelow,SourceLateDB,ModelLateDB,Speed,Samples,Residual,Error", scores)
}

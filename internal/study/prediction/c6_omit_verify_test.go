package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func loadOmit(dir string, r *omitRun) {
	q := new(omitRun)
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(r.path(dir))), q))
	kit.Assert(q.Arm == r.Arm && q.Key == r.Key && q.Stream == r.Stream && slices.Equal(q.Limits, r.Limits), "omit identity")
	for s, n := range []int{lawSteps * (1 + lawSpread), lawSteps, lawFinal} {
		kit.Assert(len(q.Stages[s]) == n, "omit coverage")
		for j, c := range q.Stages[s] {
			kit.Assert(len(c.Keys) == len(r.keys) && (s == 2 || c.Law.HalfSteps == j%lawSteps-2), "omit chain")
			for i, p := range c.Keys {
				// Only the law and local regulation may differ from the seed.
				y := omitApply(c.Law, r.seeds[i].X)
				y.K.GapLeft, y.K.GapRight, y.S.Face = p.X.K.GapLeft, p.X.K.GapRight, p.X.S.Face
				kit.Assert(y == p.X && p.Loss == r.seeds[i].Loss, "omit setting")
				kit.Assert(r.Arm != "plain" || p.X == omitPlain(p.X), "omit regulation")
			}
		}
	}
	r.Stages = q.Stages
}

func (r *omitRun) winner() *lawChain { return &r.Stages[2][omitBest(r.Stages[2])[0]] }

type omitCase struct {
	set             string
	fold, key       int // fold is the omitted key of a law, else the key itself
	stream          int
	point           jointPoint
	cost, violation float64 // as recorded, negative for predictions
}

// The only step that reads a recording of an omitted key next to a
// prediction. Every winner is frozen.
func TestC6OmitVerify(t *testing.T) {
	in, d := lawData(t)
	runs := omitRuns(in, d)
	keys := []int{76, 81, 84, 88, 93}
	targets := make([]*omitTarget, len(keys))
	var cases []omitCase
	kit.Parallel(len(keys), runtime.GOMAXPROCS(0), func(j int) {
		i := omitIndex(in.s, keys[j])
		b := lawStrings(in.s, i, in.seed(i))
		targets[j] = omitTargetOf(in, d, keys[j], b)
	})
	for _, k := range keys {
		cases = append(cases, omitCase{"reference", k, k, 0, in.seed(omitIndex(in.s, k)), -1, -1})
	}
	own := map[[2]int]*lawChain{}
	var search []string
	for _, r := range runs {
		loadOmit(in.dir, r)
		for s, chains := range r.Stages {
			for j := range chains {
				c := &chains[j]
				search = append(search, fmt.Sprintf("%s,%d,%d,%d,%d,%d,%g,%d,%d,%g,%g,%d,%s\n", r.Arm, r.Key, r.Stream, s+1, j, c.Start, 2.5+.5*float64(c.Law.HalfSteps), c.Tried, c.Accepted, c.objective(), c.excess(), b2i(omitPasses(c)), c.Law.limits()))
			}
		}
		c := r.winner()
		set := r.Arm
		if set == "law" {
			set = "train"
		}
		if set == "own" {
			own[[2]int{r.Key, r.Stream}] = c
		}
		for i, k := range r.keys {
			cases = append(cases, omitCase{set, r.Key, k, r.Stream, c.Keys[i], c.Cost[i], c.Violation[i]})
		}
	}
	for _, r := range runs {
		if r.Arm != "law" {
			continue
		}
		f := omitFolds[slices.IndexFunc(omitFolds, func(f omitFold) bool { return f.key == r.Key })]
		seed := in.seed(omitIndex(in.s, r.Key))
		between := omitBetween(own[[2]int{f.lo, r.Stream}].Keys[0].X, own[[2]int{f.hi, r.Stream}].Keys[0].X, r.Key)
		for _, p := range []struct {
			set string
			law hammerLaw
		}{{"law", r.winner().Law}, {"neighbour", between}} {
			cases = append(cases, omitCase{p.set, r.Key, r.Key, r.Stream, jointPoint{X: omitApply(p.law, omitPlain(seed.X)), Loss: seed.Loss}, -1, -1})
		}
	}
	scores, curves, sets := make([]string, len(cases)), make([]string, len(cases)), make([]string, len(cases))
	kit.Parallel(len(cases), runtime.GOMAXPROCS(0), func(j int) {
		c := cases[j]
		x := c.point.X
		k, i := x.K, omitIndex(in.s, c.key)
		target := targets[slices.Index(keys, c.key)]
		p, n := feltPanel(in.s, in.s.Keys[i], x)
		b := p.prepareLoss(n, c.point.Loss)
		defer b.close()
		m := newInverseMeter(k)
		defer m.fft.plan.Close()
		q := newLawBench(&b).clone()
		cost, violation := target.score(q, &m, x, nil)
		q.close()
		kit.Assert(cost < 1e4, "omit prediction has no rebound")
		kit.Assert(c.cost < 0 || math.Abs(cost-c.cost) < 1e-9*c.cost && math.Abs(violation-c.violation) < 1e-9*(1+violation), "omit objective")
		s := b.combinedStep(x, 100)
		tag := fmt.Sprintf("%s,%d,%d,%d", c.set, c.fold, c.key, c.stream)
		sets[j] = fmt.Sprintf("%s,%g,%g,%g,%g,%g,%g\n", tag, 2.5+.5*float64(k.HalfSteps), math.Sqrt(cost), violation, target.limit, s.Peak, s.Range-target.rise-target.shift(x, 32))
		var score, curve strings.Builder
		for l, v := range grandGrid {
			speed := oldSpeed(k, v)
			f := b.mech.Forces(k, x.S, speed, launchG, letOff)
			h, r, a := c.point.Loss.Impact(x.S, p.keys, n, speed, launchG, letOff, p.b.Modes, p.shape, 120, p.mass, false)
			kit.Assert(inverseReversal(f, k.Mass, speed) && a.MaxResidual < 1e-10 && a.Work > 0 && a.FeltLoss >= 0 && a.FeltStored == 0 && slices.Min(h) >= 0, "omit energy")
			bank := in.s.Bodies[i]
			bank.Impact.apply(k, v, h, r)
			y := bank.mix(k, r, h)
			diff := kit.Norm(kit.Sub(b.full.render(f, 48000), y)) / kit.Norm(y)
			kit.Assert(diff < 1e-8, "omit waveform")
			ref := target.strikes[l].ref
			q := m.measure(y, ref)
			_, late := contrastRatios(k, globalfit.FrameSpectra(y))
			first, source := contrastRatios(k, ref.power)
			fmt.Fprintf(&score, "%s,%d,%g,%g,%g,%g,%g,%g,%d,%g,%g,%g,%g,%g\n", tag, v, q.Level, q.Level-target.shift(x, v), q.Score, q.Attack, q.Upper, speed, len(f[0]), first, source, late, a.MaxResidual, diff)
			for i := range q.Curve {
				fmt.Fprintf(&curve, "%s,%d,%d,%g,%g\n", tag, v, i, q.Curve[i], q.Second[i])
			}
		}
		scores[j], curves[j] = score.String(), curve.String()
	})
	feltWrite(in.dir, "search", "Arm,Key,Stream,Stage,Chain,Start,Exponent,Tried,Accepted,Objective,Violation,Passes,Bounds", search)
	feltWrite(in.dir, "settings", "Set,Fold,Key,Stream,Exponent,Objective,Violation,Limit,Peak,Rise", sets)
	feltWrite(in.dir, "scores", "Set,Fold,Key,Stream,Velocity,Level,Efficiency,Score,Attack,Upper,Speed,Samples,SourceFirstDB,SourceLateDB,ModelLateDB,Residual,Error", scores)
	feltWrite(in.dir, "curves", "Set,Fold,Key,Stream,Velocity,Frame,H1,H2", curves)
}

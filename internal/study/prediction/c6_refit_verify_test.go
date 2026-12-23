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

// load reads the finished stages of a fit.
func (r *refitRun) load(dir string) *refitRun {
	q := new(refitRun)
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(r.path(dir))), q))
	kit.Assert(q.Arm == r.Arm && q.Goal == r.Goal && q.Key == r.Key && q.Held == r.Held && q.Stream == r.Stream, "refit identity")
	for s, n := range []int{lawSteps * (1 + lawSpread), lawSteps, refitFinal} {
		kit.Assert(len(q.Stages[s]) == n, "refit coverage")
	}
	r.Stages = q.Stages
	return q
}

// loadRefit also checks that only strings, hammer law and regulation differ
// from the seed.
func loadRefit(dir string, r *refitRun) {
	q := r.load(dir)
	kit.Assert(math.Abs(q.Limit-r.Limit) < 1e-9, "refit identity")
	for s, chains := range r.Stages {
		for j, c := range chains {
			kit.Assert(len(c.Keys) == 1 && (s == 2 || c.Law.HalfSteps == j%lawSteps-2), "refit chain")
			p := c.Keys[0]
			y := r.seed.X
			y.K.Cents, y.K.Skew, y.K.Strength, y.K.Corner, y.K.CouplingTilt, y.K.Slope = p.X.K.Cents, p.X.K.Skew, p.X.K.Strength, p.X.K.Corner, p.X.K.CouplingTilt, p.X.K.Slope
			y = r.apply(c.Law, y)
			if r.copied() {
				kit.Assert(y == p.X || heightsMirror(y) == p.X, "refit setting")
				continue
			}
			kit.Assert(heightsCopy(y, p.X) == p.X, "refit setting")
			kit.Assert(r.Arm == "free" || p.X == omitPlain(p.X), "refit regulation")
		}
	}
}

func (r *refitRun) winner() *lawChain { return &r.Stages[2][omitBest(r.Stages[2])[0]] }

var refitNames = [9]string{"cents", "skew", "loss", "loss", "loss", "load", "corner", "tilt", "slope"}

// refitBounds names the string parameters at a limit of the search. A zero
// load or slope switches the term off.
func refitBounds(p jointPoint) string {
	var out []string
	for i, v := range refitValues(&p) {
		a := refitAxes[i]
		if (v <= a.lo+1e-12 && i != 5 && i != 8 || v >= a.hi-1e-12) && !slices.Contains(out, refitNames[i]) {
			out = append(out, refitNames[i])
		}
	}
	return strings.Join(out, "+")
}

// refitLocal returns the wire heights in mm and the two shapes of the force
// across the face.
func refitLocal(x feltSetting) [4]float64 {
	v := [4]float64{1000 * x.K.GapLeft, 1000 * x.K.GapRight}
	if f := x.S.Face; f != ([3]float64{}) {
		v[2], v[3] = (f[0]-f[2])/2, (1-f[1])/2
	}
	return v
}

type refitCase struct {
	set             string
	run             *refitRun
	point           jointPoint
	cost, violation float64 // as recorded, negative for the existing fits
}

// The only step that reads an omitted strike. Every winner is frozen. The
// complete panel is rebuilt for every fit without the reduced support.
func TestC6RefitVerify(t *testing.T) {
	in, d := lawData(t)
	runs := refitRuns(in, d)
	var cases []refitCase
	var search []string
	for _, r := range runs {
		if r.Arm == "free" && r.Goal == "limits" && r.Stream == 0 {
			cases = append(cases, refitCase{"existing", r, r.seed, -1, -1})
		}
	}
	local := map[[2]int]map[string][][4]float64{} // key and split, goal
	for _, r := range runs {
		loadRefit(in.dir, r)
		for s, chains := range r.Stages {
			for j := range chains {
				c := &chains[j]
				search = append(search, fmt.Sprintf("%s,%s,%d,%d,%d,%d,%d,%d,%g,%d,%d,%.12g,%.12g,%d,%s\n", r.Arm, r.Goal, r.Key, r.Held, r.Stream, s+1, j, c.Start, 2.5+.5*float64(c.Law.HalfSteps), c.Tried, c.Accepted, c.objective(), c.excess(), b2i(omitPasses(c)), c.Law.limits()))
			}
		}
		c := r.winner()
		cases = append(cases, refitCase{r.Arm, r, c.Keys[0], c.Cost[0], c.Violation[0]})
		if r.Arm == "free" {
			k := [2]int{r.Key, r.Held}
			if local[k] == nil {
				local[k] = map[string][][4]float64{}
			}
			local[k][r.Goal] = append(local[k][r.Goal], refitLocal(c.Keys[0].X))
		}
	}
	// Publish how far the regulation differs between streams and splits, not
	// the fitted values.
	var spread []string
	for _, goal := range refitGoals {
		for _, key := range refitKeys {
			for a, name := range []string{"left", "right", "side", "middle"} {
				var streams float64
				var means []float64
				for _, held := range refitSplits {
					var v []float64
					for _, q := range local[[2]int{key, held}][goal] {
						v = append(v, q[a])
					}
					kit.Assert(len(v) == lawStreams, "refit spread")
					streams += (slices.Max(v) - slices.Min(v)) / float64(len(refitSplits))
					means = append(means, kit.Mean(v))
				}
				span := []float64{.3, .3, .4, .24}[a]
				spread = append(spread, fmt.Sprintf("%s,%d,%s,%.6g,%.6g\n", goal, key, name, streams/span, (slices.Max(means)-slices.Min(means))/span))
			}
		}
	}
	scores, curves, sets := make([]string, len(cases)), make([]string, len(cases)), make([]string, len(cases))
	kit.Parallel(len(cases), runtime.GOMAXPROCS(0), func(j int) {
		c := cases[j]
		r, x := c.run, c.point.X
		panel := r.Held
		if panel == 0 {
			panel = omitPanel
		}
		k, i := x.K, keyIndices(in.s, r.Key)[slices.Index(grandGrid, panel)]
		p, n := feltPanel(in.s, in.s.Keys[i], x)
		b := p.prepareLoss(n, c.point.Loss)
		defer b.close()
		m := newInverseMeter(k)
		defer m.fft.plan.Close()
		q := newLawBench(&b).clone()
		cost, violation := r.target.score(q, &m, x, nil)
		q.close()
		kit.Assert(cost < 1e4, "refit has no rebound")
		kit.Assert(c.cost < 0 || math.Abs(cost-c.cost) < 1e-9*c.cost && math.Abs(violation-c.violation) < 1e-9*(1+violation), "refit objective")
		peak, drop := b.refitSweep(x, true)
		tag := fmt.Sprintf("%s,%s,%d,%d,%d", c.set, r.Goal, r.Key, r.Held, r.Stream)
		sets[j] = fmt.Sprintf("%s,%g,%.12g,%.12g,%.12g,%.9g,%.9g,%s\n", tag, 2.5+.5*float64(k.HalfSteps), math.Sqrt(cost), violation, r.Limit, peak, drop, refitBounds(c.point))
		var score, curve strings.Builder
		for l, v := range grandGrid {
			speed := oldSpeed(k, v)
			f := b.mech.Forces(k, x.S, speed, launchG, letOff)
			h, z, a := c.point.Loss.Impact(x.S, p.keys, n, speed, launchG, letOff, p.b.Modes, p.shape, 120, p.mass, false)
			kit.Assert(inverseReversal(f, k.Mass, speed) && a.MaxResidual < 1e-10 && a.Work > 0 && a.FeltLoss >= 0 && a.FeltStored == 0 && slices.Min(h) >= 0, "refit energy")
			bank := in.s.Bodies[i]
			bank.Impact.apply(k, v, h, z)
			y := bank.mix(k, z, h)
			diff := kit.Norm(kit.Sub(b.full.render(f, 48000), y)) / kit.Norm(y)
			kit.Assert(diff < 1e-8, "refit waveform")
			take := d.Targets[r.Key][l]
			ref := view{take.Mono, take.Power}
			s := m.measure(y, ref)
			_, late := contrastRatios(k, globalfit.FrameSpectra(y))
			first, source := contrastRatios(k, ref.power)
			fmt.Fprintf(&score, "%s,%d,%.12g,%.12g,%.12g,%.12g,%.12g,%.12g,%d,%.9g,%.9g,%.9g,%.3g,%.3g\n", tag, v, s.Level, s.Level-r.target.shift(x, v), s.Score, s.Attack, s.Upper, speed, len(f[0]), first, source, late, a.MaxResidual, diff)
			for i := range s.Curve {
				fmt.Fprintf(&curve, "%s,%d,%d,%.10g,%.10g\n", tag, v, i, s.Curve[i], s.Second[i])
			}
		}
		scores[j], curves[j] = score.String(), curve.String()
	})
	feltWrite(in.dir, "search", "Arm,Goal,Key,Held,Stream,Stage,Chain,Start,Exponent,Tried,Accepted,Objective,Violation,Passes,Bounds", search)
	feltWrite(in.dir, "settings", "Arm,Goal,Key,Held,Stream,Exponent,Objective,Violation,Limit,Peak,Drop,Strings", sets)
	feltWrite(in.dir, "scores", "Arm,Goal,Key,Held,Stream,Velocity,Level,Efficiency,Score,Attack,Upper,Speed,Samples,SourceFirstDB,SourceLateDB,ModelLateDB,Residual,Error", scores)
	feltWrite(in.dir, "curves", "Arm,Goal,Key,Held,Stream,Velocity,Frame,H1,H2", curves)
	feltWrite(in.dir, "regulation", "Goal,Key,Parameter,Streams,Splits", spread)
}

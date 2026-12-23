package main

import (
	"fmt"
	"math"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// heightsApart is the mean difference of heights and face as a share of
// their ranges. The fit cannot tell the outer wires apart, so swap them if
// that brings the two closer.
func heightsApart(a, b feltSetting) float64 {
	apart := func(b feltSetting) (d float64) {
		x, y := refitLocal(a), refitLocal(b)
		for i, span := range []float64{.3, .3, .4, .24} {
			d += math.Abs(x[i]-y[i]) / span / 4
		}
		return
	}
	return min(apart(b), apart(heightsMirror(b)))
}

// The only step that reads an omitted strike. Every winner is frozen. The
// arm own is measured on its training strikes alone.
func TestWireHeightsVerify(t *testing.T) {
	in, d := lawData(t)
	runs := heightsRuns(in, d, "even", "free", "own", "other")
	var cases []refitCase
	var search []string
	for _, r := range runs {
		if r.Arm == "free" && r.Stream == 0 {
			cases = append(cases, refitCase{"existing", r, r.seed, -1, -1})
		}
	}
	free := map[[3]int]feltSetting{} // key, split, stream
	for _, r := range runs {
		loadRefit(in.dir, r)
		for s, chains := range r.Stages {
			for j := range chains {
				c := &chains[j]
				search = append(search, fmt.Sprintf("%s,%d,%d,%d,%d,%d,%d,%g,%d,%d,%.12g,%.12g,%d,%s\n", r.Arm, r.Key, r.Held, r.Stream, s+1, j, c.Start, 2.5+.5*float64(c.Law.HalfSteps), c.Tried, c.Accepted, c.objective(), c.excess(), b2i(omitPasses(c)), c.Law.limits()))
			}
		}
		c := r.winner()
		cases = append(cases, refitCase{r.Arm, r, c.Keys[0], c.Cost[0], c.Violation[0]})
		if r.Arm == "free" {
			free[[3]int{r.Key, r.Held, r.Stream}] = c.Keys[0].X
		}
	}
	// Publish how far heights and face differ, not the fitted values.
	var apart []string
	for _, key := range heightsKeys {
		var streams, splits, keys []float64
		for s := range lawStreams {
			for q := range lawStreams {
				splits = append(splits, heightsApart(free[[3]int{key, 80, s}], free[[3]int{key, 127, q}]))
				for _, held := range heightsSplits {
					if s < q {
						streams = append(streams, heightsApart(free[[3]int{key, held, s}], free[[3]int{key, held, q}]))
					}
					for _, k := range heightsKeys {
						if k != key {
							keys = append(keys, heightsApart(free[[3]int{key, held, s}], free[[3]int{k, held, q}]))
						}
					}
				}
			}
		}
		apart = append(apart, fmt.Sprintf("%d,%.6g,%.6g,%.6g\n", key, kit.Mean(streams), kit.Mean(splits), kit.Mean(keys)))
	}
	scores, curves, sets := make([]string, len(cases)), make([]string, len(cases)), make([]string, len(cases))
	kit.Parallel(len(cases), runtime.GOMAXPROCS(0), func(j int) {
		c := cases[j]
		r, x := c.run, c.point.X
		k, i := x.K, keyIndices(in.s, r.Key)[slices.Index(grandGrid, r.Held)]
		p, n := feltPanel(in.s, in.s.Keys[i], x)
		b := p.prepareLoss(n, c.point.Loss)
		defer b.close()
		m := newInverseMeter(k)
		defer m.fft.plan.Close()
		q := newLawBench(&b).clone()
		defer q.close()
		cost, violation := r.target.score(q, &m, x, nil)
		kit.Assert(cost < 1e4, "heights have no rebound")
		kit.Assert(c.cost < 0 || math.Abs(cost-c.cost) < 1e-9*c.cost && math.Abs(violation-c.violation) < 1e-9*(1+violation), "heights objective")
		peak, drop := b.refitSweep(x, true)
		tag := fmt.Sprintf("%s,%d,%d,%d", c.set, r.Key, r.Held, r.Stream)
		var level []float64
		var score, curve strings.Builder
		for l, v := range grandGrid {
			speed := oldSpeed(k, v)
			f := b.mech.Forces(k, x.S, speed, launchG, letOff)
			h, z, a := c.point.Loss.Impact(x.S, p.keys, n, speed, launchG, letOff, p.b.Modes, p.shape, 120, p.mass, false)
			kit.Assert(inverseReversal(f, k.Mass, speed) && a.MaxResidual < 1e-10 && a.Work > 0 && a.FeltLoss >= 0 && a.FeltStored == 0 && slices.Min(h) >= 0, "heights energy")
			bank := in.s.Bodies[i]
			bank.Impact.apply(k, v, h, z)
			y := bank.mix(k, z, h)
			diff := kit.Norm(kit.Sub(b.full.render(f, 48000), y)) / kit.Norm(y)
			kit.Assert(diff < 1e-8, "heights waveform")
			level = append(level, refitLevel(y)-r.target.level[l]-r.target.shift(x, v))
			if c.set == "own" && v == r.Held {
				continue
			}
			take := d.Targets[r.Key][l]
			ref := view{take.Mono, take.Power}
			s := m.measure(y, ref)
			_, late := contrastRatios(k, globalfit.FrameSpectra(y))
			_, source := contrastRatios(k, ref.power)
			fmt.Fprintf(&score, "%s,%d,%.12g,%.12g,%.12g,%.9g,%.9g,%.12g,%d,%.3g,%.3g\n", tag, v, s.Score, s.Attack, s.Upper, source, late, speed, len(f[0]), a.MaxResidual, diff)
			for i := range s.Curve {
				fmt.Fprintf(&curve, "%s,%d,%d,%.10g,%.10g\n", tag, v, i, s.Curve[i], s.Second[i])
			}
		}
		sets[j] = fmt.Sprintf("%s,%g,%.12g,%.12g,%.12g,%.12g,%.12g,%.9g,%.9g,%s\n", tag, 2.5+.5*float64(k.HalfSteps), math.Sqrt(cost), violation, level[0], level[1], level[2], peak, drop, refitBounds(c.point))
		scores[j], curves[j] = score.String(), curve.String()
	})
	feltWrite(in.dir, "search", "Arm,Key,Held,Stream,Stage,Chain,Start,Exponent,Tried,Accepted,Objective,Violation,Passes,Bounds", search)
	feltWrite(in.dir, "settings", "Arm,Key,Held,Stream,Exponent,Objective,Violation,Level32,Level80,Level127,Peak,Drop,Strings", sets)
	feltWrite(in.dir, "scores", "Arm,Key,Held,Stream,Velocity,Score,Attack,Upper,SourceLateDB,ModelLateDB,Speed,Samples,Residual,Error", scores)
	feltWrite(in.dir, "curves", "Arm,Key,Held,Stream,Velocity,Frame,H1,H2", curves)
	feltWrite(in.dir, "apart", "Key,Streams,Splits,Keys", apart)
}

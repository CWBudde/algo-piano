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

var lawNames = [7]string{"stiffness", "loss", "ratespeed", "gradient", "depth", "soft", "loud"}

// Name every coordinate that ends on a search bound at either end key.
func (w hammerLaw) limits() string {
	var out []string
	if w.HalfSteps == -2 || w.HalfSteps == lawSteps-3 {
		out = append(out, "exponent")
	}
	for i, a := range lawAxes {
		lo, hi := a.bounds()
		// A zero gradient or depth switches the optional term off.
		if v := w.V[i]; min(v[0], v[1]) <= lo && i != 3 && i != 4 || max(v[0], v[1]) >= hi {
			out = append(out, lawNames[i])
		}
	}
	return strings.Join(out, "+")
}

func loadLaw(in lawInput, r *lawRun) *lawRun {
	q := new(lawRun)
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(r.path(in.dir))), q))
	kit.Assert(q.Key == r.Key && q.Stream == r.Stream && q.Held == r.Held && slices.Equal(q.Limits, r.Limits), "law identity")
	n := []int{lawSteps * (1 + lawSpread), lawSteps, lawFinal}
	for s, chains := range q.Stages {
		kit.Assert(len(chains) == n[s], "law coverage")
		for j, c := range chains {
			kit.Assert(len(c.Keys) == len(r.keys), "law keys")
			if s < 2 {
				kit.Assert(c.Law.HalfSteps == j%lawSteps-2, "law exponent")
			}
			for i, p := range c.Keys {
				x := c.Law.apply(p.X)
				seed := r.seeds[i]
				kit.Assert(x == p.X && p.X.K.Key == r.keys[i] && p.X.K.Held == r.Held, "law setting")
				if s < 2 {
					y := c.Law.apply(seed.X)
					y.K.GapLeft, y.K.GapRight, y.S.Face = x.K.GapLeft, x.K.GapRight, x.S.Face
					kit.Assert(x == y && p.Loss == seed.Loss, "law strings changed early")
				}
			}
		}
	}
	r.Stages = q.Stages
	return r
}

type lawCase struct {
	set               string
	key, stream, held int
	i                 int
	point             jointPoint
	target            *lawTarget
	cost, violation   float64 // as recorded, negative for the reference
}

func lawSet(key int) string {
	if key == 0 {
		return "shared"
	}
	return "separate"
}

// The only step that reads an omitted recording. Everything is frozen.
func TestC6LawVerify(t *testing.T) {
	in, d := lawData(t)
	runs := in.runs()
	var cases []lawCase
	var search []string
	for _, r := range runs {
		loadLaw(in, r)
		l := slices.Index(grandGrid, r.Held)
		if r.Key == 0 && r.Stream == 0 {
			for j, key := range r.keys {
				i := keyIndices(in.s, key)[l]
				cases = append(cases, lawCase{"reference", key, 0, r.Held, i, r.seeds[j], r.targets[j], -1, -1})
				if key == 84 {
					// The limits still refer to the contact fit.
					point := jointPoint{X: in.x[i], Loss: r.seeds[0].Loss}
					cases = append(cases, lawCase{"contact", key, 0, r.Held, i, point, r.targets[j], -1, -1})
				}
			}
		}
		for s, chains := range r.Stages {
			for j, c := range chains {
				search = append(search, fmt.Sprintf("%s,%d,%d,%d,%d,%d,%d,%g,%d,%d,%g,%g,%s\n", lawSet(r.Key), r.Key, r.Stream, r.Held, s+1, j, c.Start, 2.5+.5*float64(c.Law.HalfSteps), c.Tried, c.Accepted, c.objective(), c.excess(), c.Law.limits()))
			}
		}
		c := r.Stages[2][lawBest(r.Stages[2])[0]]
		for j, key := range r.keys {
			cases = append(cases, lawCase{lawSet(r.Key), key, r.Stream, r.Held, keyIndices(in.s, key)[l], c.Keys[j], r.targets[j], c.Cost[j], c.Violation[j]})
		}
	}
	scores, curves, sets := make([]string, len(cases)), make([]string, len(cases)), make([]string, len(cases))
	kit.Parallel(len(cases), runtime.GOMAXPROCS(0), func(j int) {
		c := cases[j]
		x := c.point.X
		k := x.K
		p, n := feltPanel(in.s, in.s.Keys[c.i], x)
		b := p.prepareLoss(n, c.point.Loss)
		defer b.close()
		m := newInverseMeter(k)
		defer m.fft.plan.Close()
		q := newLawBench(&b).clone()
		cost, violation := c.target.score(q, &m, x, nil)
		q.close()
		kit.Assert(c.cost < 0 || math.Abs(cost-c.cost) < 1e-9*c.cost && math.Abs(violation-c.violation) < 1e-9*(1+violation), "law objective")
		d2 := b.combinedStep(x, 100)
		rise := d2.Range - c.target.rise - c.target.shift(x, 32)
		tag := fmt.Sprintf("%s,%d,%d,%d", c.set, c.key, c.stream, c.held)
		sets[j] = fmt.Sprintf("%s,%g,%g,%g,%g,%g,%g\n", tag, math.Sqrt(cost), violation, c.target.tailLimit, d2.Peak, rise, b.contrastTouch(x))
		var score, curve strings.Builder
		for l, v := range grandGrid {
			speed := oldSpeed(k, v)
			f := b.mech.Forces(k, x.S, speed, launchG, letOff)
			h, r, a := c.point.Loss.Impact(x.S, p.keys, n, speed, launchG, letOff, p.b.Modes, p.shape, 120, p.mass, false)
			kit.Assert(inverseReversal(f, k.Mass, speed) && a.MaxResidual < 1e-10 && a.Work > 0 && a.FeltLoss >= 0 && a.FeltStored == 0 && slices.Min(h) >= 0, "law energy")
			bank := in.s.Bodies[c.i]
			bank.Impact.apply(k, v, h, r)
			y := bank.mix(k, r, h)
			diff := kit.Norm(kit.Sub(b.full.render(f, 48000), y)) / kit.Norm(y)
			kit.Assert(diff < 1e-8, "law waveform")
			ref := d.Targets[c.key][l]
			q := m.measure(y, view{ref.Mono, ref.Power})
			_, late := contrastRatios(k, globalfit.FrameSpectra(y))
			first, source := contrastRatios(k, ref.Power)
			fmt.Fprintf(&score, "%s,%d,%g,%g,%g,%g,%g,%g,%d,%g,%g,%g,%g,%g\n", tag, v, q.Level, q.Level-c.target.shift(x, v), q.Score, q.Attack, q.Upper, speed, len(f[0]), first, source, late, a.MaxResidual, diff)
			for i := range q.Curve {
				fmt.Fprintf(&curve, "%s,%d,%d,%g,%g\n", tag, v, i, q.Curve[i], q.Second[i])
			}
		}
		scores[j], curves[j] = score.String(), curve.String()
	})
	feltWrite(in.dir, "search", "Set,Key,Stream,Held,Stage,Chain,Start,Exponent,Tried,Accepted,Objective,Violation,Bounds", search)
	feltWrite(in.dir, "settings", "Set,Key,Stream,Held,Objective,Violation,Limit,Peak,Rise,Touch", sets)
	feltWrite(in.dir, "scores", "Set,Key,Stream,Held,Velocity,Level,Efficiency,Score,Attack,Upper,Speed,Samples,SourceFirstDB,SourceLateDB,ModelLateDB,Residual,Error", scores)
	feltWrite(in.dir, "curves", "Set,Key,Stream,Held,Velocity,Frame,H1,H2", curves)

	// How does the force exponent alone affect prediction? The second stage
	// has one chain for each exponent and the original strings. These
	// omitted strikes explain the result and select nothing.
	profile := make([]string, len(runs)*lawSteps)
	kit.Parallel(len(profile), runtime.GOMAXPROCS(0), func(j int) {
		r, c := runs[j/lawSteps], runs[j/lawSteps].Stages[1][j%lawSteps]
		w := r.worker(r.benches)
		defer w.close()
		var out strings.Builder
		for i, key := range r.keys {
			x := c.Keys[i].X
			l := slices.Index(grandGrid, r.Held)
			ref := d.Targets[key][l]
			q := inverseScore{Score: math.NaN(), Tail: math.NaN()}
			late := math.NaN()
			if y := w.benches[i].render(x, r.Held); y != nil {
				q = w.meters[i].measure(y, view{ref.Mono, ref.Power})
				_, a := contrastRatios(x.K, globalfit.FrameSpectra(y))
				_, b := contrastRatios(x.K, ref.Power)
				late = a - b
			}
			fmt.Fprintf(&out, "%s,%d,%d,%d,%g,%d,%g,%g,%g,%g,%g\n", lawSet(r.Key), key, r.Stream, r.Held, 2.5+.5*float64(c.Law.HalfSteps), c.Start, math.Sqrt(c.Cost[i]), c.Violation[i], q.Score, q.Tail, late)
		}
		profile[j] = out.String()
	})
	feltWrite(in.dir, "profile", "Set,Key,Stream,Held,Exponent,Start,Objective,Violation,HeldScore,HeldH1,HeldLateDB", profile)
}

package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/coupling"
)

// Do the wire heights and the force distribution across the hammer face
// describe the piano, or do they compensate for wrong strings? Refit strings
// and hammer of each key together, with both at zero (even) and with both
// fitted (free). Both arms get the same search. All of this was fixed before
// scoring any omitted strike.
//
// Each arm is fitted to all three dynamics and to every pair of them. The
// existing fit of a split supplies the acoustic field, hammer mass, strike
// point and starting strings. It never heard the omitted strike. With
// nothing omitted they come from the fit without command 80.
//
// Two goals. "limits" is the error of both partials within the limits of
// the earlier studies. A fit that meets them gains nothing from a lower
// distance, so "distance" minimizes the distance itself and keeps only the
// level and velocity checks.
//
//  1. Fit. The parameters are dispensable if, trained on all three
//     dynamics, the mean distance of even is at most refitClose above free
//     on every key, in every stream and for both goals.
//  2. Prediction. They describe the piano if, in every stream of the limits
//     goal, free has a lower mean distance on the omitted strikes of all
//     keys and splits by more than the larger range between streams, a
//     pooled late H1 RMS at most lawMargin higher and a lower late H2/H1
//     error.
//
// If 1 holds, drop them. If only 2 holds, they are data of each key. If
// neither holds, they improve the fit without predicting anything and must
// not be used in a prediction. The distance goal is reported for 2 but does
// not decide it.
const (
	refitClose  = .01
	refitDrop   = .05 // dB by which the level may fall as the command rises
	refitPeak   = 2.85
	refitGain   = 1e-4
	refitFinal  = 3
	refitString = 96 // hammer draws after each change of the strings
)

var refitKeys = []int{76, 81, 84, 88}
var refitSplits = []int{0, 32, 80, 127}
var refitArms = []string{"even", "free"}
var refitGoals = []string{"limits", "distance"}

// Hammer draws per start, then string rounds per exponent and per finalist.
var refitBudget = [3]int{600, 60, 200}

type refitTarget struct {
	base     feltSetting
	distance bool
	refs     [3]*view // nil for the omitted strike
	score3   [3]inverseScore
	level    [3]float64 // simulated by the existing fit
	limit    float64
	count    float64
}

func refitLevel(y []float64) float64 { return kit.DB20(kit.RMS(y[:9600])) }

func (t *refitTarget) shift(x feltSetting, v int) float64 {
	return kit.DB20(oldSpeed(x.K, v) / oldSpeed(t.base.K, v))
}

// score returns the squared objective and the violation of the limits. Both
// only grow over the strikes, so stop once lost rules the setting out.
func (t *refitTarget) score(b *lawBench, m *inverseMeter, x feltSetting, lost func(cost, violation float64) bool) (cost, violation float64) {
	defer func() {
		if r := recover(); r != nil {
			if s, ok := r.(string); !ok || !strings.HasPrefix(s, "hammer contact did not converge") {
				panic(r)
			}
			cost, violation = 1e4, 100
		}
	}()
	var tail, spectral, distance float64
	var level []float64
	for l, v := range grandGrid {
		y := b.render(x, v)
		if y == nil {
			return 1e4, 100
		}
		level = append(level, refitLevel(y)-t.level[l]-t.shift(x, v))
		if ref := t.refs[l]; ref != nil {
			z, old := m.measure(y, *ref), t.score3[l]
			tail += z.Tail * z.Tail / t.count
			if t.distance {
				distance += z.Score / t.count
				cost = distance * distance
			} else {
				cost += z.contrastSquared() / t.count
				for _, d := range []float64{z.Score - old.Score, z.Upper - old.Upper, z.Attack - old.Attack} {
					spectral += 100 * max(0., d-.005)
				}
			}
		}
		_, violation = omitOffset(level)
		violation += spectral
		if lost != nil && lost(cost, violation) {
			return
		}
	}
	if !t.distance {
		violation += max(0., math.Sqrt(tail)-t.limit)
	}
	if !(cost < 1e4 && violation < 1e4) {
		return 1e4, 100
	}
	return
}

// refitSweep returns the largest step between neighbouring commands and the
// largest drop of the level below an earlier command. No earlier hammer
// enters. It stops once either exceeds its limit unless full is set.
func (b *feltBench) refitSweep(x feltSetting, full bool) (peak, drop float64) {
	for _, g := range []int{4, 8, 0} {
		gap, end := combinedGap(g), 32
		if g == 4 {
			end = 127
		}
		var prev, wide float64
		top := math.Inf(-1)
		for v := 1; v <= end; v++ {
			f := b.mech.Forces(x.K, x.S, combinedSpeed(x.K, float64(v), gap), launchG, gap)
			if f == nil {
				return 100, 100
			}
			y := b.attack.render(f, 4800)
			a, w := reactionH1(x.K, y, 1), kit.DB20(kit.RMS(y))
			kit.Assert(math.Abs(a) < 1000 && math.Abs(w) < 1000, "bad sweep")
			if v > 1 {
				peak = max(peak, math.Abs(a-prev), math.Abs(w-wide))
			}
			top = max(top, w)
			drop = max(drop, top-w)
			if !full && !refitSmooth(peak, drop) {
				return
			}
			prev, wide = a, w
		}
	}
	return
}

func refitSmooth(peak, drop float64) bool { return peak <= refitPeak && drop <= refitDrop }

// The strings of the existing fits of 76, 81 and 88 partly lie outside the
// range searched on C6, and six of the sixteen rest on its limit for the
// tilt of the bridge load. Cover all of them.
var refitAxes = [9]struct {
	step, lo, hi float64
	log          bool
}{
	{.4, .1, 4, false},      // half span of the three wires, cents
	{.16, -.32, .32, false}, // offset of the middle wire relative to it
	{.7, .4, 2.5, true},     // decay of each wire
	{.7, .4, 2.5, true},
	{.7, .4, 2.5, true},
	{.6, 0, 3, false},      // common bridge load
	{1, 100, 8000, true},   // its corner frequency, Hz
	{.5, -1.2, 1.2, false}, // its tilt over the wires
	{.12, 0, 2, false},     // decay rising with frequency squared
}

func refitValues(p *jointPoint) [9]float64 {
	k := p.X.K
	return [9]float64{k.Cents, k.Skew / k.Cents, p.Loss[0], p.Loss[1], p.Loss[2], k.Strength, k.Corner, k.CouplingTilt, k.Slope}
}

func refitStrings(p jointPoint, width float64, rng *rand.Rand) jointPoint {
	v := refitValues(&p)
	count := 1 + rng.IntN(4)
	if rng.IntN(4) == 0 {
		count = len(v)
	}
	for _, i := range rng.Perm(len(v))[:count] {
		a, d := refitAxes[i], width*rng.NormFloat64()
		if a.log {
			v[i] = kit.Clip(v[i]*math.Exp(a.step*d), a.lo, a.hi)
		} else {
			v[i] = kit.Clip(v[i]+a.step*d, a.lo, a.hi)
		}
	}
	k := &p.X.K
	k.Cents, k.Skew, k.Strength, k.Corner, k.CouplingTilt, k.Slope = v[0], v[1]*v[0], v[5], v[6], v[7], v[8]
	p.Loss = coupling.WireLoss{v[2], v[3], v[4]}
	return p
}

type refitRun struct {
	Arm, Goal         string
	Key, Held, Stream int // Held is 0 if nothing is omitted
	Limit             float64
	Stages            [3][]lawChain
	index             int
	seed              jointPoint
	target            *refitTarget
	panel             speedPanel
	support           *coupling.Support
	heights           bool                                                         // a run of TestWireHeights, see there
	move              func(p jointPoint, width float64, rng *rand.Rand) jointPoint // refitStrings if nil
	skip              int                                                          // a second omitted strike, see TestHammerPull
	pull              func(x feltSetting) float64                                  // a penalty on the hammer, none if nil
}

func (r *refitRun) path(dir string) string {
	name := "refit-%s-%s-%d-%d-%d.json"
	if r.heights {
		name = "heights-%s-%s-%d-%d-%d.json"
	}
	if r.skip != 0 {
		return filepath.Join(dir, fmt.Sprintf("pullbase-%d-%d-%d-%d.json", r.Key, r.Held, r.skip, r.Stream))
	}
	return filepath.Join(dir, fmt.Sprintf(name, r.Arm, r.Goal, r.Key, r.Held, r.Stream))
}

func (r *refitRun) apply(w hammerLaw, x feltSetting) feltSetting {
	if r.heights {
		return heightsApply(w, x)
	}
	return omitApply(w, x)
}

func (r *refitRun) pulled(x feltSetting) float64 {
	if r.pull == nil {
		return 0
	}
	return r.pull(x)
}

func (r *refitRun) rounds(stage int) int {
	if r.heights {
		return heightsBudget[stage]
	}
	return refitBudget[stage]
}

func (r *refitRun) save(dir string) {
	path := r.path(dir)
	kit.Check(os.WriteFile(path+".tmp", kit.Must(json.Marshal(r)), 0600))
	kit.Check(os.Rename(path+".tmp", path))
}

// Both arms draw from the same numbers.
func (r *refitRun) rng(stage, chain int) *rand.Rand {
	goal := slices.Index(refitGoals, r.Goal)
	return rand.New(rand.NewPCG(uint64(664421+1000*r.Stream+r.Key), uint64(r.Held+1000*(goal+2*(stage+3*chain)))))
}

type refitWorker struct {
	run   *refitRun
	bench *lawBench
	meter inverseMeter
}

func (r *refitRun) worker(p jointPoint) *refitWorker {
	q := r.panel
	q.keys = slices.Clone(q.keys)
	q.keys[r.index], q.surface = p.X.K, p.X.S
	b := q.prepareKernel(r.index, r.support.NewSecondKernel(p.X.K, p.Loss, p.Second))
	defer b.close()
	return &refitWorker{r, newLawBench(&b).clone(), newInverseMeter(p.X.K)}
}

func (w *refitWorker) close() {
	w.bench.close()
	w.meter.fft.plan.Close()
}

// accept fills in the score of c and decides whether it replaces old. A
// chain within the tolerance of the limits must pass the sweep and then
// replaces any chain that does not. The sweep takes most of the time, so a
// chain that passes ignores gains below refitGain.
func (w *refitWorker) accept(c, old *lawChain) bool {
	passes, goal := omitPasses(old), old.value()
	if passes {
		goal *= 1 - refitGain
	}
	c.Touch[0] = false
	lost := func(cost, violation float64) bool {
		c.Cost[0], c.Violation[0] = cost, violation
		if passes && violation > omitTol {
			return true
		}
		return !(c.value() < goal) && (passes || violation > omitTol)
	}
	if lost(w.run.target.score(w.bench, &w.meter, c.Keys[0].X, lost)) {
		return false
	}
	if c.excess() <= omitTol {
		c.Touch[0] = refitSmooth(w.bench.refitSweep(c.Keys[0].X, false))
		return c.Touch[0]
	}
	return true
}

// hammer draws hammers for fixed strings. The arms share the split of
// draws, so even spends the local ones on the common coordinates.
func (w *refitWorker) hammer(c *lawChain, draws int, rng *rand.Rand) {
	for range draws {
		c.Tried++
		next := c.clone()
		if rng.IntN(3) == 0 && w.run.Arm == "free" {
			next.Keys[0].X = lawLocal(next.Keys[0].X, rng)
		} else {
			next.Law.move(false, rng)
			next.Keys[0].X = w.run.apply(next.Law, next.Keys[0].X)
		}
		next.Pull = w.run.pulled(next.Keys[0].X)
		if w.accept(&next, c) {
			next.Accepted++
			*c = next
		}
	}
}

func (r *refitRun) blank(start int, law hammerLaw, p jointPoint) lawChain {
	p.X = r.apply(law, p.X)
	return lawChain{Start: start, Law: law, Keys: []jointPoint{p}, Cost: []float64{1e4}, Violation: []float64{100}, Touch: []bool{false}}
}

// Start 0 is the existing fit with another exponent and start 1 its strings
// with a random hammer. Starts 2 and 3 also draw the strings and, in the
// free arm, the regulation, because the existing strings were fitted along
// with wire heights and could favour them. If a second strike is omitted, the
// existing fit has heard it, so every start draws both.
func (r *refitRun) begin(chain int) lawChain {
	rng := r.rng(0, chain)
	steps, start := chain%lawSteps-2, chain/lawSteps
	law := lawFrom([]feltSetting{r.seed.X})
	law.HalfSteps = steps
	p := r.seed
	if start > 1 || r.skip != 0 {
		for range 4 {
			p = refitStrings(p, 1, rng)
		}
		if r.Arm == "free" {
			for range 4 {
				p.X = lawLocal(p.X, rng)
			}
		}
	}
	if start%2 == 1 && r.copied() {
		p.X = heightsMirror(p.X)
	}
	w := r.worker(p)
	defer w.close()
	var c lawChain
	// A hammer that never leaves the string gives no direction to follow.
	random := start > 0 || r.skip != 0
	for try := 0; try == 0 || random && c.Violation[0] == 100 && try < 100; try++ {
		if random {
			law = lawRandom(steps, rng)
		}
		c = r.blank(start, law, p)
		x := c.Keys[0].X
		c.Cost[0], c.Violation[0] = r.target.score(w.bench, &w.meter, x, nil)
		c.Touch[0] = c.Violation[0] <= omitTol && refitSmooth(w.bench.refitSweep(x, false))
	}
	w.hammer(&c, r.rounds(0), rng)
	return c
}

// advance changes the strings, retunes the hammer to them and keeps the
// pair if it is better.
func (r *refitRun) advance(stage, chain int, c lawChain) lawChain {
	return r.resume(r.rng(stage, chain), r.rounds(stage), c)
}

func (r *refitRun) resume(rng *rand.Rand, rounds int, c lawChain) lawChain {
	c = c.clone()
	c.Tried, c.Accepted = 0, 0
	w := r.worker(c.Keys[0])
	defer func() { w.close() }()
	move := r.move
	if move == nil {
		move = refitStrings
	}
	for range rounds {
		p := move(c.Keys[0], math.Exp2(-float64(rng.IntN(9))), rng)
		q := r.worker(p)
		next := c.clone()
		next.Keys[0] = p
		next.Cost[0], next.Violation[0] = r.target.score(q.bench, &q.meter, p.X, nil)
		next.Touch[0] = next.Violation[0] <= omitTol && refitSmooth(q.bench.refitSweep(p.X, false))
		next.Tried++
		q.hammer(&next, refitString, rng)
		if omitOrder(&next, &c) < 0 {
			next.Accepted++
			c = next
			w, q = q, w
		} else {
			c.Tried = next.Tried
		}
		q.close()
		w.hammer(&c, refitString/4, rng)
	}
	return c
}

func refitTargetOf(in lawInput, d multiInput, i, held int, distance bool) *refitTarget {
	seed := in.seed(i)
	kit.Assert(held == 0 && seed.X.K.Held == omitPanel || seed.X.K.Held == held, "refit split")
	t := &refitTarget{base: seed.X, distance: distance}
	w := lawStrings(in.s, i, seed).clone()
	defer w.close()
	m := newInverseMeter(seed.X.K)
	defer m.fft.plan.Close()
	var tail float64
	for l, v := range grandGrid {
		y := slices.Clone(w.render(seed.X, v))
		t.level[l] = refitLevel(y)
		if v == held {
			continue
		}
		ref := d.Targets[seed.X.K.Key][l]
		t.refs[l] = &view{ref.Mono, ref.Power}
		t.score3[l] = m.measure(y, *t.refs[l])
		tail += t.score3[l].Tail * t.score3[l].Tail
		t.count++
	}
	t.limit = math.Sqrt(tail/t.count) + lawMargin
	return t
}

func refitRuns(in lawInput, d multiInput) []*refitRun {
	var runs []*refitRun
	for stream := range lawStreams {
		for _, held := range refitSplits {
			for _, key := range refitKeys {
				for _, goal := range refitGoals {
					for _, arm := range refitArms {
						runs = append(runs, &refitRun{Arm: arm, Goal: goal, Key: key, Held: held, Stream: stream})
					}
				}
			}
		}
	}
	refitPrepare(in, d, runs)
	return runs
}

// refitPrepare adds the seed, the targets and the instrument. Everything
// but the strings of the key is common to all fits of one split.
func refitPrepare(in lawInput, d multiInput, runs []*refitRun) {
	type split struct{ key, held int }
	type common struct {
		seed    jointPoint
		targets [2]*refitTarget
		panel   speedPanel
		n       int
		support *coupling.Support
	}
	table := map[split]*common{}
	var order []split
	for _, r := range runs {
		k := split{r.Key, r.Held}
		if table[k] == nil {
			table[k] = new(common)
			order = append(order, k)
		}
	}
	kit.Parallel(len(order), runtime.GOMAXPROCS(0), func(j int) {
		key, held := order[j].key, order[j].held
		panel := held
		if held == 0 {
			panel = omitPanel
		}
		i := keyIndices(in.s, key)[slices.Index(grandGrid, panel)]
		c := table[order[j]]
		c.seed = in.seed(i)
		c.panel, c.n = feltPanel(in.s, in.s.Keys[i], c.seed.X)
		c.support = coupling.NewSupport(c.panel.keys, c.n, c.panel.b.Modes, c.panel.shape, 120, c.panel.mass)
		for g := range refitGoals {
			c.targets[g] = refitTargetOf(in, d, i, held, g == 1)
		}
	})
	for _, r := range runs {
		c := table[split{r.Key, r.Held}]
		r.seed, r.target, r.panel, r.index, r.support = c.seed, c.targets[slices.Index(refitGoals, r.Goal)], c.panel, c.n, c.support
		r.Limit = r.target.limit
		if r.Arm == "even" {
			r.seed.X = omitPlain(r.seed.X)
		}
	}
}

// The run can be repeated after an interruption. Complete stages are kept.
// Fits are independent, so REFIT_SHARD=i/n assigns every nth to one process.
// That avoids contention for the heap on a large machine.
func TestC6RefitFit(t *testing.T) {
	in, d := lawData(t)
	refitSearch(t, in.dir, refitRuns(in, d))
}

func refitSearch(t *testing.T, dir string, runs []*refitRun) {
	if v := os.Getenv("REFIT_SHARD"); v != "" {
		var shard, shards int
		kit.Must(fmt.Sscanf(v, "%d/%d", &shard, &shards))
		kit.Assert(shard >= 0 && shard < shards, "refit shard")
		var own []*refitRun
		for i := shard; i < len(runs); i += shards {
			own = append(own, runs[i])
		}
		runs = own
	}
	for _, r := range runs {
		if raw, err := os.ReadFile(r.path(dir)); err == nil {
			q := new(refitRun)
			kit.Check(json.Unmarshal(raw, q))
			kit.Assert(q.Limit == r.Limit, "refit checkpoint")
			r.Stages = q.Stages
		}
	}
	stage := func(s, n int, f func(r *refitRun, chain int) lawChain) {
		type job struct {
			r     *refitRun
			chain int
			left  *atomic.Int32
		}
		var jobs []job
		var done atomic.Int32
		for _, r := range runs {
			if len(r.Stages[s]) != n {
				r.Stages[s] = make([]lawChain, n)
				left := new(atomic.Int32)
				left.Store(int32(n))
				for c := range n {
					jobs = append(jobs, job{r, c, left})
				}
			}
		}
		kit.Parallel(len(jobs), runtime.GOMAXPROCS(0), func(j int) {
			q := jobs[j]
			q.r.Stages[s][q.chain] = f(q.r, q.chain)
			if q.left.Add(-1) == 0 {
				q.r.save(dir)
			}
			if d := done.Add(1); d%64 == 0 {
				t.Log("stage", s+1, "chains", d, "of", len(jobs))
			}
		})
		t.Log("stage", s+1, "complete")
	}
	stage(0, lawSteps*(1+lawSpread), (*refitRun).begin)
	stage(1, lawSteps, func(r *refitRun, chain int) lawChain {
		var c []lawChain
		for i := chain; i < len(r.Stages[0]); i += lawSteps {
			c = append(c, r.Stages[0][i])
		}
		return r.advance(1, chain, c[omitBest(c)[0]])
	})
	stage(2, refitFinal, func(r *refitRun, chain int) lawChain {
		return r.advance(2, chain, r.Stages[1][omitBest(r.Stages[1])[chain]])
	})
	for _, r := range runs {
		c := r.Stages[2][omitBest(r.Stages[2])[0]]
		t.Logf("%s %s %d %d %d objective %.4f violation %.3f passes %v", r.Arm, r.Goal, r.Key, r.Held, r.Stream, c.objective(), c.excess(), omitPasses(&c))
	}
}

func TestRefitMoves(t *testing.T) {
	rng := rand.New(rand.NewPCG(5, 6))
	p := jointPoint{X: feltSetting{K: calibration{Key: 84, Cents: 1, Skew: .2, Strength: 1, Corner: 900, CouplingTilt: .3}}, Loss: coupling.WireLoss{1, 1, 1}}
	hammer := p.X
	for range 2000 {
		p = refitStrings(p, 1, rng)
		for i, v := range refitValues(&p) {
			if a := refitAxes[i]; v < a.lo-1e-12 || v > a.hi+1e-12 {
				t.Fatal("bounds", i, v)
			}
		}
	}
	x := p.X
	x.K.Cents, x.K.Skew, x.K.Strength, x.K.Corner, x.K.CouplingTilt, x.K.Slope = 1, .2, 1, 900, .3, 0
	if x != hammer {
		t.Fatal("string move changed the hammer", x)
	}
	if !refitSmooth(2.85, .05) || refitSmooth(2.86, 0) || refitSmooth(0, .06) {
		t.Fatal("velocity check")
	}
}

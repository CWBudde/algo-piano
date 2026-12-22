package main

import (
	"cmp"
	"encoding/json"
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

// Predict the hammer of a whole key that the fit never heard. All of this
// was fixed before scoring any predicted strike.
//
// Training uses all three dynamics. Key 88 is omitted first, then 84.
// Key 93 has a large attack error at every dynamic and in every earlier
// fit, whether or not a strike was in its training set. Its hammer would
// have to compensate for that. Keys 98 and 101 are worse. So 93 trains the
// law only for 88, which needs a key above it. Key 76 fits well and steadies
// the law from below.
//
// Every arm uses the same strings, hammer mass, strike point and acoustic
// field per key. They come from the existing fit that omitted command 80 and
// have therefore heard pp and ff of the omitted key, but never mf. Only
// the hammer is refitted. The omitted key gets no wire gaps and a uniform
// face, because those are local regulation that no neighbour can predict.
//
//   - law: one smooth law for the training keys, read at the omitted key.
//   - neighbour: separate hammers of the next key on each side with the
//     same effort per key, interpolated.
//   - own: a hammer fitted to the omitted key itself, the upper bound.
//   - plain: the same without gaps and face, so the cost of the unknown
//     regulation can be told from that of the law.
//   - reference: the existing fit of the key.
//
// The law beats the neighbours on one omitted key if in every random
// stream its distance, averaged over three dynamics, is lower by more than
// the larger range between streams of both arms, its pooled late H1 RMS is
// at most lawMargin higher and its late H2/H1 error is lower. It is useful if it
// also stays within omitUseful of the existing fit and passes the velocity
// check. Judge 88 first. The law passes only if it beats the neighbours on
// both keys. Whether it meets the training limits is reported.
const (
	omitUseful = .02 // the size of the only gain accepted on C6 so far
	omitTol    = .01 // run the velocity check this close to the limits
	omitPanel  = 80
)

// omitFold names the training keys and the next key on each side.
type omitFold struct {
	key    int
	train  []int
	lo, hi int
}

var omitFolds = []omitFold{{88, []int{76, 81, 84, 93}, 84, 93}, {84, []int{76, 81, 88}, 81, 88}}

// Draws per chain at each stage. A law draw costs about 2.5 key evaluations.
var omitDraws = map[bool][3]int{true: {800, 4000, 10000}, false: {500, 2500, 6250}}

// omitApply extends the law beyond its end keys but never beyond a bound.
func omitApply(w hammerLaw, x feltSetting) feltSetting {
	var v [len(lawAxes)]float64
	for i, a := range lawAxes {
		v[i] = kit.Clip(w.at(i, x.K.Key), a.lo, a.hi)
	}
	x.K.HalfSteps, x.S.Rounded = w.HalfSteps, w.Rounded
	x.K.Stiffness, x.K.RateLoss = v[0], v[1]
	x.S.RateSpeed, x.S.Gradient, x.S.Depth = v[2], v[3], v[4]
	x.K.Top, x.K.Exponent = v[6], math.Log(v[6]/v[5])/math.Log(127./32)
	return x
}

func omitPlain(x feltSetting) feltSetting {
	x.K.GapLeft, x.K.GapRight, x.S.Face = 0, 0, [3]float64{}
	return x
}

// omitBetween interpolates two separate hammers at a key between them.
func omitBetween(lo, hi feltSetting, key int) hammerLaw {
	a, b := lawFrom([]feltSetting{lo}), lawFrom([]feltSetting{hi})
	t := float64(key-lo.K.Key) / float64(hi.K.Key-lo.K.Key)
	w := hammerLaw{HalfSteps: int(math.Round((1-t)*float64(a.HalfSteps) + t*float64(b.HalfSteps))), Rounded: a.Rounded}
	if t > .5 {
		w.Rounded = b.Rounded
	}
	for i := range w.V {
		v := (1-t)*a.V[i][0] + t*b.V[i][0]
		w.V[i] = [2]float64{v, v}
	}
	return w
}

// omitOffset returns the level offset of a key and what the dynamics still
// exceed. Given a free offset, at most 2 dB may lie between any two.
func omitOffset(d []float64) (offset, excess float64) {
	lo, hi := slices.Min(d), slices.Max(d)
	return (lo + hi) / 2, max(0, hi-lo-2)
}

// omitTarget holds one training key. Its limits refer to the existing fit.
type omitTarget struct {
	lawTarget
	strikes [3]trainingPair
	base3   [3]inverseScore
	limit   float64
}

func (t *omitTarget) score(b *lawBench, m *inverseMeter, x feltSetting, lost func(cost, violation float64) bool) (cost, violation float64) {
	defer func() {
		if r := recover(); r != nil {
			if s, ok := r.(string); !ok || !strings.HasPrefix(s, "hammer contact did not converge") {
				panic(r)
			}
			cost, violation = 1e4, 100
		}
	}()
	var tail, spectral float64
	var level []float64
	for l, q := range t.strikes {
		y := b.render(x, q.velocity)
		if y == nil {
			return 1e4, 100
		}
		z, ref := m.measure(y, q.ref), t.base3[l]
		tail += z.Tail * z.Tail / 3
		cost += z.contrastSquared() / 3
		level = append(level, z.Level-ref.Level-t.shift(x, q.velocity))
		for _, d := range []float64{z.Score - ref.Score, z.Upper - ref.Upper, z.Attack - ref.Attack} {
			spectral += 100 * max(0., d-.005)
		}
		_, violation = omitOffset(level)
		violation += spectral
		if lost != nil && lost(cost, violation) {
			return
		}
	}
	violation += max(0., math.Sqrt(tail)-t.limit)
	if !(cost < 1e4 && violation < 1e4) {
		return 1e4, 100
	}
	return
}

// omitPasses reports whether a chain is within the tolerance of all limits
// and every key passed the velocity check.
func omitPasses(c *lawChain) bool { return c.excess() <= omitTol && !slices.Contains(c.Touch, false) }

// omitOrder ranks chains that pass before all others, then by value.
func omitOrder(a, b *lawChain) int {
	if p, q := omitPasses(a), omitPasses(b); p != q {
		return 1 - 2*b2i(p)
	}
	return cmp.Compare(a.value(), b.value())
}

func omitBest(c []lawChain) []int {
	ids := make([]int, len(c))
	for i := range ids {
		ids[i] = i
	}
	slices.SortStableFunc(ids, func(i, j int) int { return omitOrder(&c[i], &c[j]) })
	return ids
}

type omitRun struct {
	Arm         string // law, own or plain
	Key, Stream int    // the omitted key for a law
	Limits      []float64
	Stages      [3][]lawChain
	keys        []int
	targets     []*omitTarget
	seeds       []jointPoint
	benches     []*lawBench
}

func (r *omitRun) path(dir string) string {
	return filepath.Join(dir, fmt.Sprintf("omit-%s-%d-%d.json", r.Arm, r.Key, r.Stream))
}

func (r *omitRun) rng(stage, chain int) *rand.Rand {
	arm := slices.Index([]string{"law", "own", "plain"}, r.Arm)
	return rand.New(rand.NewPCG(uint64(880433+1000*r.Stream+r.Key), uint64(arm+10*(stage+10*chain))))
}

type omitWorker struct {
	run     *omitRun
	benches []*lawBench
	meters  []inverseMeter
}

func (r *omitRun) worker() omitWorker {
	w := omitWorker{run: r}
	for i, b := range r.benches {
		w.benches = append(w.benches, b.clone())
		w.meters = append(w.meters, newInverseMeter(r.seeds[i].X.K))
	}
	return w
}

func (w *omitWorker) close() {
	for i, b := range w.benches {
		b.close()
		w.meters[i].fft.plan.Close()
	}
}

func (w *omitWorker) refresh(c *lawChain, i int) {
	c.Cost[i], c.Violation[i] = w.run.targets[i].score(w.benches[i], &w.meters[i], c.Keys[i].X, nil)
	c.Touch[i] = false
}

// check runs the velocity sweep on every key that changed.
func (w *omitWorker) check(c *lawChain) bool {
	for i := range c.Keys {
		if !c.Touch[i] {
			if !w.run.targets[i].touch(&w.benches[i].feltBench, c.Keys[i].X) {
				return false
			}
			c.Touch[i] = true
		}
	}
	return true
}

// accept decides whether c replaces old after changing some keys. A chain
// within the tolerance must pass the sweep, and then replaces any chain
// that does not. So a chain cannot gain by stopping just outside a limit.
func (w *omitWorker) accept(c, old *lawChain, keys []int) bool {
	passes := omitPasses(old)
	for _, i := range keys {
		c.Cost[i], c.Violation[i], c.Touch[i] = 0, 0, false
	}
	for _, i := range keys {
		lost := func(cost, violation float64) bool {
			c.Cost[i], c.Violation[i] = cost, violation
			if passes && c.excess() > omitTol {
				return true
			}
			return !(c.value() < old.value()) && (passes || c.excess() > omitTol)
		}
		if lost(w.run.targets[i].score(w.benches[i], &w.meters[i], c.Keys[i].X, lost)) {
			return false
		}
	}
	return c.excess() > omitTol || w.check(c)
}

func (w *omitWorker) tune(c *lawChain, draws int, rng *rand.Rand) {
	for range draws {
		c.Tried++
		next := c.clone()
		var keys []int
		if w.run.Arm != "plain" && rng.IntN(2) == 0 {
			i := rng.IntN(len(next.Keys))
			next.Keys[i].X = lawLocal(next.Keys[i].X, rng)
			keys = append(keys, i)
		} else {
			next.Law.move(w.run.Arm == "law", rng)
			for i := range next.Keys {
				next.Keys[i].X = omitApply(next.Law, next.Keys[i].X)
			}
			keys = rng.Perm(len(next.Keys))
		}
		if w.accept(&next, c, keys) {
			next.Accepted++
			*c = next
		}
	}
}

// Start one chain. It keeps the exponent of its first law for this stage
// and the next. Start 0 regresses the existing fits of the training keys.
func (r *omitRun) begin(chain int) lawChain {
	w := r.worker()
	defer w.close()
	rng := r.rng(0, chain)
	steps, start := chain%lawSteps-2, chain/lawSteps
	var x []feltSetting
	for _, p := range r.seeds {
		x = append(x, p.X)
	}
	law := lawFrom(x)
	law.HalfSteps = steps
	var c lawChain
	// A hammer that never leaves the string gives no direction to follow.
	for try := 0; try == 0 || start > 0 && slices.Contains(c.Violation, 100) && try < 100; try++ {
		if start > 0 {
			law = lawRandom(steps, rng)
		}
		n := len(r.seeds)
		c = lawChain{Start: start, Law: law, Keys: slices.Clone(r.seeds), Cost: make([]float64, n), Violation: make([]float64, n), Touch: make([]bool, n)}
		for i := range c.Keys {
			c.Keys[i].X = omitApply(law, c.Keys[i].X)
			w.refresh(&c, i)
		}
	}
	if c.excess() <= omitTol {
		w.check(&c)
	}
	w.tune(&c, omitDraws[r.Arm == "law"][0], rng)
	return c
}

func (r *omitRun) save(dir string) {
	path := r.path(dir)
	kit.Check(os.WriteFile(path+".tmp", kit.Must(json.Marshal(r)), 0600))
	kit.Check(os.Rename(path+".tmp", path))
}

func omitIndex(s fieldState, key int) int {
	return keyIndices(s, key)[slices.Index(grandGrid, omitPanel)]
}

// omitTargetOf reads all three recordings of a training key.
func omitTargetOf(in lawInput, d multiInput, key int, b *lawBench) *omitTarget {
	i := omitIndex(in.s, key)
	seed := in.seed(i)
	t := &omitTarget{lawTarget: lawTarget{base: seed.X}}
	w := b.clone()
	defer w.close()
	m := newInverseMeter(seed.X.K)
	defer m.fft.plan.Close()
	t.rise = w.combinedStep(seed.X, 100).Range
	var tail float64
	for l, v := range grandGrid {
		ref := d.Targets[key][l]
		t.strikes[l] = trainingPair{v, view{ref.Mono, ref.Power}}
		t.base3[l] = m.measure(w.render(seed.X, v), t.strikes[l].ref)
		tail += t.base3[l].Tail * t.base3[l].Tail / 3
	}
	t.limit = math.Sqrt(tail) + lawMargin
	return t
}

func omitRuns(in lawInput, d multiInput) []*omitRun {
	keys := []int{76, 81, 84, 88, 93}
	targets, benches := make([]*omitTarget, len(keys)), make([]*lawBench, len(keys))
	kit.Parallel(len(keys), runtime.GOMAXPROCS(0), func(j int) {
		i := omitIndex(in.s, keys[j])
		benches[j] = lawStrings(in.s, i, in.seed(i))
		targets[j] = omitTargetOf(in, d, keys[j], benches[j])
	})
	var runs []*omitRun
	add := func(arm string, key, stream int, train []int) {
		r := &omitRun{Arm: arm, Key: key, Stream: stream, keys: train}
		for _, k := range train {
			kit.Assert(arm != "law" || k != key, "omitted key in training")
			j := slices.Index(keys, k)
			seed := in.seed(omitIndex(in.s, k))
			if arm == "plain" {
				seed.X = omitPlain(seed.X)
			}
			r.seeds, r.targets, r.benches = append(r.seeds, seed), append(r.targets, targets[j]), append(r.benches, benches[j])
			r.Limits = append(r.Limits, targets[j].limit)
		}
		runs = append(runs, r)
	}
	for stream := range lawStreams {
		for _, f := range omitFolds {
			add("law", f.key, stream, f.train)
		}
	}
	for stream := range lawStreams {
		for _, k := range []int{81, 84, 88, 93} {
			add("own", k, stream, []int{k})
		}
		for _, f := range omitFolds {
			add("plain", f.key, stream, []int{f.key})
		}
	}
	return runs
}

func TestC6OmitFit(t *testing.T) {
	in, d := lawData(t)
	runs := omitRuns(in, d)
	stage := func(s, n int, f func(r *omitRun, chain int) lawChain) {
		for _, r := range runs {
			r.Stages[s] = make([]lawChain, n)
		}
		kit.Parallel(n*len(runs), runtime.GOMAXPROCS(0), func(j int) {
			r := runs[j/n]
			r.Stages[s][j%n] = f(r, j%n)
		})
		t.Log("stage", s+1, "complete")
	}
	advance := func(r *omitRun, s, chain int, c lawChain) lawChain {
		w := r.worker()
		defer w.close()
		c = c.clone()
		c.Tried, c.Accepted = 0, 0
		w.tune(&c, omitDraws[r.Arm == "law"][s], r.rng(s, chain))
		return c
	}
	stage(0, lawSteps*(1+lawSpread), (*omitRun).begin)
	stage(1, lawSteps, func(r *omitRun, chain int) lawChain {
		var c []lawChain
		for i := chain; i < len(r.Stages[0]); i += lawSteps {
			c = append(c, r.Stages[0][i])
		}
		return advance(r, 1, chain, c[omitBest(c)[0]])
	})
	stage(2, lawFinal, func(r *omitRun, chain int) lawChain {
		return advance(r, 2, chain, r.Stages[1][omitBest(r.Stages[1])[chain]])
	})
	for _, r := range runs {
		r.save(in.dir)
		c := r.Stages[2][omitBest(r.Stages[2])[0]]
		t.Logf("%s %d %d objective %.3f violation %.3f passes %v", r.Arm, r.Key, r.Stream, c.objective(), c.excess(), omitPasses(&c))
	}
}

// A chain just outside the tolerance must never beat one that passes, and
// one that skipped or failed the sweep is not a pass.
func TestOmitOrder(t *testing.T) {
	chain := func(cost, violation float64, touch bool) lawChain {
		return lawChain{Cost: []float64{cost * cost}, Violation: []float64{violation}, Touch: []bool{touch}}
	}
	c := []lawChain{
		chain(1, .011, false),   // just outside, lowest value
		chain(1, 1e-5, false),   // the old gap: no sweep
		chain(3, 0, true),       // passes
		chain(2, omitTol, true), // passes at the tolerance
		chain(1, 5, true),
	}
	if got := omitBest(c); !slices.Equal(got, []int{3, 2, 1, 0, 4}) {
		t.Fatal(got)
	}
	if off, excess := omitOffset([]float64{-4, -6.5, -5}); off != -5.25 || excess != .5 {
		t.Fatal("offset", off, excess)
	}
}

func TestOmitLaw(t *testing.T) {
	k := calibration{Stiffness: 2e9, RateLoss: .3, HalfSteps: 1, Top: 5, Exponent: 1}
	x := []feltSetting{{K: k}, {K: k}}
	x[0].K.Key, x[1].K.Key, x[1].K.Stiffness, x[1].K.HalfSteps, x[1].K.RateLoss = 84, 93, 4e9, 3, .75
	for i := range x {
		x[i].S.RateSpeed = .1
		y := x[i]
		y.K.Stiffness, y.K.Top, y.K.RateLoss = 0, 0, 0
		y = omitApply(omitBetween(x[0], x[1], x[i].K.Key), y)
		if y.K.HalfSteps != x[i].K.HalfSteps || math.Abs(y.K.Stiffness/x[i].K.Stiffness-1) > 1e-12 || math.Abs(y.K.Top/5-1) > 1e-12 || math.Abs(y.K.Exponent-1) > 1e-12 {
			t.Fatal("end key", i, y.K)
		}
	}
	y := x[0]
	y.K.Key = 88
	y = omitApply(omitBetween(x[0], x[1], 88), y)
	if y.K.HalfSteps != 2 || math.Abs(y.K.RateLoss-.5) > 1e-12 || math.Abs(math.Log2(y.K.Stiffness/2e9)-4./9) > 1e-12 {
		t.Fatal("between", y.K)
	}
	rng := rand.New(rand.NewPCG(3, 4))
	for range 1000 {
		w := lawRandom(0, rng)
		y.K.Key = 76
		y = omitApply(w, y)
		if y.K.RateLoss < 0 || y.K.RateLoss > .95 || y.S.Depth < 0 || y.S.Gradient < 0 || y.K.Top > 8+1e-9 || y.K.Stiffness < 1e8-1 {
			t.Fatal("bounds", y)
		}
	}
	if z := omitPlain(y); z.K.GapLeft != 0 || z.S.Face != ([3]float64{}) {
		t.Fatal("plain")
	}
}

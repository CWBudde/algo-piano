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
	"github.com/cwbudde/algo-piano/internal/study/prediction/coupling"
)

// One hammer force law and launch curve for four treble keys, against the
// same search with an independent hammer per key. Fixed before the first
// run and before scoring any omitted strike.
//
//   - Judge the split with command 127 omitted first. The shared law passes
//     if, in every random stream, it meets all training limits, its mean
//     omitted distance over the four keys falls below the existing fits by
//     more than the range between streams, its pooled omitted late H1 RMS is
//     at most lawMargin higher and its pooled omitted late H2/H1 error is
//     lower.
//   - Only then apply the same three conditions to all three splits.
//   - Compare shared and independent hammers with the same measures. That
//     comparison explains the result and does not decide it.
//
// The recordings have no known gain. The older check pins the simulated
// level at each command within 1 dB of the starting fit, which would also
// pin the launch curve to its assumed values. Compare levels after removing
// the change in impact speed, so launch can move and hammer efficiency cannot.
const (
	lawMargin  = .2
	lawStreams = 3
	lawSpread  = 3 // random starts per exponent, next to one from existing fits
	lawFinal   = 3 // chains that also refit the strings
	lawRounds  = 16
	lawSteps   = 7 // force exponents 1.5 to 4.5
)

var lawKeys = []int{81, 84, 88, 93}

// Draws in the two hammer stages and per string round. A shared draw costs
// 2.5 key evaluations on average, so 5/8 as many draws per separate key
// give both arms the same number of evaluations on every key.
var lawDraws = map[bool][3]int{true: {600, 3000, 300}, false: {375, 1875, 188}}

const lawStringDraws = 128

type lawAxis struct {
	lo, hi, step, span float64 // span limits the change from key 81 to 93
	log                bool
}

var lawAxes = [7]lawAxis{
	{1e8, 1e12, 1, 2, true},           // stiffness, N/m^2.5 at 0.5 mm
	{0, .95, .4, .4, false},           // rate loss
	{.001, 1, 2, 2, true},             // speed scale of the loss, m/s
	{0, 30000, 4000, 6000, false},     // its growth with indentation, 1/s
	{0, .0005, .00025, .00015, false}, // depth of the surface layer, m
	{.4, 1.6, .3, .3, true},           // impact speed at command 32, m/s
	{2, 8, .3, .3, true},              // impact speed at command 127, m/s
}

// V holds each coordinate at keys 81 and 93, in log units where marked.
// Everything between is a straight line. HalfSteps and Rounded are shared.
type hammerLaw struct {
	HalfSteps int
	Rounded   bool
	V         [7][2]float64
}

func (a lawAxis) bounds() (float64, float64) {
	if a.log {
		return math.Log(a.lo), math.Log(a.hi)
	}
	return a.lo, a.hi
}

func (w *hammerLaw) clip(i int) {
	lo, hi := lawAxes[i].bounds()
	v := &w.V[i]
	v[0] = kit.Clip(v[0], lo, hi)
	v[1] = kit.Clip(kit.Clip(v[1], v[0]-lawAxes[i].span, v[0]+lawAxes[i].span), lo, hi)
}

func (w hammerLaw) at(i, key int) float64 {
	t := float64(key-lawKeys[0]) / float64(lawKeys[len(lawKeys)-1]-lawKeys[0])
	x := w.V[i][0] + t*(w.V[i][1]-w.V[i][0])
	if lawAxes[i].log {
		return math.Exp(x)
	}
	return x
}

func (w hammerLaw) apply(x feltSetting) feltSetting {
	k := x.K.Key
	x.K.HalfSteps, x.S.Rounded = w.HalfSteps, w.Rounded
	x.K.Stiffness, x.K.RateLoss = w.at(0, k), w.at(1, k)
	x.S.RateSpeed, x.S.Gradient, x.S.Depth = min(1, w.at(2, k)), w.at(3, k), w.at(4, k)
	x.K.Top = w.at(6, k)
	x.K.Exponent = math.Log(w.at(6, k)/w.at(5, k)) / math.Log(127./32)
	return x
}

// lawValues returns the coordinates of one hammer, in log units where marked.
func lawValues(x feltSetting) [len(lawAxes)]float64 {
	rate := x.S.RateSpeed
	if rate == 0 {
		rate = 1 // the solver's default
	}
	v := [...]float64{x.K.Stiffness, x.K.RateLoss, rate, x.S.Gradient, x.S.Depth, oldSpeed(x.K, 32), oldSpeed(x.K, 127)}
	for i, a := range lawAxes {
		if a.log {
			v[i] = math.Log(v[i])
		}
	}
	return v
}

// Regress the existing settings of one split on key. A single key keeps its
// own values. No setting of another split enters.
func lawFrom(x []feltSetting) hammerLaw {
	var w hammerLaw
	var steps, round int
	for _, q := range x {
		steps += q.K.HalfSteps
		round += b2i(q.S.Rounded)
	}
	w.HalfSteps = int(math.Round(float64(steps) / float64(len(x))))
	w.Rounded = 2*round > len(x)
	for i := range lawAxes {
		var t, y []float64
		for _, q := range x {
			t, y = append(t, float64(q.K.Key-81)/12), append(y, lawValues(q)[i])
		}
		mt, my := kit.Mean(t), kit.Mean(y)
		var slope, norm float64
		for j := range t {
			slope += (t[j] - mt) * (y[j] - my)
			norm += (t[j] - mt) * (t[j] - mt)
		}
		if norm > 0 {
			slope /= norm
		}
		w.V[i] = [2]float64{my - mt*slope, my + (1-mt)*slope}
		w.clip(i)
	}
	return w
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// Cover the range of stiffness, loss and launch instead of the vicinity
// of any earlier fit.
func lawRandom(steps int, rng *rand.Rand) hammerLaw {
	w := hammerLaw{HalfSteps: steps, Rounded: rng.IntN(2) == 0}
	for i, r := range [7][2]float64{{3e8, 3e11}, {0, .9}, {.01, 1}, {0, 4000}, {0, .0003}, {.5, 1.4}, {2.5, 7}} {
		if lawAxes[i].log {
			r[0], r[1] = math.Log(r[0]), math.Log(r[1])
		}
		x := r[0] + rng.Float64()*(r[1]-r[0])
		w.V[i] = [2]float64{x, x + lawAxes[i].span*(rng.Float64()-.5)}
		w.clip(i)
	}
	return w
}

// A lawTarget sees two training strikes of one key.
type lawTarget struct {
	jointTarget
	base feltSetting
}

func (t *lawTarget) shift(x feltSetting, v int) float64 {
	return kit.DB20(oldSpeed(x.K, v) / oldSpeed(t.base.K, v))
}

// Return the squared contrast objective and the total violation of the
// level, spectral, attack and H1 limits. Same limits as jointTarget. Both
// sums only grow, so stop when lost reports that a partial sum cannot win.
func (t *lawTarget) score(b *lawBench, m *inverseMeter, x feltSetting, lost func(cost, violation float64) bool) (cost, violation float64) {
	defer func() {
		if r := recover(); r != nil {
			if s, ok := r.(string); !ok || !strings.HasPrefix(s, "hammer contact did not converge") {
				panic(r)
			}
			cost, violation = 1e4, 100
		}
	}()
	var tail float64
	for i, q := range t.pairs {
		y := b.render(x, q.velocity)
		if y == nil {
			return 1e4, 100
		}
		z, ref := m.measure(y, q.ref), t.baseline[i]
		tail += .5 * z.Tail * z.Tail
		cost += .5 * z.contrastSquared()
		violation += max(0., math.Abs(z.Level-ref.Level-t.shift(x, q.velocity))-1)
		for _, d := range []float64{z.Score - ref.Score, z.Upper - ref.Upper, z.Attack - ref.Attack} {
			violation += 100 * max(0., d-.005)
		}
		if lost != nil && lost(cost, violation) {
			return cost, math.Inf(1)
		}
	}
	violation += max(0., math.Sqrt(tail)-t.tailLimit)
	if lost != nil && lost(cost, violation) {
		return cost, math.Inf(1)
	}
	y := b.render(x, x.K.Held)
	if y == nil {
		return 1e4, 100
	}
	violation += max(0., math.Abs(db(y)-t.heldLevel-t.shift(x, x.K.Held))-1)
	if !(cost < 1e4 && violation < 1e4) {
		return 1e4, 100
	}
	return
}

func (t *lawTarget) touch(b *feltBench, x feltSetting) bool {
	d := b.combinedStep(x, 2.85)
	return d.Peak <= 2.85 && math.Abs(d.Range-t.rise-t.shift(x, 32)) <= 1.5
}

// lawChain is one local search. Its keys all follow Law.
type lawChain struct {
	Start           int // 0 for the existing fits, else a random start
	Law             hammerLaw
	Keys            []jointPoint
	Cost, Violation []float64
	Touch           []bool  // passed the velocity sweep since the last change
	Pull            float64 `json:",omitempty"` // penalty of TestHammerPull
	Tried, Accepted int
}

func (c *lawChain) clone() lawChain {
	d := *c
	d.Keys, d.Cost, d.Violation, d.Touch = slices.Clone(c.Keys), slices.Clone(c.Cost), slices.Clone(c.Violation), slices.Clone(c.Touch)
	return d
}

func (c *lawChain) objective() float64 { return math.Sqrt(kit.Mean(c.Cost)) }
func (c *lawChain) excess() float64    { return kit.Sum(c.Violation) }
func (c *lawChain) value() float64     { return c.objective() + c.Pull + 20*c.excess() }

// lawRun is one split of one population. Key is 0 for the shared law.
type lawRun struct {
	Key, Stream, Held int
	Limits            []float64
	Stages            [3][]lawChain
	keys              []int
	targets           []*lawTarget
	seeds             []jointPoint
	benches           []*lawBench
}

func (r *lawRun) path(dir string) string {
	return filepath.Join(dir, fmt.Sprintf("law-%d-%d-%d.json", r.Key, r.Stream, r.Held))
}

func (r *lawRun) rng(stage, chain, step int) *rand.Rand {
	return rand.New(rand.NewPCG(uint64(550321+1000*r.Stream+r.Key), uint64(r.Held+1000*(stage+10*(chain+100*step)))))
}

// Forces last at most 1152 samples. Convolve them with the one-second
// response in blocks instead of one long transform. The result is the same
// and most of the search time is spent here.
const lawBlock = 8192 - 1152

type lawBench struct {
	feltBench // full stays without kernels
	blocks    [][][]complex128
	sum       []float64
	spec      [3][]complex128
}

func newLawBench(b *feltBench) *lawBench {
	q := &lawBench{feltBench: feltBench{mech: b.mech, attack: feltFFT{kernels: b.attack.kernels}}}
	for _, k := range b.full.kernels {
		clear(b.full.output)
		copy(b.full.spec, k)
		kit.Check(b.full.plan.Inverse(b.full.output, b.full.spec))
		for i := 0; i*lawBlock < 48000; i++ {
			if len(q.blocks) == i {
				q.blocks = append(q.blocks, nil)
			}
			q.blocks[i] = append(q.blocks[i], kit.RFFT(b.full.output[i*lawBlock:min(48000, (i+1)*lawBlock)], 8192))
		}
	}
	return q
}

// Benches share the computed kernels. Each worker needs its own buffers.
func (b *lawBench) clone() *lawBench {
	c := &lawBench{feltBench: feltBench{mech: b.mech, attack: feltTransform(8192)}, blocks: b.blocks, sum: make([]float64, 48000+8192)}
	c.attack.kernels = b.attack.kernels
	for i := range c.spec {
		c.spec[i] = make([]complex128, len(c.attack.spec))
	}
	return c
}

func (b *lawBench) close() { b.attack.plan.Close() }

// The same strike as jointRender.
func (b *lawBench) render(x feltSetting, v int) []float64 {
	speed := oldSpeed(x.K, v)
	f := b.mech.Forces(x.K, x.S, speed, launchG, letOff)
	if !inverseReversal(f, x.K.Mass, speed) {
		return nil
	}
	t := &b.attack
	for i, y := range f {
		clear(t.input)
		copy(t.input, y)
		kit.Check(t.plan.Forward(b.spec[i], t.input))
	}
	clear(b.sum)
	for i, wires := range b.blocks {
		clear(t.spec)
		for w, h := range wires {
			for j, a := range b.spec[w] {
				t.spec[j] += h[j] * a
			}
		}
		kit.Check(t.plan.Inverse(t.output, t.spec))
		out := b.sum[i*lawBlock:]
		for j, a := range t.output {
			out[j] += a
		}
	}
	return b.sum[:48000]
}

type lawWorker struct {
	run     *lawRun
	benches []*lawBench
	meters  []inverseMeter
}

func (r *lawRun) worker(benches []*lawBench) lawWorker {
	w := lawWorker{run: r}
	for i, b := range benches {
		w.benches = append(w.benches, b.clone())
		w.meters = append(w.meters, newInverseMeter(r.seeds[i].X.K))
	}
	return w
}

func (w *lawWorker) close() {
	for i, b := range w.benches {
		b.close()
		w.meters[i].fft.plan.Close()
	}
}

func (w *lawWorker) refresh(c *lawChain, i int) {
	c.Cost[i], c.Violation[i] = w.run.targets[i].score(w.benches[i], &w.meters[i], c.Keys[i].X, nil)
	c.Touch[i] = false
}

// improve refreshes the changed keys. It reports false without finishing
// once the chain can no longer fall below the given value.
func (w *lawWorker) improve(c *lawChain, keys []int, value float64) bool {
	for _, i := range keys {
		c.Cost[i], c.Violation[i], c.Touch[i] = 0, 0, false
	}
	for _, i := range keys {
		lost := func(cost, violation float64) bool {
			c.Cost[i], c.Violation[i] = cost, violation
			return !(c.value() < value)
		}
		cost, violation := w.run.targets[i].score(w.benches[i], &w.meters[i], c.Keys[i].X, lost)
		if lost(cost, violation) {
			return false
		}
	}
	return true
}

// Accept c over old if it is better. Run the expensive velocity sweep only
// for a chain that meets all other limits. This keeps such chains smooth.
func (w *lawWorker) accept(c, old *lawChain) bool {
	if !(c.value() < old.value()) {
		return false
	}
	if c.excess() == 0 {
		for i := range c.Keys {
			if !c.Touch[i] {
				if !w.run.targets[i].touch(&w.benches[i].feltBench, c.Keys[i].X) {
					return false
				}
				c.Touch[i] = true
			}
		}
	}
	return true
}

func lawWidth(rng *rand.Rand) float64 {
	if rng.IntN(8) == 0 {
		return 1
	}
	return math.Exp2(-float64(rng.IntN(11)))
}

func (w *hammerLaw) move(shared bool, rng *rand.Rand) {
	width := lawWidth(rng)
	for _, i := range rng.Perm(8)[:1+rng.IntN(4)] {
		if i == 7 {
			if rng.IntN(4) == 0 {
				w.Rounded = !w.Rounded
			}
			continue
		}
		d := lawAxes[i].step * width * rng.NormFloat64()
		ends := 0
		if shared {
			ends = rng.IntN(3)
		}
		if ends != 2 {
			w.V[i][0] += d
		}
		if ends != 1 {
			w.V[i][1] += d
		}
		w.clip(i)
	}
}

// Wire heights and the force distribution across the face are local
// regulation. They stay individual in both arms, with the older bounds.
func lawLocal(x feltSetting, rng *rand.Rand) feltSetting {
	width := lawWidth(rng)
	a, b := 0., 0.
	if f := x.S.Face; f != ([3]float64{}) {
		a, b = (f[0]-f[2])/2, (1-f[1])/2
	}
	for _, i := range rng.Perm(4)[:1+rng.IntN(3)] {
		d := width * rng.NormFloat64()
		switch i {
		case 0:
			x.K.GapLeft = kit.Clip(x.K.GapLeft+.00015*d, -.00015, .00015)
		case 1:
			x.K.GapRight = kit.Clip(x.K.GapRight+.00015*d, -.00015, .00015)
		case 2:
			a = kit.Clip(a+.2*d, -.2, .2)
		case 3:
			b = kit.Clip(b+.12*d, -.12, .12)
		}
	}
	x.S.Face = unisonFace(a, b)
	return x
}

// only restricts the search to local settings of one key, or is negative.
func (w *lawWorker) tune(c *lawChain, draws, only int, rng *rand.Rand) {
	for range draws {
		c.Tried++
		next := c.clone()
		var keys []int
		if only >= 0 || rng.IntN(2) == 0 {
			i := only
			if i < 0 {
				i = rng.IntN(len(next.Keys))
			}
			next.Keys[i].X = lawLocal(next.Keys[i].X, rng)
			keys = append(keys, i)
		} else {
			next.Law.move(len(next.Keys) > 1, rng)
			for i := range next.Keys {
				next.Keys[i].X = next.Law.apply(next.Keys[i].X)
			}
			keys = rng.Perm(len(next.Keys))
		}
		if w.improve(&next, keys, c.value()) && w.accept(&next, c) {
			next.Accepted++
			*c = next
		}
	}
}

func (w *lawWorker) start(law hammerLaw, id int) lawChain {
	n := len(w.run.seeds)
	c := lawChain{Start: id, Law: law, Keys: slices.Clone(w.run.seeds), Cost: make([]float64, n), Violation: make([]float64, n), Touch: make([]bool, n)}
	for i := range c.Keys {
		c.Keys[i].X = law.apply(c.Keys[i].X)
	}
	for i := range c.Keys {
		c.Violation[i] = 100
	}
	for i := range c.Keys {
		w.refresh(&c, i)
		if id > 0 && c.Violation[i] >= 100 {
			break
		}
	}
	return c
}

func (r *lawRun) save(dir string) {
	path := r.path(dir)
	kit.Check(os.WriteFile(path+".tmp", kit.Must(json.Marshal(r)), 0600))
	kit.Check(os.Rename(path+".tmp", path))
}

func lawBest(c []lawChain) []int {
	ids := make([]int, len(c))
	for i := range ids {
		ids[i] = i
	}
	slices.SortStableFunc(ids, func(i, j int) int { return cmp.Compare(c[i].value(), c[j].value()) })
	return ids
}

// Stages: every start, then the best start of each exponent. Both keep the
// existing strings, so all exponents can be compared on equal terms.
func (r *lawRun) begin(chain int) lawChain {
	w := r.worker(r.benches)
	defer w.close()
	rng := r.rng(0, chain, 0)
	steps, start := chain%lawSteps-2, chain/lawSteps
	var x []feltSetting
	for _, p := range r.seeds {
		x = append(x, p.X)
	}
	law := lawFrom(x)
	law.HalfSteps = steps
	if start > 0 {
		law = lawRandom(steps, rng)
	}
	c := w.start(law, start)
	// A hammer that never leaves the string gives no direction to follow.
	for try := 0; start > 0 && slices.Contains(c.Violation, 100) && try < 100; try++ {
		c = w.start(lawRandom(steps, rng), start)
	}
	w.tune(&c, lawDraws[r.Key == 0][0], -1, rng)
	return c
}

// lawStrings rebuilds the strings of one key. The panel ignores the hammer.
func lawStrings(s fieldState, i int, p jointPoint) *lawBench {
	panel, n := feltPanel(s, s.Keys[i], p.X)
	b := panel.prepareLoss(n, p.Loss)
	defer b.close()
	return newLawBench(&b)
}

type lawInput struct {
	dir   string
	s     fieldState
	x     []feltSetting
	pairs [][]trainingPair
	joint []jointRow
}

func lawData(t *testing.T) (lawInput, multiInput) {
	dir, s, x, idx := unisonReference(t)
	_, d, _ := fieldInput(t)
	pairs := d.Data.training()
	checkIdentificationSplit(s.Keys, pairs)
	return lawInput{dir, s, x, pairs, dualSeeds(dir, x, idx)}, d.Data
}

// The existing fit of a key: the joint fit on C6, otherwise its contact fit.
func (in *lawInput) seed(i int) jointPoint {
	if k := in.x[i].K; k.Key == 84 {
		return in.joint[slices.Index(grandGrid, k.Held)].Point
	}
	return jointPoint{X: in.x[i], Loss: coupling.WireLoss{1, 1, 1}}
}

func (in *lawInput) target(i int) *lawTarget {
	t := &lawTarget{jointC6Reference(in.s, i, in.x[i], in.pairs[i]), in.x[i]}
	var tail float64
	for _, z := range t.baseline {
		tail += .5 * z.Tail * z.Tail
	}
	t.tailLimit = math.Sqrt(tail) + lawMargin
	if k := in.x[i].K; k.Key == 84 {
		// The seed objective is exactly its pooled late H1 RMS.
		t.tailLimit = in.joint[slices.Index(grandGrid, k.Held)].Objective + lawMargin
	}
	return t
}

func (in *lawInput) runs() []*lawRun {
	type entry struct {
		target *lawTarget
		bench  *lawBench
	}
	n := len(in.s.Keys)
	table := make([]entry, n)
	kit.Parallel(n, runtime.GOMAXPROCS(0), func(i int) {
		if slices.Contains(lawKeys, in.s.Keys[i].Key) {
			table[i] = entry{in.target(i), lawStrings(in.s, i, in.seed(i))}
		}
	})
	var runs []*lawRun
	for stream := range lawStreams {
		for _, set := range [][]int{lawKeys, {81}, {84}, {88}, {93}} {
			for l, v := range grandGrid {
				r := &lawRun{Stream: stream, Held: v, keys: set}
				if len(set) == 1 {
					r.Key = set[0]
				}
				for _, key := range set {
					i := keyIndices(in.s, key)[l]
					r.targets, r.benches = append(r.targets, table[i].target), append(r.benches, table[i].bench)
					r.seeds = append(r.seeds, in.seed(i))
					r.Limits = append(r.Limits, table[i].target.tailLimit)
				}
				runs = append(runs, r)
			}
		}
	}
	return runs
}

type lawJob struct{ run, chain, key int }

func TestC6LawFit(t *testing.T) {
	in, _ := lawData(t)
	runs := in.runs()
	workers := runtime.GOMAXPROCS(0)
	stage := func(n int, f func(j lawJob)) {
		var jobs []lawJob
		for c := range n {
			for i := range runs {
				jobs = append(jobs, lawJob{i, c, 0})
			}
		}
		kit.Parallel(len(jobs), workers, func(i int) { f(jobs[i]) })
	}
	for _, r := range runs {
		r.Stages[0], r.Stages[1] = make([]lawChain, lawSteps*(1+lawSpread)), make([]lawChain, lawSteps)
	}
	stage(lawSteps*(1+lawSpread), func(j lawJob) { runs[j.run].Stages[0][j.chain] = runs[j.run].begin(j.chain) })
	t.Log("starts complete")
	stage(lawSteps, func(j lawJob) {
		r := runs[j.run]
		// Best start of this exponent.
		var c *lawChain
		for i := j.chain; i < len(r.Stages[0]); i += lawSteps {
			if q := &r.Stages[0][i]; c == nil || q.value() < c.value() {
				c = q
			}
		}
		w := r.worker(r.benches)
		defer w.close()
		q := c.clone()
		q.Tried, q.Accepted = 0, 0
		w.tune(&q, lawDraws[r.Key == 0][1], -1, r.rng(1, j.chain, 0))
		r.Stages[1][j.chain] = q
	})
	t.Log("exponents complete")
	benches := make([][lawFinal][]*lawBench, len(runs))
	for i, r := range runs {
		for c, id := range lawBest(r.Stages[1])[:lawFinal] {
			q := r.Stages[1][id].clone()
			q.Tried, q.Accepted = 0, 0
			r.Stages[2] = append(r.Stages[2], q)
			benches[i][c] = slices.Clone(r.benches)
		}
		r.save(in.dir)
	}
	for round := range lawRounds {
		var jobs []lawJob
		for i, r := range runs {
			for c := range lawFinal {
				for k := range r.keys {
					jobs = append(jobs, lawJob{i, c, k})
				}
			}
		}
		// One string proposal per key. Retune its local contact and keep
		// the hammer law, so the four keys do not depend on each other.
		type proposal struct {
			c lawChain
			b *lawBench
		}
		found := make([]proposal, len(jobs))
		kit.Parallel(len(jobs), workers, func(n int) {
			j := jobs[n]
			r := runs[j.run]
			rng := r.rng(2, j.chain, 1+8*round+j.key)
			c := r.Stages[2][j.chain].clone()
			p := &c.Keys[j.key]
			*p, rng = dualMove(*p, round/2, 3*rng.IntN(6), rng)
			i := keyIndices(in.s, r.keys[j.key])[slices.Index(grandGrid, r.Held)]
			b := lawStrings(in.s, i, *p)
			set := slices.Clone(benches[j.run][j.chain])
			set[j.key] = b
			w := r.worker(set)
			defer w.close()
			w.refresh(&c, j.key)
			c.Tried = 1
			w.tune(&c, lawStringDraws, j.key, rng)
			found[n] = proposal{c, b}
		})
		for n, j := range jobs {
			c, q := &runs[j.run].Stages[2][j.chain], found[n].c
			next := c.clone()
			next.Keys[j.key], next.Cost[j.key], next.Violation[j.key], next.Touch[j.key] = q.Keys[j.key], q.Cost[j.key], q.Violation[j.key], q.Touch[j.key]
			next.Tried += q.Tried
			c.Tried += q.Tried
			set := slices.Clone(benches[j.run][j.chain])
			set[j.key] = found[n].b
			w := runs[j.run].worker(set)
			if w.accept(&next, c) {
				next.Accepted++
				*c, benches[j.run][j.chain] = next, set
			}
			w.close()
		}
		stage(lawFinal, func(j lawJob) {
			r := runs[j.run]
			w := r.worker(benches[j.run][j.chain])
			defer w.close()
			w.tune(&r.Stages[2][j.chain], lawDraws[r.Key == 0][2], -1, r.rng(3, j.chain, round))
		})
		var line []string
		for _, r := range runs {
			r.save(in.dir)
			if r.Key == 0 {
				c := r.Stages[2][lawBest(r.Stages[2])[0]]
				line = append(line, fmt.Sprintf("%.2f/%.3f", c.objective(), c.excess()))
			}
		}
		t.Log("round", round, line)
	}
}

func TestLawBlocks(t *testing.T) {
	k := calibration{Key: 84, Held: 32, Count: 3, Hz: 1046, B: .0009, Mass: .005, Position: .12, Stiffness: 12e9, Base: 2, RateLoss: .5, Cents: .6, Strength: 2, Corner: 800, Low: 55, High: 8900, Decay: 1, Top: 5, Exponent: 1.2}
	bank := bridgeBody{Reaction: true, Poles: []bridgePole{{400, .2, false}}, Gains: []float64{.35}, Impact: &impactLaw{Scale: 11}}
	p := speedPanel{b: pilotBoard(10), keys: []calibration{k}, banks: []bridgeBody{bank}, shape: [][]float64{bodyShape(84, 8)}, mass: []float64{coupling.ScaleMass(84)}}
	b := p.prepare(0)
	defer b.close()
	c := newLawBench(&b).clone()
	defer c.close()
	for _, v := range grandGrid {
		x := feltSetting{K: k}
		want := slices.Clone(b.jointRender(x, v))
		if err := kit.Norm(kit.Sub(c.render(x, v), want)) / kit.Norm(want); !(err < 1e-12) {
			t.Fatal(v, err)
		}
	}
}

func TestHammerLaw(t *testing.T) {
	k := calibration{Key: 81, Stiffness: 2e9, RateLoss: .3, HalfSteps: 1}
	x := []feltSetting{{K: k, S: coupling.Surface{RateSpeed: .1}}, {K: k, S: coupling.Surface{RateSpeed: .1}}}
	x[1].K.Key, x[1].K.Stiffness = 93, 4e9
	w := lawFrom(x)
	y := x[0]
	y.K.Key = 87
	y = w.apply(y)
	if w.HalfSteps != 1 || math.Abs(y.K.Stiffness/math.Sqrt(8e18)-1) > 1e-12 || math.Abs(y.S.RateSpeed-.1) > 1e-12 {
		t.Fatal("regression", w, y)
	}
	for _, v := range []int{1, 32, 80, 127} {
		if math.Abs(oldSpeed(y.K, v)/oldSpeed(x[0].K, v)-1) > 1e-12 {
			t.Fatal("launch")
		}
	}
	rng := rand.New(rand.NewPCG(1, 2))
	for range 1000 {
		w.move(true, rng)
		for i, a := range lawAxes {
			lo, hi := a.bounds()
			if v := w.V[i]; min(v[0], v[1]) < lo || max(v[0], v[1]) > hi || math.Abs(v[1]-v[0]) > a.span+1e-12 {
				t.Fatal("bounds", i, v)
			}
		}
	}
}

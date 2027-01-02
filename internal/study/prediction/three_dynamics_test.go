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

// From 60 to 84 a fit that has heard pp and mf plays ff too dull. Do two
// strikes leave the strings and the hammer open, or can no strings and
// hammer of the model play all three? Fit every key in both present fields.
//
//	mf       hears pp and mf
//	ff       hears pp and ff
//	all      hears all three
//	hammer   all, with a hammer of its own at ff
//	strings  all, with strings of their own at ff, as a control
//
// Real strings cannot change between two strikes. If strings helps as much
// as hammer, only the additional freedom does. The two dynamics of hammer
// share the exponent of the felt, which no search changes after the start.
//
// The strike point, the mass of the hammer, the stretch of the partials and
// the pitch date from a first calibration. It set them for each pair of
// dynamics on its own, and no later search changed them. On 81 the hammer
// strikes at .090 of the string in one fit and at .139 in the other. A key
// has only one of each. All arms search them within their earlier ranges,
// and hammer and strings keep them the same at all dynamics.
//
// All arms get the same number of trials and random numbers. They start from
// the finished chains of the search in middle_direction_test.go and from
// random strings with the hammers of these chains. Mf and ff only get the
// eight chains that heard the same strikes, the others all sixteen. A chain
// from the other field starts far off, so the first stage is broad.
//
// D is the distance of an arm, a heard strike being one of its arm. The gap
// of a dynamic is the distance of the arm that did not hear it less that of
// the arm that did, in the same field. Each field has heard one of the two
// itself, so the gap measures only what strings and hammer gain by hearing. Three questions, each with a rule of
// its own, averaged over keys, fields and streams, and a fourth. The rules
// were fixed before the first fit.
//
//  1. Two strikes leave the model open if all closes at least threeClosed
//     of the gap at ff, and its mean over the three dynamics is at most
//     threeCost above the heard strikes of mf and ff.
//
//  2. The hammer law is wrong if hammer has a lower mean over the three
//     dynamics than all, by at least threeGain, in every stream, on at least
//     six of nine keys, and gains more than strings.
//
//  3. The strings act differently at ff if strings does so and gains
//     more than hammer.
//
//  4. The four numbers were held back if fits that search them predict
//     better. Mf in the field that has not heard ff and ff in the field that
//     has not heard mf must be closer to the omitted strike than the
//     existing fits, by at least threeFree, and closer in every stream.
//
// A gain of threeGain is .02 at ff if the other two stay. The first three
// questions use strikes that were heard, so they show no prediction.
const (
	threeFree   = .01
	threeClosed = .7
	threeCost   = .015
	threeGain   = .02 / 3
)

var threeArms = []string{"mf", "ff", "all", "hammer", "strings"}

type threeStage struct{ chains, rounds int }

var threeStages = []threeStage{{64, 300}, {16, 1000}, {8, 1500}}

const threeDraws = 1000 // random strings per fit

const threeColumns = "Arm,Key,Field,Stream,Chain,Best,Tried,Accepted,Objective,Violation,Passes,Score32,Score80,Score127,Stiffness,Loss,Speed32,Speed127,LoudStiffness,LoudLoss,LoudSpeed32,LoudSpeed127,Position,Mass,Stretch,Hz"
const threeScores = "Arm,Key,Field,Stream,Velocity,EarlyBelow,EarlyAround,EarlyAbove,LateBelow,LateAround,LateAbove,Residual,Error"

// threeChain has the setting of pp and mf in Law and the first key and that
// of ff in Loud and the second.
type threeChain struct {
	lawChain
	Loud hammerLaw
}

func (c *threeChain) clone() threeChain { return threeChain{c.lawChain.clone(), c.Loud} }

func threeOrder(c []threeChain) []int {
	var all []lawChain
	for i := range c {
		all = append(all, c[i].lawChain)
	}
	return omitBest(all)
}

type threeFit struct {
	*secondFit
	arm   string
	name  string   // of its files, usually that of the arm
	side  [3]int   // the setting of each dynamic
	refs  [3]*view // nil for a strike the arm does not hear
	count float64
	outer *outerKey      // only in outer_keys_test.go
	plate *mobilityBoard // only in smooth_plate_test.go
}

// threeLoad prepares the fits that keep selects by their number.
func threeLoad(in lawInput, d multiInput, keep func(n int) bool) []*threeFit {
	arms := make([]int, len(threeArms))
	for a := range arms {
		arms[a] = a
	}
	var ids []int
	some := func(i int) bool {
		if !slices.ContainsFunc(arms, func(a int) bool { return keep(i*len(arms) + a) }) {
			return false
		}
		ids = append(ids, i)
		return true
	}
	var fits []*threeFit
	for n, f := range secondLoad(in, d, middleDirectionKeys, []string{"one"}, some) {
		for a, arm := range threeArms {
			if keep(ids[n]*len(arms) + a) {
				fits = append(fits, threeNew(d, f, arm))
			}
		}
	}
	return fits
}

func threeNew(d multiInput, f *secondFit, arm string) *threeFit {
	g := &threeFit{secondFit: f, arm: arm, name: arm, side: [3]int{2: 1}}
	for l, v := range grandGrid {
		if arm == "mf" && v == 127 || arm == "ff" && v == 80 {
			continue
		}
		t := d.Targets[f.run.Key][l]
		g.refs[l] = &view{t.Mono, t.Power}
		g.count++
	}
	return g
}

func (f *threeFit) path(dir string) string {
	return filepath.Join(dir, fmt.Sprintf("three-%s-%d-%d-%d.json", f.name, f.run.Key, f.run.Held, f.run.Stream))
}

// start lists the stored chains that heard no more than this arm, then the
// random ones.
func (f *threeFit) start(dir string) []threeChain {
	var out []threeChain
	for _, held := range heightsSplits {
		if held == 127 && f.arm == "ff" || held == 80 && f.arm == "mf" {
			continue
		}
		g := *f.secondFit
		g.run.Held = held
		s := limitsRead[secondState](g.path(dir))
		kit.Assert(s.Stage == len(secondStages) && len(s.Chains) == 8, "three start")
		for _, c := range s.Chains {
			x := f.adopt(c, nil)
			// Its own field has to repeat the score of the earlier study.
			kit.Assert(held != f.run.Held || f.count == 3 || f.outer != nil || math.Abs(x.objective()-c.objective()) < 1e-6, "three start repeats")
			out = append(out, x)
		}
	}
	return f.drawn(out, threeDraws)
}

// drawn adds chains with random strings.
func (f *threeFit) drawn(out []threeChain, count int) []threeChain {
	n := len(out)
	out = append(out, make([]threeChain, count)...)
	kit.Parallel(count, runtime.GOMAXPROCS(0), func(i int) { out[n+i] = f.draw(i, out[i%n]) })
	return out
}

// draw keeps the hammer of a stored chain, because the existing fit of this
// field may have heard more than the arm.
func (f *threeFit) draw(i int, from threeChain) threeChain {
	rng := f.numbers(0, i)
	if f.outer != nil {
		from = f.outer.hammer(f, i, from, rng)
	}
	c := f.adopt(from.lawChain, rng)
	w := f.worker(&c)
	defer w.close()
	for range secondTry {
		if next := f.struck(&c, rng); w.accept(&next, &c) {
			c = next
		}
	}
	return c
}

func (f *threeFit) numbers(stage, chain int) *rand.Rand {
	return rand.New(rand.NewPCG(uint64(337711+1000*f.run.Stream+f.run.Key), uint64(f.run.Held+1000*(stage+4*chain))))
}

// adopt plays strings and hammer of a chain with the field of this fit. With
// rng it draws new strings.
func (f *threeFit) adopt(c lawChain, rng *rand.Rand) threeChain {
	p := c.Keys[0]
	k, own := &p.X.K, f.run.seed.X.K
	k.Held, k.Low, k.High, k.Decay, k.Weights = own.Held, own.Low, own.High, own.Decay, own.Weights
	if rng != nil {
		p = f.random(p, rng)
		k = &p.X.K
		lo, hi := threeMass(*k)
		k.Position, k.Mass = threeNear+rng.Float64()*(threeFar-threeNear), lo+rng.Float64()*(hi-lo)
		if rng.IntN(2) == 0 {
			k.B = 1e-5 * math.Pow(1e3, rng.Float64())
		}
	}
	if cents := 1200 * math.Log2(k.Hz/own.Hz); math.Abs(cents) > f.pitch() {
		k.Hz = own.Hz * math.Exp2(math.Copysign(f.pitch(), cents)/1200) // only from the other field
	}
	x := threeChain{lawChain{Start: c.Start, Law: c.Law, Keys: []jointPoint{p, p}, Cost: []float64{1e4}, Violation: []float64{100}, Touch: []bool{false}}, c.Law}
	w := f.worker(&x)
	defer w.close()
	w.score(&x, nil)
	x.Touch[0] = x.excess() <= omitTol && w.smooth(&x, nil)
	return x
}

// The range of the strike point and of the pitch in cents. Those of the
// mass and the stretch are in threeMass and frame.
const (
	threeNear, threeFar = .09, .165
	threePitch          = 5
)

// pitch is wider above 88, where the earlier search was too, and for keys
// without a calibration.
func (f *threeFit) pitch() float64 {
	if f.run.Key > 88 || f.outer != nil && f.outer.fresh {
		return limitsPitch
	}
	return threePitch
}

func threeMass(k calibration) (lo, hi float64) {
	m := .008 * math.Pow(260/kit.PitchHz(k.Key), .15)
	return .75 * m, 1.3 * m
}

// frame moves the four numbers of a key that no dynamic can change.
func (f *threeFit) frame(p jointPoint, width float64, rng *rand.Rand) jointPoint {
	k := &p.X.K
	for _, i := range rng.Perm(4)[:1+rng.IntN(4)] {
		d := width * rng.NormFloat64()
		switch i {
		case 0:
			k.Position = kit.Clip(k.Position+.012*d, threeNear, threeFar)
		case 1:
			lo, hi := threeMass(*k)
			k.Mass = kit.Clip(k.Mass*math.Exp(.14*d), lo, hi)
		case 2:
			k.B = kit.Clip(k.B*math.Exp(.2*d), 1e-5, .01)
		case 3:
			base := f.run.seed.X.K.Hz
			k.Hz = base * math.Exp2(kit.Clip(1200*math.Log2(k.Hz/base)+1.5*d, -f.pitch(), f.pitch())/1200)
		}
	}
	return p
}

// threeWorker has one bench for each set of strings.
type threeWorker struct {
	f     *threeFit
	bench [2]*lawBench
	meter inverseMeter
}

func (f *threeFit) worker(c *threeChain) *threeWorker {
	w := &threeWorker{f: f, meter: newInverseMeter(c.Keys[0].X.K)}
	for i := range w.bench {
		w.bench[i] = f.body.bench(c.Keys[i])
		if f.arm != "strings" {
			w.bench[1] = w.bench[0]
			break
		}
	}
	return w
}

func (w *threeWorker) close() {
	w.bench[0].close()
	if w.bench[1] != w.bench[0] {
		w.bench[1].close()
	}
	w.meter.fft.plan.Close()
}

// score fills in the squared distance of the heard strikes and the violation
// of the level limits, like refitTarget.score.
func (w *threeWorker) score(c *threeChain, lost func(cost, violation float64) bool) (gone bool) {
	set := func(cost, violation float64) { c.Cost[0], c.Violation[0] = cost, violation }
	defer func() {
		if r := recover(); r != nil {
			if s, ok := r.(string); !ok || !strings.HasPrefix(s, "hammer contact did not converge") {
				panic(r)
			}
			set(1e4, 100)
			gone = lost != nil && lost(1e4, 100)
		}
	}()
	t := w.f.run.target
	var distance float64
	var level []float64
	for l, v := range grandGrid {
		x := c.Keys[w.f.side[l]].X
		y := w.bench[w.f.side[l]].render(x, v)
		if y == nil {
			set(1e4, 100)
			return lost != nil && lost(1e4, 100)
		}
		level = append(level, refitLevel(y)-t.level[l]-t.shift(x, v))
		if ref := w.f.refs[l]; ref != nil {
			distance += w.meter.measure(y, *ref).Score / w.f.count
		}
		_, violation := omitOffset(level)
		set(distance*distance, violation)
		if lost != nil && lost(distance*distance, violation) {
			return true
		}
	}
	return false
}

// smooth runs the velocity check with each hammer and set of strings. It
// skips what passed in old.
func (w *threeWorker) smooth(c, old *threeChain) bool {
	for i, p := range c.Keys {
		if i == 1 && p == c.Keys[0] || old != nil && omitPasses(&old.lawChain) && slices.Contains(old.Keys, p) {
			continue
		}
		if !refitSmooth(w.bench[i].refitSweep(p.X, false)) {
			return false
		}
	}
	return true
}

// accept follows refitWorker.accept.
func (w *threeWorker) accept(c, old *threeChain) bool {
	passes, goal := omitPasses(&old.lawChain), old.value()
	if passes {
		goal *= 1 - refitGain
	}
	c.Touch[0] = false
	if w.score(c, func(cost, violation float64) bool {
		if passes && violation > omitTol {
			return true
		}
		return !(c.value() < goal) && (passes || violation > omitTol)
	}) {
		return false
	}
	if c.excess() <= omitTol {
		c.Touch[0] = w.smooth(c, old)
		return c.Touch[0]
	}
	return true
}

// sides picks the settings that a move changes: both, unless the arm may
// change this part for ff alone. Then it is either or both.
func (f *threeFit) sides(part string, rng *rand.Rand) []int {
	pick := rng.IntN(3)
	if f.arm != part || pick == 2 {
		return []int{0, 1}
	}
	return []int{pick}
}

// strung changes the strings and struck the hammer. The same random numbers
// apply to both settings, so that equal parts stay equal.
func (f *threeFit) strung(c *threeChain, rng *rand.Rand) threeChain {
	next := c.clone()
	width, seed := math.Exp2(-float64(rng.IntN(9))), rng.Uint64()
	if rng.IntN(4) == 0 {
		for i := range next.Keys {
			next.Keys[i] = f.frame(c.Keys[i], width, rand.New(rand.NewPCG(seed, 3)))
		}
		return next
	}
	for _, i := range f.sides("strings", rng) {
		next.Keys[i] = f.move(c.Keys[i], width, rand.New(rand.NewPCG(seed, 1)))
		next.Keys[i].X.K.Hz = c.Keys[i].X.K.Hz // move rounds it
	}
	return next
}

func (f *threeFit) struck(c *threeChain, rng *rand.Rand) threeChain {
	next := c.clone()
	seed := rng.Uint64()
	for _, i := range f.sides("hammer", rng) {
		law := []*hammerLaw{&next.Law, &next.Loud}[i]
		law.move(false, rand.New(rand.NewPCG(seed, 2)))
		next.Keys[i].X = f.run.apply(*law, next.Keys[i].X)
	}
	return next
}

// climb is that of secondFit.
func (f *threeFit) climb(rng *rand.Rand, rounds int, c threeChain) threeChain {
	c = c.clone()
	w := f.worker(&c)
	defer func() { w.close() }()
	for round := range rounds {
		if round%secondEvery == secondEvery-1 {
			for range secondHammer {
				c.Tried++
				if next := f.struck(&c, rng); w.accept(&next, &c) {
					next.Accepted++
					c = next
				}
			}
		}
		c.Tried++
		next := f.strung(&c, rng)
		q := f.worker(&next)
		if q.accept(&next, &c) {
			next.Accepted++
			c = next
			w, q = q, w
		}
		q.close()
	}
	return c
}

// stages is the plan of the search.
func (f *threeFit) stages() []threeStage {
	if f.outer != nil {
		return f.outer.stages()
	}
	return threeStages
}

type threeState struct {
	Stage  int
	Chains []threeChain
}

// TestThreeDynamicsFit runs all fits. REFIT_SHARD=i/n assigns every nth to
// one process. Finished stages are kept.
func TestThreeDynamicsFit(t *testing.T) {
	in, d := lawData(t)
	shard, shards := 0, 1
	if v := os.Getenv("REFIT_SHARD"); v != "" {
		kit.Must(fmt.Sscanf(v, "%d/%d", &shard, &shards))
	}
	for _, f := range threeLoad(in, d, func(n int) bool { return n%shards == shard }) {
		f.fit(t, in.dir)
	}
}

// fit runs the stages that are not yet stored.
func (f *threeFit) fit(t *testing.T, dir string) {
	s := threeState{}
	path := f.path(dir)
	if kit.Exists(path) {
		s = limitsRead[threeState](path)
	} else {
		if f.outer != nil {
			s.Chains = f.outer.start(f, dir)
		} else {
			s.Chains = f.start(dir)
		}
		best := &s.Chains[threeOrder(s.Chains)[0]]
		t.Logf("%s %d %d %d start: %d chains, training %.5f, passes %v", f.name, f.run.Key, f.run.Held, f.run.Stream, len(s.Chains), best.objective(), omitPasses(&best.lawChain))
	}
	stages := f.stages()
	for ; s.Stage < len(stages); s.Stage++ {
		p := stages[s.Stage]
		next := make([]threeChain, p.chains)
		order := threeOrder(s.Chains)
		kit.Parallel(p.chains, runtime.GOMAXPROCS(0), func(j int) {
			next[j] = f.climb(f.numbers(1+s.Stage, j), p.rounds, s.Chains[order[j%len(order)]])
		})
		s.Chains = next
		limitsSave(path, threeState{s.Stage + 1, next})
		best := &next[threeOrder(next)[0]]
		t.Logf("%s %d %d %d stage %d: training %.5f, passes %v", f.name, f.run.Key, f.run.Held, f.run.Stream, s.Stage+1, best.objective(), omitPasses(&best.lawChain))
	}
}

// check confirms that a chain changed only what its arm may change.
func (f *threeFit) check(c *threeChain) {
	kit.Assert(len(c.Keys) == 2 && c.Law.HalfSteps == c.Loud.HalfSteps, "three chain")
	own := f.run.seed.X.K
	for i, law := range []hammerLaw{c.Law, c.Loud} {
		p := c.Keys[i]
		k := p.X.K
		kit.Assert(f.run.apply(law, p.X) == p.X && p.X == omitPlain(p.X) && (p.Second.Decay != 0) == (f.secondFit.arm == "two"), "three hammer")
		kit.Assert(k.Key == own.Key && k.Held == own.Held && k.Low == own.Low && k.High == own.High && k.Decay == own.Decay && k.Weights == own.Weights, "three field")
		lo, hi := threeMass(k)
		kit.Assert(k.Position >= threeNear && k.Position <= threeFar && k.Mass >= lo && k.Mass <= hi && k.B >= 1e-5 && k.B <= .01 && math.Abs(1200*math.Log2(k.Hz/own.Hz)) < f.pitch()+1e-6, "three frame")
		v := f.values(&p)
		for _, j := range f.axes() {
			a := f.axis(j)
			kit.Assert(v[j] >= a.lo-1e-9 && v[j] <= a.hi+1e-9, "three range")
		}
	}
	a, b := c.Keys[0], c.Keys[1]
	kit.Assert(f.arm == "hammer" || c.Law == c.Loud, "three one hammer")
	kit.Assert(f.arm == "strings" || slices.Equal(f.values(&a), f.values(&b)), "three one set of strings")
	x, y := a.X.K, b.X.K
	kit.Assert(x.Position == y.Position && x.Mass == y.Mass && x.B == y.B && x.Hz == y.Hz, "three one frame")
}

// TestThreeDynamicsVerify is the only step that measures the strikes that mf
// and ff do not hear. It solves the best chain of every fit directly.
func TestThreeDynamicsVerify(t *testing.T) {
	in, d := lawData(t)
	fits := threeLoad(in, d, func(int) bool { return true })
	ledger, scores := make([]string, len(fits)), make([]string, len(fits))
	old := make([]string, len(fits))
	kit.Parallel(len(fits), runtime.GOMAXPROCS(0), func(n int) {
		f := fits[n]
		if f.arm == "mf" && f.run.Held == 127 || f.arm == "ff" && f.run.Held == 80 {
			// The existing fit of the same strikes.
			c := limitsRead[secondState](f.secondFit.path(in.dir)).Chains
			best := c[omitBest(c)[0]]
			refs := threeNew(d, f.secondFit, "all").refs
			var row strings.Builder
			for l, v := range grandGrid {
				y, _, res := f.direct(in, best.Keys[0], v)
				fmt.Fprintf(&row, "old,%d,%d,%d,%d", f.run.Key, f.run.Held, f.run.Stream, v)
				for _, x := range limitsParts(best.Keys[0].X.K, y, *refs[l]) {
					fmt.Fprintf(&row, ",%.9g", x)
				}
				fmt.Fprintf(&row, ",%.3g,0\n", res)
			}
			old[n] = row.String()
		}
		ledger[n], scores[n] = f.rows(in, d)
	})
	feltWrite(in.dir, "three-chains", threeColumns, ledger)
	feltWrite(in.dir, "three-scores", threeScores, append(old, scores...))
}

// rows lists all chains of a finished fit and the strikes of the best.
func (f *threeFit) rows(in lawInput, d multiInput) (ledger, scores string) {
	s := limitsRead[threeState](f.path(in.dir))
	stages := f.stages()
	kit.Assert(s.Stage == len(stages) && len(s.Chains) == stages[s.Stage-1].chains, "three stage")
	tag := fmt.Sprintf("%s,%d,%d,%d", f.name, f.run.Key, f.run.Held, f.run.Stream)
	all := threeNew(d, f.secondFit, "all").refs
	best := threeOrder(s.Chains)[0]
	var rows, row strings.Builder
	for j := range s.Chains {
		c := &s.Chains[j]
		f.check(c)
		w := f.worker(c)
		var part [3][6]float64
		var wave [3][]float64
		var heard float64
		for l, v := range grandGrid {
			wave[l] = slices.Clone(w.bench[f.side[l]].render(c.Keys[f.side[l]].X, v))
			part[l] = limitsParts(c.Keys[0].X.K, wave[l], *all[l])
			if f.refs[l] != nil {
				heard += kit.Sum(part[l][:]) / f.count
			}
		}
		w.close()
		kit.Assert(math.Abs(heard-c.objective()) < 1e-7, "three objective")
		fmt.Fprintf(&rows, "%s,%d,%d,%d,%d,%.9g,%.9g,%d", tag, j, b2i(j == best), c.Tried, c.Accepted, c.objective(), c.excess(), b2i(omitPasses(&c.lawChain)))
		for l := range grandGrid {
			fmt.Fprintf(&rows, ",%.9g", kit.Sum(part[l][:]))
		}
		for i := range c.Keys {
			k := c.Keys[i].X.K
			fmt.Fprintf(&rows, ",%.4g,%.4g,%.4g,%.4g", k.Stiffness, k.RateLoss, oldSpeed(k, 32), oldSpeed(k, 127))
		}
		k := c.Keys[0].X.K
		fmt.Fprintf(&rows, ",%.5g,%.5g,%.5g,%.5g", k.Position, k.Mass, k.B, k.Hz)
		rows.WriteString("\n")
		if j != best {
			continue
		}
		for l, v := range grandGrid {
			y, force, res := f.direct(in, c.Keys[f.side[l]], v)
			diff := kit.Norm(kit.Sub(wave[l], y)) / kit.Norm(y)
			kit.Assert(diff < 1e-8 || diff < 1e-4 && f.touchesAgain(w, c.Keys[f.side[l]], l, force), "three waveform")
			fmt.Fprintf(&row, "%s,%d", tag, v)
			for _, x := range limitsParts(c.Keys[0].X.K, y, *all[l]) {
				fmt.Fprintf(&row, ",%.9g", x)
			}
			fmt.Fprintf(&row, ",%.3g,%.3g\n", res, diff)
		}
	}
	return rows.String(), row.String()
}

// touchesAgain reports whether the string meets the retreating hammer once
// more after the bench has stopped. The bench ends a strike 16 samples after
// the last contact. Up to there both must find the same force. This was added
// after the last fit, for one light touch among 810 strikes.
func (f *threeFit) touchesAgain(w *threeWorker, p jointPoint, l int, force []float64) bool {
	fast := w.bench[f.side[l]].mech.Forces(p.X.K, p.X.S, oldSpeed(p.X.K, grandGrid[l]), launchG, letOff)
	end := len(fast[0])
	sum := make([]float64, end)
	for _, x := range fast {
		for i := range x {
			sum[i] += x[i]
		}
	}
	first := slices.IndexFunc(force[end:], func(x float64) bool { return x > 0 })
	return kit.Norm(kit.Sub(sum, force[:end])) < 1e-8*kit.Norm(sum) && first >= 16
}

// direct solves the strings and the body at once instead of the kernels. It
// also returns the force of the hammer.
func (f *threeFit) direct(in lawInput, p jointPoint, v int) (y, force []float64, residual float64) {
	k := p.X.K
	i := keyIndices(in.s, k.Key)[slices.Index(grandGrid, f.run.Held)]
	panel, at := feltPanel(in.s, in.s.Keys[i], p.X)
	if f.plate != nil {
		panel = panel.with(*f.plate)
	}
	h, z, a := p.Loss.Impact(p.X.S, panel.keys, at, oldSpeed(k, v), launchG, letOff, panel.b.Modes, panel.shape, 120, panel.mass, false)
	if f.secondFit.arm == "two" {
		h, z, a = p.Second.Impact(p.Loss, p.X.S, panel.keys, at, oldSpeed(k, v), launchG, letOff, panel.b.Modes, panel.shape, 120, panel.mass)
	}
	kit.Assert(a.MaxResidual < 1e-10 && a.Work > 0 && a.FeltLoss >= 0 && a.FeltStored == 0 && slices.Min(h) >= 0, "three energy")
	force = slices.Clone(h)
	bank := in.s.Bodies[i]
	bank.Impact.apply(k, v, h, z)
	y = bank.mix(k, z, h)
	if f.outer != nil && f.outer.knock != nil {
		y = f.outer.added(k, y, h)
	}
	return y, force, a.MaxResidual
}

// Only hammer gets a second hammer and only strings second strings.
func TestThreeDynamics(t *testing.T) {
	rng := rand.New(rand.NewPCG(5, 8))
	x := jointPoint{X: feltSetting{K: calibration{Key: 84, Hz: 1046, Cents: 1, Corner: 500, Stiffness: 1e10, RateLoss: .5, Top: 5, Exponent: 1.2, Base: 2}}, Loss: [3]float64{1, 1, 1}}
	x.X.S.RateSpeed = .1
	law := lawFrom([]feltSetting{x.X})
	x.X = omitApply(law, x.X)
	l := &limitsFit{board: &boardFit{Chains: map[string][][][]lawChain{"old": {nil, nil, {{{Keys: []jointPoint{x}, Cost: []float64{1}, Violation: []float64{0}, Touch: []bool{true}}}}}}}}
	seen := map[string]bool{}
	for _, arm := range threeArms {
		f := &threeFit{secondFit: &secondFit{limitsFit: l, arm: "one", run: refitRun{Key: 84, seed: x}}, arm: arm, name: arm}
		if p := f.path(""); seen[p] {
			t.Fatal(p)
		}
		seen[f.path("")] = true
		c := threeChain{lawChain{Law: law, Keys: []jointPoint{x, x}}, law}
		old := c.clone()
		var alone [2]int
		for range 500 {
			c = f.strung(&c, rng)
			c = f.struck(&c, rng)
			a, b := c.Keys[0], c.Keys[1]
			alone[0] += b2i(!slices.Equal(f.values(&a), f.values(&b)))
			alone[1] += b2i(c.Law != c.Loud)
			if j, k := a.X.K, b.X.K; j.Position != k.Position || j.Mass != k.Mass || j.B != k.B || j.Hz != k.Hz {
				t.Fatal(arm, "frame")
			}
			for i, w := range []hammerLaw{c.Law, c.Loud} {
				if omitApply(w, c.Keys[i].X) != c.Keys[i].X {
					t.Fatal(arm, "hammer")
				}
			}
		}
		if (alone[0] > 0) != (arm == "strings") || (alone[1] > 0) != (arm == "hammer") {
			t.Fatal(arm, alone)
		}
		if old.Keys[0] != x || old.Keys[1] != x || c.Keys[0] == x || c.Keys[1] == x {
			t.Fatal(arm, "clone")
		}
	}
}

package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/coupling"
)

// Why does the model miss how the fundamental fades from 93 up? Three
// answers, each with a rule of its own.
//
// The search. Earlier studies drew 120 hammers for each change of the
// strings and changed them less than a thousand times per fit. In the treble
// a fraction of a cent decides how the fundamental beats.
//
// A second direction. On 98 and 101 the recordings need more tones than
// three wires can make in one direction. Real wires also vibrate across the
// line of the bridge.
//
// Uneven contact. On 93 the fundamental fades faster the louder it is
// struck. Linear strings that are always excited in the same proportion
// cannot do that. A hammer that reaches the wires one after the other can.
// Wires that move against each other ring longer.
//
//	one     a new search of the wires as before, up to 28 cents apart, with
//	        a free pitch and a wider range of decays
//	two     and a second direction with its own tuning, decay, line of the
//	        bridge and line of the hammer
//	uneven  one, and free wire heights and hammer face
//
// Two adds five parameters and uneven four. All arms get the same number of
// trials and random starts, keep the present field and hear pp and one of mf
// and ff.
//
// Trials on the heard strikes of stream 0 with mf omitted chose these arms
// and the budget. They also showed that 64, 73 and 84 gain little from the
// new search, so this study leaves the middle alone. The rules below were
// fixed before any omitted strike was scored. An arm is ahead if its mean
// distance on the omitted strikes is lower
//
//  1. in every stream, averaged over its keys and both splits,
//
//  2. in every part, averaged over the rest,
//
//  3. with no more fits that fail the level or velocity check.
//
//     question          arms            keys         parts
//     search            one, existing   93, 98, 101  keys
//     second direction  two, one        98, 101      keys
//     uneven contact    uneven, one     93           omitted dynamics
//
// The other pairs of arm and key decide nothing. Key 88 needs only three
// tones and serves as a control with the older range of its strings.
const (
	secondDraws  = 4000 // random strings per fit
	secondTry    = 4    // hammers for each of them
	secondEvery  = 50   // changes of the strings between two hammer searches
	secondHammer = 40   // hammers in each of them
)

// The best chains go on to the next stage.
var secondStages = []struct{ chains, rounds int }{{128, 400}, {32, 1000}, {8, 1500}}

var secondKeys = []int{88, 93, 98, 101}
var secondArms = []string{"one", "two", "uneven"}

// The range of the strings, of the second direction and of the contact. The
// angles lie within 45 degrees, because beyond that both directions only
// swap their names.
type secondAxis struct {
	step, lo, hi float64
	log          bool
}

var secondAxes = []secondAxis{
	{2, .5, 14, false},      // half span of the three wires, cents
	{.16, -.32, .32, false}, // offset of the middle wire relative to it
	{1.5, -limitsPitch, limitsPitch, false},
	{.7, .2, 5, true}, // decay of each wire
	{.7, .2, 5, true},
	{.7, .2, 5, true},
	{.6, 0, 3, false},      // common bridge load
	{1, 100, 8000, true},   // its corner frequency, Hz
	{.5, -1.2, 1.2, false}, // its tilt over the wires
	{.12, 0, 2, false},     // decay rising with frequency squared
	// Second direction, only in two.
	{2, -10, 10, false},                    // cents
	{1, -4, 4, false},                      // its tilt over the wires, cents
	{.7, .2, 5, true},                      // decay
	{.3, 0, math.Pi / 4, false},            // line of the bridge
	{.4, -math.Pi / 4, math.Pi / 4, false}, // line of the hammer
	// Contact, only in uneven.
	{.00015, -.00015, .00015, false}, // wire heights, m
	{.00015, -.00015, .00015, false},
	{.2, -.2, .2, false}, // hammer face
	{.12, -.12, .12, false},
}

const (
	secondPitch    = 2
	secondOfTwo    = 10 // first axis of each part
	secondOfUneven = 15
)

// secondFit is one key, split and stream of the treble limits study.
type secondFit struct {
	*limitsFit
	arm  string
	run  refitRun
	body *secondBody
}

// secondBody holds the support and the constant filter from the bridge and
// the hammer to the microphone. Changed strings then need no new solve of
// all resonances.
type secondBody struct {
	support *coupling.FastSupport
	dry     []complex128
	force   []float64
}

func newSecondBody(p speedPanel, n int, support *coupling.Support) *secondBody {
	k, bank := p.keys[n], p.banks[n]
	pulse, none := make([]float64, 48000), make([]float64, 48000)
	pulse[0] = 1
	b := &secondBody{support: coupling.NewFastSupport(support)}
	b.dry = b.support.Filter(bank.mix(k, pulse, none))
	bank.Impact.apply(k, 127, pulse, none)
	b.force = bank.mix(k, none, pulse)
	return b
}

// bench gives the same strikes as the bench of a refitRun.
func (b *secondBody) bench(p jointPoint) *lawBench {
	mech := b.support.NewKernel(p.X.K, p.Loss, p.Second, b.dry)
	q := &lawBench{feltBench: feltBench{mech: mech}}
	for _, y := range mech.Reaction {
		for i, v := range b.force {
			y[i] += v
		}
		q.attack.kernels = append(q.attack.kernels, kit.RFFT(y[:4800], 8192))
		for i := 0; i*lawBlock < len(y); i++ {
			if len(q.blocks) == i {
				q.blocks = append(q.blocks, nil)
			}
			q.blocks[i] = append(q.blocks[i], kit.RFFT(y[i*lawBlock:min(len(y), (i+1)*lawBlock)], 8192))
		}
	}
	return q.clone()
}

func (f *secondFit) worker(p jointPoint) *refitWorker {
	return &refitWorker{&f.run, f.body.bench(p), newInverseMeter(p.X.K)}
}

// secondLoad prepares the fits that keep selects by their number.
func secondLoad(in lawInput, d multiInput, keys []int, arms []string, keep func(n int) bool) []*secondFit {
	var fits []*secondFit
	n := 0
	for stream := range lawStreams {
		for _, held := range heightsSplits {
			var b *boardFit
			for _, key := range keys {
				var body *secondBody
				for _, arm := range arms {
					n++
					if !keep(n - 1) {
						continue
					}
					if b == nil {
						b = boardLoad(in, d, held, stream)
					}
					i := slices.Index(boardKeys, key)
					r := *b.runs[i]
					if body == nil {
						body = newSecondBody(r.panel, r.index, r.support)
					}
					if arm == "uneven" {
						r.Arm = "free"
					}
					fits = append(fits, &secondFit{&limitsFit{b, i, b.runs[i]}, arm, r, body})
				}
			}
		}
	}
	return fits
}

func (f *secondFit) path(dir string) string {
	return filepath.Join(dir, fmt.Sprintf("second-%s-%d-%d-%d.json", f.arm, f.run.Key, f.run.Held, f.run.Stream))
}

// All arms draw the strings from the same numbers.
func (f *secondFit) rng(stage, chain int) *rand.Rand {
	return rand.New(rand.NewPCG(uint64(771023+1000*f.run.Stream+f.run.Key), uint64(f.run.Held+1000*(stage+4*chain))))
}

// axis returns the range of a coordinate. Up to 88 the strings keep the
// range of the earlier fits, so that only the search differs.
func (f *secondFit) axis(i int) secondAxis {
	if f.run.Key > 88 || i >= secondOfTwo {
		return secondAxes[i]
	}
	if i > secondPitch {
		i--
	}
	return secondAxis(refitAxes[i])
}

// axes lists what an arm may change besides the hammer.
func (f *secondFit) axes() []int {
	var ids []int
	for i := range secondAxes {
		if i == secondPitch && f.run.Key <= 88 {
			continue
		}
		if i < secondOfTwo || f.arm == "two" && i < secondOfUneven || f.arm == "uneven" && i >= secondOfUneven {
			ids = append(ids, i)
		}
	}
	return ids
}

func (f *secondFit) values(p *jointPoint) []float64 {
	k, d := p.X.K, p.Second
	pitch := 1200 * math.Log2(k.Hz/f.start().Keys[0].X.K.Hz)
	v := []float64{k.Cents, k.Skew / k.Cents, pitch, p.Loss[0], p.Loss[1], p.Loss[2], k.Strength, k.Corner, k.CouplingTilt, k.Slope}
	v = append(v, d.Cents, d.Tilt, d.Decay, d.Bridge, d.Strike, k.GapLeft, k.GapRight, 0, 0)
	if x := p.X.S.Face; x != ([3]float64{}) {
		v[secondOfUneven+2], v[secondOfUneven+3] = (x[0]-x[2])/2, (1-x[1])/2
	}
	return v
}

func (f *secondFit) with(p jointPoint, v []float64) jointPoint {
	k := &p.X.K
	k.Cents, k.Skew, k.Hz = v[0], v[1]*v[0], f.start().Keys[0].X.K.Hz*math.Exp2(v[2]/1200)
	p.Loss = coupling.WireLoss{v[3], v[4], v[5]}
	k.Strength, k.Corner, k.CouplingTilt, k.Slope = v[6], v[7], v[8], v[9]
	switch f.arm {
	case "two":
		v = v[secondOfTwo:]
		p.Second = coupling.Second{Cents: v[0], Tilt: v[1], Decay: v[2], Bridge: v[3], Strike: v[4]}
	case "uneven":
		v = v[secondOfUneven:]
		k.GapLeft, k.GapRight, p.X.S.Face = v[0], v[1], unisonFace(v[2], v[3])
	}
	return p
}

func (f *secondFit) random(p jointPoint, rng *rand.Rand) jointPoint {
	v := f.values(&p)
	for _, i := range f.axes() {
		if a, u := f.axis(i), rng.Float64(); a.log {
			v[i] = a.lo * math.Pow(a.hi/a.lo, u)
		} else {
			v[i] = a.lo + u*(a.hi-a.lo)
		}
	}
	return f.with(p, v)
}

func (f *secondFit) move(p jointPoint, width float64, rng *rand.Rand) jointPoint {
	v, ids := f.values(&p), f.axes()
	count := 1 + rng.IntN(4)
	if rng.IntN(4) == 0 {
		count = len(ids)
	}
	for _, j := range rng.Perm(len(ids))[:count] {
		i := ids[j]
		a, d := f.axis(i), width*rng.NormFloat64()
		if a.log {
			v[i] = kit.Clip(v[i]*math.Exp(a.step*d), a.lo, a.hi)
		} else {
			v[i] = kit.Clip(v[i]+a.step*d, a.lo, a.hi)
		}
	}
	return f.with(p, v)
}

func (f *secondFit) draw(i int) lawChain {
	rng := f.rng(0, i)
	c := f.start().clone()
	c.Start, c.Tried, c.Accepted = i, 1, 0
	c.Keys[0] = f.random(c.Keys[0], rng)
	w := f.worker(c.Keys[0])
	defer w.close()
	x := c.Keys[0].X
	c.Cost[0], c.Violation[0] = f.run.target.score(w.bench, &w.meter, x, nil)
	c.Touch[0] = c.Violation[0] <= omitTol && refitSmooth(w.bench.refitSweep(x, false))
	w.hammer(&c, secondTry, rng)
	return c
}

// climb changes the strings with the hammer at rest and searches the hammer
// only now and then. Earlier studies drew 120 hammers for each change of the
// strings, although the tuning decides how the fundamental beats.
func (f *secondFit) climb(rng *rand.Rand, rounds int, c lawChain) lawChain {
	c = c.clone()
	w := f.worker(c.Keys[0])
	defer func() { w.close() }()
	for round := range rounds {
		if round%secondEvery == secondEvery-1 {
			w.hammer(&c, secondHammer, rng)
		}
		c.Tried++
		next := c.clone()
		next.Keys[0] = f.move(c.Keys[0], math.Exp2(-float64(rng.IntN(9))), rng)
		q := f.worker(next.Keys[0])
		if q.accept(&next, &c) {
			next.Accepted++
			c = next
			w, q = q, w
		}
		q.close()
	}
	return c
}

// secondState is the search of one fit after some stages.
type secondState struct {
	Stage  int
	Chains []lawChain
}

func TestSecondDirectionFit(t *testing.T) { secondSearch(t, secondKeys, secondArms) }

// secondSearch runs all fits of a study. REFIT_SHARD=i/n assigns every nth
// fit to one process. Finished stages are kept.
func secondSearch(t *testing.T, keys []int, arms []string) {
	in, d := lawData(t)
	shard, shards := 0, 1
	if v := os.Getenv("REFIT_SHARD"); v != "" {
		kit.Must(fmt.Sscanf(v, "%d/%d", &shard, &shards))
	}
	for _, f := range secondLoad(in, d, keys, arms, func(n int) bool { return n%shards == shard }) {
		var s secondState
		path := f.path(in.dir)
		if kit.Exists(path) {
			s = limitsRead[secondState](path)
		} else {
			s.Chains = make([]lawChain, secondDraws)
			kit.Parallel(len(s.Chains), runtime.GOMAXPROCS(0), func(i int) { s.Chains[i] = f.draw(i) })
		}
		for ; s.Stage < len(secondStages); s.Stage++ {
			p := secondStages[s.Stage]
			next := make([]lawChain, p.chains)
			order := omitBest(s.Chains)
			kit.Parallel(p.chains, runtime.GOMAXPROCS(0), func(j int) {
				next[j] = f.climb(f.rng(1+s.Stage, j), p.rounds, s.Chains[order[j]])
			})
			s.Chains = next
			limitsSave(path, secondState{s.Stage + 1, next})
			best := &next[omitBest(next)[0]]
			t.Logf("%s %d %d %d stage %d: training %.5f -> %.5f, passes %v", f.arm, f.run.Key, f.run.Held, f.run.Stream, s.Stage+1, f.start().objective(), best.objective(), omitPasses(best))
		}
	}
}

// The fast bench plays the strikes of the complete solution.
func TestSecondBody(t *testing.T) {
	k := calibration{Key: 98, Held: 32, Count: 3, Hz: 2350, B: .002, Mass: .005, Position: .12, Stiffness: 12e9, Base: 2, Hammer: 4, RateLoss: .5, Cents: 6, Strength: 2, Corner: 800, Low: 55, High: 8900, Decay: 1}
	other := k
	other.Key, other.Hz = 60, 262
	poles := append(bridgeBank(80, .4, 0, false), impactModes(true)...)
	bank := bridgeBody{Reaction: true, Poles: poles, Impact: &impactLaw{Scale: 11}}
	for i := range poles {
		bank.Gains = append(bank.Gains, math.Sin(float64(i)))
	}
	board := pilotBoard(10)
	for i := range 40 {
		board.Modes = append(board.Modes, coupling.Mode{Hz: 100 + 50*float64(i), Mass: 1, Loss: 20})
	}
	p := speedPanel{b: board, keys: []calibration{other, k}, banks: []bridgeBody{bank, bank}, mass: []float64{coupling.ScaleMass(60), coupling.ScaleMass(98)}}
	for i := range p.keys {
		var x []float64
		for j := range board.Modes {
			x = append(x, math.Sin(float64((i+2)*(j+1))*.7))
		}
		p.shape = append(p.shape, x)
	}
	support := coupling.NewSupport(p.keys, 1, board.Modes, p.shape, 120, p.mass)
	fast := newSecondBody(p, 1, support)
	loss := coupling.WireLoss{.5, 1, 2}
	for _, d := range []coupling.Second{{}, {Cents: 3, Tilt: 1, Decay: .5, Bridge: .4, Strike: -.2}} {
		full := p.prepareKernel(1, support.NewSecondKernel(k, loss, d))
		want, got := newLawBench(&full).clone(), fast.bench(jointPoint{X: feltSetting{K: k}, Loss: loss, Second: d})
		full.close()
		for _, v := range grandGrid {
			a := slices.Clone(want.render(feltSetting{K: k}, v))
			if e := kit.Norm(kit.Sub(a, got.render(feltSetting{K: k}, v))) / kit.Norm(a); !(e < 1e-9) {
				t.Fatal(v, e)
			}
		}
		want.close()
		got.close()
	}
}

func TestSecondDirection(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	x := jointPoint{X: feltSetting{K: calibration{Key: 98, Hz: 2350, Cents: 1, Corner: 500}}, Loss: coupling.WireLoss{1, 1, 1}}
	l := &limitsFit{board: &boardFit{Chains: map[string][][][]lawChain{"old": {nil, nil, {{{Keys: []jointPoint{x}, Cost: []float64{1}, Violation: []float64{0}, Touch: []bool{true}}}}}}}}
	for _, arm := range secondArms {
		f := &secondFit{limitsFit: l, arm: arm, run: refitRun{Key: 98}}
		p := f.random(x, rng)
		used := map[int]bool{}
		for _, i := range f.axes() {
			used[i] = true
		}
		for range 3000 {
			q := f.move(p, 1, rng)
			old := f.values(&p)
			for i, v := range f.values(&q) {
				if a := f.axis(i); !used[i] && v != 0 || used[i] && (v < a.lo-1e-9 || v > a.hi+1e-9) {
					t.Fatal(arm, "range", i, v)
				}
			}
			back := f.with(q, old)
			if e := kit.Sub(f.values(&back), old); kit.Peak(e) > 1e-9 {
				t.Fatal(arm, "values", e)
			}
			p = q
		}
	}
	// No other arm or study gets a file of this one.
	seen := map[string]bool{}
	for _, arm := range secondArms {
		for _, key := range secondKeys {
			for _, held := range heightsSplits {
				for stream := range lawStreams {
					seen[(&secondFit{arm: arm, run: refitRun{Key: key, Held: held, Stream: stream}}).path("")] = true
				}
			}
		}
	}
	if len(seen) != 72 {
		t.Fatal(len(seen))
	}
}

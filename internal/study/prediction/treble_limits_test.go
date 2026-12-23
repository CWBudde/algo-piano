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
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/coupling"
	"github.com/cwbudde/algo-piano/internal/study/prediction/radiation"
)

// What limits the keys from 93 up? A refitted acoustic field did not help
// them, and a field of its own hardly lowers the training error of a key.
// Test the two remaining parts of the model separately. Everything starts
// from the winners that kept the present field. Trials on the training
// strikes of stream 0 suggested the arms. The rule below was fixed before
// any omitted strike was scored.
//
// Soundboard. Strings and hammer stay. Each key gets gains of its own.
//
//	own   the present resonances
//	slow  and 80 more that ring four times as long
//	rich  and 80 between the present ones, 80 that ring a quarter as long,
//	      40 short ones driven by the hammer, a free level of the direct
//	      sound and the 8 ms that the recordings begin before the onset
//
// Rich is far too free for a model of the instrument. It bounds what a
// better linear soundboard could do.
//
// Strings. The field stays. Two arms spend the same number of trials.
//
//	near    continue the present finalists
//	global  begin anywhere in the range of the strings
//
// A part limits the top keys if a change to it predicts their omitted
// strikes better. Compare rich with the present fit and global with near.
//
//  1. In every stream the mean distance over 93, 98 and 101 and both splits
//     falls by more than limitsGain.
//  2. Averaged over splits and streams it falls on each of the three keys.
//
// Added after that rule had been applied. An earlier analysis found the
// resonances of the recorded D7 spread over 20 cents, but the strings above
// span at most 8. A trial on training strikes confirmed that D7 wants more.
//
//	wide  like global with a span of up to 28 cents and a free pitch
//
// The rule for wide against near is the same. It was fixed before scoring
// the omitted strikes of this arm, but after those of all others.
//
// If the soundboard passes, extend the shared field. If the strings pass,
// search the top keys again with global starts. If neither passes, more
// fitting of this model is no use there. Then leave these keys out of the
// field and look at the reference and the physics first.
const (
	limitsGain   = .03
	limitsSteps  = 800
	limitsDraws  = 1500 // random strings per fit
	limitsTry    = 20   // hammers for each of them
	limitsChains = 8
	limitsRounds = 60 // changes of the strings per chain in arm global
	limitsNear   = 93 // the same number of trials without the random strings
	limitsDelay  = 384
)

var limitsTop = []int{93, 98, 101}
var limitsKeys = []int{81, 84, 88, 93, 98, 101} // the first three as a control
var limitsStrings = []string{"near", "global", "wide"}

// The range of arm wide for the half span of the three wires and for the
// pitch relative to the present fit, both in cents.
var limitsSpan = [2]float64{.5, 14}

const limitsPitch = 8.

var limitsBodies = []string{"own", "slow", "rich"}

// Choose the penalty by fitting one training strike and predicting the other.
var limitsPenalty = []float64{0, 1e-5, 1e-4, 1e-3}

// limitsFit is one key, split and stream.
type limitsFit struct {
	board *boardFit
	index int // of the key
	run   *refitRun
}

func limitsLoad(in lawInput, d multiInput, keys []int) []*limitsFit {
	var fits []*limitsFit
	for stream := range lawStreams {
		for _, held := range heightsSplits {
			b := boardLoad(in, d, held, stream)
			for _, key := range keys {
				i := slices.Index(boardKeys, key)
				fits = append(fits, &limitsFit{b, i, b.runs[i]})
			}
		}
	}
	return fits
}

func (f *limitsFit) start() *lawChain { return f.board.winner("old", boardRounds, f.index) }

func (f *limitsFit) path(dir, name string) string {
	return filepath.Join(dir, fmt.Sprintf("limits-%s-%d-%d-%d.json", name, f.run.Key, f.run.Held, f.run.Stream))
}

func (f *limitsFit) rng(stage, chain int) *rand.Rand {
	return rand.New(rand.NewPCG(uint64(550011+1000*f.run.Stream+f.run.Key), uint64(f.run.Held+1000*(stage+3*chain))))
}

// limitsWide draws like limitsRandom, then replaces span and pitch.
func (f *limitsFit) limitsWide(p jointPoint, rng *rand.Rand) jointPoint {
	p = limitsRandom(p, rng)
	k := &p.X.K
	ratio := k.Skew / k.Cents
	k.Cents = limitsSpan[0] + rng.Float64()*(limitsSpan[1]-limitsSpan[0])
	k.Skew = ratio * k.Cents
	k.Hz = f.start().Keys[0].X.K.Hz * math.Exp2(limitsPitch*(2*rng.Float64()-1)/1200)
	return p
}

// wideMove changes the strings like refitStrings, and span and pitch each
// in one of four moves.
func (f *limitsFit) wideMove(p jointPoint, width float64, rng *rand.Rand) jointPoint {
	span, hz := p.X.K.Cents, p.X.K.Hz
	p = refitStrings(p, width, rng)
	k := &p.X.K
	ratio := k.Skew / k.Cents
	if rng.IntN(4) == 0 {
		span = kit.Clip(span+2*width*rng.NormFloat64(), limitsSpan[0], limitsSpan[1])
	}
	if rng.IntN(4) == 0 {
		base := f.start().Keys[0].X.K.Hz
		cents := 1200*math.Log2(hz/base) + 1.5*width*rng.NormFloat64()
		hz = base * math.Exp2(kit.Clip(cents, -limitsPitch, limitsPitch)/1200)
	}
	k.Cents, k.Skew, k.Hz = span, ratio*span, hz
	return p
}

func limitsRandom(p jointPoint, rng *rand.Rand) jointPoint {
	var v [9]float64
	for i, a := range refitAxes {
		if u := rng.Float64(); a.log {
			v[i] = a.lo * math.Pow(a.hi/a.lo, u)
		} else {
			v[i] = a.lo + u*(a.hi-a.lo)
		}
	}
	k := &p.X.K
	k.Cents, k.Skew, k.Strength, k.Corner, k.CouplingTilt, k.Slope = v[0], v[1]*v[0], v[5], v[6], v[7], v[8]
	p.Loss = coupling.WireLoss{v[2], v[3], v[4]}
	return p
}

// draw tries random strings with the hammer of the present fit.
func (f *limitsFit) draw(arm string, i int) lawChain {
	rng := f.rng(0, i)
	c := f.start().clone()
	c.Start, c.Tried, c.Accepted = i, 1, 0
	if arm == "wide" {
		c.Keys[0] = f.limitsWide(c.Keys[0], rng)
	} else {
		c.Keys[0] = limitsRandom(c.Keys[0], rng)
	}
	w := f.run.worker(c.Keys[0])
	defer w.close()
	x := c.Keys[0].X
	c.Cost[0], c.Violation[0] = f.run.target.score(w.bench, &w.meter, x, nil)
	c.Touch[0] = c.Violation[0] <= omitTol && refitSmooth(w.bench.refitSweep(x, false))
	w.hammer(&c, limitsTry, rng)
	return c
}

// REFIT_SHARD=i/n assigns every nth fit to one process.
func TestTrebleLimitsStrings(t *testing.T) {
	in, d := lawData(t)
	shard, shards := 0, 1
	if v := os.Getenv("REFIT_SHARD"); v != "" {
		kit.Must(fmt.Sscanf(v, "%d/%d", &shard, &shards))
	}
	for n, f := range limitsLoad(in, d, limitsTop) {
		if n%shards != shard {
			continue
		}
		for _, arm := range limitsStrings {
			path := f.path(in.dir, arm)
			if kit.Exists(path) {
				continue
			}
			begin := make([]lawChain, limitsChains)
			rounds, tried := limitsNear, 0
			if arm == "near" {
				old := f.board.chains("old", boardRounds, f.index)
				for j := range begin {
					begin[j] = old[j%len(old)]
				}
			} else {
				rounds = limitsRounds
				drawn := make([]lawChain, limitsDraws)
				kit.Parallel(len(drawn), runtime.GOMAXPROCS(0), func(i int) { drawn[i] = f.draw(arm, i) })
				for i, id := range omitBest(drawn) {
					tried += drawn[id].Tried
					if i < limitsChains {
						begin[i] = drawn[id]
					}
				}
			}
			run := *f.run
			offset := 0
			if arm == "wide" {
				run.move, offset = f.wideMove, limitsDraws
			}
			chains := make([]lawChain, limitsChains)
			kit.Parallel(len(chains), runtime.GOMAXPROCS(0), func(j int) {
				chains[j] = run.resume(f.rng(1+slices.Index(limitsStrings, arm)%2, offset+j), rounds, begin[j])
			})
			best := &chains[omitBest(chains)[0]]
			t.Logf("%d %d %d %s: training %.5f -> %.5f, passes %v, %d drawn", f.run.Key, f.run.Held, f.run.Stream, arm, f.start().objective(), best.objective(), omitPasses(best), tried)
			limitsSave(path, chains)
		}
	}
}

func limitsSave(path string, v any) {
	kit.Check(os.WriteFile(path+".tmp", kit.Must(json.Marshal(v)), 0600))
	kit.Check(os.Rename(path+".tmp", path))
}

func limitsRead[T any](path string) (v T) {
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(path)), &v))
	return
}

// limitsPoles returns the resonances of an arm with their first gains.
func limitsPoles(arm string, poles []bridgePole, gains []float64) ([]bridgePole, []float64) {
	poles, gains = slices.Clone(poles), slices.Clone(gains)
	add := func(count int, offset, factor float64, action bool) {
		for i := range count {
			hz := 75 * math.Pow(8200./75, (float64(i)+offset)/float64(count))
			t60 := factor * kit.Clip(.4*math.Pow(400/hz, .35), .035, .85)
			poles, gains = append(poles, bridgePole{hz, t60, action}), append(gains, 0)
		}
	}
	if arm != "own" {
		add(80, .5, 4, false)
	}
	if arm == "rich" {
		add(80, .9, 1, false)
		add(80, .5, .25, false)
		add(40, .5, 1./3, true)
		gains = append(gains, 0) // the direct sound
	}
	return poles, gains
}

// strike solves one command with unit gains. The reference is added by the
// caller, so nothing here sees a recording.
func (f *limitsFit) strike(in lawInput, arm string, velocity int) (radiation.Strike, []float64) {
	p := f.start().Keys[0]
	k := p.X.K
	i := keyIndices(in.s, k.Key)[slices.Index(grandGrid, f.run.Held)]
	panel, n := feltPanel(in.s, in.s.Keys[i], p.X)
	h, z, a := p.Loss.Impact(p.X.S, panel.keys, n, oldSpeed(k, velocity), launchG, letOff, panel.b.Modes, panel.shape, 120, panel.mass, false)
	kit.Assert(a.MaxResidual < 1e-10 && a.Work > 0 && a.FeltLoss >= 0 && a.FeltStored == 0 && slices.Min(h) >= 0, "limits energy")
	bank := in.s.Bodies[i]
	bank.Impact.apply(k, velocity, h, z)
	poles, gains := limitsPoles(arm, bank.Poles, f.board.gains(f.board.old, k.Key))
	late := func(y []float64) []float64 {
		if arm == "rich" {
			copy(y[limitsDelay:], y)
			clear(y[:limitsDelay])
		}
		return y
	}
	s := radiation.Strike{Base: late(k.Radiate(z))}
	for _, pole := range poles {
		s.Modes = append(s.Modes, late(pole.response(k, z, h)))
	}
	if arm == "rich" {
		s.Modes = append(s.Modes, s.Base)
	}
	return s, gains
}

type limitsBody struct {
	Penalty float64
	Cross   []float64 // mean distance on the strike left out, per penalty
	Gains   []float64
	Train   float64
}

func TestTrebleLimitsBody(t *testing.T) {
	in, d := lawData(t)
	fits := limitsLoad(in, d, limitsKeys)
	type job struct {
		f    *limitsFit
		arm  string
		skip int // training strike that is left out, 2 for none
		pen  int
		out  *limitsBody
	}
	row := func(f *limitsFit) []trainingPair {
		return in.pairs[keyIndices(in.s, f.run.Key)[slices.Index(grandGrid, f.run.Held)]]
	}
	run := func(j job, penalty float64) (score float64) {
		var strikes []radiation.Strike
		var first []float64
		for n, q := range row(j.f) {
			kit.Assert(q.velocity != j.f.run.Held, "limits omitted strike")
			if n == j.skip {
				continue
			}
			s, g := j.f.strike(in, j.arm, q.velocity)
			s.Mono, s.Power = q.ref.mono, q.ref.power
			strikes, first = append(strikes, s), g
		}
		limit := 30.
		if j.arm == "own" {
			limit = 3
		}
		g := radiation.Fit(strikes, first, limit, penalty, limitsSteps)
		m := newInverseMeter(j.f.run.seed.X.K)
		defer m.fft.plan.Close()
		if j.skip < 2 {
			q := row(j.f)[j.skip]
			s, _ := j.f.strike(in, j.arm, q.velocity)
			return m.measure(bodyPrediction(s, g), q.ref).Score
		}
		for n, q := range row(j.f) {
			score += m.measure(bodyPrediction(strikes[n], g), q.ref).Score / 2
		}
		j.out.Gains = g
		return
	}
	var cross, final []job
	for _, f := range fits {
		for _, arm := range limitsBodies {
			if kit.Exists(f.path(in.dir, arm)) {
				continue
			}
			out := &limitsBody{Cross: make([]float64, len(limitsPenalty))}
			final = append(final, job{f, arm, 2, 0, out})
			for pen := range limitsPenalty {
				for skip := range 2 {
					cross = append(cross, job{f, arm, skip, pen, out})
				}
			}
		}
	}
	scores := make([]float64, len(cross))
	kit.Parallel(len(cross), runtime.GOMAXPROCS(0), func(i int) { scores[i] = run(cross[i], limitsPenalty[cross[i].pen]) })
	for i, j := range cross {
		j.out.Cross[j.pen] += scores[i] / 2
	}
	kit.Parallel(len(final), runtime.GOMAXPROCS(0), func(i int) {
		j := final[i]
		j.out.Penalty = limitsPenalty[slices.Index(j.out.Cross, slices.Min(j.out.Cross))]
		j.out.Train = run(j, j.out.Penalty)
		limitsSave(j.f.path(in.dir, j.arm), j.out)
	})
	for _, j := range final {
		t.Logf("%d %d %d %s: training %.5f, penalty %g, left out %.4f", j.f.run.Key, j.f.run.Held, j.f.run.Stream, j.arm, j.out.Train, j.out.Penalty, j.out.Cross)
	}
}

func TestTrebleLimits(t *testing.T) {
	// The arms spend the same number of trials on strings and hammers.
	perRound := 1 + refitString + refitString/4
	near, global := limitsChains*limitsNear*perRound, limitsDraws*(1+limitsTry)+limitsChains*limitsRounds*perRound
	if math.Abs(float64(near-global)) > .01*float64(near) {
		t.Fatal(near, global)
	}
	rng := rand.New(rand.NewPCG(1, 2))
	for range 100 {
		p := limitsRandom(jointPoint{X: feltSetting{K: calibration{Key: 93, Base: 2, Position: .1}}}, rng)
		if p.X.K.Base != 2 || p.X.K.Position != .1 {
			t.Fatal("moved a fixed setting")
		}
		for i, v := range refitValues(&p) {
			if a := refitAxes[i]; v < a.lo-1e-12 || v > a.hi+1e-9 {
				t.Fatal(i, v)
			}
		}
	}
	x := jointPoint{X: feltSetting{K: calibration{Key: 98, Hz: 2350, Cents: 1, Corner: 500}}, Loss: coupling.WireLoss{1, 1, 1}}
	f := &limitsFit{board: &boardFit{Chains: map[string][][][]lawChain{"old": {nil, nil, {{{Keys: []jointPoint{x}, Cost: []float64{1}, Violation: []float64{0}, Touch: []bool{true}}}}}}}}
	var widest float64
	for i := range 2000 {
		x = f.wideMove(x, 1, rng)
		if i%100 == 0 {
			x = f.limitsWide(x, rng)
		}
		k := x.X.K
		if k.Cents < limitsSpan[0] || k.Cents > limitsSpan[1] || math.Abs(k.Skew) > .3200001*k.Cents || math.Abs(1200*math.Log2(k.Hz/2350)) > limitsPitch+1e-9 {
			t.Fatal("wide", k)
		}
		widest = max(widest, k.Cents)
	}
	if widest < 10 {
		t.Fatal("wide", widest)
	}
	base := append(bridgeBank(80, .4, 0, false), impactModes(true)...)
	for arm, n := range map[string]int{"own": 112, "slow": 192, "rich": 392} {
		poles, gains := limitsPoles(arm, base, make([]float64, 112))
		if len(poles) != n || len(gains) != n+b2i(arm == "rich") {
			t.Fatal(arm, len(poles), len(gains))
		}
		if len(base) != 112 || !slices.Equal(poles[:112], base) {
			t.Fatal(arm, "present resonances")
		}
	}
}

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
)

// Does a weak pull towards a smooth law keep the separate hammers from 60 to
// 88 from learning the peculiarities of single strikes?
//
// Each fit minimizes the mean distance over the strikes it hears, plus
//
//	strength / strikes heard * mean squared distance from the law.
//
// The sum runs over the nine hammer quantities, each in units of pullScale.
// Seven follow a straight line over the key. The force exponent and the
// rounding switch have one mean for all keys. Law and hammers are fitted in
// turn: the law by least squares to the ten hammers, then strings and hammer
// of each key together. Every strength has the same starts, budget and random
// numbers. Strength zero is the control. Wire heights are equal, the hammer
// face is even and the present field stays.
//
// Choose the strength without the omitted strike. A split hears pp and one
// of mf and ff. Hide each of the two in turn, fit to the other alone and
// score the hidden one. The strength of a split is the one with the lowest
// mean distance there over keys, streams and both hidden strikes, the weaker
// one if equal. Because the pull is divided by the number of strikes heard,
// a strength means the same for one strike and for two.
//
// Then fit both strikes at that strength. The pull helps if on the omitted
// strikes, against strength zero,
//
//  1. the mean distance over keys and splits is lower in every stream
//  2. at least pullKeys of the ten keys are closer, averaged over splits and
//     streams
//  3. no more fits fail the level or velocity check.
//
// If the choice is zero in both splits, nothing is closer and the test fails.
// All of this was fixed before the first fit. The other strengths are also
// scored on the omitted strikes. They explain the result and decide nothing.
//
// The hidden strikes are not entirely new to their fits. The present field,
// the level limits and the ranges from which the strings start come from fits
// that heard them. That is the same for every strength.
const (
	pullKeys   = 8
	pullRounds = 4  // of law and hammers in turn
	pullFirst  = 25 // string changes in the first round, which has all starts
	pullDraws  = 50
	pullStarts = lawSteps + refitFinal + 1
)

var pullStrengths = []float64{0, .01, .03, .1, .3}

// The step of each coordinate in the search, then one for the exponent and
// one for the rounding.
var pullScale = func() (s [len(lawAxes) + 2]float64) {
	for i, a := range lawAxes {
		s[i] = a.step
	}
	s[7], s[8] = 2, 1
	return
}()

func pullValues(x feltSetting) (v [len(lawAxes) + 2]float64) {
	w := lawValues(x)
	copy(v[:], w[:])
	v[7], v[8] = float64(x.K.HalfSteps), float64(b2i(x.S.Rounded))
	return
}

// pullLaw is a line over the key for each quantity, by its value at key 74
// and its slope per octave.
type pullLaw struct{ Mid, Slope [len(lawAxes) + 2]float64 }

func pullPosition(key int) float64 { return float64(key-74) / 12 }

func (l *pullLaw) at(i, key int) float64 { return l.Mid[i] + l.Slope[i]*pullPosition(key) }

func pullFrom(x []feltSetting) (l pullLaw) {
	t := kit.Map(x, func(q feltSetting) float64 { return pullPosition(q.K.Key) })
	mean := kit.Mean(t)
	for i := range l.Mid {
		y := kit.Map(x, func(q feltSetting) float64 { return pullValues(q)[i] })
		l.Mid[i] = kit.Mean(y)
		if i >= len(lawAxes) {
			continue
		}
		var slope, norm float64
		for j := range t {
			slope += (t[j] - mean) * y[j]
			norm += (t[j] - mean) * (t[j] - mean)
		}
		l.Slope[i] = slope / norm
		l.Mid[i] -= mean * l.Slope[i]
	}
	return
}

func (l *pullLaw) distance(x feltSetting) (sum float64) {
	for i, v := range pullValues(x) {
		d := (v - l.at(i, x.K.Key)) / pullScale[i]
		sum += d * d / float64(len(pullScale))
	}
	return
}

// hammer reads the law at one key.
func (l *pullLaw) hammer(key int) hammerLaw {
	w := hammerLaw{HalfSteps: int(math.Round(l.at(7, key))), Rounded: l.at(8, key) > .5}
	w.HalfSteps = int(kit.Clip(float64(w.HalfSteps), -2, lawSteps-3))
	for i := range w.V {
		v := l.at(i, key)
		w.V[i] = [2]float64{v, v}
		w.clip(i)
	}
	return w
}

// pullFit is one split, stream, hidden strike and strength over all keys.
type pullFit struct {
	Held, Stream int
	Skip         int // the hidden strike, or zero
	Strength     float64
	Laws         []pullLaw
	Chains       [][][]lawChain // by round and key
	runs         []*refitRun
}

func (f *pullFit) path(dir string) string {
	return filepath.Join(dir, fmt.Sprintf("pull-%d-%d-%d-%g.json", f.Held, f.Skip, f.Stream, f.Strength))
}

func (f *pullFit) load(dir string) {
	raw, err := os.ReadFile(f.path(dir))
	if err != nil {
		kit.Assert(os.IsNotExist(err), "pull checkpoint")
		return
	}
	var q pullFit
	kit.Check(json.Unmarshal(raw, &q))
	kit.Assert(q.Held == f.Held && q.Stream == f.Stream && q.Skip == f.Skip && q.Strength == f.Strength, "pull checkpoint")
	f.Laws, f.Chains = q.Laws, q.Chains
}

func pullBest(c []lawChain) *lawChain { return &c[omitBest(c)[0]] }

// winners returns the best chains after some rounds, or those of the fits
// without a pull.
func (f *pullFit) winners(round int) []*lawChain {
	var out []*lawChain
	for i, r := range f.runs {
		if round == 0 {
			out = append(out, pullBest(r.Stages[2]))
		} else {
			out = append(out, pullBest(f.Chains[round-1][i]))
		}
	}
	return out
}

func (f *pullFit) law(round int) pullLaw {
	return pullFrom(kit.Map(f.winners(round), func(c *lawChain) feltSetting { return c.Keys[0].X }))
}

// with returns the fit of one key with the pull of a law.
func (f *pullFit) with(law pullLaw, key int) *refitRun {
	r := *f.runs[key]
	scale := f.Strength / r.target.count
	r.pull = func(x feltSetting) float64 { return scale * law.distance(x) }
	return &r
}

// starts returns the best fit without a pull for every exponent, its three
// finalists and the hammer of the first law with the strings of the best.
func (f *pullFit) starts(r *refitRun, law pullLaw) []lawChain {
	c := slices.Concat(r.Stages[1], r.Stages[2])
	last := r.blank(lawSpread+1, law.hammer(r.Key), pullBest(r.Stages[2]).Keys[0])
	return append(c, last)
}

func (f *pullFit) advance(round, key, chain int) lawChain {
	r := f.with(f.Laws[round], key)
	var c lawChain
	draws := pullDraws
	if round == 0 {
		c, draws = f.starts(r, f.Laws[0])[chain], pullFirst
	} else {
		last := f.Chains[round-1][key]
		c = last[omitBest(last)[chain]]
	}
	rng := rand.New(rand.NewPCG(uint64(271828+1000*f.Stream+r.Key), uint64(f.Held+1000*(f.Skip+1000*(round+pullRounds*chain)))))
	return r.resume(rng, draws, r.rescore(c))
}

func pullChains(round int) int {
	if round == 0 {
		return pullStarts
	}
	return refitFinal
}

func (f *pullFit) begin(round int) {
	kit.Assert(len(f.Laws) == round && len(f.Chains) == round, "pull rounds")
	f.Laws = append(f.Laws, f.law(round))
	out := make([][]lawChain, len(f.runs))
	for i := range out {
		out[i] = make([]lawChain, pullChains(round))
	}
	f.Chains = append(f.Chains, out)
}

// skips returns the strikes to hide in a split. Zero hides none.
func pullSkips(held int) []int { return []int{0, 32, map[int]int{80: 127, 127: 80}[held]} }

// hide removes a second strike from a prepared fit.
func (r *refitRun) hide() {
	t := *r.target
	l := slices.Index(grandGrid, r.skip)
	kit.Assert(t.distance && t.refs[l] != nil && t.count == 2, "pull hidden strike")
	t.refs[l], t.score3[l], t.count = nil, inverseScore{}, 1
	r.target = &t
}

func pullBase(key, held, skip, stream int) *refitRun {
	r := boardBase(key, held, stream)
	r.skip = skip
	return r
}

// pullRuns prepares the fits without a pull, by split, stream and hidden
// strike. Those that hide none are the base fits of the field refit.
func pullRuns(in lawInput, d multiInput) [][]*refitRun {
	var out [][]*refitRun
	var all []*refitRun
	for stream := range lawStreams {
		for _, held := range heightsSplits {
			for _, skip := range pullSkips(held) {
				var runs []*refitRun
				for _, key := range boardKeys[:slices.Index(boardKeys, middleTop)+1] {
					runs = append(runs, pullBase(key, held, skip, stream))
				}
				out, all = append(out, runs), append(all, runs...)
			}
		}
	}
	refitPrepare(in, d, all)
	for _, r := range all {
		if r.skip != 0 {
			r.hide()
		}
	}
	return out
}

func pullFits(in lawInput, d multiInput) []*pullFit {
	var fits []*pullFit
	for _, runs := range pullRuns(in, d) {
		for _, r := range runs {
			r.load(in.dir)
		}
		for _, strength := range pullStrengths {
			f := &pullFit{Held: runs[0].Held, Stream: runs[0].Stream, Skip: runs[0].skip, Strength: strength, runs: runs}
			f.load(in.dir)
			fits = append(fits, f)
		}
	}
	return fits
}

// The fits that hear one strike, without a pull. REFIT_SHARD as before.
func TestHammerPullBase(t *testing.T) {
	in, d := lawData(t)
	var runs []*refitRun
	for _, row := range pullRuns(in, d) {
		if row[0].skip != 0 {
			runs = append(runs, row...)
		}
	}
	refitSearch(t, in.dir, runs)
}

// REFIT_SHARD=i/n assigns every nth fit to one process. Finished rounds are
// kept.
func TestHammerPullFit(t *testing.T) {
	in, d := lawData(t)
	shard, shards := 0, 1
	if v := os.Getenv("REFIT_SHARD"); v != "" {
		kit.Must(fmt.Sscanf(v, "%d/%d", &shard, &shards))
		kit.Assert(shard >= 0 && shard < shards, "pull shard")
	}
	var fits []*pullFit
	for i, f := range pullFits(in, d) {
		if i%shards == shard {
			fits = append(fits, f)
		}
	}
	for round := range pullRounds {
		type job struct {
			f          *pullFit
			key, chain int
		}
		var jobs []job
		var open []*pullFit
		for _, f := range fits {
			if len(f.Chains) > round {
				continue
			}
			f.begin(round)
			open = append(open, f)
			for key := range f.runs {
				for chain := range pullChains(round) {
					jobs = append(jobs, job{f, key, chain})
				}
			}
		}
		kit.Parallel(len(jobs), runtime.GOMAXPROCS(0), func(j int) {
			q := jobs[j]
			q.f.Chains[round][q.key][q.chain] = q.f.advance(round, q.key, q.chain)
		})
		for _, f := range open {
			limitsSave(f.path(in.dir), f)
			var heard, pull float64
			for _, c := range f.winners(round + 1) {
				heard += c.objective() / float64(len(f.runs))
				pull += c.Pull / float64(len(f.runs))
			}
			t.Logf("%d hidden %d stream %d strength %g round %d: heard %.5f pull %.5f", f.Held, f.Skip, f.Stream, f.Strength, round+1, heard, pull)
		}
	}
}

func TestHammerPull(t *testing.T) {
	var x []feltSetting
	for i, key := range boardKeys[:10] {
		q := feltSetting{K: calibration{Key: key}}
		x = append(x, omitApply(hammerLaw{HalfSteps: 1, Rounded: i%2 == 0, V: [7][2]float64{{23, 24}, {.2, .3}, {-3, -2}, {1000, 1100}, {.0003, .0004}, {-.2, -.1}, {1.5, 1.6}}}, q))
	}
	// A law recovers hammers on a line and does not pull them.
	l := pullFrom(x)
	for _, q := range x {
		want := .25 / 9 // half of the hammers are rounded
		if got := l.distance(q); math.Abs(got-want) > 1e-12 {
			t.Fatal(got)
		}
		w := omitApply(l.hammer(q.K.Key), q)
		a, b := pullValues(w), pullValues(q)
		for i := range 8 {
			if math.Abs(a[i]-b[i]) > 1e-9*(1+math.Abs(b[i])) {
				t.Fatal(i, a[i], b[i])
			}
		}
	}
	// The fitted law is the best one for its hammers.
	x[3].K.Stiffness *= 3
	l = pullFrom(x)
	sum := func(l pullLaw) (s float64) {
		for _, q := range x {
			s += l.distance(q)
		}
		return
	}
	for i := range l.Mid {
		for _, d := range []float64{-.01, .01} {
			a, b := l, l
			a.Mid[i] += d * pullScale[i]
			b.Slope[i] += d * pullScale[i]
			if sum(a) <= sum(l) || i < len(lawAxes) && sum(b) <= sum(l) {
				t.Fatal("law is not optimal", i)
			}
		}
	}
	// The pull enters the value but not the distance.
	c := lawChain{Cost: []float64{.04}, Violation: []float64{0}, Touch: []bool{true}, Pull: .1}
	if c.objective() != .2 || math.Abs(c.value()-.3) > 1e-15 {
		t.Fatal(c.value())
	}
	// Fits that hide a strike have files of their own and never hear it.
	seen := map[string]bool{}
	for _, held := range heightsSplits {
		skips := pullSkips(held)
		if len(skips) != 3 || slices.Contains(skips, held) {
			t.Fatal(skips)
		}
		for _, skip := range skips {
			r := pullBase(76, held, skip, 1)
			if p := r.path(""); seen[p] {
				t.Fatal(p)
			} else {
				seen[p] = true
			}
			if skip == 0 {
				continue
			}
			full := &refitTarget{distance: true, count: 2}
			for l, v := range grandGrid {
				if v != held {
					full.refs[l] = &view{}
				}
			}
			r.target = full
			r.hide()
			for l, v := range grandGrid {
				if (r.target.refs[l] != nil) != (v != held && v != skip) {
					t.Fatal("hears", v)
				}
			}
			if r.target.count != 1 || full.count != 2 || full.refs[slices.Index(grandGrid, skip)] == nil {
				t.Fatal("changed the shared target")
			}
		}
	}
}

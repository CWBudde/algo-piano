package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Three_dynamics_test.go gave every key from 60 to 84 one setting for pp, mf
// and ff. Do the same for the other nine plain development keys, so that all
// eighteen have one.
//
//	mf   hears pp and mf
//	ff   hears pp and ff
//	all  hears all three
//
// The arms, distance, limits, ranges and random numbers are those of that
// study. The model is the best of each key so far. 98 and 101 have the
// second direction of the strings and the added knock that has not heard
// them. The others have no added knock.
//
// The first run left the second direction out on 88 and 93 as well, although
// second_direction_test.go had found it better there. This was noticed after
// its result was known. 36 more fits, named two, give them the second
// direction. The rules count these. The report also lists the first run.
//
// The keys from 88 up start from the finished searches of the strings like
// 60 to 84. Those from 43 to 57 have none with level wires. They start from
// their present calibration with all seven exponents of the felt and from
// more random strings, half of them with a random hammer, and get a longer
// search. Mf and ff only start from calibrations that heard the same strikes.
//
// The rules were fixed before the first fit.
//
//  1. One setting is enough for a key if the mean of all over the three
//     dynamics is at most outerCost above the strikes that mf and ff heard,
//     averaged over fields and streams. The question holds if this is true
//     for each of the nine keys.
//  2. The model may stay as it is if the mean of all over the eighteen keys
//     and three dynamics is at most outerGoal. This is the goal of the
//     campaign for strikes that were not heard, so it is necessary but not
//     sufficient.
//
// Strikes that neither the arm nor the field have heard are reported and
// decide nothing.
const (
	outerCost  = .015
	outerGoal  = .25
	outerDraws = 4000 // random strings per fit from 43 to 57
)

var (
	outerLow  = []int{43, 46, 50, 53, 57}
	outerHigh = []int{88, 93, 98, 101}
	outerArms = []string{"mf", "ff", "all"}
	outerTwo  = []int{88, 93} // repeated with the second direction
	outerLong = []threeStage{{128, 400}, {32, 1000}, {8, 1500}}
)

// outerKey holds what differs from the keys between.
type outerKey struct {
	base  map[int][]lawChain // calibrations up to 57 by omitted strike
	knock *wideJob
	fresh bool // only in fresh_keys_test.go
}

func (o *outerKey) stages() []threeStage {
	if o.base != nil {
		return outerLong
	}
	return threeStages
}

// start lists the chains that heard no more than this arm.
func (o *outerKey) start(f *threeFit, dir string) []threeChain {
	if o.base == nil {
		out := f.start(dir)
		if k := o.knock; k != nil && f.count == 2 && (f.arm == "mf") == (k.Held == 127) {
			// The knock was scored on this key with the best of these chains.
			own := *f.secondFit
			c := limitsRead[secondState](own.path(dir)).Chains
			x := f.adopt(c[omitBest(c)[0]], nil)
			kit.Assert(math.Abs(x.objective()-k.Heard) < 1e-6, "outer knock")
		}
		return out
	}
	var out []threeChain
	for _, held := range heightsSplits {
		if held == 127 && f.arm == "ff" || held == 80 && f.arm == "mf" {
			continue
		}
		for _, b := range o.base[held] {
			for step := range lawSteps {
				c := b.clone()
				c.Start = step
				c.Law.HalfSteps = step - 2
				c.Keys[0].X = f.run.apply(c.Law, c.Keys[0].X)
				out = append(out, f.adopt(c, nil))
			}
		}
	}
	return f.drawn(out, outerDraws)
}

// hammer replaces the hammer of every second random chain up to 57.
func (o *outerKey) hammer(f *threeFit, i int, c threeChain, rng *rand.Rand) threeChain {
	if o.base == nil || i/(2*lawSteps*len(o.base[f.run.Held]))%2 == 0 {
		return c
	}
	c = c.clone()
	c.Law = lawRandom(c.Law.HalfSteps, rng)
	c.Keys[0].X = f.run.apply(c.Law, c.Keys[0].X)
	return c
}

// added gives a directly solved strike the knock.
func (o *outerKey) added(k calibration, y, force []float64) []float64 {
	for i, p := range widePoles(o.knock.Arm, o.knock.Count) {
		for n, x := range p.response(k, nil, force) {
			y[n] += o.knock.Gains[i] * x
		}
	}
	return y
}

// outerLoad prepares the fits that keep selects by their number. The first
// 162 are those of the first run.
func outerLoad(in lawInput, d multiInput, keep func(n int) bool) []*threeFit {
	var fits []*threeFit
	n := 0
	for stream := range lawStreams {
		for _, held := range heightsSplits {
			var arms [][]string
			for range len(outerLow) + len(outerHigh) {
				var a []string
				for _, arm := range outerArms {
					if keep(n) {
						a = append(a, arm)
					}
					n++
				}
				arms = append(arms, a)
			}
			for i, key := range outerLow {
				if arms[i] != nil {
					f, o := outerSecond(in, d, key, held, stream)
					for _, arm := range arms[i] {
						fits = append(fits, outerNew(d, f, o, arm))
					}
				}
			}
			var b *boardFit
			for i, key := range outerHigh {
				a := arms[len(outerLow)+i]
				if a == nil {
					continue
				}
				if b == nil {
					b = boardLoad(in, d, held, stream)
				}
				at := slices.Index(boardKeys, key)
				r := *b.runs[at]
				f, o := &secondFit{&limitsFit{b, at, b.runs[at]}, "one", r, newSecondBody(r.panel, r.index, r.support)}, &outerKey{}
				if key > 93 {
					f.arm = "two"
					j := knockSource(in.dir, f)
					f, o.knock = f.knocked(j), &j
				}
				for _, arm := range a {
					fits = append(fits, outerNew(d, f, o, arm))
				}
			}
		}
	}
	for stream := range lawStreams {
		for _, held := range heightsSplits {
			var b *boardFit
			for _, key := range outerTwo {
				for _, arm := range outerArms {
					n++
					if !keep(n - 1) {
						continue
					}
					if b == nil {
						b = boardLoad(in, d, held, stream)
					}
					at := slices.Index(boardKeys, key)
					r := *b.runs[at]
					g := outerNew(d, &secondFit{&limitsFit{b, at, b.runs[at]}, "two", r, newSecondBody(r.panel, r.index, r.support)}, &outerKey{}, arm)
					g.name = "two-" + arm
					fits = append(fits, g)
				}
			}
		}
	}
	return fits
}

func outerNew(d multiInput, f *secondFit, o *outerKey, arm string) *threeFit {
	g := threeNew(d, f, arm)
	g.outer = o
	return g
}

// outerSecond gives a key up to 57 what the board fits hold for the others.
func outerSecond(in lawInput, d multiInput, key, held, stream int) (*secondFit, *outerKey) {
	run := &refitRun{Arm: "even", Goal: "distance", Key: key, Held: held, Stream: stream, heights: true}
	refitPrepare(in, d, []*refitRun{run})
	o := &outerKey{base: map[int][]lawChain{}}
	for _, h := range heightsSplits {
		p := in.seed(keyIndices(in.s, key)[slices.Index(grandGrid, h)])
		p.X = omitPlain(p.X)
		o.base[h] = []lawChain{run.blank(0, lawFrom([]feltSetting{p.X}), p)}
	}
	old := make([][][]lawChain, boardRounds)
	old[boardRounds-1] = [][]lawChain{o.base[held][:1]}
	b := &boardFit{Held: held, Stream: stream, Chains: map[string][][][]lawChain{"old": old}, runs: []*refitRun{run}}
	return &secondFit{&limitsFit{b, 0, run}, "one", *run, newSecondBody(run.panel, run.index, run.support)}, o
}

// TestOuterKeysFit runs the fits. REFIT_SHARD=i/n assigns every nth to one
// process. Finished stages are kept.
func TestOuterKeysFit(t *testing.T) {
	in, d := lawData(t)
	shard, shards := 0, 1
	if v := os.Getenv("REFIT_SHARD"); v != "" {
		kit.Must(fmt.Sscanf(v, "%d/%d", &shard, &shards))
	}
	for _, f := range outerLoad(in, d, func(n int) bool { return n%shards == shard }) {
		f.fit(t, in.dir)
	}
}

// TestOuterKeysVerify is the only step that measures the strikes that mf and
// ff do not hear. It solves the best chain of every fit directly.
func TestOuterKeysVerify(t *testing.T) {
	in, d := lawData(t)
	fits := outerLoad(in, d, func(int) bool { return true })
	ledger, scores := make([]string, len(fits)), make([]string, len(fits))
	old := make([]string, len(fits))
	kit.Parallel(len(fits), runtime.GOMAXPROCS(0), func(n int) {
		f := fits[n]
		if f.arm == "all" {
			old[n] = f.outer.present(f, in)
		}
		ledger[n], scores[n] = f.rows(in, d)
	})
	feltWrite(in.dir, "outer-chains", threeColumns, ledger)
	feltWrite(in.dir, "outer-scores", threeScores, append(old, scores...))
}

// present scores the setting of a key before this study. Up to 57 it is the
// calibration with its wire heights.
func (o *outerKey) present(f *threeFit, in lawInput) string {
	var p jointPoint
	if o.base != nil {
		p = in.seed(keyIndices(in.s, f.run.Key)[slices.Index(grandGrid, f.run.Held)])
	} else {
		c := limitsRead[secondState](f.secondFit.path(in.dir)).Chains
		p = c[omitBest(c)[0]].Keys[0]
	}
	var row strings.Builder
	name := strings.Replace(f.name, "all", "old", 1)
	for l, v := range grandGrid {
		y, _, res := f.direct(in, p, v)
		fmt.Fprintf(&row, "%s,%d,%d,%d,%d", name, f.run.Key, f.run.Held, f.run.Stream, v)
		for _, x := range limitsParts(p.X.K, y, *f.refs[l]) {
			fmt.Fprintf(&row, ",%.9g", x)
		}
		fmt.Fprintf(&row, ",%.3g,0\n", res)
	}
	return row.String()
}

// The nine keys and the nine of three_dynamics_test.go are the plain
// development keys, each once, and none is reserved.
func TestOuterKeys(t *testing.T) {
	all := slices.Concat(outerLow, middleDirectionKeys, outerHigh)
	if !slices.IsSorted(all) || len(slices.Compact(slices.Clone(all))) != 18 {
		t.Fatal(all)
	}
	for _, key := range []int{30, 36, 52, 59, 69, 78, 86, 94} {
		if slices.Contains(all, key) {
			t.Fatal("reserved", key)
		}
	}
	// Up to 57 every exponent gets random strings with both kinds of hammers.
	seen := map[[2]int]int{}
	for i := range outerDraws {
		seen[[2]int{i % (2 * lawSteps), i / (2 * lawSteps) % 2}]++
	}
	if len(seen) != 4*lawSteps {
		t.Fatal(len(seen))
	}
	x := jointPoint{X: feltSetting{K: calibration{Key: 50, Hz: 147, Cents: 1, Corner: 500, Stiffness: 1e10, RateLoss: .5, Top: 5, Exponent: 1.2, Base: 2}}, Loss: [3]float64{1, 1, 1}}
	x.X.S.RateSpeed = .1
	f := &threeFit{secondFit: &secondFit{run: refitRun{Key: 50, Held: 127, Arm: "even", heights: true}}}
	c := f.run.blank(0, lawFrom([]feltSetting{x.X}), x)
	o := &outerKey{base: map[int][]lawChain{127: {c}}}
	from := threeChain{c, c.Law}
	if y := o.hammer(f, 0, from, nil); y.Law != c.Law {
		t.Fatal("kept hammer")
	}
	y := o.hammer(f, 2*lawSteps, from, rand.New(rand.NewPCG(1, 2)))
	if y.Law == c.Law || y.Law.HalfSteps != c.Law.HalfSteps || f.run.apply(y.Law, y.Keys[0].X) != y.Keys[0].X || from.Keys[0] != c.Keys[0] {
		t.Fatal("random hammer")
	}
}

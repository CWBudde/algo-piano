package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Does one smooth hammer law predict the hammer of a key between 60 and 88
// that it never saw? This repeats the prediction of omitted keys below the
// problematic top keys, with equal wire heights and an even hammer face.
//
// Each fold leaves out two keys. The law is fitted to the other eight. Its
// seven quantities are straight lines over the key, and it has one exponent
// and one rounding switch. As before a fit hears pp and one of mf and ff of
// its training keys. Strings, field, strike point and mass come from the
// fits of each key. So those have heard two strikes of an omitted key, and
// only its hammer is predicted.
//
//	law        the law, read at the omitted key
//	neighbour  between the separate hammers of the next key on each side
//	own        the hammer fitted to the key itself, the bound
//
// Score the mean distance over all three dynamics of the omitted key. The
// law passes if it is
//
//  1. lower than that of the neighbours in every stream, averaged over the
//     eight keys and both splits
//  2. lower on at least 6 of the 8 keys, averaged over splits and streams.
//
// It is also useful if it loses at most omitUseful to the own hammers.
// Fixed before any prediction was scored.
//
// The search minimizes the mean distance on training strikes and adds
// middlePenalty per dB that the levels of the dynamics exceed the limit of
// the separate fits. A strict limit would refer to an earlier hammer.
const (
	middlePenalty = .02
	middleStarts  = 4 // per exponent, the first from the separate hammers
	middleFinal   = 3
	middleField   = false // set by the verdict of the middle field
)

var middleFolds = [4][2]int{{62, 73}, {64, 76}, {67, 81}, {70, 84}}
var middleDraws = [3]int{300, 1500, 4000}

type middleChain struct {
	Start           int
	Law             hammerLaw
	Value           []float64 // per training key
	Tried, Accepted int
}

func (c *middleChain) value() float64 { return kit.Mean(c.Value) }

func middleBest(c []middleChain) []int {
	ids := make([]int, len(c))
	for i := range ids {
		ids[i] = i
	}
	slices.SortStableFunc(ids, func(i, j int) int { return b2i(c[i].value() > c[j].value()) - b2i(c[i].value() < c[j].value()) })
	return ids
}

type middleLaw struct {
	Fold, Held, Stream int
	Stages             [3][]middleChain
	runs               []*refitRun
	points             []jointPoint
}

func (l *middleLaw) path(dir string) string {
	return filepath.Join(dir, fmt.Sprintf("middlelaw-%d-%d-%d.json", l.Fold, l.Held, l.Stream))
}

func (l *middleLaw) rng(stage, chain int) *rand.Rand {
	return rand.New(rand.NewPCG(uint64(330617+1000*l.Stream+l.Fold), uint64(l.Held+1000*(stage+3*chain))))
}

// middleFit holds the separate fits of one split and stream.
type middleFit struct {
	b    *boardFit
	arm  string
	runs []*refitRun
}

func middleFits(in lawInput, d multiInput, held, stream int) *middleFit {
	old := boardLoad(in, d, held, stream)
	f := &middleFit{b: old, arm: "old"}
	if middleField {
		f.b, f.arm = middleLoad(old, in.dir), "new"
	}
	for i := range slices.Index(boardKeys, middleTop) + 1 {
		f.runs = append(f.runs, f.b.with(f.b.field(f.arm, boardRounds), i))
	}
	return f
}

func (f *middleFit) point(i int) jointPoint { return f.b.winner(f.arm, boardRounds, i).Keys[0] }

func (f *middleFit) law(fold int) *middleLaw {
	l := &middleLaw{Fold: fold, Held: f.b.Held, Stream: f.b.Stream}
	for i, r := range f.runs {
		if !slices.Contains(middleFolds[fold][:], r.Key) {
			l.runs, l.points = append(l.runs, r), append(l.points, f.point(i))
		}
	}
	return l
}

type middleWorker struct {
	law     *middleLaw
	workers []*refitWorker
}

func (l *middleLaw) worker() middleWorker {
	w := middleWorker{law: l}
	for i, r := range l.runs {
		w.workers = append(w.workers, r.worker(l.points[i]))
	}
	return w
}

func (w *middleWorker) close() {
	for _, q := range w.workers {
		q.close()
	}
}

// score stops once the keys so far cost more than the limit for all.
func (w *middleWorker) score(law hammerLaw, order []int, limit float64) []float64 {
	out := make([]float64, len(w.workers))
	var sum float64
	for _, i := range order {
		q := w.workers[i]
		x := omitApply(law, w.law.points[i].X)
		value := func(cost, violation float64) float64 { return math.Sqrt(cost) + middlePenalty*violation }
		out[i] = value(q.run.target.score(q.bench, &q.meter, x, func(cost, violation float64) bool {
			return sum+value(cost, violation) >= limit
		}))
		if sum += out[i]; sum >= limit {
			return nil
		}
	}
	return out
}

func (w *middleWorker) tune(c *middleChain, draws int, rng *rand.Rand) {
	for range draws {
		c.Tried++
		law := c.Law
		law.move(true, rng)
		if v := w.score(law, rng.Perm(len(w.workers)), kit.Sum(c.Value)); v != nil {
			c.Law, c.Value = law, v
			c.Accepted++
		}
	}
}

func (l *middleLaw) begin(chain int) middleChain {
	w := l.worker()
	defer w.close()
	rng := l.rng(0, chain)
	steps, start := chain%lawSteps-2, chain/lawSteps
	c := middleChain{Start: start, Law: lawFrom(kit.Map(l.points, func(p jointPoint) feltSetting { return p.X }))}
	c.Law.HalfSteps = steps
	order := make([]int, len(l.runs))
	for i := range order {
		order[i] = i
	}
	for try := 0; try == 0 || start > 0 && slices.Max(c.Value) > 50 && try < 100; try++ {
		if start > 0 {
			c.Law = lawRandom(steps, rng)
		}
		c.Value = w.score(c.Law, order, math.Inf(1))
	}
	w.tune(&c, middleDraws[0], rng)
	return c
}

func (l *middleLaw) advance(stage, chain int, c middleChain) middleChain {
	w := l.worker()
	defer w.close()
	c.Tried, c.Accepted = 0, 0
	w.tune(&c, middleDraws[stage], l.rng(stage, chain))
	return c
}

func (l *middleLaw) fit() {
	run := func(stage, n int, f func(chain int) middleChain) {
		l.Stages[stage] = make([]middleChain, n)
		kit.Parallel(n, runtime.GOMAXPROCS(0), func(j int) { l.Stages[stage][j] = f(j) })
	}
	run(0, lawSteps*middleStarts, l.begin)
	run(1, lawSteps, func(chain int) middleChain {
		var c []middleChain
		for i := chain; i < len(l.Stages[0]); i += lawSteps {
			c = append(c, l.Stages[0][i])
		}
		return l.advance(1, chain, c[middleBest(c)[0]])
	})
	run(2, middleFinal, func(chain int) middleChain {
		return l.advance(2, chain, l.Stages[1][middleBest(l.Stages[1])[chain]])
	})
}

func TestMiddleLawFit(t *testing.T) {
	in, d := lawData(t)
	for stream := range lawStreams {
		for _, held := range heightsSplits {
			f := middleFits(in, d, held, stream)
			var own float64
			for i, r := range f.runs {
				w := r.worker(f.point(i))
				cost, _ := r.target.score(w.bench, &w.meter, f.point(i).X, nil)
				w.close()
				own += math.Sqrt(cost) / float64(len(f.runs))
			}
			for fold := range middleFolds {
				l := f.law(fold)
				if kit.Exists(l.path(in.dir)) {
					continue
				}
				l.fit()
				limitsSave(l.path(in.dir), l)
				c := l.Stages[2][middleBest(l.Stages[2])[0]]
				t.Logf("%d %d %d: training %.4f, separate hammers %.4f, exponent %g", fold, held, stream, c.value(), own, 2.5+.5*float64(c.Law.HalfSteps))
			}
		}
	}
}

func TestMiddleLaw(t *testing.T) {
	seen := map[int]bool{}
	for _, f := range middleFolds {
		for _, key := range f {
			i := slices.Index(boardKeys, key)
			// The next keys on both sides must stay in the training set.
			if i < 1 || key >= middleTop || seen[key] || slices.Contains(f[:], boardKeys[i-1]) || slices.Contains(f[:], boardKeys[i+1]) {
				t.Fatal(key)
			}
			seen[key] = true
		}
	}
	if len(seen) != 8 {
		t.Fatal(len(seen))
	}
	c := []middleChain{{Value: []float64{1, 2}}, {Value: []float64{.5, .7}}, {Value: []float64{.7, .5}}}
	if got := middleBest(c); !slices.Equal(got, []int{1, 2, 0}) {
		t.Fatal(got)
	}
	f := &middleFit{b: &boardFit{Held: 80, Stream: 1, Chains: map[string][][][]lawChain{"old": {nil, nil, nil}}}, arm: "old"}
	for _, key := range boardKeys[:10] {
		f.runs = append(f.runs, boardBase(key, 80, 1))
		f.b.Chains["old"][2] = append(f.b.Chains["old"][2], []lawChain{{Keys: []jointPoint{{X: feltSetting{K: calibration{Key: key}}}}, Cost: []float64{1}, Violation: []float64{0}, Touch: []bool{true}}})
	}
	l := f.law(2)
	if len(l.runs) != 8 || len(l.points) != 8 {
		t.Fatal(len(l.runs))
	}
	for i, r := range l.runs {
		if r.Key != l.points[i].X.K.Key || r.Key == 67 || r.Key == 81 {
			t.Fatal("omitted key in training", r.Key)
		}
	}
}

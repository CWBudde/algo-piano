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

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/coupling"
	"github.com/cwbudde/algo-piano/internal/study/prediction/radiation"
)

// Does a soundboard of its own help a key at a loudness that it has not heard?
// Keys cannot share one, as shared_board_test.go found. One fitted to a single
// key lowers its distance, but so far on the strikes that it was fitted to.
//
// Take the 28 plain keys from 43 to 88. Let each fit hear two strikes only, pp
// and mf or pp and ff, and judge it on the third. Neither strings, hammer nor
// soundboard have heard that one.
//
//  1. bare: strings and hammer follow without a soundboard, from the earlier
//     fits to the same two strikes.
//  2. Fit the gains of the 112 resonances to the two strikes of each key. They
//     start without a soundboard and from two random ones. The cost for loud
//     resonances is the one that suits the third strike of the other 27 keys
//     best.
//  3. Strings and hammer follow again, from the same chains and with the same
//     effort and random numbers:
//     none  still without a soundboard
//     own   with that of the key
//
// The rules were fixed before any of these fits. The distance of soundboards
// fitted to all three strikes was known, but nothing about a strike that such a
// soundboard had not heard. A trial of all steps on 60 and 72 with two rounds
// of search followed. It preferred the least of the costs, so none at all
// replaced the largest one. The rules did not change.
//
//  1. own is better if its mean distance at the third strike over all keys and
//     both choices is at least soloGain below that of none.
//  2. It must be better at both mf and ff.
//  3. All its settings keep the limits of level and velocity.
//
// The plate stays the present one. Neither of two others was enough better, as
// smooth_plate_test.go and bare_plate_test.go found before any of these fits.
//
// All three must hold. The groups of keys and the heard strikes are reported
// and decide nothing. No recording is opened that was closed before.
const (
	soloGain   = .015
	soloRounds = 400
	soloChains = 8
	soloStarts = 3
	soloPlate  = "present"
)

var (
	soloArms      = []string{"none", "own"}
	soloPenalties = []float64{0, 2e-5, 1e-4, 5e-4, 2e-3}
)

// soloHears is the earlier fit that, like its first soundboard, has not heard
// the dynamic held.
func soloHears(held int) string { return map[int]string{80: "ff", 127: "mf"}[held] }

// soloBoard is the choice of soundboards for one key without one dynamic.
type soloBoard struct {
	Key, Held int
	Bare      [3]float64   // distance of each strike without a soundboard
	Scores    [][3]float64 // and for each of soloPenalties
	Gains     [][]float64  // as the strings hear them
}

// third is the distance at the strike that the fit has not heard.
func (b soloBoard) third(n int) float64 { return b.Scores[n][slices.Index(grandGrid, b.Held)] }

// soloChoice is the cost that suits the other keys best.
func soloChoice(boards []soloBoard, key int) int {
	sum := make([]float64, len(soloPenalties))
	for _, b := range boards {
		if b.Key != key {
			for n := range sum {
				sum[n] += b.third(n)
			}
		}
	}
	return slices.Index(sum, slices.Min(sum))
}

func soloPath(dir string) string { return filepath.Join(dir, "own-boards.json") }

func soloBoards(dir string) (out []soloBoard) {
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(soloPath(dir))), &out))
	kit.Assert(len(out) == len(heightsSplits)*len(benchKeys()), "own boards")
	return out
}

// soloLoad gives the earlier fit of a key other gains. Without gains it has no
// soundboard.
func soloLoad(in lawInput, d multiInput, key, held int, name string, gains []float64) (x freshFit, from *threeFit) {
	x = benchArm(in, d, key, held, soloHears(held))
	return soloWith(x, "own-"+name, gains), x.threeFit
}

// soloWith puts gains on the present plate under a name of its own.
func soloWith(x freshFit, name string, gains []float64) freshFit {
	if gains == nil {
		gains = make([]float64, len(x.run.panel.banks[x.run.index].Gains))
	}
	g := benchBoard(x.threeFit, gains)
	b := plateOf(soloPlate)
	s := g.secondFit // a copy of its own
	s.run.panel = s.run.panel.with(b)
	p := s.run.panel
	s.run.support = coupling.NewSupport(p.keys, s.run.index, p.b.Modes, p.shape, 120, p.mass)
	s.body = newSecondBody(p, s.run.index, s.run.support)
	g.plate, g.name = &b, name
	x.threeFit = g
	// The direct solver takes the soundboard from the inputs.
	x.in.s = x.in.s.fork()
	x.in.s.Bodies = slices.Clone(x.in.s.Bodies)
	x.in.s.Bodies[keyIndices(x.in.s, x.run.Key)[slices.Index(grandGrid, x.run.Held)]].Gains = gains
	return x
}

// follow searches strings and hammer from the chains of another fit.
func (x freshFit) follow(chains []threeChain, stage int) (start float64, out []threeChain) {
	kit.Assert(len(chains) == soloChains, "own chains")
	out = make([]threeChain, len(chains))
	first := make([]float64, len(chains))
	kit.Parallel(len(chains), runtime.GOMAXPROCS(0), func(i int) {
		c := chains[i].clone()
		w := x.worker(&c)
		w.score(&c, nil)
		c.Touch[0] = c.excess() <= omitTol && w.smooth(&c, nil)
		w.close()
		c.Tried, c.Accepted = 0, 0
		first[i] = c.objective()
		out[i] = x.climb(x.numbers(stage, i), soloRounds, c)
	})
	limitsSave(x.path(x.in.dir), threeState{len(x.stages()), out})
	return first[0], out
}

func soloShard(t *testing.T) func(n int) bool {
	if os.Getenv("REFIT_SHARD") == "" {
		t.Skip("offline fit")
	}
	var shard, shards int
	kit.Must(fmt.Sscanf(os.Getenv("REFIT_SHARD"), "%d/%d", &shard, &shards))
	return func(n int) bool { return n%shards == shard }
}

// soloEach visits the 56 pairs of a key and the dynamic it does not hear.
func soloEach(f func(n, key, held int)) {
	for i, held := range heightsSplits {
		for j, key := range benchKeys() {
			f(i*len(benchKeys())+j, key, held)
		}
	}
}

// TestOwnBoardBare is step 1. REFIT_SHARD=i/n assigns every nth of 56 fits to
// one process. Finished fits are kept.
func TestOwnBoardBare(t *testing.T) {
	mine := soloShard(t)
	in, d := lawData(t)
	soloEach(func(n, key, held int) {
		if !mine(n) {
			return
		}
		x, from := soloLoad(in, d, key, held, "bare", nil)
		if kit.Exists(x.path(in.dir)) {
			return
		}
		start, out := x.follow(benchChains(from, in.dir), 9)
		best := &out[threeOrder(out)[0]]
		t.Logf("%s %d %d: %.5f -> %.5f, passes %v", x.name, key, held, start, best.objective(), omitPasses(&best.lawChain))
	})
}

// TestOwnBoardGains is step 2 for all keys at once.
func TestOwnBoardGains(t *testing.T) {
	if os.Getenv("OWN_GAINS") == "" {
		t.Skip("offline fit")
	}
	in, d := lawData(t)
	strikes := make([]benchStrike, len(heightsSplits)*len(benchKeys()))
	var pairs [][2]int
	soloEach(func(_, key, held int) { pairs = append(pairs, [2]int{key, held}) })
	kit.Parallel(len(pairs), runtime.GOMAXPROCS(0), func(n int) {
		x, _ := soloLoad(in, d, pairs[n][0], pairs[n][1], "bare", nil)
		c := &benchChains(x.threeFit, in.dir)[0]
		// The third strike is there to be judged on. No fit hears it.
		f := *x.threeFit
		f.refs = threeNew(x.d, f.secondFit, "all").refs
		strikes[n] = benchSolve(&f, c)
	})
	boards := soloGains(strikes, combinedProjection(strikes[0].Poles), benchSteps, soloPenalties, soloHeard)
	kit.Check(os.WriteFile(soloPath(in.dir), kit.Must(json.Marshal(boards)), 0o600))
}

// soloHeard leaves out the dynamic held.
func soloHeard(held, v int) bool { return v != held }

// soloGains fits a soundboard for every strike set and cost to the dynamics
// that it hears.
func soloGains(strikes []benchStrike, factors map[int][]float64, steps int, penalties []float64, hears func(held, v int) bool) []soloBoard {
	modes := len(strikes[0].Poles)
	board := radiation.NewBoard(3*len(strikes), modes, func(i int) radiation.Strike {
		return strikes[i/3].factored(i%3, factors[strikes[i/3].Key])
	})
	score := func(i int, gains []float64) (x [3]float64) {
		for l := range x {
			x[l] = board.Score(3*i+l, gains)
		}
		return
	}
	out := make([]soloBoard, len(strikes))
	for i, s := range strikes {
		out[i] = soloBoard{Key: s.Key, Held: s.Held, Bare: score(i, make([]float64, modes))}
		var all []float64
		for l, v := range grandGrid {
			if hears(s.Held, v) {
				all = append(all, out[i].Bare[l])
			}
		}
		heard := kit.Mean(all)
		kit.Assert(math.Abs(heard-s.Heard) < 1e-4, "own repeats %d %d: %v %v", s.Key, s.Held, heard, s.Heard)
	}
	for _, penalty := range penalties {
		best, value := make([][]float64, len(strikes)), make([]float64, len(strikes))
		for start := range soloStarts {
			initial := make([]float64, modes)
			if start > 0 {
				rng := rand.New(rand.NewPCG(731, uint64(start)))
				for j := range initial {
					initial[j] = kit.Clip(.5*rng.NormFloat64(), -benchLimit, benchLimit)
				}
			}
			fits := make([]radiation.BoardFit, len(strikes))
			for i, s := range strikes {
				fits[i] = radiation.BoardFit{Shapes: make([][]float64, 3*len(strikes)), Initial: initial, Penalty: penalty}
				for l, v := range grandGrid {
					if hears(s.Held, v) {
						fits[i].Shapes[3*i+l] = []float64{1}
					}
				}
			}
			g, v := board.Fit(fits, benchLimit, steps)
			for i := range g {
				if start == 0 || v[i] < value[i] {
					best[i], value[i] = g[i], v[i]
				}
			}
		}
		for i := range out {
			out[i].Scores = append(out[i].Scores, score(i, best[i]))
			g := slices.Clone(best[i])
			for j, w := range factors[out[i].Key] {
				g[j] *= w
			}
			out[i].Gains = append(out[i].Gains, g)
		}
	}
	return out
}

// soloFollowing prepares the fit of step 3.
func soloFollowing(in lawInput, d multiInput, boards []soloBoard, n int, arm string) (x freshFit, want float64) {
	b := boards[n]
	var gains []float64
	scores := b.Bare
	if arm == "own" {
		i := soloChoice(boards, b.Key)
		gains, scores = b.Gains[i], b.Scores[i]
	}
	for l, v := range grandGrid {
		if v != b.Held {
			want += scores[l] / 2
		}
	}
	x, _ = soloLoad(in, d, b.Key, b.Held, arm, gains)
	return x, want
}

// TestOwnBoardFit is step 3. REFIT_SHARD=i/n assigns every nth of 112 fits to
// one process. Finished fits are kept.
func TestOwnBoardFit(t *testing.T) {
	mine := soloShard(t)
	in, d := lawData(t)
	boards := soloBoards(in.dir)
	soloEach(func(n, key, held int) {
		for a, arm := range soloArms {
			if !mine(n*len(soloArms) + a) {
				continue
			}
			x, want := soloFollowing(in, d, boards, n, arm)
			if kit.Exists(x.path(in.dir)) {
				continue
			}
			bare := *x.threeFit
			bare.name = "own-bare"
			start, out := x.follow(benchChains(&bare, in.dir), 10)
			kit.Assert(math.Abs(start-want) < 1e-3, "own start %v %v", start, want)
			best := &out[threeOrder(out)[0]]
			t.Logf("%s %d %d: %.5f -> %.5f, passes %v", x.name, key, held, start, best.objective(), omitPasses(&best.lawChain))
		}
	})
}

// TestOwnBoardVerify solves the best chain of every fit directly.
func TestOwnBoardVerify(t *testing.T) {
	if os.Getenv("OWN_VERIFY") == "" {
		t.Skip("offline scores")
	}
	in, d := lawData(t)
	boards := soloBoards(in.dir)
	arms := len(soloArms)
	ledger, scores := make([]string, arms*len(boards)), make([]string, arms*len(boards))
	kit.Parallel(len(ledger), runtime.GOMAXPROCS(0), func(n int) {
		x, _ := soloFollowing(in, d, boards, n/arms, soloArms[n%arms])
		ledger[n], scores[n] = x.rows(x.in, x.d)
	})
	feltWrite(in.dir, "own-chains", threeColumns, ledger)
	feltWrite(in.dir, "own-scores", threeScores, scores)
	var rows []string
	for _, b := range boards {
		line := func(penalty float64, x [3]float64, chosen bool) {
			rows = append(rows, fmt.Sprintf("%d,%d,%g,%.9g,%.9g,%.9g,%d\n", b.Key, b.Held, penalty, x[0], x[1], x[2], b2i(chosen)))
		}
		line(-1, b.Bare, false)
		for i, p := range soloPenalties {
			line(p, b.Scores[i], i == soloChoice(boards, b.Key))
		}
	}
	feltWrite(in.dir, "own-boards", "Key,Unheard,Penalty,Score32,Score80,Score127,Chosen", rows)
}

// soloPlanted gives a made-up key a known soundboard. Third changes it at the
// third strike.
func soloPlanted(third float64) (benchStrike, map[int][]float64) {
	poles := []bridgePole{{Hz: 300, T60: .01}, {Hz: 450, T60: .01}, {Hz: 700, T60: .01}, {Hz: 1100, T60: .01}}
	planted := []float64{1.2, -.8, .5, -1}
	rng := rand.New(rand.NewPCG(5, 6))
	s := benchStrike{Key: 60, Held: 127, K: calibration{Key: 60, Held: 127, Hz: kit.PitchHz(60), Low: 55, High: 6000, Decay: 1}, Poles: poles, Gains: make([]float64, len(poles))}
	for l := range 3 {
		z, h := make([]float64, 48000), make([]float64, 48000)
		for i := range z {
			x := float64(i) / 48000
			for n := 1; n <= 8; n++ {
				z[i] += math.Exp(-x*float64(2+n)) * math.Sin(2*math.Pi*s.K.Hz*float64(n)*x+float64(l*n))
			}
			if i < 400 {
				z[i] += 3 * rng.NormFloat64()
			}
		}
		s.Z[l], s.H[l] = z, h
		gains := slices.Clone(planted)
		if l == 2 {
			gains[0] *= third
		}
		y := bridgeBody{Poles: poles, Gains: gains}.mix(s.K, z, h)
		s.Mono[l] = globalfit.FrameSpectra(kit.Scaled(y, 1/kit.RMS(y[:9600])))
		s.Power[l] = s.Mono[l]
	}
	return s, map[int][]float64{60: {1, .5, .8, 1}}
}

func TestOwnBoard(t *testing.T) {
	// Only the third strike of the other keys may choose the cost.
	boards := []soloBoard{
		{Key: 1, Held: 80, Scores: [][3]float64{{0, 0, 0}, {9, 9, 9}, {9, 9, 9}, {9, 9, 9}, {9, 9, 9}}},
		{Key: 2, Held: 127, Scores: [][3]float64{{0, 0, 3}, {9, 9, 1}, {0, 0, 2}, {0, 0, 2}, {0, 0, 2}}},
	}
	if a, b := soloChoice(boards, 1), soloChoice(boards, 2); a != 1 || b != 0 {
		t.Fatal(a, b)
	}
	// A planted soundboard has to come back from two strikes and hold at the
	// third. Another recording of the third must not change it.
	fit := func(third float64) soloBoard {
		s, factors := soloPlanted(third)
		board := radiation.NewBoard(3, len(s.Poles), func(l int) radiation.Strike { return s.factored(l, factors[60]) })
		s.Heard = (board.Score(0, make([]float64, 4)) + board.Score(1, make([]float64, 4))) / 2
		return soloGains([]benchStrike{s}, factors, 80, soloPenalties, soloHeard)[0]
	}
	a, b := fit(1), fit(-1)
	if !(a.Bare[2] > .1 && a.third(0) < .15*a.Bare[2] && b.third(0) > 2*a.third(0)) {
		t.Fatal(a, b)
	}
	if !slices.Equal(a.Gains[0], b.Gains[0]) {
		t.Fatal("the third strike was heard")
	}
}

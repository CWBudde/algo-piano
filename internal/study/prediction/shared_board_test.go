package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Which soundboard suits a key that it has not heard? The present one comes
// from 24 development keys. On the keys of fresh_keys_test.go below 58 it was
// no better than none at all.
//
// Take the 28 plain keys from 43 to 88 with a fit to all three dynamics.
// Share a new soundboard between them, with more or fewer points along the
// bridge, a cost for differences between neighbouring points and a cost for
// loud resonances. Leave out one key after another and score it with the
// soundboard of the other 27.
//
// Strings and hammer were fitted with the present soundboard, which favours
// it. So each key then searches them again with three soundboards and the same
// effort and random numbers:
//
//	stored  the present one, which has not heard the fresh keys
//	none    the direct path of the bridge alone
//	new     the one that the other 27 keys share
//
// A design must not be chosen by the key that it is judged on. Each key takes
// the design with the least mean distance over the other 27 when these are
// left out. Those soundboards have heard the key, so a little of it can enter
// through the choice among the designs, but never through the gains.
//
// The strings of every key come from two fits, one with the soundboard that
// has not heard mf and one with that without ff. Both go through all steps
// separately. The new soundboards always hear all three dynamics.
//
// An early look preceded these rules. With 12 points, no cost for differences
// and strings that did not follow, left-out keys did worse than with the
// present soundboard. The first of three independent fits of each fresh key
// was finished then, and its distances were known.
//
// The rules were fixed before any other design was tried and before all fits
// of the fresh keys were finished.
//
//  1. The new soundboard is better if the mean over the 13 fresh keys, both
//     fits and three dynamics is at least shareGain below that with stored.
//  2. It is worth having if this mean is also shareGain below that with none.
//  3. It is safe if it beats stored in both fits and all its settings keep the
//     limits of level and velocity.
//
// All three must hold. The 15 known keys decide nothing, because the present
// soundboard has heard them. No recording is opened that was closed before.
const (
	shareGain   = .015
	shareStarts = 3
	shareRounds = 400
	shareChains = 8
)

var shareArms = []string{"stored", "none", "new"}

func shareDesigns() (out []benchDesign) {
	for _, n := range []int{4, 8, 12, 24} {
		for _, s := range []float64{0, 1e-5, 1e-4, 1e-3} {
			for _, p := range []float64{2e-5, 2e-4, 2e-3} {
				out = append(out, benchDesign{n, p, s})
			}
		}
	}
	return out
}

type shareFile struct {
	Designs   []benchDesign
	Objective [][]float64
	Rows      []benchRow
}

func sharePath(dir string, held int) string {
	return filepath.Join(dir, fmt.Sprintf("share-%d.json", held))
}

// shareChoice is the design that suits the other keys best when they are left
// out.
func shareChoice(rows []benchRow, key int) int {
	sum := make([]float64, len(rows[0].Out))
	for _, r := range rows {
		if r.Key != key {
			for n, x := range r.Out {
				sum[n] += x
			}
		}
	}
	return slices.Index(sum, slices.Min(sum))
}

// TestSharedBoardDesigns fits all soundboards to the strikes that
// TestBoardBenchStrikes has prepared in FIELD_RUN for BENCH_HELD.
func TestSharedBoardDesigns(t *testing.T) {
	dir := os.Getenv("FIELD_RUN")
	if dir == "" {
		t.Skip("offline fit")
	}
	held := benchNumber("BENCH_HELD", 80)
	kit.Assert(slices.Contains(heightsSplits, held), "share field")
	var strikes []benchStrike
	for _, key := range benchKeys() {
		strikes = append(strikes, benchRead[benchStrike](benchPath(dir, key, held)))
	}
	f := shareFile{Designs: shareDesigns()}
	f.Rows, f.Objective = benchCompare(strikes, combinedProjection(strikes[0].Poles), f.Designs, benchSteps, shareStarts)
	t.Log("\n" + benchReport(f.Rows, f.Designs, f.Objective))
	kit.Check(os.WriteFile(sharePath(dir, held), kit.Must(json.Marshal(f)), 0o600))
}

// shareFit is the fit of one key with one of the three soundboards.
type shareFit struct {
	freshFit
	from   *threeFit // with the present soundboard
	design int       // -1 without a new soundboard
	want   float64   // distance before strings and hammer follow
}

// shareLoad prepares the fits that keep selects by their number.
func shareLoad(in lawInput, d multiInput, keep func(n int) bool) (out []shareFit) {
	n := 0
	for _, held := range heightsSplits {
		var f shareFile
		kit.Check(json.Unmarshal(kit.Must(os.ReadFile(sharePath(in.dir, held))), &f))
		kit.Assert(slices.Equal(f.Designs, shareDesigns()) && len(f.Rows) == len(benchKeys()), "share designs")
		for i, key := range benchKeys() {
			r := f.Rows[i]
			kit.Assert(r.Key == key, "share key")
			var from freshFit
			for _, arm := range shareArms {
				n++
				if !keep(n - 1) {
					continue
				}
				if from.threeFit == nil {
					from = benchWhole(in, d, key, held)
				}
				x := shareFit{freshFit: from, from: from.threeFit, design: -1, want: r.Stored}
				switch arm {
				case "stored":
					g := *from.threeFit
					x.threeFit = &g
				case "none":
					x.threeFit, x.want = benchBoard(from.threeFit, make([]float64, len(r.OutGains[0]))), r.None
				case "new":
					x.design = shareChoice(f.Rows, key)
					x.threeFit, x.want = benchBoard(from.threeFit, r.OutGains[x.design]), r.Out[x.design]
				}
				x.name = "share-" + arm
				// The direct solver takes the soundboard from the inputs.
				x.in.s = x.in.s.fork()
				x.in.s.Bodies = slices.Clone(x.in.s.Bodies)
				body := &x.in.s.Bodies[keyIndices(x.in.s, key)[slices.Index(grandGrid, held)]]
				body.Gains = x.run.panel.banks[x.run.index].Gains
				out = append(out, x)
			}
		}
	}
	return out
}

// again plays the chains of the earlier fit with the soundboard of this one.
func (f *shareFit) again(dir string) []threeChain {
	out := benchChains(f.from, dir)
	kit.Assert(len(out) == shareChains, "share chains")
	kit.Parallel(len(out), runtime.GOMAXPROCS(0), func(i int) {
		c := out[i].clone()
		w := f.worker(&c)
		defer w.close()
		w.score(&c, nil)
		c.Touch[0] = c.excess() <= omitTol && w.smooth(&c, nil)
		c.Tried, c.Accepted = 0, 0
		out[i] = c
	})
	kit.Assert(math.Abs(out[0].objective()-f.want) < 1e-3, "share start %v %v", out[0].objective(), f.want)
	return out
}

// TestSharedBoardFit lets strings and hammer follow. REFIT_SHARD=i/n assigns
// every nth of 168 fits to one process. Finished fits are kept.
func TestSharedBoardFit(t *testing.T) {
	if os.Getenv("REFIT_SHARD") == "" {
		t.Skip("offline fit")
	}
	in, d := lawData(t)
	var shard, shards int
	kit.Must(fmt.Sscanf(os.Getenv("REFIT_SHARD"), "%d/%d", &shard, &shards))
	for _, f := range shareLoad(in, d, func(n int) bool { return n%shards == shard }) {
		if kit.Exists(f.path(in.dir)) {
			continue
		}
		chains := f.again(in.dir)
		start := chains[0].objective()
		kit.Parallel(len(chains), runtime.GOMAXPROCS(0), func(i int) {
			chains[i] = f.climb(f.numbers(9, i), shareRounds, chains[i])
		})
		limitsSave(f.path(in.dir), threeState{len(f.stages()), chains})
		best := &chains[threeOrder(chains)[0]]
		t.Logf("%s %d %d: %.5f -> %.5f, passes %v", f.name, f.run.Key, f.run.Held, start, best.objective(), omitPasses(&best.lawChain))
	}
}

// TestSharedBoardVerify solves the best chain of every fit directly.
func TestSharedBoardVerify(t *testing.T) {
	if os.Getenv("SHARE_VERIFY") == "" {
		t.Skip("offline scores")
	}
	in, d := lawData(t)
	fits := shareLoad(in, d, func(int) bool { return true })
	starts, ledger, scores := make([]string, len(fits)), make([]string, len(fits)), make([]string, len(fits))
	kit.Parallel(len(fits), runtime.GOMAXPROCS(0), func(n int) {
		f := fits[n]
		starts[n] = fmt.Sprintf("%s,%d,%d,%d,%.9g\n", f.name, f.run.Key, f.run.Held, f.design, f.want)
		ledger[n], scores[n] = f.rows(f.in, f.d)
	})
	feltWrite(in.dir, "share-starts", "Arm,Key,Field,Design,Distance", starts)
	feltWrite(in.dir, "share-chains", threeColumns, ledger)
	feltWrite(in.dir, "share-scores", threeScores, scores)
	var boards []string
	for _, held := range heightsSplits {
		var f shareFile
		kit.Check(json.Unmarshal(kit.Must(os.ReadFile(sharePath(in.dir, held))), &f))
		for _, r := range f.Rows {
			for n, x := range f.Designs {
				boards = append(boards, fmt.Sprintf("%d,%d,%d,%d,%g,%g,%.9g,%.9g,%.9g,%.9g,%.9g\n", held, r.Key, n, x.Nodes, x.Smooth, x.Penalty, r.Stored, r.None, r.Own, r.In[n], r.Out[n]))
			}
		}
	}
	feltWrite(in.dir, "share-boards", "Field,Key,Design,Nodes,Smooth,Penalty,Stored,None,Own,In,Out", boards)
}

func TestSharedBoard(t *testing.T) {
	keys := benchKeys()
	if len(keys) != 28 || keys[0] != 43 || keys[27] != 88 || len(slices.Compact(slices.Clone(keys))) != 28 {
		t.Fatal(keys)
	}
	for _, key := range keys {
		if campaignExclude(key) || slices.Contains(freshLater, key) {
			t.Fatal("closed key", key)
		}
	}
	if x := shareDesigns(); len(x) != 48 || !strings.HasPrefix(x[24].String(), "12 nodes") {
		t.Fatal(x)
	}
	// The key itself must not choose its design.
	rows := []benchRow{{Key: 1, Out: []float64{0, 9}}, {Key: 2, Out: []float64{3, 2}}, {Key: 3, Out: []float64{3, 2}}}
	if a, b := shareChoice(rows, 1), shareChoice(rows, 2); a != 1 || b != 0 {
		t.Fatal(a, b)
	}
}

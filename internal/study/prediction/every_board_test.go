package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/radiation"
)

// A soundboard for every open plain key from 43 to 88, fitted to all three
// strikes. own_board_test.go found that one fitted to two of them also helps at
// the third. Here nothing is left out, so that the model can be listened to.
//
//  1. The strings and hammers without a soundboard come from
//     bare_plate_test.go. They have heard all three strikes.
//  2. Fit the gains of the 112 resonances to the three strikes of each key,
//     with the cost that won there and the same three starts.
//  3. Strings and hammer follow with the same effort and random numbers, with
//     the soundboard (own) and without one (none).
//
// Each key has two fits. They share the recordings but not the early
// calibration. Listening uses the one that is closer to the recordings.
//
// The rules were fixed before any of these fits:
//
//  1. The mean distance of own over all keys, both fits and three strikes is at
//     most everyGoal.
//  2. It is lower than that of none at each of the three dynamics.
//  3. All settings of own keep the limits of level and velocity.
//  4. Between pp and ff, which no recording covers, the level of own never falls
//     by more than refitDrop below that of a softer strike.
//
// The goal is the one for strikes that were heard. The distances at the third
// strike in own_board_test.go remain the measure of a prediction.
const (
	everyGoal    = .25
	everyPenalty = 2e-5
)

func everyPath(dir string) string { return filepath.Join(dir, "every-boards.json") }

func everyBoards(dir string) (out []soloBoard) {
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(everyPath(dir))), &out))
	kit.Assert(len(out) == len(heightsSplits)*len(benchKeys()), "every board")
	return out
}

// everyBare is step 1.
func everyBare(in lawInput, d multiInput, key, held int) freshFit {
	return soloWith(benchWhole(in, d, key, held), "bare-present", nil)
}

// TestEveryBoardGains is step 2 for all keys at once.
func TestEveryBoardGains(t *testing.T) {
	if os.Getenv("EVERY_GAINS") == "" {
		t.Skip("offline fit")
	}
	in, d := lawData(t)
	strikes := make([]benchStrike, len(heightsSplits)*len(benchKeys()))
	var pairs [][2]int
	soloEach(func(_, key, held int) { pairs = append(pairs, [2]int{key, held}) })
	kit.Parallel(len(pairs), runtime.GOMAXPROCS(0), func(n int) {
		x := everyBare(in, d, pairs[n][0], pairs[n][1])
		strikes[n] = benchSolve(x.threeFit, &benchChains(x.threeFit, in.dir)[0])
	})
	boards := soloGains(strikes, combinedProjection(strikes[0].Poles), benchSteps, []float64{everyPenalty}, func(int, int) bool { return true })
	kit.Check(os.WriteFile(everyPath(in.dir), kit.Must(json.Marshal(boards)), 0o600))
}

// everyFollowing prepares the fit of step 3.
func everyFollowing(in lawInput, d multiInput, boards []soloBoard, n int, arm string) (x freshFit, want float64) {
	b := boards[n]
	var gains []float64
	scores := b.Bare
	if arm == "own" {
		gains, scores = b.Gains[0], b.Scores[0]
	}
	return soloWith(benchWhole(in, d, b.Key, b.Held), "every-"+arm, gains), kit.Mean(scores[:])
}

// TestEveryBoardFit is step 3. REFIT_SHARD=i/n assigns every nth of 112 fits to
// one process. Finished fits are kept.
func TestEveryBoardFit(t *testing.T) {
	mine := soloShard(t)
	in, d := lawData(t)
	boards := everyBoards(in.dir)
	soloEach(func(n, key, held int) {
		for a, arm := range soloArms {
			if !mine(n*len(soloArms) + a) {
				continue
			}
			x, want := everyFollowing(in, d, boards, n, arm)
			if kit.Exists(x.path(in.dir)) {
				continue
			}
			start, out := x.follow(benchChains(everyBare(in, d, key, held).threeFit, in.dir), 11)
			kit.Assert(math.Abs(start-want) < 1e-3, "every start %v %v", start, want)
			best := &out[threeOrder(out)[0]]
			t.Logf("%s %d %d: %.5f -> %.5f, passes %v", x.name, key, held, start, best.objective(), omitPasses(&best.lawChain))
		}
	})
}

// everyBetween plays all velocities from pp to ff. It returns the level of each
// and its distance to the spectrum of the one before.
func (x freshFit) everyBetween(c *threeChain) (level, step []float64) {
	w := x.worker(c)
	defer w.close()
	var old [][]float64
	for v := grandGrid[0]; v <= grandGrid[2]; v++ {
		y := w.bench[0].render(c.Keys[0].X, v)
		kit.Assert(y != nil, "every strike")
		z := globalfit.FrameSpectra(kit.Scaled(y, 1/kit.RMS(y[:9600])))
		var d float64
		for i := range old {
			d += kit.Norm(kit.Sub(z[i], old[i])) / max(1, kit.Norm(old[i])) / float64(len(z))
		}
		level, step, old = append(level, refitLevel(y)), append(step, d), z
	}
	return level, step
}

// TestEveryBoardVerify solves the best chain of every fit directly and plays
// the velocities in between.
func TestEveryBoardVerify(t *testing.T) {
	if os.Getenv("EVERY_VERIFY") == "" {
		t.Skip("offline scores")
	}
	in, d := lawData(t)
	boards := everyBoards(in.dir)
	arms := len(soloArms)
	ledger, scores, between := make([]string, arms*len(boards)), make([]string, arms*len(boards)), make([]string, arms*len(boards))
	kit.Parallel(len(ledger), runtime.GOMAXPROCS(0), func(n int) {
		b, arm := boards[n/arms], soloArms[n%arms]
		x, _ := everyFollowing(in, d, boards, n/arms, arm)
		ledger[n], scores[n] = x.rows(x.in, x.d)
		level, step := x.everyBetween(&benchChains(x.threeFit, in.dir)[0])
		for i := range level {
			between[n] += fmt.Sprintf("%s,%d,%d,%d,%.6f,%.6g\n", x.name, b.Key, b.Held, grandGrid[0]+i, level[i]-level[0], step[i])
		}
	})
	feltWrite(in.dir, "every-chains", threeColumns, ledger)
	feltWrite(in.dir, "every-scores", threeScores, scores)
	feltWrite(in.dir, "every-between", "Arm,Key,Field,Velocity,Level,Step", between)
	var rows []string
	for _, b := range boards {
		for i, x := range [][3]float64{b.Bare, b.Scores[0]} {
			rows = append(rows, fmt.Sprintf("%s,%d,%d,%.9g,%.9g,%.9g\n", soloArms[i], b.Key, b.Held, x[0], x[1], x[2]))
		}
	}
	feltWrite(in.dir, "every-boards", "Arm,Key,Field,Score32,Score80,Score127", rows)
}

// With all strikes heard, a planted soundboard has to hold at each of them.
func TestEveryBoard(t *testing.T) {
	s, factors := soloPlanted(1)
	board := radiation.NewBoard(3, len(s.Poles), func(l int) radiation.Strike { return s.factored(l, factors[60]) })
	for l := range 3 {
		s.Heard += board.Score(l, make([]float64, len(s.Poles))) / 3
	}
	b := soloGains([]benchStrike{s}, factors, 80, []float64{0}, func(int, int) bool { return true })[0]
	if !(slices.Min(b.Bare[:]) > .05 && slices.Max(b.Scores[0][:]) < .15*slices.Min(b.Bare[:])) {
		t.Fatal(b)
	}
}

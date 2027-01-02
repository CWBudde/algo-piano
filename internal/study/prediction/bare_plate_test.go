package main

import (
	"fmt"
	"math"
	"os"
	"runtime"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/coupling"
)

// The plates of smooth_plate_test.go again, but without a soundboard.
//
// shared_board_test.go found that the present soundboard only helps the keys
// that shaped it. It was fitted to the 15 known keys together with the present
// plate, so on these it favours that plate. Without a soundboard neither group
// of keys has heard anything in advance. Only the strings and the hammer start
// from fits with the present plate. They then follow with the same effort and
// random numbers as in the two other studies.
//
// The rules were fixed before any other plate was tried without a soundboard.
// The first eight fits of smooth_plate_test.go, on 43, 45 and 46, were known.
//
//  1. smooth is better if its mean over 28 keys, both fits and three dynamics
//     is at least plateGain below that of present.
//  2. This must hold in direction for the 13 fresh and the 15 known keys, and
//     in both fits.
//  3. smooth must also be better than moved.
//  4. All settings with smooth keep the limits of level and velocity.
//
// All four must hold. This study decides about the plate, and the one with the
// present soundboard only about a change that keeps this soundboard.

// bareLoad prepares the fits that keep selects by their number.
func bareLoad(in lawInput, d multiInput, keep func(n int) bool) (out []shareFit, arms []string) {
	for a, arm := range plateArms {
		// Every third fit there has no soundboard.
		for _, x := range shareLoad(in, d, func(n int) bool { return n%3 == 1 && keep(n/3*len(plateArms)+a) }) {
			kit.Assert(x.name == "share-none", "bare fit")
			g, s := *x.threeFit, *x.secondFit
			b := plateOf(arm)
			g.secondFit, g.plate, g.name = &s, &b, "bare-"+arm
			s.run.panel = s.run.panel.with(b)
			p := s.run.panel
			s.run.support = coupling.NewSupport(p.keys, s.run.index, p.b.Modes, p.shape, 120, p.mass)
			s.body = newSecondBody(p, s.run.index, s.run.support)
			x.threeFit = &g
			out, arms = append(out, x), append(arms, arm)
		}
	}
	return out, arms
}

// TestBarePlateFit lets strings and hammer follow. REFIT_SHARD=i/n assigns
// every nth of 168 fits to one process. Finished fits are kept.
func TestBarePlateFit(t *testing.T) {
	if os.Getenv("REFIT_SHARD") == "" {
		t.Skip("offline fit")
	}
	in, d := lawData(t)
	var shard, shards int
	kit.Must(fmt.Sscanf(os.Getenv("REFIT_SHARD"), "%d/%d", &shard, &shards))
	fits, arms := bareLoad(in, d, func(n int) bool { return n%shards == shard })
	for n, f := range fits {
		if kit.Exists(f.path(in.dir)) {
			continue
		}
		chains := benchChains(f.from, in.dir)
		kit.Assert(len(chains) == plateChains, "bare chains")
		start := make([]float64, len(chains))
		kit.Parallel(len(chains), runtime.GOMAXPROCS(0), func(i int) {
			c := chains[i].clone()
			w := f.worker(&c)
			w.score(&c, nil)
			c.Touch[0] = c.excess() <= omitTol && w.smooth(&c, nil)
			w.close()
			c.Tried, c.Accepted = 0, 0
			start[i] = c.objective()
			chains[i] = f.climb(f.numbers(9, i), plateRounds, c)
		})
		kit.Assert(arms[n] != "present" || math.Abs(start[0]-f.want) < 1e-3, "bare start %v %v", start[0], f.want)
		limitsSave(f.path(in.dir), threeState{len(f.stages()), chains})
		best := &chains[threeOrder(chains)[0]]
		t.Logf("%s %d %d: %.5f -> %.5f, passes %v", f.name, f.run.Key, f.run.Held, start[0], best.objective(), omitPasses(&best.lawChain))
	}
}

// TestBarePlateVerify solves the best chain of every fit directly.
func TestBarePlateVerify(t *testing.T) {
	if os.Getenv("BARE_VERIFY") == "" {
		t.Skip("offline scores")
	}
	in, d := lawData(t)
	fits, _ := bareLoad(in, d, func(int) bool { return true })
	ledger, scores := make([]string, len(fits)), make([]string, len(fits))
	kit.Parallel(len(fits), runtime.GOMAXPROCS(0), func(n int) {
		ledger[n], scores[n] = fits[n].rows(fits[n].in, fits[n].d)
	})
	feltWrite(in.dir, "bare-chains", threeColumns, ledger)
	feltWrite(in.dir, "bare-scores", threeScores, scores)
}

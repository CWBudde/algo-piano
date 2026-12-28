package main

import (
	"fmt"
	"os"
	"runtime"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// In three_dynamics_test.go strings of their own at ff lowered the distance
// by .0112, a hammer of its own by only .0021. Either strings act
// differently when struck hard, or a second set of strings simply describes
// more of any three recordings. Give other dynamics their own strings.
//
//	middle  pp and ff share strings, mf has its own
//	soft    mf and ff share strings, pp has its own
//
// Everything else equals strings, with the same starts and random numbers.
// The gain of an arm is that of its mean over the three dynamics on that of
// all. If loudness changes the strings, pp and ff differ the most. Then
// middle has to describe both with one set and gains little.
//
// Loudness changes the strings if middle gains at most ownHalf of what
// strings does, less in every stream, and less on at least six of nine keys.
// Only the freedom helps if it gains at least ownSame of it. Everything
// between is open. Soft decides nothing. The rule was fixed before the first
// fit, but after the result of strings. The machine is free for a limited
// time, so soft counts only in streams in which all its fits are finished.
const (
	ownHalf = .5
	ownSame = .8
)

var ownArms = []struct {
	name string
	side [3]int
}{{"middle", [3]int{0, 1, 0}}, {"soft", [3]int{1, 0, 0}}}

// ownLoad prepares the fits of both arms.
func ownLoad(in lawInput, d multiInput) [][]*threeFit {
	out := make([][]*threeFit, len(ownArms))
	for _, f := range secondLoad(in, d, middleDirectionKeys, []string{"one"}, func(int) bool { return true }) {
		for a, arm := range ownArms {
			g := threeNew(d, f, "strings")
			g.name, g.side = arm.name, arm.side
			out[a] = append(out[a], g)
		}
	}
	return out
}

// TestOwnStringsFit runs all fits of middle and then those of soft.
// REFIT_SHARD=i/n assigns every nth to one process.
func TestOwnStringsFit(t *testing.T) {
	in, d := lawData(t)
	shard, shards := 0, 1
	if v := os.Getenv("REFIT_SHARD"); v != "" {
		kit.Must(fmt.Sscanf(v, "%d/%d", &shard, &shards))
	}
	for _, fits := range ownLoad(in, d) {
		for n, f := range fits {
			if n%shards == shard {
				f.fit(t, in.dir)
			}
		}
	}
}

// ownFinished returns all fits of middle and the complete streams of soft.
func ownFinished(in lawInput, d multiInput) []*threeFit {
	all := ownLoad(in, d)
	missing := map[int]bool{}
	for _, f := range all[1] {
		path := f.path(in.dir)
		if !kit.Exists(path) || limitsRead[threeState](path).Stage < len(threeStages) {
			missing[f.run.Stream] = true
		}
	}
	soft := slices.DeleteFunc(all[1], func(f *threeFit) bool { return missing[f.run.Stream] })
	return append(all[0], soft...)
}

// TestOwnStringsVerify solves the best chain of every finished fit directly.
func TestOwnStringsVerify(t *testing.T) {
	in, d := lawData(t)
	fits := ownFinished(in, d)
	ledger, scores := make([]string, len(fits)), make([]string, len(fits))
	kit.Parallel(len(fits), runtime.GOMAXPROCS(0), func(n int) { ledger[n], scores[n] = fits[n].rows(in, d) })
	feltWrite(in.dir, "own-chains", threeColumns, ledger)
	feltWrite(in.dir, "own-scores", threeScores, scores)
}

// TestOwnStringsSettings lists both sets of strings of these fits and of
// strings. It was added after the first fits and decides nothing.
func TestOwnStringsSettings(t *testing.T) {
	in, d := lawData(t)
	var rows []string
	add := func(f *threeFit) {
		s := limitsRead[threeState](f.path(in.dir))
		c := s.Chains[threeOrder(s.Chains)[0]]
		for own, p := range c.Keys {
			k := p.X.K
			rows = append(rows, fmt.Sprintf("%s,%d,%d,%d,%d,%.5g,%.5g,%.5g,%.5g,%.5g,%.5g,%.5g,%.5g,%.5g\n", f.name, f.run.Key, f.run.Held, f.run.Stream, own,
				k.Cents, k.Skew, p.Loss[0], p.Loss[1], p.Loss[2], k.Strength, k.Corner, k.CouplingTilt, k.Slope))
		}
	}
	for _, f := range threeLoad(in, d, func(n int) bool { return threeArms[n%len(threeArms)] == "strings" }) {
		add(f)
	}
	for _, f := range ownFinished(in, d) {
		add(f)
	}
	feltWrite(in.dir, "own-settings", "Arm,Key,Field,Stream,Own,Cents,Skew,LossLeft,LossMiddle,LossRight,Load,Corner,Tilt,Slope", rows)
}

// Each arm gives another dynamic its own setting.
func TestOwnStrings(t *testing.T) {
	seen := map[[3]int]bool{{0, 0, 1}: true}
	for _, a := range ownArms {
		if a.side[0]+a.side[1]+a.side[2] != 1 || seen[a.side] {
			t.Fatal(a)
		}
		seen[a.side] = true
	}
}

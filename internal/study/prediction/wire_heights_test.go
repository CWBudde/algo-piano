package main

import (
	"math"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Do fitted wire heights and hammer faces predict a strike they never
// heard, if the soft strike is in the training set? The refit of 76, 81, 84
// and 88 suggested it after scoring. This is the test on four keys which
// that series has not fitted. All of it was fixed before scoring.
//
// Every fit hears command 32 and one of 80 and 127 and minimizes the mean
// distance. The limits of the older goal come from fits with free heights.
// Four arms refit strings and hammer with the same search.
//
//	even   equal heights and an even face
//	free   both fitted
//	own    both copied from the free fit of this key for the other split
//	other  both copied from the free fit of another key for this split
//
// The copies stay fixed. Half of the starts swap the outer wires, because
// the sound hardly tells which of them is the higher one. The donor of own
// has heard the omitted strike. That arm is judged on its training strikes
// and never scored on the omitted one.
//
//  1. Prediction. In every stream free has a lower mean distance than even
//     on the omitted strikes of all keys and splits, by more than the larger
//     range between streams. Averaged over streams it is lower on at least
//     three of the four keys.
//  2. Identity. The same two conditions for own against other, on the
//     training strikes.
//
// 1 alone decides. If it holds, keep the parameters as data of each key.
// Otherwise use equal heights and an even face in every prediction. 2 tells
// whether the values belong to the key or only add freedom.
var heightsKeys = []int{64, 67, 70, 73}
var heightsSplits = []int{80, 127}
var heightsBudget = [3]int{600, 120, 400}

// The coordinates of a hammer law belong to keys 81 and 93. Read them at
// C6, as in the search there. Only one key follows each law.
func heightsApply(w hammerLaw, x feltSetting) feltSetting {
	key := x.K.Key
	x.K.Key = 84
	x = omitApply(w, x)
	x.K.Key = key
	return x
}

func heightsMirror(x feltSetting) feltSetting {
	x.K.GapLeft, x.K.GapRight = x.K.GapRight, x.K.GapLeft
	x.S.Face[0], x.S.Face[2] = x.S.Face[2], x.S.Face[0]
	return x
}

func heightsCopy(x, from feltSetting) feltSetting {
	x.K.GapLeft, x.K.GapRight, x.S.Face = from.K.GapLeft, from.K.GapRight, from.S.Face
	return x
}

func (r *refitRun) copied() bool { return r.Arm == "own" || r.Arm == "other" }

// donor names the free fit that supplies the heights and face.
func (r *refitRun) donor() *refitRun {
	q := &refitRun{Arm: "free", Goal: r.Goal, Key: r.Key, Held: r.Held, Stream: r.Stream, heights: true}
	if r.Arm == "own" {
		q.Held = heightsSplits[1-slices.Index(heightsSplits, r.Held)]
	} else {
		q.Key = heightsKeys[(slices.Index(heightsKeys, r.Key)+1+r.Stream)%len(heightsKeys)]
	}
	return q
}

func heightsRuns(in lawInput, d multiInput, arms ...string) []*refitRun {
	var runs []*refitRun
	for stream := range lawStreams {
		for _, held := range heightsSplits {
			for _, key := range heightsKeys {
				for _, arm := range arms {
					runs = append(runs, &refitRun{Arm: arm, Goal: "distance", Key: key, Held: held, Stream: stream, heights: true})
				}
			}
		}
	}
	refitPrepare(in, d, runs)
	for _, r := range runs {
		if r.copied() {
			q := r.donor()
			q.load(in.dir)
			r.seed.X = heightsCopy(r.seed.X, q.winner().Keys[0].X)
		}
	}
	return runs
}

func TestWireHeightsFit(t *testing.T) {
	in, d := lawData(t)
	refitSearch(t, in.dir, heightsRuns(in, d, "even", "free"))
}

// Needs every free fit.
func TestWireHeightsCopy(t *testing.T) {
	in, d := lawData(t)
	refitSearch(t, in.dir, heightsRuns(in, d, "own", "other"))
}

func TestHeights(t *testing.T) {
	x := feltSetting{K: calibration{Key: 64, GapLeft: 1e-4, GapRight: -5e-5}}
	x.S.Face = unisonFace(.1, .05)
	if y := heightsMirror(x); y == x || heightsMirror(y) != x || math.Abs(kit.Sum(y.S.Face[:])-kit.Sum(x.S.Face[:])) > 1e-15 {
		t.Fatal("mirror", y)
	}
	if y := heightsCopy(omitPlain(x), x); y != x {
		t.Fatal("copy", y)
	}
	law := lawFrom([]feltSetting{{K: calibration{Key: 64, Stiffness: 2e9, Top: 5, Exponent: 1.2}}})
	y := heightsApply(law, x)
	if y.K.Key != 64 || math.Abs(y.K.Stiffness/2e9-1) > 1e-12 || heightsCopy(y, x) != y {
		t.Fatal("hammer law", y)
	}
	for _, key := range heightsKeys {
		for _, held := range heightsSplits {
			seen := map[int]bool{key: true}
			for stream := range lawStreams {
				a := (&refitRun{Arm: "own", Key: key, Held: held, Stream: stream}).donor()
				b := (&refitRun{Arm: "other", Key: key, Held: held, Stream: stream}).donor()
				if a.Key != key || a.Held == held || b.Held != held || seen[b.Key] {
					t.Fatal("donor", key, held, stream)
				}
				seen[b.Key] = true
			}
		}
	}
}

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Refit the acoustic field on the ten keys from 60 to 88 alone. The field
// that also heard 93, 98 and 101 predicted these ten better and the top keys
// worse, and failed its rule. The keys from 93 up keep the present field.
//
// Everything else repeats the arm new of the field refit: the same base
// fits, rounds, random numbers, supports and penalty per strike. The arm old
// of that study is reused, because its fits of one key do not depend on any
// other key.
//
// Use the new field up to key 88 if on the omitted strikes
//
//  1. the mean distance is lower than that of old in every stream
//  2. at least middleKeys of the ten keys are closer, averaged over splits
//     and streams
//  3. no key loses more than boardLoss in that average
//  4. no more fits fail the level or velocity check than in old.
//
// The rule was fixed before scoring this field. But we knew by then that the
// earlier field meets points 1 to 3 on these keys. The rule of the field
// refit also asked for a lead larger than the range between streams. Both
// arms share their starts and random numbers, so that range is common to
// them, and point 2 replaces it.
const (
	middleTop  = 88
	middleKeys = 8
)

func middleLoad(b *boardFit, dir string) *boardFit {
	n := slices.Index(boardKeys, middleTop) + 1
	m := &boardFit{Held: b.Held, Stream: b.Stream, Chains: map[string][][][]lawChain{}}
	if raw, err := os.ReadFile(middlePath(dir, b.Held, b.Stream)); err == nil {
		kit.Check(json.Unmarshal(raw, m))
		kit.Assert(m.Held == b.Held && m.Stream == b.Stream, "middle checkpoint")
	}
	m.runs, m.old, m.factors = b.runs[:n:n], b.old, b.factors
	return m
}

func middlePath(dir string, held, stream int) string {
	return filepath.Join(dir, fmt.Sprintf("middle-%d-%d.json", held, stream))
}

// REFIT_SHARD=i/6 selects one split and stream. Finished rounds are kept.
func TestMiddleFieldFit(t *testing.T) {
	in, d := lawData(t)
	shard, shards := 0, 1
	if v := os.Getenv("REFIT_SHARD"); v != "" {
		kit.Must(fmt.Sscanf(v, "%d/%d", &shard, &shards))
	}
	for job := shard; job < lawStreams*len(heightsSplits); job += shards {
		b := middleLoad(boardLoad(in, d, heightsSplits[job%2], job/2), in.dir)
		path := middlePath(in.dir, b.Held, b.Stream)
		for round := range boardRounds {
			if len(b.Nodes) == round {
				b.Nodes = append(b.Nodes, b.refit(in, round))
				limitsSave(path, b)
			}
			if len(b.Chains["new"]) == round {
				out := make([][]lawChain, len(b.runs))
				for i := range out {
					out[i] = make([]lawChain, refitFinal)
				}
				kit.Parallel(len(out)*refitFinal, runtime.GOMAXPROCS(0), func(j int) {
					out[j/refitFinal][j%refitFinal] = b.advance("new", round, j/refitFinal, j%refitFinal)
				})
				b.Chains["new"] = append(b.Chains["new"], out)
				limitsSave(path, b)
			}
			var cost float64
			for i := range b.runs {
				cost += b.winner("new", round+1, i).objective() / float64(len(b.runs))
			}
			t.Logf("%d %d round %d: training %.5f", b.Held, b.Stream, round+1, cost)
		}
	}
}

func TestMiddleField(t *testing.T) {
	runs := make([]*refitRun, len(boardKeys))
	for i, key := range boardKeys {
		runs[i] = boardBase(key, 80, 1)
	}
	b := middleLoad(&boardFit{Held: 80, Stream: 1, runs: runs, old: make([]float64, 12)}, t.TempDir())
	if len(b.runs) != 10 || b.runs[9].Key != middleTop || len(b.Nodes) != 0 {
		t.Fatal(len(b.runs))
	}
	// Leaving three keys out must not change the random numbers of the rest.
	for i, r := range b.runs {
		if r.Key != boardKeys[i] || r.Held != 80 || r.Stream != 1 {
			t.Fatal(i, r.Key)
		}
	}
}

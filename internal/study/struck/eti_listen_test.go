package struck

import (
	"math"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestETIPatterns(t *testing.T) {
	j := etiFullJob(28)
	p := etiPatterns(j)
	if len(p) != 42 || !slices.Equal(p[0].Ranks, etiHeldRanks(j)) {
		t.Fatal("incomplete sweep or pattern list")
	}
	for i, b := range p[1:9] {
		for k, r := range b.Ranks {
			if slices.Contains(j.ranks, r) || r <= j.ranks[i] || r >= j.ranks[i+1] || (2*r >= j.ranks[i]+j.ranks[i+1]) != (k%2 == 1) {
				t.Fatalf("bad boundary %v", b)
			}
		}
		if len(b.Ranks) != 6 || b.Ranks[1] != b.Ranks[0]+1 {
			t.Fatalf("bad repeated ranks %v", b)
		}
	}
	for i, r := range p[0].Ranks {
		if !slices.Equal(p[9+i].Ranks, []int{r}) {
			t.Fatalf("missing single %d", r)
		}
	}
}

func TestETISequence(t *testing.T) {
	tone := func(level float64) []float64 {
		x := make([]float64, sr/2)
		for i := range x {
			x[i] = level
		}
		return x
	}
	notes := map[int]etiTrio{2: {tone(.25), tone(4), tone(-1)}, 3: {tone(.5), tone(1), tone(-2)}}
	for _, id := range []string{"sweep", "pair0"} {
		p := etiPattern{id, []int{2, 3}, sr / 2}
		out := etiSequence(p, notes)
		for m, x := range out {
			want := .85
			if id == "sweep" {
				want /= 2
			}
			if math.Abs(kit.RMS(x[:opening])-want) > 1e-10 || math.Abs(kit.RMS(x[p.Samples:][:opening])-.85) > 1e-10 || kit.Peak(x) > .851 {
				t.Fatalf("level mismatch %s %d", id, m)
			}
			if kit.Peak(x[p.Samples-sr/50:p.Samples]) != 0 || kit.Peak(x[len(x)-sr/50:]) != 0 {
				t.Fatal("missing note gap")
			}
		}
	}
	if notes[2][1][sr/2-1] != 4 {
		t.Fatal("source mutated")
	}
}

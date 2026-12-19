package physical

import (
	"math"
	"sync"
	"testing"
)

// A loss barrier around the incumbent means the improvement is reachable
// only by changing width, coupling and radiation in one poll.
func TestSearchUnisonCoupledStep(t *testing.T) {
	for _, n := range []int{2, 3} {
		seed := unisonPoint{[3]float64{-5, 1, 7}, 2, 6}
		if n == 2 {
			seed.cents = [3]float64{-5, 7}
		}
		want := seed
		want.cents[0] -= 3
		want.cents[n-1] += 3
		want.b++
		want.a--
		var seen sync.Map
		got := searchUnison(seed, n, func(p unisonPoint) float64 {
			if !p.valid(n) {
				t.Errorf("out of range %v", p)
			}
			if _, repeat := seen.LoadOrStore(p, true); repeat {
				t.Errorf("repeated setting %v", p)
			}
			switch p {
			case seed:
				return 1
			case want:
				return 0
			default:
				return 2
			}
		})
		if got != want {
			t.Fatal(n, got, want)
		}
		if got = searchUnison(seed, n, func(unisonPoint) float64 { return 1 }); got != seed {
			t.Fatal("lost incumbent on tie")
		}
	}
}

func TestSearchUnisonWideStart(t *testing.T) {
	seed := unisonPoint{[3]float64{-1, 0, 1}, 2, 6}
	want := unisonPoint{[3]float64{-12, 1.5, 12}, 2, 6}
	best := searchUnison(seed, 3, func(p unisonPoint) float64 {
		d := math.Abs(float64(p.b-want.b)) + math.Abs(float64(p.a-want.a))
		for j := range p.cents {
			d += math.Abs(p.cents[j] - want.cents[j])
		}
		return d
	})
	if best != want {
		t.Fatal(best)
	}
}

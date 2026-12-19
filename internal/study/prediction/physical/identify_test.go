package physical

import (
	"math"
	"math/cmplx"
	"testing"
)

func TestLossShapePassiveAndMatched(t *testing.T) {
	for _, weight := range []float64{-4, -.25, .25, 4} {
		l := lossShape{lag: 23, weight: weight}
		for _, hz := range []float64{55, 261, 1300} {
			filter := l.filter(hz)
			taps := make([]float64, 2*l.lag+1)
			taps[0] = filter(1)
			for i := 1; i < len(taps); i++ {
				taps[i] = filter(0)
			}
			for f := 0.; f <= 24000; f += 100 {
				var h complex128
				for i, a := range taps {
					h += cmplx.Rect(a, 2*math.Pi*f*float64(i-l.lag)/rate)
				}
				want := math.Exp(-l.loss(f, hz) / hz)
				if want > 1 || cmplx.Abs(h-complex(want, 0)) > 1e-12 {
					t.Fatalf("f=%g h=%v want=%g", f, h, want)
				}
			}
		}
	}
}

func TestLossFromPartialDecay(t *testing.T) {
	s := stringFit{hz: 260, loss: 2}
	l := lossShape{lag: 23, weight: -1.5}
	var train [][]float64
	for _, scale := range []float64{.1, .5, 1} {
		x := make([]float64, rate)
		for n := 1.; n <= 6; n++ {
			f := s.partial(n)
			for i := range x {
				sec := float64(i) / rate
				x[i] += scale * math.Cos(2*math.Pi*f*sec) * math.Exp(-(1+l.loss(f, s.hz))*sec)
			}
		}
		train = append(train, x)
	}
	obs := observations(s, train)
	if len(obs) != 6 {
		t.Fatalf("got %d partials", len(obs))
	}
	g := fitLoss(group{s: s}, obs)
	for _, o := range obs {
		got := g.s.loss + g.damping.loss(o.hz, s.hz)
		want := 1 + l.loss(o.hz, s.hz)
		if math.Abs(got-want) > .25 {
			t.Fatalf("at %g got %g want %g", o.hz, got, want)
		}
	}
}
func TestIdentifyRejectsTarget(t *testing.T) {
	if _, _, err := Identify([]TrainingKey{{Vel: []int{32, 56, 80}}}, 80); err == nil {
		t.Fatal("target in training")
	}
}

// A known coupled pair must be recoverable when both solvers see their
// own noise-free responses. This checks the search, not identifiability
// on a mixed microphone recording.
func TestJointUnisonRecovery(t *testing.T) {
	g := group{s: stringFit{hz: 880, b: .0003, loss: 2, slope: .04, stiffness: 4e9, position: .115}, count: 2, cents: .85}
	k := fittedKey{selected: selected{group: g, TrainingKey: TrainingKey{Vel: []int{56, 80}}}}
	var ref [2][2][]float64
	for i, v := range k.Vel {
		for j := range 2 {
			ref[i][j] = g.coupled(v, rate, j == 1, .25, hammer3{})
		}
	}
	k.Loss = func(i int, x []float64) (float64, float64) {
		best := math.Inf(1)
		for _, r := range ref[i] {
			var cost float64
			for n, y := range x {
				cost += (y - r[n]) * (y - r[n])
			}
			best = min(best, cost)
		}
		return best, 0
	}
	k.count, k.cents = 1, 0
	got := jointUnison(k, board3{})
	if got.count != 2 || got.cents != .85 || got.strength != .25 {
		t.Fatalf("got %d %g %g", got.count, got.cents, got.strength)
	}
}

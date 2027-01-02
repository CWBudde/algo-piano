package radiation

import (
	"math"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func boardExample() (*Board, []Strike, [][]float64) {
	all := []Strike{example(0), example(.5), example(.9), example(1.7)}
	clear(all[0].Mono[3]) // a quiet frame clips the denominator
	return NewBoard(len(all), 2, func(i int) Strike { return all[i] }), all, [][]float64{{1, 0, 0}, {.4, .6, 0}, {0, .7, .3}, {0, 0, 1}}
}

func TestBoardScore(t *testing.T) {
	b, all, _ := boardExample()
	for i, s := range all {
		for _, w := range [][]float64{{0, 0}, {.3, -.25}, {-2, 1}} {
			if a, want := b.Score(i, w), loss([]Strike{s}, w, 0); !(math.Abs(a-want) < 1e-10) {
				t.Fatal(i, w, a, want)
			}
		}
	}
}

// Fields fitted side by side equal those of the older search one by one, also
// when they hear different strikes.
func TestBoardFit(t *testing.T) {
	b, all, shapes := boardExample()
	start := []float64{.1, -.2, 0, .3, .2, 0}
	var fits []BoardFit
	var want [][]float64
	for _, c := range []struct {
		out             int
		penalty, smooth float64
	}{{-1, 2e-5, 0}, {1, .01, 0}, {3, 0, .02}, {0, 2e-5, .5}} {
		f := BoardFit{Shapes: append([][]float64{}, shapes...), Initial: start, Penalty: c.penalty, Smooth: c.smooth, Split: 1}
		var some [][]float64
		var heard []Strike
		for i := range all {
			if i == c.out {
				f.Shapes[i] = nil
				continue
			}
			some, heard = append(some, shapes[i]), append(heard, all[i])
		}
		fits = append(fits, f)
		want = append(want, FitSmooth(some, func(i int) Strike { return heard[i] }, start, 3, c.penalty, 40, 1, c.smooth))
	}
	fitted, value := b.Fit(fits, 3, 40)
	for q, got := range fitted {
		var sum, n float64
		for i, x := range fits[q].Shapes {
			if x != nil {
				sum, n = sum+b.Score(i, FieldMix(x, got)), n+1
			}
		}
		if sum /= n; !(value[q] >= sum-1e-12 && value[q] < sum+.2) || fits[q].Penalty == 2e-5 && fits[q].Smooth == 0 && value[q] > sum+1e-4 {
			t.Fatal("objective", q, value[q], sum)
		}
		if d := kit.Peak(kit.Sub(got, want[q])); !(d < 1e-7) {
			t.Fatal(q, d, got, want[q])
		}
		if kit.Peak(kit.Sub(got, start)) < .01 {
			t.Fatal("no search", q)
		}
	}
}

func BenchmarkBoard(b *testing.B) {
	const modes, fits = 112, 29
	s := example(0)
	for len(s.Modes) < modes {
		s.Modes = append(s.Modes, s.Modes[len(s.Modes)%2])
	}
	w := make([]float64, modes)
	for j := range w {
		w[j] = math.Sin(float64(j)) / 50
	}
	old, board := prepare([]Strike{s}, modes), NewBoard(1, modes, func(int) Strike { return s })
	b.Run("old", func(b *testing.B) {
		g := make([]float64, modes)
		for b.Loop() {
			old.evaluate(w, g, 0)
		}
	})
	for _, n := range []int{1, fits} {
		b.Run(map[int]string{1: "one", fits: "many"}[n], func(b *testing.B) {
			sum := newBoardSum(modes, n)
			var all [][]float64
			for range n {
				all = append(all, w)
			}
			for b.Loop() {
				sum.start(&board.p[0], all)
				for j := range board.p[0].frames {
					sum.frame(&board.p[0].frames[j])
				}
				sum.finish(&board.p[0])
			}
			b.ReportMetric(float64(b.Elapsed().Microseconds())/float64(b.N*n), "us/fit")
		})
	}
}

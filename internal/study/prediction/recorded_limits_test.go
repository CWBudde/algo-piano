package main

import (
	"fmt"
	"math"
	"os"
	"runtime"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// How close can any prediction come? own_board_test.go judges a fit on a
// strike that it has not heard. Put the recordings themselves in its place.
//
//	floor    the best single sound for this strike. It cannot match the mono
//	         and the power view at once.
//	shared   the best sound that stays the same at all three dynamics. It has
//	         heard them all.
//	both     the best such sound for the two heard strikes
//	loudest  the louder of the two heard strikes, halfway between its views
//	own      the model with a soundboard of its own
//	none     and without one
//
// Each is free in every frame and frequency. The distance is the usual one.
// A second part counts only the fundamental after the first two frames, still
// relative to the whole spectrum.
//
// A first look at the same numbers came before this file. It has no rule and
// decides nothing by itself. It opens no recording that was closed before.

var (
	recordedParts = []string{"all", "fundamental"}
	recordedKinds = []string{"floor", "shared", "both", "loudest", "own", "none"}
)

// recordedFrame is one frame of several targets with the weight of each.
type recordedFrame struct {
	r [][]float64
	w []float64
}

func (f recordedFrame) cost(z []float64) (sum float64) {
	for i, r := range f.r {
		sum += f.w[i] * kit.Norm(kit.Sub(z, r))
	}
	return
}

func (f recordedFrame) some(i ...int) (g recordedFrame) {
	for _, n := range i {
		g.r, g.w = append(g.r, f.r[2*n], f.r[2*n+1]), append(g.w, f.w[2*n], f.w[2*n+1])
	}
	return
}

func (f recordedFrame) mean() []float64 {
	z := make([]float64, len(f.r[0]))
	for i, r := range f.r {
		for j, a := range r {
			z[j] += f.w[i] * a / kit.Sum(f.w)
		}
	}
	return z
}

// best minimises the cost, which is convex. It uses Weiszfeld's iteration. The
// best point can also be one of the targets.
func (f recordedFrame) best() []float64 {
	z := f.mean()
	for range 200 {
		g := recordedFrame{f.r, make([]float64, len(f.w))}
		for i, r := range f.r {
			g.w[i] = f.w[i] / max(1e-12, kit.Norm(kit.Sub(z, r)))
		}
		z = g.mean()
	}
	for _, r := range f.r {
		if f.cost(r) < f.cost(z) {
			z = r
		}
	}
	return z
}

// TestRecordedLimits needs the finished fits of own_board_test.go.
func TestRecordedLimits(t *testing.T) {
	if os.Getenv("RECORDED_LIMITS") == "" {
		t.Skip("offline scores")
	}
	in, d := lawData(t)
	boards := soloBoards(in.dir)
	rows := make([]string, len(boards))
	kit.Parallel(len(boards), runtime.GOMAXPROCS(0), func(n int) {
		b := boards[n]
		un := slices.Index(grandGrid, b.Held)
		heard := []int{0, 3 - un}
		var model [2][][]float64
		var refs [3]*view
		var k calibration
		for a, arm := range []string{"own", "none"} {
			x, _ := soloFollowing(in, d, boards, n, arm)
			s := limitsRead[threeState](x.path(in.dir))
			c := s.Chains[threeOrder(s.Chains)[0]]
			k, refs = c.Keys[0].X.K, threeNew(x.d, x.secondFit, "all").refs
			w := x.worker(&c)
			y := slices.Clone(w.bench[0].render(c.Keys[0].X, b.Held))
			w.close()
			model[a] = globalfit.FrameSpectra(kit.Scaled(y, 1/kit.RMS(y[:9600])))
		}
		for p, part := range recordedParts {
			sub := func(q []float64) (out []float64) {
				for j, v := range q {
					if p == 0 || limitsBand(k, j) == 1 {
						out = append(out, v)
					}
				}
				return
			}
			sum := make([]float64, len(recordedKinds))
			for f := 2 * p; f < 22; f++ {
				var all recordedFrame
				for _, v := range refs {
					for _, q := range [][]float64{v.mono[f], v.power[f]} {
						all.r, all.w = append(all.r, sub(q)), append(all.w, 1/max(1, kit.Norm(q)))
					}
				}
				one := all.some(un)
				for i, z := range [][]float64{one.best(), all.best(), all.some(heard...).best(), all.some(heard[1]).mean(), sub(model[0][f]), sub(model[1][f])} {
					sum[i] += one.cost(z) / 44
				}
			}
			rows[n] += fmt.Sprintf("%d,%d,%s", b.Key, b.Held, part)
			for _, v := range sum {
				rows[n] += fmt.Sprintf(",%.6g", v)
			}
			rows[n] += "\n"
		}
	})
	feltWrite(in.dir, "recorded-limits", "Key,Unheard,Part,Floor,Shared,Both,Loudest,Own,None", rows)
}

func TestRecordedFrame(t *testing.T) {
	// Of two targets the heavier one is best.
	f := recordedFrame{[][]float64{{0, 0}, {3, 4}}, []float64{1, 2}}
	if z := f.best(); !slices.Equal(z, f.r[1]) || f.cost(z) != 5 {
		t.Fatal(z, f.cost(z))
	}
	// The corners of a square are best met in its middle.
	f = recordedFrame{[][]float64{{0, 0}, {2, 0}, {0, 2}, {2, 2}}, []float64{1, 1, 1, 1}}
	if z := f.best(); math.Hypot(z[0]-1, z[1]-1) > 1e-9 {
		t.Fatal(z)
	}
	// No point near the best one of uneven targets does better.
	f = recordedFrame{[][]float64{{0, 0}, {4, 1}, {1, 3}}, []float64{1, 1.2, .9}}
	z := f.best()
	for i := range 16 {
		a := math.Pi / 8 * float64(i)
		if f.cost([]float64{z[0] + .01*math.Cos(a), z[1] + .01*math.Sin(a)}) < f.cost(z) {
			t.Fatal(z)
		}
	}
}

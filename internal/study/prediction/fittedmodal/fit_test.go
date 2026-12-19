package fittedmodal

import (
	"math"
	"math/cmplx"
	"testing"

	"github.com/cwbudde/algo-piano/internal/lab/fit/modal"
)

func TestInterpolatedDelay(t *testing.T) {
	// Adjacent strikes differ by six samples of delay. A 4 kHz partial
	// would vanish in a direct crossfade. Expect unit magnitude at midpoint.
	v := []int{20, 60, 120}
	p := modal.Pole{Hz: 4000, Rate: 1, X: []float64{-1, 1, -1}, Y: make([]float64, 3)}
	low := modal.Pole{Hz: 440, Rate: 1}
	for _, lag := range []float64{-6, 0, 6} {
		z := cmplx.Rect(1, -2*math.Pi*440*lag/rate)
		low.X = append(low.X, real(z))
		low.Y = append(low.Y, imag(z))
	}
	for target, lag := range map[int]float64{1: -6, 20: -6, 40: -3, 60: 0, 90: 3, 120: 6, 127: 6} {
		got := predict(69, v, []modal.Pole{low, p}, target)
		for i := 1000; i < 2000; i++ {
			phase := 2 * math.Pi * (float64(i) - lag) / rate
			want := (math.Cos(440*phase) + math.Cos(4000*phase)) * math.Exp(-float64(i)/rate)
			if math.Abs(got[i]-want) > 1e-8 {
				t.Fatalf("v%d sample %d got %g want %g", target, i, got[i], want)
			}
		}
	}
}

func TestFit(t *testing.T) {
	train := make([][]float64, 3)
	for l := range train {
		x := make([]float64, 2*rate)
		for j := 1; j <= 16; j++ {
			for i := range x {
				sec := float64(i) / rate
				x[i] += float64(l+1) * math.Cos(2*math.Pi*440*float64(j)*sec) * math.Exp(-float64(j)*sec) / float64(j)
			}
		}
		train[l] = x
	}
	if _, err := Fit(69, []int{20, 20, 120}, train, 40); err == nil {
		t.Fatal("accepted duplicate anchors")
	}
	got, err := Fit(69, []int{20, 60, 120}, train, 40)
	if err != nil {
		t.Fatal(err)
	}
	var power float64
	for _, s := range got {
		power += s * s
	}
	if len(got) != rate || !(power > 0 && power < 10*rate) {
		t.Fatalf("length %d power %g", len(got), power)
	}
}

package radiation

import (
	"math"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func direct(s Strike, w []float64) [][]float64 {
	y := slices.Clone(s.Base)
	for j, row := range s.Modes {
		for i, v := range row {
			y[i] += w[j] * v
		}
	}
	return globalfit.FrameSpectra(kit.Scaled(y, 1/kit.RMS(y[:9600])))
}

func example(shift float64) Strike {
	wave := func(f, phase float64) []float64 {
		x := make([]float64, 48000)
		for i := range x {
			t := float64(i) / 48000
			x[i] = math.Exp(-t*(3+phase)) * math.Sin(2*math.Pi*f*t+phase+shift)
		}
		return x
	}
	s := Strike{Base: wave(440, 0), Modes: [][]float64{wave(442, .4), wave(613, .8)}}
	s.Mono = direct(s, []float64{.6, .4})
	s.Power = direct(s, []float64{.59, .41})
	return s
}

func loss(strikes []Strike, w []float64, penalty float64) float64 {
	var total float64
	for _, s := range strikes {
		y := direct(s, w)
		for i, a := range y {
			for _, r := range [][]float64{s.Mono[i], s.Power[i]} {
				total += kit.Norm(kit.Sub(a, r)) / max(1, kit.Norm(r))
			}
		}
	}
	return total/float64(2*len(strikes)*len(strikes[0].Mono)) + penalty*kit.Energy(w)
}

func TestGradient(t *testing.T) {
	strikes := []Strike{example(0), example(.5)}
	// Include a quiet reference frame where the denominator is clipped.
	clear(strikes[0].Mono[3])
	const penalty = .013
	w := []float64{.3, -.25}
	g := make([]float64, len(w))
	got := prepare(strikes, len(w)).evaluate(w, g, penalty)
	if want := loss(strikes, w, penalty); !(math.Abs(got-want) < 1e-10) {
		t.Fatalf("objective %.15g, want %.15g", got, want)
	}
	for j, v := range w {
		const h = 1e-6
		w[j] = v + h
		a := loss(strikes, w, penalty)
		w[j] = v - h
		b := loss(strikes, w, penalty)
		w[j] = v
		if want := (a - b) / (2 * h); !(math.Abs(g[j]-want) < 2e-6) {
			t.Fatalf("gradient %d: %.15g, want %.15g", j, g[j], want)
		}
	}
}

func TestFit(t *testing.T) {
	strikes := []Strike{example(.2), example(.7)}
	initial := []float64{.1, .01}
	const penalty = .0001
	w := Fit(strikes, initial, .5, penalty, 24)
	if !slices.Equal(initial, []float64{.1, .01}) || !slices.Equal(w, Fit(strikes, initial, .5, penalty, 24)) || kit.Peak(w) > .5 {
		t.Fatal("mutation, non-determinism or invalid projection", w)
	}
	if before, after := loss(strikes, initial, penalty), loss(strikes, w, penalty); !(after < .6*before) {
		t.Fatalf("weak fit %v: %.6g -> %.6g", w, before, after)
	}
	if got := Fit(strikes, initial, 2, penalty, 0); !slices.Equal(initial, got) {
		t.Fatal("zero budget changed initial", got)
	}
	start := []float64{.6, .4}
	strikes[0].Power = strikes[0].Mono
	strikes[1].Power = strikes[1].Mono
	if got := Fit(strikes, start, 2, 0, 8); !slices.Equal(start, got) {
		t.Fatal("failed to retain exact fit", got)
	}
}

func TestSpatialGradient(t *testing.T) {
	strikes := []Strike{example(.2), example(.7)}
	shapes := []Shape{{.3, .7, 0, 0}, {0, 0, .8, .2}}
	p := prepare(strikes, 2)
	w := []float64{.1, .2, -.25, .13, .31, .4, -.14, .6}
	g := make([]float64, len(w))
	objective := func() float64 { return p.spatial(shapes, w, make([]float64, len(w)), .001) }
	p.spatial(shapes, w, g, .001)
	for i, v := range w {
		const h = 1e-6
		w[i] = v + h
		a := objective()
		w[i] = v - h
		b := objective()
		w[i] = v
		if math.Abs(g[i]-(a-b)/(2*h)) > 2e-6 {
			t.Fatal("wrong shape gradient", i)
		}
	}
	same := FitSpatial([]Shape{{.5, .5, 0, 0}, {.5, .5, 0, 0}}, func(i int) Strike { return strikes[i] }, 2, .5, .001, 8)
	if !slices.Equal(same[0], same[1]) || kit.Peak(same[0]) > .5 || loss(strikes, same[0], 0) >= loss(strikes, []float64{0, 0}, 0) {
		t.Fatal("inconsistent response", same)
	}
}

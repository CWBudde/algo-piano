package main

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestMicSplit(t *testing.T) {
	var all []micTraining
	for _, k := range traceKeys("mic-fir") {
		for _, v := range grandGrid {
			all = append(all, micTraining{key: k, velocity: v})
		}
	}
	for _, v := range grandGrid {
		for _, k := range []int{0, 91} {
			got := micSplit(all, v, k)
			if len(got) != 14 && k == 0 || len(got) != 12 && k == 91 {
				t.Fatalf("bad fold size %d", len(got))
			}
			for _, e := range got {
				if e.key == k || e.velocity == v {
					t.Fatal("data leaked into microphone fit")
				}
			}
		}
	}
}

func TestMicFilterDelay(t *testing.T) {
	x := make([]float64, frames+micDelay)
	x[0], x[frames-1], x[frames+micDelay-1] = 1, 2, 3
	h := micIdentity(960)
	h[1][0] = .5
	h[1][959] = .25
	y := h.filter(x)
	for i, a := range y[0] {
		want := x[i] + .5*x[i+micDelay]
		if i == 959-micDelay {
			want += .25
		}
		if math.Abs(a-x[i]) > 1e-10 || math.Abs(y[1][i]-want) > 1e-10 {
			t.Fatalf("sample %d got %g %g, want %g %g", i, a, y[1][i], x[i], want)
		}
	}
}

func TestMicRelativePhase(t *testing.T) {
	a := micSpectrum{{1}, {1}}
	if micError(a, micSpectrum{{1i}, {1i}}) != 0 || micError(a, micSpectrum{{1i}, {-1i}}) < 1.4 {
		t.Fatal("relative phase not distinguished from absolute phase")
	}
}

func TestMicTransfer(t *testing.T) {
	// Broadband training and independent test excitation, one unknown
	// gain per recording and a delayed, quieter right microphone.
	rng := rand.New(rand.NewPCG(17, 9))
	noise := func() []float64 {
		x := make([]float64, frames+micDelay)
		for i := range x {
			x[i] = rng.NormFloat64()
		}
		return x
	}
	ref := func(x []float64, gain float64) micSpectrum {
		r := make([]float64, frames)
		copy(r[7:], x)
		return micFrames(micPair{kit.Scaled(x, gain), kit.Scaled(r, gain*.8)})
	}
	x, y := noise(), noise()
	dry := micFrames(micPair{y, y})
	before := micError(dry, ref(y, 1))
	if micError(ref(x, 1), ref(x, .001)) > 1e-6 {
		t.Fatal("sensitive to recording gain")
	}
	for _, ms := range []int{2, 5, 10, 20} {
		h, proxy := fitMicPair([]micTraining{micExample(85, 32, x, ref(x, .01))}, ms)
		after := micError(micFrames(h.filter(y)), ref(y, 1))
		if !(after < before*.5 && proxy < before*.5) {
			t.Errorf("%d ms: dry %g wet %g proxy %g", ms, before, after, proxy)
		}
	}
	h, cost := fitMicPair([]micTraining{micExample(85, 32, y, dry)}, 5)
	if cost > 1e-6 || kit.Norm(kit.Sub(h[1], micIdentity(240)[1])) > 1e-9 {
		t.Errorf("identity fit changed the signal, cost %g", cost)
	}
}

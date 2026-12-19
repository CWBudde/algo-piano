package physical

import (
	"math"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestDownsample(t *testing.T) {
	for _, hz := range []float64{0, 11000, 26000, 35000, 60000} {
		raw := make([]float64, 1024*oversample+len(lowpass)/2)
		for i := range raw {
			raw[i] = math.Cos(2 * math.Pi * hz * float64(i) / fastRate)
		}
		for i, y := range downsample(raw, 1024) {
			if i < 32 {
				continue
			}
			want := 0.
			if hz < 12000 {
				want = math.Cos(2 * math.Pi * hz * float64(i) / rate)
			}
			if math.Abs(y-want) > .0005 {
				t.Fatalf("at %g Hz sample %d got %g want %g", hz, i, y, want)
			}
		}
	}
}

func TestStressMemory(t *testing.T) {
	var h feltHistory
	if h.stress(1) != 1 {
		t.Fatal("missing initial stress")
	}
	for range fastRate / 50 {
		h.stress(1)
	}
	if math.Abs(h.stress(1)) > 1e-8 || h.stress(.5) >= 0 {
		t.Fatal("failed relaxation or unloading")
	}
	response := func(hz float64) float64 {
		var m feltHistory
		var sum float64
		for i := range fastRate / 10 {
			y := m.stress(1 + .5*math.Sin(2*math.Pi*hz*float64(i)/fastRate))
			if i >= fastRate/20 {
				sum += y * y
			}
		}
		return sum
	}
	if response(100) >= response(1000) || response(1000) >= response(5000) {
		t.Fatal("expected higher dynamic stiffness at higher frequencies")
	}
}

func TestFastStrike(t *testing.T) {
	for _, wave := range []bool{false, true} {
		k := fittedKey{selected: selected{group: group{s: stringFit{hz: 440, loss: 2, slope: .02, stiffness: 4e9, position: .115}, count: 2, cents: .85, damping: lossShape{lag: 8, weight: -.5}}, strength: .25}}
		e := k.excitation()
		e.relax = 1
		e.width = .024
		x := k.strike(127, rate, wave, e)
		if !kit.Finite(x) || kit.RMS(x[:9600]) < 1e-10 || kit.RMS(x[rate-9600:]) >= kit.RMS(x[:9600]) {
			t.Fatalf("invalid strike wave=%v", wave)
		}
		if !slices.Equal(x[:9600], k.strike(127, 9600, wave, e)) {
			t.Fatal("truncated attack differs")
		}
		peak, best := 0., 0.
		for f := 434.; f <= 446; f += .25 {
			if v := component(x, f); v > peak {
				peak, best = v, f
			}
		}
		if math.Abs(best-440) > 1 {
			t.Fatalf("pitch drift wave=%v at %g", wave, best)
		}
	}
}

func TestExcitationRejectsHeldVelocity(t *testing.T) {
	if _, err := ExcitationStudy([]TrainingKey{{Key: 60, Vel: []int{32, 56, 80}}}, 80); err == nil {
		t.Fatal("target in training")
	}
}

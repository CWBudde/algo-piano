package main

import (
	"math"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestBridgeReadout(t *testing.T) {
	k := calibration{Key: 60, Held: 32, Count: 2, Cents: 1, Hz: 260, B: .001, Stiffness: 4e9, Position: .11, Low: 55, High: 6000, Decay: 1, Base: 1}
	for _, wave := range []bool{false, true} {
		if !slices.Equal((bridgeBody{}).render(k, 32, wave), k.Render(32, wave)) {
			t.Fatal("bypass")
		}
		_, f, _ := k.Reaction(32, wave)
		if !slices.Equal((bridgeBody{Reaction: true}).render(k, 32, wave), k.Radiate(f)) {
			t.Fatal("wrong force")
		}
		b := bridgeBody{Reaction: true, Poles: []bridgePole{{400, .21, false}, {300, .15, true}}, Gains: []float64{-.25, .35}}
		a := b.render(k, 32, wave)
		s := b.strike(k, 32, wave)
		for j, m := range s.Modes {
			for i, x := range m {
				s.Base[i] += x * b.Gains[j]
			}
		}
		if !kit.Finite(a) || kit.Norm(kit.Sub(a, s.Base)) > 1e-10*kit.Norm(a) {
			t.Fatal("fitted observation differs from playback")
		}
	}
}
func TestBridgeTiming(t *testing.T) {
	pulse := make([]float64, frames)
	pulse[0], pulse[9599] = 1, 2
	if reactionPeak(pulse) != .8 || reactionDelay(pulse, 384)[384] != 1 {
		t.Fatal("peak or time offset")
	}
	for _, n := range []int{15, 24, 36} {
		p := bridgeBank(n, .16, 0, true)
		for _, m := range p {
			if m.Hz < 60 || m.Hz >= 12000 || m.T60 <= 0 || math.IsNaN(m.Hz) {
				t.Fatal(m)
			}
		}
	}
}

func TestBridgeConvolution(t *testing.T) {
	k := calibration{Key: 60, Held: 32, Count: 2, Cents: 1, Hz: 260, B: .001, Stiffness: 4e9, Position: .11, Low: 55, High: 6000, Decay: 1, Base: 1}
	for _, action := range []bool{false, true} {
		b := bridgeBody{Reaction: true, Poles: bridgeBank(24, .18, .5, action)}
		for i := range b.Poles {
			b.Gains = append(b.Gains, math.Sin(float64(i)))
		}
		filter := b.filter(k)
		for _, wave := range []bool{false, true} {
			direct := b.render(k, 80, wave)
			fast := filter.render(k, 80, wave)
			if !(kit.Norm(kit.Sub(direct, fast)) < 1e-10*kit.Norm(direct)) {
				t.Fatal("convolution mismatch")
			}
		}
	}
}

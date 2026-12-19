package main

import (
	"math"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestDecayProbeStereo(t *testing.T) {
	x := make([]float64, 2*frames)
	for i := range x {
		x[i] = math.Sin(2 * math.Pi * 1325 * float64(i) / frames)
	}
	mono := decaySpectra(x)
	stereo := channelSpectra(x, kit.Scaled(x, -1))
	if len(mono) != 45 || len(stereo) != 45 {
		t.Fatal("wrong trace duration")
	}
	if e, _, _ := distance(mono, stereo); !(e < 1e-10) {
		t.Fatal("channel cancellation", e)
	}
	for _, y := range mono {
		if !(decayBand(y, 1325) > .99*kit.Norm(y) && decayBand(y, 2650) < .001*kit.Norm(y)) {
			t.Fatal("partial selection")
		}
	}
}

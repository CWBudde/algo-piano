package main

import (
	"math"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

func TestWireProjection(t *testing.T) {
	x := wireBand{{1i, 0, 0, 0}, {0, 1 - 1i, 0, 0}, {1, 2, 1, 0}}
	y := [3][]complex128{{2i, 3i, 4, 0}, {0, 0, 0, 1i}, {3, 0, 0, 4i}}
	got := wireProjection(x, y)
	for i, want := range []float64{0, 1, .8} {
		if !(math.Abs(got[i]-want) < 1e-10) {
			t.Fatalf("channel %d got %g want %g", i, got[i], want)
		}
	}
}

func TestJointG6MicrophoneHoldout(t *testing.T) {
	var trace physical.EndpointTrace
	var refs [3]g6ProfileRef
	for i, hz := range []float64{1575, 1578, 1580} {
		x := make([]float64, frames)
		for j := range x {
			x[j] = math.Cos(2 * math.Pi * hz * float64(j) / frames)
		}
		trace.Out[i] = x
	}
	for l, hz := range []float64{1575, 1579, 1586} {
		x := make([]float64, frames)
		for j := range x {
			x[j] = math.Cos(2 * math.Pi * hz * float64(j) / frames)
		}
		z := baseband(x, kit.PitchHz(91))
		refs[l].channels = [3][]complex128{z, z, z}
	}
	var expected [3]float64
	for l := range refs {
		expected[l] = trainingMicLoss([3]g6ProfileRef{refs[l], refs[l], refs[l]}, 2)(0, &trace)
	}
	if expected[0] > 1e-6 || expected[1] < .1 || expected[2] < .9 || math.Abs(expected[1]-expected[2]) < 1e-6 {
		t.Fatal("indistinct references", expected)
	}
	for held := range refs {
		training := refs
		training[held] = g6ProfileRef{} // any access to a held track would fail
		fn := trainingMicLoss(training, held)
		i := 0
		for l := range refs {
			if l == held {
				continue
			}
			if got := fn(i, &trace); math.Abs(got-expected[l]) > 1e-10 {
				t.Fatal("fold ordering", held, l, got)
			}
			i++
		}
	}
}

func TestG6RadiationSwell(t *testing.T) {
	// Match the narrow audit to the full normalized envelope measurement
	// including two nearby tones, an upper partial and a changing level.
	x := make([]float64, frames)
	for i := range x {
		sec := float64(i) / frames
		x[i] = math.Exp(-4*sec) * (math.Cos(2*math.Pi*1575.5*sec) +
			.95*math.Sin(2*math.Pi*1579*sec) + .2*math.Cos(2*math.Pi*3160*sec))
	}
	for _, hz := range []float64{1579.34, 1579.80} {
		want := g6Swell(fundamentalDB(decaySpectra(x), hz))
		if got := radiationSwell(x, hz); !(math.Abs(got-want) < 1e-10) || math.Abs(want) < 1 {
			t.Fatal(hz, got, want)
		}
	}
}

package struck

import (
	"math"
	"testing"
)

func TestForkDiscovery(t *testing.T) {
	var frames []forkFrame
	for i, hz := range []float64{291, 292, 293, 315} {
		frames = append(frames, forkFrame{Rank: i + 1, LengthMS: 200, F0: 44, Lines: []forkLine{{288, -50, 0}, {hz, -25, 0}}})
	}
	if _, ok := forkDiscover(frames[:2], 6, 8); ok {
		t.Fatal("insufficient support")
	}
	p, ok := forkDiscover(frames, 6, 8)
	if !ok || p.Hz != 292 || p.Support != 3 || p.MedianDB != -25 {
		t.Fatal(p)
	}
}

func TestForkMixing(t *testing.T) {
	var frames []forkFrame
	for i := range 5 {
		phase := float64(i)
		frames = append(frames, forkFrame{Rank: i + 15, LengthMS: 200, F0: 44, Lines: []forkLine{
			{44, -8, phase}, {292, -12, .2}, {336, -22, .5 + phase}, {308, -12, .2},
		}})
	}
	s := forkSideband(frames, 292, 1)
	if s.Matches != 5 || math.Abs(s.PhaseLock-1) > 1e-8 {
		t.Fatal(s)
	}
	s = forkSideband(frames, 308, 1)
	if s.Eligible != 0 || s.HarmonicOverlap != 5 {
		t.Fatal(s)
	}
	c := forkMiddle(frames[0])
	if c.Peaks != 2 || c.HarmonicPeaks != 1 || math.Abs(c.HarmonicPeakPowerFraction-10./11) > 1e-8 {
		t.Fatal(c)
	}
}

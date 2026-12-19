package physical

import (
	"math"
	"testing"
)

func TestFootprintReciprocity(t *testing.T) {
	for _, span := range []float64{.1, 1, 1.5, 4, 8.5, 41.25} {
		f := strikeFootprint(span, 90, 90)
		var total, variance float64
		for i, w := range f.weights {
			if w < 0 || w != f.weights[len(f.weights)-1-i] {
				t.Fatal(span, i, w)
			}
			total += w
			d := float64(i - len(f.weights)/2)
			variance += d * d * w
		}
		if math.Abs(total-1) > 1e-13 || math.Abs(variance-span*span/12) > 1e-11 {
			t.Fatal(span, total, variance)
		}
		// The outgoing force impulse and the observation of a wave
		// passing through the footprint have the same impulse response.
		probe := strikeFootprint(span, 90, 90)
		for i, w := range f.weights {
			pulse := 0.
			if i == 0 {
				pulse = 1
			}
			r, l, _ := f.scatter(0, 0, pulse)
			_, _, v := probe.scatter(pulse, 0, 0)
			if r != w || l != w || v != w {
				t.Fatal(span, i, w, r, l, v)
			}
		}
	}
	for _, f := range []footprint{strikeFootprint(0, 90, 90), strikeFootprint(5, 2, 90)} {
		r, l, v := f.scatter(2, 3, 7)
		if r != 9 || l != 10 || v != 12 || f.stored() != 0 {
			t.Fatal(r, l, v)
		}
	}
}

func TestFootprintRoundTrip(t *testing.T) {
	// At an integer pitch period with dispersion disabled, the first
	// reflection from the near end must stay centered at 120 samples.
	s := stringFit{hz: 80, position: .2}
	for _, width := range []float64{0, .008, .024} {
		p := s.guidePort(.01, width, lossShape{}, rate)
		var sum, centroid float64
		for i := range 180 {
			f := 0.
			if i == 0 {
				f = 1
			}
			free, _ := p.velocity()
			p.advance(f)
			p.reflect(0)
			if i >= 60 {
				sum += free
				centroid += float64(i) * free
			}
		}
		if !(sum < 0 && math.Abs(centroid/sum-120) < 1e-10) {
			t.Fatal(width, sum, centroid)
		}
	}
}

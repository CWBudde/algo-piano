package hybrid

import (
	"math"
	"math/cmplx"
	"testing"

	"gonum.org/v1/gonum/dsp/fourier"
)

// Compare the folded feedback with direct overlap-add. Neither the host
// chunks nor the internal 64-sample quantum divide these delays.
func TestFeedback(t *testing.T) {
	for _, d := range []int{11, 109, 1750} {
		l := layer{delay: d}
		p := Pole{Rate / float64(d) * 1.03, 1.3, .7, -.2}
		q := Pole{372.1, 2.1, .12, .43}
		l.prepare([]Pole{p, q}, 1)
		var s stream
		s.start(&l, 1)
		const n = 12000
		var want, got [n]float64
		z := complex(p.X, p.Y)
		for start := -d; start < n; start += d {
			for i := 0; i < 2*d; i++ {
				if j := start + i; j >= 0 && j < n {
					window := .5 - .5*math.Cos(math.Pi*float64(i)/float64(d))
					want[j] += window * real(z*cmplx.Rect(1, 2*math.Pi*float64(i-d)/float64(d)))
				}
			}
			z *= cmplx.Exp(complex(-p.Loss, 2*math.Pi*p.Hz) * complex(float64(d)/Rate, 0))
		}
		for i := 0; i < n; i += 37 {
			s.add(got[i:min(i+37, n)])
		}
		for i, v := range got {
			want[i] += real(complex(q.X, q.Y) * cmplx.Exp(complex(-q.Loss, 2*math.Pi*q.Hz)*complex(float64(i)/Rate, 0)))
			if !(math.Abs(v-want[i]) < 1e-6) {
				t.Fatalf("delay %d at %d: %g want %g", d, i, v, want[i])
			}
		}
	}
}

func TestAttackDecoding(t *testing.T) {
	if half(0x3c00) != 1 || half(0xc000) != -2 || half(1) != 0x1p-24 || !math.IsNaN(half(0x7c00)) {
		t.Fatal("binary16")
	}
	phases := noisePhases()
	for i, v := range []float64{.50171196, .53933541, .1358742} {
		if cmplx.Abs(phases[i]-cmplx.Rect(1, 2*math.Pi*v)) > 1e-7 {
			t.Fatalf("phase %d", i)
		}
	}
}

// An inverted second partial must not disappear halfway between strikes.
// The delay is one exact period. Exercise both feedback and corrective
// oscillators with independently inverted phases.
func TestPhaseInterpolation(t *testing.T) {
	const f0 = 250
	var k Key
	var signal [2][]float64
	for i, sign := range []float64{1, -1} {
		l := &k.layers[i]
		l.delay = Rate / f0
		l.prepare([]Pole{{f0, 1, 1, 0}, {2 * f0, 1, .4 * sign, 0}, {4 * f0, 1, .2 * sign, 0}}, 2)
		l.scale = 1
		signal[i] = make([]float64, probeSamples)
		var s stream
		s.start(l, 1)
		for n := 0; n < probeSamples; n += quantum {
			s.add(signal[i][n : n+quantum])
		}
	}
	k.blends[0].prepare(fourier.NewFFT(phaseFFT), f0, &k.layers[0], &k.layers[1], signal[0], signal[1])
	for velocity := 33; velocity < 80; velocity++ {
		var v Voice
		v.Start(&k, velocity, Rate, 1)
		var partials [2][3]complex128
		for i := range Rate / 5 {
			x := float64(v.Sample()) * math.Exp(float64(i)/Rate)
			if i >= 4608 && i < 6528 {
				continue
			}
			window := 0
			if i >= 6528 {
				window = 1
			}
			for h, m := range []int{1, 2, 4} {
				partials[window][h] += cmplx.Rect(x, -2*math.Pi*f0*float64(i*m)/Rate)
			}
		}
		for w, p := range partials {
			for h, want := range []float64{1, .4, .2} {
				got := cmplx.Abs(p[h]) / cmplx.Abs(p[0])
				if !(math.Abs(got/want-1) < .06) {
					t.Fatalf("velocity %d window %d: ratio %g, want %g", velocity, w, got, want)
				}
			}
		}
	}
}

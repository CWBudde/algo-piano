package physical

import (
	"math"
	"slices"
	"testing"
)

func TestFeedbackGuideVelocity(t *testing.T) {
	s := stringFit{hz: 440, position: .12, loss: 2, b: .0002}
	for _, fs := range []float64{rate, fastRate} {
		for _, w := range []float64{0, .024} {
			p := s.guidePort(.004, w, lossShape{}, fs)
			var previous float64
			for i := range 1600 {
				v, mob := p.velocity()
				force := 7 * math.Exp(-float64(i)/80)
				x, _ := p.advance(force)
				p.reflect(0)
				if !(math.Abs((x-previous)*fs-(v+mob*force)) < 1e-10) {
					t.Fatal(fs, w, i)
				}
				previous = x
			}
		}
	}
}

func TestFeedbackModalVelocity(t *testing.T) {
	// One mode below cutoff. Under constant load, the exact step
	// response from rest is q(t)=2*shape²*F*(1-cos(wt))/(m*w²).
	const mass, force = .004, 3.
	s := stringFit{hz: 12000, position: .25}
	p := s.modalPort(mass, 0, lossShape{}, fastRate)
	w := 2 * math.Pi * s.hz
	position := func(i int) float64 {
		return 2 * math.Pow(math.Sin(math.Pi*s.position), 2) * force * (1 - math.Cos(w*float64(i)/fastRate)) / (mass * w * w)
	}
	for i := range 50 {
		free, mob := p.velocity()
		want := (position(i+1) - position(i)) * fastRate
		x, _ := p.advance(force)
		if !(mob > 0 && math.Abs(free+mob*force-want) < 1e-13 && math.Abs(x-position(i+1)) < 1e-17 && p.reflect(0) == 0) {
			t.Fatal(i, free, mob, want, x)
		}
	}
}

func TestFeedbackImplicitForce(t *testing.T) {
	const k = 4e9
	for _, law := range felts() {
		for _, d := range []float64{-.001, 0, .0001, .001} {
			for _, speed := range []float64{-4, 0, 4} {
				for _, mob := range []float64{0, .1, 1} {
					f := law.contactForce(k, d, speed, mob, 1.35)
					check := 1.35 * law.forceAtSpeed(k, d, speed-mob*f)
					if !(f >= 0 && math.Abs(f-check) < 1e-8*max(1, f)) || (d <= 0 && f != 0) {
						t.Fatal(law, d, speed, mob, f, check)
					}
				}
			}
		}
	}
}

func checkContactSamples(t *testing.T, a, b []float64, label string) {
	t.Helper()
	var peak, err float64
	for i, v := range a {
		peak = max(peak, math.Abs(v))
		err = max(err, math.Abs(v-b[i]))
	}
	t.Log(label, err/peak)
	if !(peak > 0 && err < 1e-11*peak) {
		t.Fatal(label, err/peak)
	}
}

func TestFeedbackControls(t *testing.T) {
	k := fittedKey{selected: selected{group: group{s: stringFit{1579, .004, 1, .04, 4e9, .115}, count: 3, cents: 1.65, law: felt{loss: .25}}, strength: 2}, hammer: 3}
	for _, wave := range []bool{false, true} {
		m := k.mechanics()
		native := m.feedbackStrike(80, wave, contactCase{name: "native"})
		ref := m.coupled(80, rate, wave, m.strength, m.hammer)
		if !slices.Equal(native.Signal, ref) {
			t.Fatal("native mismatch", wave)
		}
		fast := m.feedbackStrike(80, wave, contactCase{fast: true, difference: true})
		checkContactSamples(t, fast.Signal, k.strike(80, rate, wave, k.excitation()), "4x")
		m.hammer.steps = 1
		m.wires.gap = [3]float64{.00016, .00016, 0}
		a := m.feedbackStrike(32, wave, contactCase{name: "native"})
		ref = m.coupled(32, rate, wave, m.strength, m.hammer)
		checkContactSamples(t, a.Signal, ref, "one-step with gaps")
		m.law.loss = 0
		a = m.feedbackStrike(32, wave, contactCase{})
		b := m.feedbackStrike(32, wave, contactCase{relative: true})
		if !slices.Equal(a.Signal, b.Signal) || a.Exit >= 0 || a.LastMS >= 100 {
			t.Fatal("zero loss or separation", wave, a.Exit, a.LastMS)
		}
	}
}

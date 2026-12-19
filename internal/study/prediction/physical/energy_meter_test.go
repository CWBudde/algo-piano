package physical

import (
	"math"
	"testing"
)

// A known impulse into a single initially stationary coordinate has a
// closed-form energy. With no damping, propagation and reflection must
// preserve it even through fractional delays and dispersion.
func TestEnergyImpulse(t *testing.T) {
	const hz, force = 12000., 10.
	g := group{s: stringFit{hz: hz, position: .25}}
	mass := .012 * math.Pow(260/hz, .65)
	for _, wave := range []bool{false, true} {
		var meter energyMeter
		b := g.meteredPorts(wave, 0, 0, fastRate, &meter.wires)
		var p EnergyProbe
		meter.begin(b, &p, 0, 1)
		// One mode, sin²(pi/4). A rectangular pulse lasting one
		// sample drives the oscillator with the corresponding sinc.
		angle := math.Pi * hz / fastRate
		want := math.Pow(force/fastRate*math.Sin(angle)/angle, 2) * .5 / mass
		if wave {
			want = force * force / (4 * mass * hz * fastRate)
		}
		var wire [3]float64
		for i := range 1600 {
			f := [3]float64{}
			if i == 0 {
				f[0] = force
			}
			meter.step(b, f, f, &wire, 0, fastRate)
			if !(math.Abs(meter.stored(b)-want) < 1e-11*want && math.Abs(meter.work-want) < 1e-11*want) {
				t.Fatal(i, wave, want, meter.stored(b), meter.work)
			}
		}
	}
}

// Exercise signed three-tap losses, fractional lengths, unequal
// impedances and bridge memory. Check closure even inside the transient.
func TestEnergyPassivePropagation(t *testing.T) {
	for _, wave := range []bool{false, true} {
		for _, fs := range []float64{rate, 2 * rate, fastRate} {
			for _, weight := range []float64{-2, 2} {
				g := group{s: stringFit{261.3, .0002, 2, .05, 4e9, .117}, damping: lossShape{lag: 9, weight: weight}, count: 3, cents: 3}
				var e energyMeter
				b := g.meteredPorts(wave, 2, .024, fs, &e.wires)
				var wire [3]float64
				for i := range 820 {
					b.step([3]float64{math.Sin(float64(i) * .12), 0, 1}, &wire)
				}
				var p EnergyProbe
				e.begin(b, &p, 0, 1)
				for i := range 2900 {
					f := [3]float64{}
					if i < 400 {
						f[1] = 5 * math.Sin(float64(i)*.04)
					}
					e.step(b, f, f, &wire, 0, fs)
					if i%13 != 0 {
						continue
					}
					err := e.stored(b) - p.Start - e.work + e.bridgeLoss
					for j := range b.count {
						err += e.wires[j].loss - e.wires[j].mismatch
					}
					if !(math.Abs(err) < 1e-12 && e.bridgeLoss >= 0) {
						t.Fatal(wave, fs, weight, i, err)
					}
				}
				if e.bridgeLoss <= 0 || e.wires[0].loss <= 0 {
					t.Fatal("missing passive loss")
				}
			}
		}
	}
}

func TestEnergyRepeat(t *testing.T) {
	m := keyMechanics{group: group{s: stringFit{260, .0003, 1, .04, 4e9, .115}, count: 3, cents: 1.65, law: felt{loss: .25}}, strength: 2, hammer: hammers3()[4]}
	for _, wave := range []bool{false, true} {
		_, ref := m.repeat(board3{}, wave, 127, 32, rate/8)
		for _, factor := range []int{1, 2, 4} {
			var p EnergyProbe
			event := m.repeatAt(wave, 127, 32, rate/8, factor, nil, &p)
			if factor == 1 && event != ref {
				t.Fatal("meter perturbed trajectory", event, ref)
			}
			if !(p.Start > 0 && p.In > 0 && p.Out > 0 && p.Felt > 0 && p.Smooth == 0 && math.Abs(p.Elastic) < 1e-11) {
				t.Fatal(wave, factor, p)
			}
			var solo EnergyProbe
			m.repeatAt(wave, 0, 32, approach, factor, nil, &solo)
			if solo.Start != 0 || solo.Work <= 0 || solo.Out+solo.End >= solo.In {
				t.Fatal("silent lead-in", solo)
			}
		}
	}
}

func TestEnergyTimingGrid(t *testing.T) {
	seen := map[int]bool{}
	const hz = 1325.76533
	repeatTimings(hz, func(ms, phase, delay int) {
		if seen[delay] || math.Abs(float64(delay-ms*48)-float64(phase)*3000/hz) > .5 {
			t.Fatal(ms, phase, delay)
		}
		seen[delay] = true
	})
	if len(seen) != 48 {
		t.Fatal(len(seen))
	}
}

// On E1 the hammer can meet the returning wire more than 20 ms after
// nominal impact. The energy audit must include the same impulses as
// the full repeated-strike simulation, including the late contact.
func TestEnergyBassRecontact(t *testing.T) {
	m := keyMechanics{
		group: group{
			s:     stringFit{40.8833935210635, .00014125375446227546, .5038577848494792, .4051693840609991, 1e9, .1525},
			count: 1, law: felt{loss: .5}, damping: lossShape{lag: 59, weight: -.125},
		},
		strength: .25,
	}
	const delay = 7027
	for _, factor := range []int{1, 2, 4} {
		want := m.repeatAt(false, 80, 32, delay, factor, nil, nil)
		var p EnergyProbe
		got := m.repeatAt(false, 80, 32, delay, factor, nil, &p)
		if got != want || got.last <= (delay+2*approach)*factor || got.episodes < 2 {
			t.Fatalf("factor %d: audit %+v, full %+v", factor, got, want)
		}
		if !(p.Out-p.In+p.Work < 1e-10 && p.Out-p.In+p.End-p.Start < 1e-10) {
			t.Fatalf("factor %d: energy gain %+v", factor, p)
		}
	}
}

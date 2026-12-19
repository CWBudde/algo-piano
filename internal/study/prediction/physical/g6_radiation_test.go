package physical

import (
	"math"
	"slices"
	"testing"
)

func TestG6RadiationGrid(t *testing.T) {
	var counts [2]int
	best := fitG6Radiation(func(p polarization) func(g6Mix) float64 {
		return func(m g6Mix) float64 {
			i := 0
			if m.resonant {
				i = 1
			}
			counts[i]++
			if p.exchange == 0 && m.side != 0 {
				t.Fatal("unexcited side")
			}
			return math.Abs(p.exchange-2) + math.Abs(p.cents+4) + math.Abs(p.lossScale-.35) +
				math.Abs(m.side+.5) + math.Abs(m.rock-float64(2*i-1))
		}
	})
	if counts != [2]int{755, 755} || len(best) != 5 {
		t.Fatal(counts, best)
	}
	if best["combined"].cost != 0 || best["flat"].cost != 0 ||
		best["axis"].cost != 1 || best["rock"].axis.exchange != 0 ||
		best["gaps"].mix != (g6Mix{}) || best["gaps"].axis != (polarization{}) {
		t.Fatal(best)
	}
}

func TestG6RadiationPaths(t *testing.T) {
	b := board3{low: 25, high: 1200, decay: 1.5, weights: [8]float64{1, 1, 1, 1, 1, 1, 1, 3}}
	m := keyMechanics{group: group{s: stringFit{1579, .004, 1, .04, 4e9, .115}, count: 3, cents: 1.65, law: felts()[0]}, hammer: hammers3()[0]}
	m.wires.participation = [3]float64{.5, 1, .75}
	for _, wave := range []bool{false, true} {
		for _, strength := range []float64{0, 4} {
			m.strength = strength
			m.axis = polarization{}
			ref := m.coupled(80, rate, wave, strength, m.hammer)
			d := m.g6Drives(b, 80, wave)
			if !slices.Equal(d.mix(g6Mix{side: 1, resonant: true}), b.apply(ref)) {
				t.Fatal("disabled polarization changed control", wave, strength)
			}
			// Even when the two-axis junction runs, zero exchange must
			// recover the original weighted bridge feedback exactly.
			m.axis = polarization{lossScale: 1}
			step := m.polarizedStep(m.ports(wave, strength, 0), wave, strength, 0)
			primary := m.ports(wave, strength, 0)
			var force, x, y [3]float64
			force[0] = 100
			for range 4096 {
				if step(force, &x) != primary.step(force, &y) || x != y {
					t.Fatal("load bypass", wave, strength)
				}
				force[0] = 0
			}

			m.axis = polarization{exchange: 6, cents: -4, lossScale: .35}
			d = m.g6Drives(b, 80, wave)
			load1, load2 := make([]float64, rate), make([]float64, rate)
			direct := b.apply(m.coupledTrace(80, rate, wave, strength, m.hammer, load1))
			if !slices.Equal(d.mean, direct) {
				t.Fatal("observer changed the strike")
			}
			m.axis.radiation = .5
			old := b.apply(m.coupledTrace(80, rate, wave, strength, m.hammer, load2))
			if !slices.Equal(load1, load2) {
				t.Fatal("radiation altered contact")
			}
			flat := d.mix(g6Mix{side: .5})
			var peak, err float64
			for i, v := range flat {
				peak = max(peak, math.Abs(v))
				err = max(err, math.Abs(old[i]-v))
			}
			if !(peak > 0 && err < 1e-10*peak) {
				t.Fatal("constant mix disagrees with previous readout", peak, err)
			}
			for i := range d.flat {
				if slices.Equal(d.flat[i], d.resonant[i]) || slices.Equal(d.resonant[i], make([]float64, rate)) {
					t.Fatal("missing resonant path", wave, strength, i)
				}
			}
		}
	}
}

func TestG6RadiationMode(t *testing.T) {
	b := board3{low: 25, high: 1200, decay: 1.5, weights: [8]float64{1, 1, 1, 1, 1, 1, 1, 3}}
	without := b
	without.weights[7] = 0
	mode := b
	clear(mode.weights[:7])
	x := make([]float64, rate)
	x[55] = 1
	full, rest, y := b.apply(x), without.apply(x), mode.radiate(x, make([]float64, rate))
	var peak, tail float64
	for i, v := range y {
		if i < 55 && v != 0 || !(math.Abs(full[i]-rest[i]-v) < 1e-13) {
			t.Fatal(i, v)
		}
		peak = max(peak, math.Abs(v))
		if i > rate/2 {
			tail = max(tail, math.Abs(v))
		}
	}
	if !(peak > 0 && tail < 1e-4*peak) {
		t.Fatal(peak, tail)
	}
}

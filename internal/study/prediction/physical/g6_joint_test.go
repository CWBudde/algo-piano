package physical

import (
	"math"
	"testing"
)

func TestJointG6Pool(t *testing.T) {
	base := keyMechanics{group: group{count: 3, cents: 1.5}, strength: 4}
	base.wires.participation = [3]float64{.5, 1, .9375}
	seen := map[wireFit]g6Cost{}
	gapCount := 0
	selected, n := searchG6Joint(base, func(m keyMechanics) g6Cost {
		if _, duplicate := seen[m.wires]; duplicate {
			t.Fatal("duplicate simulation")
		}
		if !validG6Tuning(m) {
			t.Fatal("invalid tuning")
		}
		copy := m
		copy.wires.shift = base.wires.shift
		copy.wires.gap = base.wires.gap
		if copy != base {
			t.Fatal("changed frozen parameter")
		}
		if m.wires.shift == base.wires.shift {
			gapCount++
		}
		gap := gapMicrons(m)
		if min(gap[0], gap[1], gap[2]) != 0 {
			t.Fatal("missing contact")
		}
		for _, x := range gap {
			if x != 0 && x != 30 && x != 80 && x != 160 {
				t.Fatal("gap outside grid")
			}
		}
		// Opposing minima. The sum is minimized between the two,
		// outside the old coarse tuning range.
		a, b := m.offset(0)+2, m.offset(0)+6
		common := math.Pow((gap[0]-80)/100, 2) + math.Pow(gap[1]/100, 2) + math.Pow(gap[2]/100, 2)
		cost := g6Cost{a*a + common, b*b + common}
		seen[m.wires] = cost
		return cost
	})
	if n != len(seen) || gapCount != 37 || len(selected) != 4 || selected[0].m != base {
		t.Fatal("missing controls or incomplete cache", n, gapCount)
	}
	for i, want := range []float64{-2, -4} {
		r := selected[2+i]
		if math.Abs(r.m.offset(0)-want) > 1e-8 || gapMicrons(r.m) != [3]float64{80, 0, 0} {
			t.Fatalf("incorrect joint solution %+v", r)
		}
		for _, c := range seen {
			if c.value(i == 1) < r.cost.value(i == 1) {
				t.Fatal("did not compare identical pool")
			}
		}
	}
}

func TestJointG6TuningBounds(t *testing.T) {
	for _, test := range []struct {
		offsets [3]float64
		valid   bool
	}{
		{[3]float64{-6, -5.75, 6}, true},
		{[3]float64{-6.01, 0, 1}, false},
		{[3]float64{-1, 0, 6.01}, false},
		{[3]float64{1, 0, 2}, false},
		{[3]float64{-2, .8, 1}, false},
	} {
		m := keyMechanics{group: group{count: 3, wires: wireFit{shift: test.offsets}}}
		if validG6Tuning(m) != test.valid {
			t.Fatal(test)
		}
	}
}

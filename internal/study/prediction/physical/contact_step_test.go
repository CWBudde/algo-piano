package physical

import (
	"math"
	"testing"
)

func TestContactWorkAtSeparation(t *testing.T) {
	const k = 4e9
	depths := []float64{-.00005, .00001, .0001, .00025, .00025, .000250000001, .0005, .0003, .00004, -.0001}
	for _, law := range felts() {
		var stored float64
		for i := 1; i < len(depths); i++ {
			a, b := depths[i-1], depths[i]
			c := compressionStep{law: law, start: a, k: k, fs: rate}
			force, elastic := c.force((b - a) * rate)
			stored += elastic * (b - a)
			if !(force >= 0 && elastic >= 0 && (force-elastic)*(b-a) >= 0) {
				t.Fatal(law, i, force, elastic)
			}
		}
		if math.Abs(stored) > 1e-14 {
			t.Fatal(law, stored)
		}
	}
}

func TestContactSolve(t *testing.T) {
	// Shared, detuned and partially separated wires with different
	// mobilities. Check both nonlinear solvers against the force law.
	for _, law := range felts() {
		for _, speed := range []float64{-3, -.25, 0, .1, 4} {
			c := contactSystem{n: 3, a: 1 / (2 * .008 * rate), free: [3]float64{speed, speed - .2, speed + .5}, y: [3]float64{0, .05, .3}}
			for j, d := range []float64{.00028, -.00005, .0005} {
				c.steps[j] = compressionStep{law, d, 16e9, rate, .0002, .35}
			}
			newton, _ := c.solve()
			bisected, _ := c.bracket()
			for _, f := range [][3]float64{newton, bisected} {
				for j := range f {
					v := c.free[j] - c.a*(f[0]+f[1]+f[2]) - c.y[j]*f[j]
					want, _ := c.steps[j].force(v)
					if !(f[j] >= 0 && math.Abs(want-f[j]) < 1e-8 && math.Abs(newton[j]-bisected[j]) < 1e-8) {
						t.Fatal(law, speed, j, want, newton, bisected)
					}
				}
			}
		}
	}
}

func TestContactBassRegressions(t *testing.T) {
	// Previously unfunded rebounds, largest relative DWG and Modal
	// surpluses, and a zero-width strike with reversed felt loss.
	for _, tt := range []struct {
		key, second, ms, phase int
		wave                   bool
	}{
		{39, 32, 125, 6, true}, {40, 32, 125, 13, true}, {40, 32, 250, 6, true},
		{40, 32, 125, 12, true}, {40, 32, 250, 8, false}, {39, 127, 250, 4, true},
		{33, 32, 125, 14, true},
	} {
		matched := false
		for _, r := range contactPanel {
			if r.held != tt.second || r.key != tt.key {
				continue
			}
			m := r.mechanics()
			repeatTimings(m.s.hz, func(ms, phase, delay int) {
				if ms != tt.ms || phase != tt.phase {
					return
				}
				matched = true
				for _, factor := range []int{1, 2, 4} {
					var p EnergyProbe
					m.repeatAt(tt.wave, 127, tt.second, delay, factor, nil, &p)
					if !(p.Smooth == 0 && math.Abs(p.Elastic) < 1e-11 && p.Felt >= -1e-11 && p.Out-p.In+p.Work < 1e-11 && p.Out+p.End <= p.In+p.Start) {
						t.Fatal(tt, factor, p)
					}
					if tt.key == 33 && !(p.Out > p.In && p.Work < 0) {
						t.Fatal("lost legitimate rebound", factor, p)
					}
				}
			})
		}
		if !matched {
			t.Fatal("missing calibration", tt)
		}
	}
}

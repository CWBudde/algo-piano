package main

import (
	"cmp"
	"math"
	"math/cmplx"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/prediction/coupling"
)

// These are proxies from a concert grand. Only the interpolation within
// each region is meaningful. Never interpolate across the bass break.
func landing(key int) (x, y float64) {
	const width, length = 165., 250.
	grid := [][3]float64{{21, 43, 220}, {30, 56.5, 204}, {35, 62.5, 184.5}, {40, 68, 160}, {41, 30.5, 203}, {43, 35.5, 187}, {46, 43.5, 167}, {50, 52, 143.5}, {54, 62.6, 120.5}, {59, 71.5, 103}, {65, 81.5, 84.5}, {73, 93, 69.5}, {83, 109, 56.5}, {94, 125.5, 48.5}, {108, 144.5, 41.5}}
	for i, q := range grid[1:] {
		p := grid[i]
		if float64(key) >= p[0] && float64(key) <= q[0] {
			t := (float64(key) - p[0]) / (q[0] - p[0])
			return (p[1] + t*(q[1]-p[1])) / width, (p[2] + t*(q[2]-p[2])) / length
		}
	}
	panic("unknown bridge location")
}

// A family of bending shapes ordered by equivalent plate eigenvalue.
// Frequencies use the independent density, not per-key peak matching.
type plateSpec struct {
	name                   string
	aspect, damping, level float64
	tail                   bool
}

func (p plateSpec) board() mobilityBoard {
	return p.build(plateMove{})
}

func (p plateSpec) build(v plateMove) mobilityBoard {
	b := mobilityBoard{Name: p.name, Shapes: map[int][]float64{}}
	type mode struct {
		m, n int
		rank float64
	}
	var grid []mode
	for i := 1; i <= 24; i++ {
		for j := 1; j <= 24; j++ {
			x, y := float64(i)+.5, float64(j)+.5
			grid = append(grid, mode{i, j, p.aspect*x*x + y*y/p.aspect})
		}
	}
	slices.SortStableFunc(grid, func(a, b mode) int { return cmp.Compare(a.rank, b.rank) })
	add := func(j int, f, width, zeta float64) {
		// 2 sin sin has unit RMS over the rectangular domain. Each
		// resonance contributes 1/(4 M) to the frequency integral of Re Y.
		z := 380 + 1020*math.Sqrt(f/1000)
		b.Modes = append(b.Modes, coupling.Mode{Hz: f, Mass: z / (4 * width), Loss: 2 * math.Pi * f * zeta})
		q := grid[j]
		for k := 25; k <= 101; k++ {
			x, y := landing(k)
			x += .035*v[4] + .08*v[5]*(x-.5)
			y += .035*v[6] + .08*v[7]*(y-.5)
			shape := 2 * math.Sin(float64(q.m)*math.Pi*x) * math.Sin(float64(q.n)*math.Pi*y)
			b.Shapes[k] = append(b.Shapes[k], shape)
		}
	}
	const spacing = 1 / .057
	for j := range 80 {
		// Use a perturbed equal-density spectrum. The rank fluctuation
		// preserves nearby mode pairs without creating exact degeneracies.
		f := 76 + float64(j)*spacing + .4*((grid[j].rank-grid[0].rank)*79*spacing/(grid[79].rank-grid[0].rank)-float64(j)*spacing)
		if v[0] != 0 || v[1] != 0 {
			f = 76 + 8*v[0] + (f-76)/(1+.035*v[1])
		}
		add(j, f, spacing, p.damping)
	}
	if p.tail {
		// A small number of broadened sections represent the unresolved
		// high-frequency admittance. These are quadrature bins, not modes
		// counted in the density comparison.
		for j := range 24 {
			a := b.Modes[79].Hz + .5*spacing
			l, r := a*math.Exp2(float64(j)/7), a*math.Exp2(float64(j+1)/7)
			add(80+j, math.Sqrt(l*r), r-l, .085)
		}
	}
	// Match a band mean once, keeping the variation between positions.
	if p.level != 0 {
		factor := b.meanMobility() / p.level
		for i := range b.Modes {
			b.Modes[i].Mass *= factor
		}
	}
	return b
}

// Unloaded, collocated velocity per force for sinusoidal excitation.
// The midpoint velocity transfer uses the prewarp from makeOscillator.
func (b mobilityBoard) response(source, receiver int, f float64) complex128 {
	w := 96000 * math.Tan(math.Pi*f/48000)
	var y complex128
	for i, m := range b.Modes {
		t := math.Tan(math.Pi * m.Hz / 48000)
		v := 96000 * t
		y += complex(0, w*b.Shapes[source][i]*b.Shapes[receiver][i]/m.Mass) / complex(v*v-w*w, 2*w*m.Loss*(1+t*t))
	}
	return y
}

func (b mobilityBoard) meanMobility() float64 {
	var total float64
	for key := 25; key <= 101; key++ {
		for j := range 950 {
			total += cmplx.Abs(b.response(key, key, 50.5+float64(j)))
		}
	}
	return total / (77 * 950)
}

var mobilityPlates = []plateSpec{
	{"plate", 1.43, .012, .00066, true},
	{"short", 1.43, .012, .00066, false},
	{"soft", 1.43, .006, .00066, true},
	{"damped", 1.43, .024, .00066, true},
	{"wide", 1.09, .012, .00066, true},
	{"narrow", 1.82, .012, .00066, true},
	{"half", 1.43, .012, .00033, true},
	{"quarter", 1.43, .012, .000165, true},
	{"absolute", 1.43, .012, 0, true},
}

func TestPlateLaw(t *testing.T) {
	for _, p := range mobilityPlates {
		b := p.board()
		mean := b.meanMobility()
		if p.level != 0 && math.Abs(mean-p.level) > 1e-14 {
			t.Fatal(p, mean)
		}
		t.Log(p.name, len(b.Modes), b.Modes[:3], b.Modes[79].Hz, mean)
		for _, f := range []float64{25, 75, 125, 350, 761, 3000, 5100} {
			for _, k := range []int{25, 40, 41, 60, 101} {
				if !(real(b.response(k, k, f)) > 0) || cmplx.Abs(b.response(k, 60, f)-b.response(60, k, f)) > 1e-15 {
					t.Fatal("reciprocal passive response", p, f, k)
				}
			}
		}
	}
}

func TestMobilitySurvey(t *testing.T) {
	dir, d, _ := fieldInput(t)
	boards := []mobilityBoard{pilotBoard(0), pilotBoard(40.96)}
	for _, p := range mobilityPlates {
		boards = append(boards, p.board())
	}
	for _, b := range boards {
		for _, off := range []bool{false, true} {
			c := b
			c.Name += "-initial"
			if off {
				c.Name += "-bare"
			}
			c.run(t, dir, d, []mobilityStage{{0, 1, "locked", off}})
		}
	}
}

func TestMobilityPlate(t *testing.T) {
	dir, d, _ := fieldInput(t)
	for _, p := range mobilityPlates {
		t.Run(p.name, func(t *testing.T) { p.board().run(t, dir, d, longSchedule()) })
	}
}

func gaugeBoard(b mobilityBoard) mobilityBoard {
	b.Gauge = true
	b.Name = "wire-" + b.Name
	return b
}

func TestMobilityGauge(t *testing.T) {
	dir, d, _ := fieldInput(t)
	boards := []mobilityBoard{pilotBoard(0), pilotBoard(40.96)}
	for _, p := range mobilityPlates {
		boards = append(boards, p.board())
	}
	for _, b := range boards {
		c := gaugeBoard(b)
		t.Run(b.Name, func(t *testing.T) {
			ini := c
			ini.Name += "-initial"
			ini.run(t, dir, d, []mobilityStage{{0, 1, "locked", false}})
			c.run(t, dir, d, longSchedule())
		})
	}
}

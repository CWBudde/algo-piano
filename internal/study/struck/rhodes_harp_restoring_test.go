package struck

import (
	"math"
	"math/cmplx"
	"os"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestHarpRestoringBeam(t *testing.T) {
	// Independent integrals of the exact first clamped-free eigenfunction
	// normalized to unit tip, with beta L = 1.875104068711961.
	for _, length := range []float64{.1, .2} {
		a := forkAssembly{Tine: assemblyBeam{length, .06, .015}, Bar: assemblyBeam{.1, 10, .1}, BlockMass: .05, Inertia: 1e-5, Translation: 1e11, Rotation: 1e10}
		m := a.modes(32, .3)[0]
		g := restoringBeam(a, m)
		for _, pair := range [][2]float64{{g.elastic * length * length, .306681828}, {g.inertia * length * length, .287298281}, {g.shortening * length, 1.16194458}} {
			if !(math.Abs(pair[0]-pair[1]) < 2e-6) {
				t.Fatal(length, pair)
			}
		}
	}
}

func TestHarpRestoringField(t *testing.T) {
	// The component along the pickup axis must reproduce the existing
	// ridge integral. Check the derivative along the curved path too.
	for _, x := range []float64{-3, -.25, 0, .4, 1.5, 4} {
		for _, gap := range []float64{.16, .5, 1} {
			b, _ := restoringField(x, gap)
			if math.Abs(real(b)-ridgeFlux(x, gap, 1, 1.2)) > 1e-10 {
				t.Fatal(x, gap, b)
			}
			path := func(q float64) float64 {
				v, _ := restoringField(x+q, gap+.015*q*q)
				return math.Pow(cmplx.Abs(v), 2)
			}
			for _, q := range []float64{-.5, 0, .75} {
				const h = 1e-5
				want := (path(q+h) - path(q-h)) / (2 * h)
				if d := restoringForce(q, x, gap, .03) - want; !(math.Abs(d) < 1e-7) {
					t.Fatal(q, d)
				}
			}
		}
	}
}

func TestHarpRestoringProjection(t *testing.T) {
	// A cubic restoring force contributes 3/8 of its coefficient
	// times squared amplitude to the relative frequency shift.
	for _, a := range []float64{.2, 1, 4} {
		got := restoringShift(a, func(x float64) float64 { return .4 - 2*x - 3*x*x*x }, 128)
		if !(math.Abs(got-(1+9*a*a/8)) < 1e-10) {
			t.Fatal(a, got)
		}
	}
}

type restoringShape struct {
	elastic, inertia, shortening, stiffness float64
}

// Expand an inextensible tine y(s)=q*phi(s), phi(tip)=1, through
// fourth order in modal energy. Only the tine and tuning mass supply
// nonlinear terms. Use the complete assembly's modal mass and stiffness.
func restoringBeam(a forkAssembly, m assemblyMode) restoringShape {
	n := (len(m.shape) - 2) / 2
	h := m.length / float64(n)
	mass := 1 / (m.Tip * m.Tip)
	k := mass * math.Pow(turn*m.Hz, 2)
	var j, b, c float64
	// Axial shortening is q² J(s)/2 where J is the integral of phi'².
	// On each element phi' is quadratic, hence J² has degree ten.
	nodes := [3]float64{.2386191860831969, .6612093864662645, .932469514203152}
	weights := [3]float64{.467913934572691, .3607615730481386, .1713244923791704}
	for i := range n {
		start := float64(i) / float64(n)
		ei, rho := a.Tine.EI, a.Tine.MassPerLength
		if a.TineSection != nil {
			ei, rho = a.TineSection(start + .5/float64(n))
		}
		u := m.slopeAt(start) / m.Tip
		v := h * (m.shape[2+2*i] - math.Sqrt(3)*m.shape[3+2*i]) / m.Tip
		w := h * math.Sqrt(3) * m.shape[3+2*i] / m.Tip
		at := func(t float64) float64 {
			return j + h*t*(u*u+t*(u*v+t*((v*v+2*u*w)/3+t*(v*w/2+t*w*w/5))))
		}
		for l, x := range nodes {
			for _, t := range []float64{(1 - x) / 2, (1 + x) / 2} {
				slope, curvature := u+t*(v+t*w), (v+2*w*t)/h
				c += .5 * h * weights[l] * ei * curvature * curvature * slope * slope
				b += .5 * h * weights[l] * rho * at(t) * at(t)
			}
		}
		if t := a.SpringPosition*float64(n) - float64(i); t > 0 && t <= 1 {
			b += a.SpringMass * at(t) * at(t)
		}
		j = at(1)
	}
	return restoringShape{.75 * c / k, .25 * b / mass, j, k}
}

// In units of the nominal half width, combine the axial and transverse
// components of the same line sources as ridgeFlux. Return the field
// and its analytic derivative with respect to gap + i*position.
func restoringField(x, gap float64) (complex128, complex128) {
	z := complex(gap, x)
	var b, deriv complex128
	for _, p := range []complex128{1.2 + 1i, 1.2 - 1i} {
		b += (cmplx.Log(z+p) - cmplx.Log(z)) / p
		deriv -= 1 / (z * (z + p))
	}
	return b / 2, deriv / 2
}

// Energy = -E |B|². Include the axial component of attraction as the
// tine moves away from the pole on either side of the turning cycle.
func restoringForce(q, offset, gap, beta float64) float64 {
	b, v := restoringField(offset+q, gap+.5*beta*q*q)
	return 2 * real(cmplx.Conj(b)*v*complex(beta*q, 1))
}

// Project the generalized force onto the in-phase fundamental.
func restoringShift(a float64, force func(float64) float64, n int) float64 {
	var sum float64
	for i := range n {
		c := math.Cos(math.Pi * (float64(i) + .5) / float64(n))
		sum += c * force(a*c)
	}
	return -sum / (a * float64(n))
}

func TestHarpRestoringFit(t *testing.T) {
	var p []restoringDelta
	for _, s := range strikePanel(true) {
		y := 3.
		if s.Split != "train" || s.Key >= 52 || s.Rank < 30 {
			y = 100
		}
		p = append(p, restoringDelta{key: s.Key, rank: s.Rank, split: s.Split, observed: 2*y - 1, magnetic: 2, geometry: -1, clear: true})
	}
	p = append(p, restoringDelta{key: 28, rank: 42, split: "train", observed: 1000, magnetic: 2})
	if c, n := restoringFit(p); c != 3 || n != 144 {
		t.Fatal(c, n)
	}
	for i := range p {
		p[i].observed = -3
	}
	if c, _ := restoringFit(p); c != 0 {
		t.Fatal("repulsive strength", c)
	}
}

func TestHarpRestoringQuadrature(t *testing.T) {
	for _, beta := range []float64{0, .05} {
		for _, gap := range []float64{.16, .5, 1} {
			for _, off := range []float64{0, .35, 1} {
				f := func(q float64) float64 { return restoringForce(q, off, gap, beta) }
				for _, a := range []float64{.04, .8, 4, 8} {
					if e := restoringShift(a, f, 512) - restoringShift(a, f, 2048); !(math.Abs(e) < 1e-8) {
						t.Fatal(beta, gap, off, a, e)
					}
				}
			}
		}
	}
}

type restoringDelta struct {
	key, rank                    int
	split                        string
	observed, geometry, magnetic float64
	clear                        bool
}

// The only fitted coefficient is a nonnegative shared magnetic energy.
// Only pitch differences enter the fit, with no recording level.
func restoringFit(rows []restoringDelta) (float64, int) {
	var xx, xy float64
	var n int
	for _, r := range rows {
		if r.split != "train" || r.key >= 52 || r.rank < 30 || !r.clear {
			continue
		}
		n++
		xx += r.magnetic * r.magnetic
		xy += r.magnetic * (r.observed - r.geometry)
	}
	if xx == 0 {
		return 0, n
	}
	return max(0, xy/xx), n
}

type restoringPoint struct {
	hz, excursion, geometry, magnetic float64
	clear                             bool
}
type restoringStrike struct {
	key, rank int
	split     string
	points    [25]restoringPoint // 0.55 to 5.35 s in 0.2 s steps
}
type restoringPanel [36][43]restoringStrike

// Check the small perturbation assumption near the inferred equilibrium.
// The static deflection is already absorbed in the calibrated offset.
type restoringScale struct {
	position                   ridgePosition
	deflection, stiffnessRatio float64 // metres and fractional k per joule
}

func (p *restoringPanel) changes(i, j int) []restoringDelta {
	var out []restoringDelta
	for k := range p {
		for r := 30; r <= 42; r++ {
			s := &p[k][r]
			a, b := s.points[i], s.points[j]
			if a.hz > 0 && b.hz > 0 {
				out = append(out, restoringDelta{s.key, s.rank, s.split, 1200 * math.Log2(b.hz/a.hz), b.geometry - a.geometry, b.magnetic - a.magnetic, a.clear && b.clear})
			}
		}
	}
	return out
}

func restoringData(frames []cycleFrame, shapes []restoringShape, minGap float64) (*restoringPanel, [36]restoringScale) {
	const width = ridgeWidth * rhodesInch
	const cents = 1200 / math.Ln2
	panel := new(restoringPanel)
	var scales [36]restoringScale
	grid := calibrationGrid(ridgeProjector(1.2))
	kit.Parallel(len(panel), 5, func(i int) {
		k := i + 28
		m := shapes[i]
		project := ridgeProjector(1.2)
		p := calibrateRidge(project, grid, calibrationSamples(frames, k), minGap)
		lib := calibrationLibrary(project, p)
		force := func(q float64) float64 {
			return restoringForce(q, p.offset/ridgeWidth, p.gap/ridgeWidth, m.shortening*width)
		}
		const h = 1e-5
		scales[i] = restoringScale{
			position:       p,
			deflection:     force(0) / (m.stiffness * width),
			stiffnessRatio: -(force(h) - force(-h)) / (2 * h * m.stiffness * width * width),
		}
		for _, f := range frames {
			if f.key != k || f.rank < 30 {
				continue
			}
			s := &panel[i][f.rank]
			s.key, s.rank, s.split = k, f.rank, f.split
			a := matchCycle(lib, f.z)
			s.points[(f.tick-1)/4] = restoringPoint{
				hz: f.hz, excursion: a.ratio,
				geometry: cents * (m.elastic - m.inertia) * math.Pow(a.ratio*rhodesInch, 2),
				magnetic: cents * restoringShift(a.ratio/ridgeWidth, force, 512) / (m.stiffness * width * width),
				clear:    clearExcursion(f.z, lib, a),
			}
		}
	})
	return panel, scales
}

func reportRestoring(t *testing.T, rows []restoringDelta, lo int, ranks []int, energy float64, clear bool) {
	var y, g, m, err, base, geomErr []float64
	var wins, up int
	for _, r := range rows {
		if (r.split != "rank" && r.split != "both") || r.key < lo || r.key >= lo+12 || !slices.Contains(ranks, r.rank) || clear && !r.clear {
			continue
		}
		pred := r.geometry + energy*r.magnetic
		y = append(y, r.observed)
		g = append(g, r.geometry)
		m = append(m, pred)
		err = append(err, math.Abs(pred-r.observed))
		base = append(base, math.Abs(r.observed))
		geomErr = append(geomErr, math.Abs(r.geometry-r.observed))
		if math.Abs(pred-r.observed) < math.Abs(r.observed) {
			wins++
		}
		if pred > 0 {
			up++
		}
	}
	t.Logf("key %d ranks %v clear %v n %d rise %.3f geometry %.3f combined %.3f errors flat/geometry/both %.3f %.3f %.3f wins %d up %d", lo, ranks, clear, len(y), kit.Median(y), kit.Median(g), kit.Median(m), kit.Median(base), kit.Median(geomErr), kit.Median(err), wins, up)
}

func TestLowHarpRestoring(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_RESTORING") != "1" {
		t.Skip()
	}
	params, _ := circuitParams(root)
	var shapes [36]restoringShape
	kit.Parallel(len(shapes), 4, func(i int) {
		k := 28 + i
		v, _, _, pos := params.voice(k, 48)
		_, a := params.tuneFrame(k)
		a.SpringPosition = pos
		shapes[i] = restoringBeam(a, v.modes[0].assemblyMode)
	})
	chain := cycleChain{lowCircuit: lowCircuit{l: .9, hp: true}}
	frames := correctCyclePanel(readCyclePanel(t), chain)
	for _, gap := range []float64{.0625, .02} {
		p, scales := restoringData(frames, shapes[:], gap)
		energy, n := restoringFit(p.changes(0, 8))
		if n == 0 || math.IsNaN(energy) || math.IsInf(energy, 0) {
			t.Fatal(n, energy)
		}
		var peak, deflection, stiffness float64
		for i := range p {
			deflection = max(deflection, energy*math.Abs(scales[i].deflection))
			stiffness = max(stiffness, energy*math.Abs(scales[i].stiffnessRatio))
			for r := 30; r <= 42; r++ {
				for _, v := range p[i][r].points {
					if v.clear {
						peak = max(peak, energy*math.Abs(v.magnetic))
					}
				}
			}
		}
		t.Logf("gap %.4f energy %.6g J training n %d peak magnetic shift %.3f cents", gap, energy, n, peak)
		t.Logf("max absolute static deflection %.3f mm and stiffness change %.2f%%", 1000*deflection, 100*stiffness)
		for _, lo := range []int{28, 40, 52} {
			reportRestoringCrossings(t, p, lo)
		}
		for _, ij := range [][2]int{{0, 8}, {8, 17}, {0, 17}} {
			rows := p.changes(ij[0], ij[1])
			t.Logf("interval %.2f to %.2f", .55+.2*float64(ij[0]), .55+.2*float64(ij[1]))
			for _, lo := range []int{28, 40, 52} {
				ranks := []int{32, 35, 38, 41}
				reportRestoring(t, rows, lo, ranks, energy, true)
				if ij == [2]int{0, 17} {
					reportRestoring(t, rows, lo, ranks, energy, false)
					if lo == 28 {
						reportRestoring(t, rows, lo, []int{41}, energy, false)
						for _, r := range ranks {
							reportRestoring(t, rows, lo, []int{r}, energy, true)
						}
					}
				}
			}
		}
	}
}

func TestHarpRestoringCrossing(t *testing.T) {
	// Both strikes follow log pitch = -0.01 log excursion + constant.
	at := func(x float64) restoringPoint {
		return restoringPoint{excursion: x, hz: 55 * math.Pow(x, -.01), clear: true}
	}
	var s restoringStrike
	for i, x := range []float64{2, 1.5, .75, .5} {
		s.points[i] = at(x)
	}
	before, after, ok := restoringCrossing(at(1), s)
	if !ok || math.Abs(before+12) > 1e-10 || math.Abs(after) > 1e-10 {
		t.Fatal(before, after, ok)
	}
	s.points[1].clear = false
	if _, _, ok := restoringCrossing(at(1), s); ok {
		t.Fatal("bridged an ambiguous crossing")
	}
	if _, _, ok := restoringCrossing(at(2.1), s); ok {
		t.Fatal("extrapolated")
	}
}

// Compare two reserved strikes on one key. Interpolate log frequency
// against log excursion only inside the first downward crossing.
func restoringCrossing(target restoringPoint, strong restoringStrike) (before, after float64, ok bool) {
	start := strong.points[0]
	if !target.clear || !start.clear || start.excursion <= target.excursion {
		return 0, 0, false
	}
	for i := 1; i < len(strong.points); i++ {
		a, b := strong.points[i-1], strong.points[i]
		if b.hz == 0 {
			return 0, 0, false
		}
		if b.excursion > target.excursion {
			continue
		}
		if !a.clear || !b.clear {
			return 0, 0, false
		}
		u := math.Log(target.excursion/a.excursion) / math.Log(b.excursion/a.excursion)
		return 1200 * math.Log2(start.hz/target.hz), 1200 * (math.Log2(a.hz/target.hz) + u*math.Log2(b.hz/a.hz)), true
	}
	return 0, 0, false
}

func reportRestoringCrossings(t *testing.T, p *restoringPanel, lo int) {
	var before, after, start, end []float64
	var keys, wins, positive int
	ranks := []int{32, 35, 38, 41}
	for k := lo - 28; k < lo-28+12; k++ {
		n := len(before)
		for i, r := range ranks {
			for _, s := range ranks[i+1:] {
				a, b, ok := restoringCrossing(p[k][r].points[0], p[k][s])
				if !ok {
					continue
				}
				before = append(before, math.Abs(a))
				after = append(after, math.Abs(b))
				start = append(start, a)
				end = append(end, b)
				if math.Abs(b) < math.Abs(a) {
					wins++
				}
				if b > 0 {
					positive++
				}
			}
		}
		if len(before) > n {
			keys++
		}
	}
	t.Logf("crossings from %d keys %d pairs %d signed %.3f to %.3f absolute %.3f to %.3f closer %d positive %d", lo, keys, len(before), kit.Median(start), kit.Median(end), kit.Median(before), kit.Median(after), wins, positive)
}

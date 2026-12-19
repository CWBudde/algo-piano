package struck

import (
	"math"
	"math/cmplx"
	"os"
	"testing"

	algofft "github.com/cwbudde/algo-fft"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestHarpLagSpectrum(t *testing.T) {
	// Field components 3 x and 2 x² have cosine coefficients
	// 3 A at n=1 and A² at n=2. The DC field cannot dissipate.
	spectrum := lagSpectrum(512)
	for _, a := range []float64{.1, 1, 4} {
		v := spectrum(a, func(x float64) complex128 { return complex(5+3*x, 2*x*x-1) })
		for i, x := range v {
			want := 0.
			switch i {
			case 0:
				want = 9
			case 1:
				want = 4 * a * a
			}
			if !(math.Abs(x-want) < 1e-10) {
				t.Fatal(i, a, x, want)
			}
		}
	}
}

func TestHarpLagBound(t *testing.T) {
	weak := []float64{4, 2, 1}
	strong := []float64{1, 4, .25}
	// The second harmonic alone is stronger, yet no decreasing
	// weighting can exceed the largest cumulative ratio, 5/6.
	b := lagBound(weak, strong)
	if math.Abs(b-5./6) > 1e-12 {
		t.Fatal(b)
	}
	for _, x := range []float64{0, .001, .1, 1, 10, 1000} {
		weighted := func(v []float64) float64 {
			var total float64
			for i, h := range v {
				y := float64(i+1) * x
				total += h / (1 + y*y)
			}
			return total
		}
		if !(weighted(strong) <= b*weighted(weak)) {
			t.Fatal(x)
		}
	}
	if !math.IsInf(lagBound([]float64{0, 1}, []float64{1, 0}), 1) {
		t.Fatal("unbounded leading ratio")
	}
}

// For x=A cos(theta), return n² times the squared length of the
// vector field's nth cosine coefficient, divided by A². The real
// and imaginary parts denote two field directions, not time phase.
func lagSpectrum(size int) func(float64, func(float64) complex128) []float64 {
	plan := kit.Must(algofft.NewPlanReal64(size))
	x, y := make([]float64, size), make([]float64, size)
	bins := make([]complex128, size/2+1)
	return func(a float64, field func(float64) complex128) []float64 {
		for i := range x {
			b := field(a * math.Cos(turn*float64(i)/float64(size)))
			x[i], y[i] = real(b), imag(b)
		}
		v := make([]float64, size/2-1)
		for _, data := range [][]float64{x, y} {
			kit.Check(plan.Forward(bins, data))
			for j := range v {
				n := j + 1
				u := 2 * float64(n) * real(bins[n]) / (float64(size) * a)
				v[j] += u * u
			}
		}
		return v
	}
}

// Every positive decreasing weight sequence is a nonnegative sum
// of prefix indicators. Thus the largest prefix ratio bounds the
// ratio of weighted sums even for mixtures of relaxation times.
func lagBound(weak, strong []float64) float64 {
	var w, s, upper float64
	for j, x := range weak {
		w += x
		s += strong[j]
		if s > 0 {
			upper = max(upper, s/w)
		}
	}
	return upper
}

type lagWindow struct {
	spectrum                        []float64
	attenuation, rise, minHz, maxHz float64
}

func lagMeasure(points []restoringPoint, field func(float64) complex128, spectrum func(float64, func(float64) complex128) []float64) (lagWindow, bool) {
	r := lagWindow{minHz: math.Inf(1)}
	for j, p := range points {
		if !p.clear || !(p.hz > 0 && p.excursion > 0) {
			return lagWindow{}, false
		}
		r.minHz = min(r.minHz, p.hz)
		r.maxHz = max(r.maxHz, p.hz)
		v := spectrum(p.excursion/ridgeWidth, field)
		if j == 0 {
			r.spectrum = make([]float64, len(v))
		}
		weight := 1.
		if j == 0 || j == len(points)-1 {
			weight = .5
		}
		for h, x := range v {
			r.spectrum[h] += weight * x
		}
	}
	a, b := points[0], points[len(points)-1]
	r.attenuation = kit.DB20(a.excursion / b.excursion)
	r.rise = 1200 * math.Log2(b.hz/a.hz)
	return r, true
}

func TestHarpLagCoverage(t *testing.T) {
	v := []restoringPoint{{hz: 55, excursion: .1, clear: true}, {hz: 55.5, excursion: .08, clear: true}, {hz: 56, excursion: .05, clear: true}}
	field := func(x float64) complex128 { return complex(2*x, 0) }
	s := lagSpectrum(512)
	r, ok := lagMeasure(v, field, s)
	if !ok || math.Abs(r.spectrum[0]-8) > 1e-10 || math.Abs(r.attenuation-6.020599913) > 1e-8 || r.minHz != 55 || r.maxHz != 56 {
		t.Fatal(ok, r)
	}
	v[1].clear = false
	if _, ok := lagMeasure(v, field, s); ok {
		t.Fatal("bridged ambiguous inversion")
	}
}

func TestHarpLagGradient(t *testing.T) {
	// Independently check the fast relaxation limit by integrating
	// the squared time derivative, including the transverse field.
	for _, gap := range []float64{.16, .5, 1} {
		for _, a := range []float64{.04, 1, 4, 8} {
			const beta = .05
			field := func(x float64) complex128 {
				b, _ := restoringField(.3+x, gap+.5*beta*x*x)
				return b
			}
			var want float64
			const size = 8192
			for i := range size {
				s, c := math.Sincos(turn * float64(i) / size)
				x := a * c
				_, d := restoringField(.3+x, gap+.5*beta*x*x)
				want += 2 * s * s * (1 + beta*beta*x*x) * real(d*cmplx.Conj(d)) / size
			}
			var got float64
			for _, x := range lagSpectrum(1024)(a, field) {
				got += x
			}
			if !(math.Abs(got/want-1) < 1e-6) {
				t.Fatal(gap, a, got, want)
			}
		}
	}
}

// Integrate the existing fundamental loss law and Stage circuit on
// the inferred trajectory. This checks an additive explanation for
// the remaining attenuation without refitting any of the rates.
func lagBaseline(key int, mode forkCoordinate, fit coupledFit) func([]restoringPoint) (mechanical, total float64) {
	k := fit.keys[key-28]
	p := k.pickup
	loss := coupledLoss()
	return func(points []restoringPoint) (mechanical, total float64) {
		for i, point := range points {
			dt := .2
			if i == 0 || i == len(points)-1 {
				dt *= .5
			}
			a := point.excursion * rhodesInch
			v := mode.omega * a / fit.speed
			db := dt * 20 / math.Ln10
			mechanical += db * (mode.decay + mode.energyLoss*v*v)
			total += db * p.linkage * p.linkage * loss(p, coupledGroup(key), k.mass, point.hz, a)
		}
		return mechanical, mechanical + total
	}
}

// A passive correction cannot supply negative attenuation. When both
// strikes need more loss, match the weaker one exactly and check the
// largest possible contribution on the stronger one.
type lagResidual struct {
	negative int
	deficits []float64
}

func (r *lagResidual) add(weak, strong, bound float64) {
	if weak < 0 || strong < 0 {
		r.negative++
		return
	}
	r.deficits = append(r.deficits, strong-bound*weak)
}

func (r lagResidual) report(t *testing.T, label string) {
	var above int
	for _, d := range r.deficits {
		if d > 0 {
			above++
		}
	}
	t.Logf("%s negative %d positive pairs %d above bound %d median shortfall %.3f dB", label, r.negative, len(r.deficits), above, kit.Median(r.deficits))
}

func TestHarpLagResidual(t *testing.T) {
	var r lagResidual
	r.add(1, 2, .75)
	r.add(-1, 2, .75)
	r.add(1, -2, .75)
	if r.negative != 2 || len(r.deficits) != 1 || r.deficits[0] != 1.25 {
		t.Fatal(r)
	}
}

type lagPanel struct {
	data   *restoringPanel
	pickup [36]coupledPickup
	mode   [36]forkCoordinate
	fit    *coupledFit
}

func (p *lagPanel) report(t *testing.T, lo, end int, ranks [2]int) {
	spectrum, check := lagSpectrum(1024), lagSpectrum(512)
	var deltas, ratios, limits, rises, base []float64
	var faster, wrong, margin, baseline int
	var mech, total lagResidual
	var maxDiff float64
	for i := lo; i < lo+12; i++ {
		pickup := p.pickup[i]
		field := func(x float64) complex128 {
			b, _ := restoringField(pickup.offset+x, pickup.gap+.5*pickup.shortening*coupledWidth*x*x)
			return b
		}
		w, s := p.data[i][ranks[0]].points[:end+1], p.data[i][ranks[1]].points[:end+1]
		if s[0].excursion <= w[0].excursion {
			continue
		}
		a, ok := lagMeasure(w, field, spectrum)
		b, ok2 := lagMeasure(s, field, spectrum)
		if !ok || !ok2 || a.attenuation <= 0 {
			continue
		}
		// Allow the slowest strong and fastest weak frequency
		// simultaneously at every center, for every harmonic.
		slack := max(1, math.Pow(a.maxHz/b.minHz, 2))
		bound := slack * lagBound(a.spectrum, b.spectrum)
		a2, _ := lagMeasure(w, field, check)
		b2, _ := lagMeasure(s, field, check)
		maxDiff = max(maxDiff, math.Abs(bound-slack*lagBound(a2.spectrum, b2.spectrum)))
		d := b.attenuation - a.attenuation
		linearDB := p.mode[i].decay * .2 * float64(end) * 20 / math.Ln10
		residual := a.attenuation - linearDB
		deltas = append(deltas, d)
		ratios = append(ratios, b.attenuation/a.attenuation)
		limits = append(limits, bound)
		rises = append(rises, b.rise)
		base = append(base, residual)
		if d > 0 {
			faster++
		}
		if d > 0 && bound < 1 {
			wrong++
		}
		if b.attenuation-max(1, bound)*a.attenuation > .25 {
			margin++
		}
		if residual < 0 {
			baseline++
		}
		if p.fit != nil {
			loss := lagBaseline(i+28, p.mode[i], *p.fit)
			ma, ta := loss(w)
			mb, tb := loss(s)
			mech.add(a.attenuation-ma, b.attenuation-mb, bound)
			total.add(a.attenuation-ta, b.attenuation-tb, bound)
			if end == 8 && ranks[0] == 32 {
				t.Logf("MIDI %d losses %.3f %.3f linear %.3f mech %.3f %.3f total %.3f %.3f ratio %.3f limit %.3f rise %.3f", i+28, a.attenuation, b.attenuation, linearDB, ma, mb, ta, tb, b.attenuation/a.attenuation, bound, b.rise)
			}
		}
	}
	t.Logf("end %.2f ranks %v MIDI %d n %d strong rise %.3f delta %.3f ratio %.3f limit %.3f faster %d opposite %d above .25 dB %d weak minus linear %.3f negative %d grid %.2g", .55+.2*float64(end), ranks, lo+28, len(deltas), kit.Median(rises), kit.Median(deltas), kit.Median(ratios), kit.Median(limits), faster, wrong, margin, kit.Median(base), baseline, maxDiff)
	if p.fit != nil {
		mech.report(t, "after mechanical")
		total.report(t, "after mechanical and electrical")
	}
	if !(maxDiff <= 1e-5) || (lo == 0 && len(deltas) == 0) {
		t.Fatal("check coverage and convergence")
	}
}

func TestLowHarpLag(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_LAG") != "1" {
		t.Skip()
	}
	panel := harpStrikes(root, transferPanel())
	raw := readCyclePanel(t)
	fit := calibrateCoupled(t, root, panel, raw)
	if !(fit.speed > 0) {
		t.Fatal("missing calibration")
	}
	var shapes [36]restoringShape
	p := lagPanel{data: fit.observations, fit: &fit}
	for i, k := range fit.keys {
		shapes[i], p.pickup[i] = k.shape, k.pickup
	}
	for _, s := range panel {
		if s.Key < 28 || s.Key >= 64 || s.Rank < 30 {
			continue
		}
		m := coupledModes(s)[0]
		prev := p.mode[s.Key-28]
		if prev.omega != 0 && (prev.omega != m.omega || prev.decay != m.decay || prev.energyLoss != m.energyLoss) {
			t.Fatal("rank-dependent fundamental", s.Key)
		}
		p.mode[s.Key-28] = m
	}
	for _, gap := range []float64{.0625, .02} {
		t.Logf("minimum clearance %.4f inch", gap)
		if gap != .0625 {
			// Only the scale-free test applies to the wider clearance range.
			frames := correctCyclePanel(raw, cycleChain{lowCircuit: lowCircuit{l: harpL, hp: true}})
			data, scales := restoringData(frames, shapes[:], gap)
			p.data, p.fit = data, nil
			for i, s := range scales {
				p.pickup[i].gap = s.position.gap / ridgeWidth
				p.pickup[i].offset = s.position.offset / ridgeWidth
			}
		}
		for _, end := range []int{8, 17} {
			for _, ranks := range [][2]int{{32, 41}, {35, 38}} {
				for lo := 0; lo < 36; lo += 12 {
					p.report(t, lo, end, ranks)
				}
			}
		}
	}
}

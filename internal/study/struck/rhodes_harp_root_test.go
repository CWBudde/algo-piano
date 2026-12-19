package struck

import (
	"math"
	"os"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestHarpRootCompliance(t *testing.T) {
	a := forkAssembly{Tine: assemblyBeam{.18, .06, .015}, Bar: assemblyBeam{.1, 10, .1}, BlockMass: .05, Inertia: 1e-5, Translation: 65000, Rotation: 14, SupportOffset: -.025, SpringMass: .00025, SpringPosition: .89}
	for _, inertia := range []float64{0, 3e-6} {
		const flex = .004
		var tip, cross, angle float64
		for _, m := range a.rootModes(16, .3, flex, inertia) {
			w := turn * m.Hz
			r := m.slopeAt(0) - m.Slope
			tip += m.Tip * m.Tip / (w * w)
			cross += m.Tip * m.BarTip / (w * w)
			angle += r * m.Tip / (w * w)
			s := m.strain
			if !(math.Abs(r*r/(flex*w*w)-m.rootFraction) < 1e-9 && math.Abs(s.Tine+s.Bar+s.Translation+s.Rotation+m.rootFraction-1) < 1e-9) {
				t.Fatal(m.Hz, s, r, m.rootFraction)
			}
		}
		l := a.Tine.Length
		check := func(got, want float64) {
			t.Helper()
			if !(math.Abs(got/want-1) < 1e-9) {
				t.Fatal(got, want)
			}
		}
		check(tip, 1/a.Translation+math.Pow(l-a.SupportOffset, 2)/a.Rotation+l*l*l/(3*a.Tine.EI)+flex*l*l)
		check(cross, 1/a.Translation+(l-a.SupportOffset)*(a.Bar.Length-a.SupportOffset)/a.Rotation)
		check(angle, flex*l)
	}
}

func TestHarpRootSensitivity(t *testing.T) {
	a := forkAssembly{Tine: assemblyBeam{.18, .06, .015}, Bar: assemblyBeam{.1, 10, .1}, BlockMass: .05, Inertia: 1e-5, Translation: 65000, Rotation: 14}
	rigid := a.modes(16, .3)[0]
	for _, j := range []float64{0, 3e-6} {
		f := func(c float64) assemblyMode { return a.rootModes(16, .3, c, j)[0] }
		if diff := math.Abs(f(1e-9).Hz/rigid.Hz - 1); !(diff < 1e-7) {
			t.Fatal(diff)
		}
		const h = 1e-3
		d := math.Log(f(.01*math.Exp(-h)).Hz/f(.01*math.Exp(h)).Hz) / h
		if e := math.Abs(d/f(.01).rootFraction - 1); !(e < 1e-4) {
			t.Fatal(d, e)
		}
	}
}

func TestHarpRootSlip(t *testing.T) {
	for _, p := range []float64{1, 2} {
		for _, d := range []float64{0, .15} {
			at := func(x, time float64) float64 {
				scale := time
				if d > 0 {
					scale = -math.Expm1(-p*d*time) / (p * d)
				}
				return x * math.Exp(-d*time) / math.Pow(1+p*.27*math.Pow(x, p)*scale, 1/p)
			}
			for _, scale := range []float64{1, .02, 20} {
				m, ok := rootTransition(scale*.5, scale*at(.5, 1.6), scale, scale*at(1, 1.6), p)
				if !ok || math.Abs(m.linearDB()-20*d*1.6/math.Ln10) > 1e-10 {
					t.Fatal(m)
				}
				for _, dt := range []float64{.8, 1.6, 3.4} {
					if y := m.at(.7*scale, dt/1.6); !(math.Abs(y/(scale*at(.7, dt))-1) < 1e-10) {
						t.Fatal(p, d, dt, y)
					}
				}
			}
		}
	}
}

// For dA/dt=-(d+b*A^p)*A the step in A^-p is affine. Recover
// the two step coefficients from simultaneous intervals, independently
// of the hammer speed or any constant common displacement scale.
type rootStep struct{ p, logSlope, intercept float64 }

func rootTransition(a, b, c, d, p float64) (rootStep, bool) {
	if !(a > 0 && b > 0 && c >= a*math.Pow(10, .15) && d > b) {
		return rootStep{}, false
	}
	x := func(v float64) float64 { return math.Pow(v, -p) }
	slope := (x(b) - x(d)) / (x(a) - x(c))
	return rootStep{p, math.Log(slope), x(d) - slope*x(c)}, true
}
func (m rootStep) linearDB() float64 { return 20 * m.logSlope / (math.Ln10 * m.p) }
func (m rootStep) at(a, t float64) float64 {
	ratio := t
	if m.logSlope != 0 {
		ratio = math.Expm1(m.logSlope*t) / math.Expm1(m.logSlope)
	}
	x := math.Pow(a, -m.p)*math.Exp(m.logSlope*t) + m.intercept*ratio
	return math.Pow(x, -1/m.p)
}

// Match by tine displacement overlap, including the tuning mass.
// Do not choose the nearest pitch in a cluster of mixed modes.
func rootTrack(a forkAssembly, ref assemblyMode, modes []assemblyMode) (assemblyMode, float64) {
	const n = 96
	var x [n]float64
	for i := range n {
		u := (float64(i) + .5) / n
		_, rho := a.TineSection(u)
		x[i] = rho * a.Tine.Length / n * ref.at(u)
	}
	spring := a.SpringMass * ref.at(a.SpringPosition)
	best, peak := assemblyMode{}, 0.
	for _, m := range modes {
		if m.Hz > ref.Hz*1.5 {
			break
		}
		if m.Hz < ref.Hz*.5 {
			continue
		}
		dot := spring * m.at(a.SpringPosition)
		for i, v := range x {
			dot += v * m.at((float64(i)+.5)/n)
		}
		if math.Abs(dot) > peak {
			best, peak = m, math.Abs(dot)
		}
	}
	return best, peak
}

type rootResponse struct {
	cents, ratioCents, share, linear, unit, overlap float64
}

func rootResponseAt(a forkAssembly, modes []geometryMode, n int, w, flex, j float64, law modeLoss) rootResponse {
	fund := modes[0]
	var partial geometryMode
	for _, m := range modes {
		if m.Order == 1 {
			partial = m
			break
		}
	}
	kit.Assert(fund.Order == 0 && partial.Hz > 0 && a.SpringInertia == 0, "missing tine reference")
	flexed := a.rootModes(n, .5, flex, j)
	base, b := rootTrack(a, fund.assemblyMode, flexed)
	high, h := rootTrack(a, partial.assemblyMode, flexed)
	kit.Assert(base.Hz > 0 && high.Hz > base.Hz, "invalid mode tracking")
	// Keep the nominal-pitch convention of renderLoss for the rates.
	linear, _ := law.rates(w, base.strain)
	return rootResponse{
		cents:      1200 * math.Log2(base.Hz/fund.Hz),
		ratioCents: 1200 * math.Log2((high.Hz/base.Hz)/(partial.Hz/fund.Hz)),
		share:      base.rootFraction, linear: linear, unit: .5 * w * base.rootFraction, overlap: min(b, h),
	}
}

var rootLengths = [...]float64{.1, 1, 10}

type rootKey struct {
	rigid  float64
	probes [2][len(rootLengths)]rootResponse
}

func rootPanel(t *testing.T, root string) map[int]rootKey {
	p, law := circuitParams(root)
	var keys [36]rootKey
	kit.Parallel(len(keys), 4, func(i int) {
		k := i + 28
		w := turn * kit.PitchHz(k)
		v, _, _, pos := p.voice(k, 48)
		_, a := p.tuneFrame(k)
		a.SpringPosition = pos
		ei, _ := a.TineSection(0)
		keys[i].rigid, _ = law.rates(w, v.modes[0].strain)
		// Either just the tine moves or the existing centered 25 g
		// block rotates with it. Leave the rear mounting arm on the bar.
		for side, j := range []float64{0, .025 * rhodesInch * rhodesInch / 6} {
			for q, mm := range rootLengths {
				flex := .001 * mm / ei
				keys[i].probes[side][q] = rootResponseAt(a, v.modes, 48, w, flex, j, law)
			}
		}
	})
	out := map[int]rootKey{}
	for i, key := range keys {
		out[28+i] = key
		for side, v := range key.probes {
			for q, r := range v {
				if !(r.share > 0 && r.share < 1 && r.overlap > 0) {
					t.Fatal(i+28, side, q, r)
				}
			}
		}
	}
	return out
}

func reportRoot(t *testing.T, keys map[int]rootKey, rows []calibrationRow, frames []cycleFrame, gap float64) {
	pitch := map[[3]int]float64{}
	for _, f := range frames {
		pitch[[3]int{f.key, f.rank, f.tick}] = f.hz
	}
	index := map[[3]int]calibrationRow{}
	for _, r := range rows {
		if r.split == "rank" || r.split == "both" {
			index[[3]int{r.key, r.rank, r.tick}] = r
		}
	}
	t.Logf("root gap %.4f", gap)
	for lo := 28; lo <= 52; lo += 12 {
		var inferred [2]map[int]float64
		for i, tick := range []int{33, 69} {
			inferred[i] = map[int]float64{}
			var trend [2]calibrationPairs
			var forced, clear calibrationPairs
			var negative int
			for k := lo; k < lo+12; k++ {
				a, b := index[[3]int{k, 32, 1}], index[[3]int{k, 32, tick}]
				c, d := index[[3]int{k, 41, 1}], index[[3]int{k, 41, tick}]
				dt := float64(tick-1) * clockHop
				value, ok := linearContrast(a.inferred, b.inferred, c.inferred, d.inferred)
				if !ok {
					continue
				}
				inferred[i][k] = value
				base := keys[k].rigid * dt
				for j, p := range []float64{1, 2} {
					m, valid := rootTransition(a.inferred, b.inferred, c.inferred, d.inferred, p)
					if !valid || j == 1 && math.Abs(value-m.linearDB()) > 1e-8 {
						t.Fatal("invalid transition", k)
					}
					trend[j].add(m.linearDB(), base*20/math.Ln10)
				}
				// Hold linear damping fixed and give cubic slip all available
				// extra attenuation on rank 32. Predict rank 41 on the same key.
				offset := a.inferred/b.inferred - math.Exp(base)
				if offset < 0 {
					negative++
				}
				pred := kit.DB20(math.Exp(base) + max(0., offset)*c.inferred/a.inferred)
				measured := kit.DB20(c.inferred / d.inferred)
				forced.add(measured, pred)
				if a.clear && b.clear && c.clear && d.clear {
					clear.add(measured, pred)
				}
			}
			t.Logf("root key %d end %.2f insufficient weak loss %d", lo, .5+float64(tick)*clockHop, negative)
			trend[0].report(t, "root linear p1")
			trend[1].report(t, "root linear p2")
			forced.report(t, "root cubic 41")
			clear.report(t, "root clear cubic 41")
		}
		if lo == 28 && (len(inferred[0]) != 12 || len(inferred[1]) != 12) {
			t.Fatal("missing bass pairs")
		}
		reportRootForecast(t, index, lo)
		reportRootPitch(t, index, pitch, lo)
		for side := range 2 {
			for q, length := range rootLengths {
				var vals [9][]float64
				var below [2]int
				minOverlap := math.Inf(1)
				for k := lo; k < lo+12; k++ {
					r := keys[k].probes[side][q]
					minOverlap = min(minOverlap, r.overlap)
					for i, v := range []float64{r.cents, r.ratioCents, math.Abs(r.ratioCents), r.share, r.unit} {
						vals[i] = append(vals[i], v)
					}
					for i, dt := range []float64{1.6, 3.4} {
						if y, ok := inferred[i][k]; ok {
							factor := dt * 20 / math.Ln10
							missing := y - factor*r.linear
							if missing < 0 {
								below[i]++
							}
							vals[5+2*i] = append(vals[5+2*i], missing)
							vals[6+2*i] = append(vals[6+2*i], missing/(factor*r.unit))
						}
					}
				}
				var med [9]float64
				for i, v := range vals {
					med[i] = kit.Median(v)
				}
				t.Logf("root %d side %d mm %.1f [cents ratio absRatio share unit missing eta lateMissing lateEta] %.6f negative %v overlap %.3f", lo, side, length, med, below, minOverlap)
			}
		}
	}
}

// Endpoints of ranks 32 and 41 determine each local diagnostic.
// Evaluate ranks 35 and 38 and the unseen late endpoint separately.
func reportRootForecast(t *testing.T, index map[[3]int]calibrationRow, lo int) {
	var mid, late [2]calibrationPairs
	var nonpassive [2]int
	var pairs int
	for k := lo; k < lo+12; k++ {
		get := func(rank, tick int) float64 { return index[[3]int{k, rank, tick}].inferred }
		var steps [2]rootStep
		for j, p := range []float64{1, 2} {
			steps[j], _ = rootTransition(get(32, 1), get(32, 33), get(41, 1), get(41, 33), p)
		}
		if steps[0].p == 0 {
			continue
		}
		pairs++
		valid := true
		for j, m := range steps {
			if m.logSlope < 0 || m.intercept < 0 {
				nonpassive[j]++
				valid = false
			}
		}
		if !valid {
			continue
		}
		for _, rank := range []int{35, 38} {
			a := get(rank, 1)
			if a < get(32, 1) || a > get(41, 1) {
				continue
			}
			for j, m := range steps {
				if b := get(rank, 33); b > 0 {
					mid[j].add(kit.DB20(a/b), kit.DB20(a/m.at(a, 1)))
				}
				if b := get(rank, 69); b > 0 {
					late[j].add(kit.DB20(a/b), kit.DB20(a/m.at(a, 3.4/1.6)))
				}
			}
		}
	}
	t.Logf("root forecast pairs %d nonpassive %v", pairs, nonpassive)
	mid[0].report(t, "root mid p1")
	mid[1].report(t, "root mid p2")
	late[0].report(t, "root late p1")
	late[1].report(t, "root late p2")
}

// Integrate the loading and unloading branches of a weakly softening
// Masing loop. Compare work and in-phase stiffness independently.
func TestHarpRootSoftening(t *testing.T) {
	const w = turn * 50
	const c = .02
	const n = 16384
	for _, a := range []float64{.12, .8} {
		var work, stiffness float64
		f := func(x float64) float64 { return x - c*x*math.Abs(x) }
		for i := range n {
			theta := turn * (float64(i) + .5) / n
			x, dx := a*math.Cos(theta), -a*math.Sin(theta)
			start := a
			if dx > 0 {
				start = -a
			}
			force := f(start) + 2*f((x-start)/2)
			work += force * dx * turn / n
			stiffness += 2 * force * x / (n * a * a)
		}
		extra := w * work / (turn * a * a)
		if e := math.Abs(rootSoftening(w, extra) - (1-stiffness)/2); !(e < 1e-10) {
			t.Fatal(e)
		}
	}
}

// For a weak quadratic softening of the backbone with Masing reversal,
// cycle work = 4*c*A^3/3 and the in-phase stiffness drops by c*A.
// Return the positive fractional depression of natural frequency.
func rootSoftening(w, extra float64) float64 { return 3 * math.Pi * extra / (4 * w) }

// On the cubic hypothesis infer b in dA/dt=-(d+b*A)*A from the
// rank-32 and rank-41 early interval. Compare predicted pitch recovery
// to the H3-12 phase clock. No pitch observation determines b.
func reportRootPitch(t *testing.T, index map[[3]int]calibrationRow, pitch map[[3]int]float64, lo int) {
	for _, ranks := range [][]int{{35, 38}, {41}} {
		var observed, expected, err, zero []float64
		var up int
		for k := lo; k < lo+12; k++ {
			get := func(rank, tick int) float64 { return index[[3]int{k, rank, tick}].inferred }
			m, ok := rootTransition(get(32, 1), get(32, 33), get(41, 1), get(41, 33), 1)
			if !ok || m.logSlope < 0 || m.intercept < 0 {
				continue
			}
			b := m.intercept / 1.6
			if m.logSlope != 0 {
				b *= m.logSlope / math.Expm1(m.logSlope)
			}
			for _, rank := range ranks {
				a, last := get(rank, 1), get(rank, 69)
				if a == 0 || last == 0 || a < get(32, 1) || a > get(41, 1) {
					continue
				}
				y := 1200 * math.Log2(pitch[[3]int{k, rank, 69}]/pitch[[3]int{k, rank, 1}])
				pred := 1200 / math.Ln2 * rootSoftening(turn*kit.PitchHz(k), b*(a-last))
				if y > 0 {
					up++
				}
				observed = append(observed, y)
				expected = append(expected, pred)
				err = append(err, math.Abs(pred-y))
				zero = append(zero, math.Abs(y))
			}
		}
		t.Logf("root pitch %d ranks %v n %d up %d cents observed %.4f predicted %.4f absolute error %.4f zero %.4f", lo, ranks, len(observed), up, kit.Median(observed), kit.Median(expected), kit.Median(err), kit.Median(zero))
	}
}

// Cross-check the apparent late recovery with a harmonic excluded
// from the H3-12 cycle clock. The prepared bass panel is sufficient.
func TestLowHarpRootClock(t *testing.T) {
	if os.Getenv("LOW_ROOT") == "" || os.Getenv("HARP_ROOT") != "1" {
		t.Skip()
	}
	for _, ranks := range [][]int{{35, 38}, {41}} {
		var glide, diff []float64
		for k := 28; k < 40; k++ {
			for _, rank := range ranks {
				s := lowStrike{Key: k, Rank: rank}
				x := kit.ReadF32(s.path())
				x = x[:min(len(x), 5*sr)]
				p := phaseBands(x, kit.PitchHz(k))
				y := 1200 * math.Log2(inspectHz(p, 2, 3.90, 4.00)/inspectHz(p, 2, .50, .60))
				var early, late float64
				for _, f := range cycleTake(s, x) {
					if f.tick == 1 {
						early = f.hz
					}
					if f.tick == 69 {
						late = f.hz
					}
				}
				if !math.IsNaN(y) && early > 0 && late > 0 {
					glide = append(glide, y)
					diff = append(diff, math.Abs(y-1200*math.Log2(late/early)))
				}
			}
		}
		if len(glide) == 0 {
			t.Fatal("missing H2 pitch estimates")
		}
		t.Logf("bass ranks %v n %d H2 change %.4f cents absolute difference from H3–12 %.4f", ranks, len(glide), kit.Median(glide), kit.Median(diff))
	}
}

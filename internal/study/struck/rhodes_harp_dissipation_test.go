package struck

import (
	"math"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestHarpDissipationSum(t *testing.T) {
	law := modeLoss{.103, .89, 1.1, .32, .09, 256}
	strain := modeStrain{.95, .049, .0003, .0007}
	for _, hz := range []float64{41, 110, 347} {
		m := forkCoordinate{omega: turn * hz, v: .12}
		m.decay, m.energyLoss = law.rates(m.omega, strain)
		h := mountHandoff{state: []forkCoordinate{m}, TimeMS: 9}
		a := mechanicalEnvelope(h, .55)
		b := mechanicalEnvelope(h, 3.95)
		p := dissipationDB(law, strain, m.omega, a, 3.4)
		if d := p.total() - 20*math.Log10(a/b); !(math.Abs(d) < 1e-10) {
			t.Errorf("sum error %g dB at %g Hz", d, hz)
		}
		if !(p.tine > 0 && p.bar > 0 && p.translation > 0 && p.rotation > 0 && p.extra > 0) {
			t.Fatal(p)
		}
	}
}

func TestHarpDissipationContrast(t *testing.T) {
	// Recover linear attenuation from two different launches with
	// unknown common pickup units, including a pure linear decay.
	for _, b := range []float64{0, .35, 2.5} {
		for _, scale := range []float64{.014, 1, 25} {
			const d, dt = .16, 3.4
			advance := func(a float64) float64 {
				return a * math.Exp(-d*dt) / math.Sqrt(1+b*a*a*(-math.Expm1(-2*d*dt))/d)
			}
			got, ok := linearContrast(.4*scale, advance(.4)*scale, scale, advance(1)*scale)
			if !ok || !(math.Abs(got-20*d*dt/math.Ln10) < 1e-10) {
				t.Fatal(b, scale, got, ok)
			}
			check := intermediateEnd(.4*scale, advance(.4)*scale, scale, advance(1)*scale, .7*scale)
			if !(math.Abs(check/(advance(.7)*scale)-1) < 1e-10) {
				t.Fatal("intermediate excursion", check)
			}
		}
	}
	if _, ok := linearContrast(.5, .2, .51, .21); ok {
		t.Fatal("nearly equal starts")
	}
	if _, ok := linearContrast(.5, .21, 1, .2); ok {
		t.Fatal("crossing trajectories")
	}
}

// Positive dB of amplitude lost on the actual frozen trajectory.
// The first four terms are constant rates. Integrate the remaining
// b*(omega*amplitude)^2 exactly from the motion at the first center.
type dissipation struct {
	tine, bar, translation, rotation, extra float64
}

func (p dissipation) linear() float64 { return p.tine + p.bar + p.translation + p.rotation }
func (p dissipation) total() float64  { return p.linear() + p.extra }

func dissipationDB(law modeLoss, s modeStrain, w, start, dt float64) dissipation {
	d, b := law.rates(w, s)
	linear := func(part modeStrain) float64 {
		rate, _ := law.rates(w, part)
		return rate * dt * 20 / math.Ln10
	}
	integral := 2 * dt
	if d > 0 {
		integral = -math.Expm1(-2*d*dt) / d
	}
	return dissipation{
		tine:        linear(modeStrain{Tine: s.Tine}),
		bar:         linear(modeStrain{Bar: s.Bar}),
		translation: linear(modeStrain{Translation: s.Translation}),
		rotation:    linear(modeStrain{Rotation: s.Rotation}),
		extra:       10 * math.Log1p(b*w*w*start*start*integral) / math.Ln10,
	}
}

// With x = 1/amplitude², x(end) = exp(2*d*dt)*x(start) + constant.
// The constant cancels between two strikes of the same key. Retain
// negative estimates, which flag a mismatch with passive damping.
func linearContrast(weak0, weak1, strong0, strong1 float64) (float64, bool) {
	if !(weak0 > 0 && weak1 > 0 && strong0 >= weak0*math.Pow(10, 3./20) && strong1 > weak1) {
		return 0, false
	}
	diff := func(a, b float64) float64 { return 1/(a*a) - 1/(b*b) }
	return 10 * math.Log10(diff(weak1, strong1)/diff(weak0, strong0)), true
}

// Check the affine relation on ranks 35 and 38 without using their
// final excursions to estimate either the slope or the intercept.
func intermediateEnd(weak0, weak1, strong0, strong1, start float64) float64 {
	x := func(v float64) float64 { return 1 / (v * v) }
	f := (x(start) - x(weak0)) / (x(strong0) - x(weak0))
	return 1 / math.Sqrt((1-f)*x(weak1)+f*x(strong1))
}

type lossInterval struct {
	start, end calibrationRow
	parts      dissipation
	observed   float64
}

func (r lossInterval) clear() bool { return r.start.clear && r.end.clear }

func reportDissipation(t *testing.T, panel []lowStrike, handoffs map[[2]int]mountHandoff, rows []calibrationRow) {
	index := make(map[[3]int]calibrationRow)
	for _, r := range rows {
		if r.split == "rank" || r.split == "both" {
			index[[3]int{r.key, r.rank, r.tick}] = r
		}
	}
	// Include a shorter window to check the influence of missing tails.
	for _, end := range []int{69, 33} {
		dt := float64(end-1) * clockHop
		by := make(map[[2]int]lossInterval)
		for _, s := range panel {
			a, ok := index[[3]int{s.Key, s.Rank, 1}]
			b, okEnd := index[[3]int{s.Key, s.Rank, end}]
			if !ok || !okEnd {
				continue
			}
			id := [2]int{s.Key, s.Rank}
			m := handoffs[id].state[0]
			mode := s.Voice.v.modes[0]
			strain := mode.strain
			if end == 33 && s.Rank == 41 {
				t.Logf("key %d fundamental %.2f tuned %.2f strain [tine bar translation rotation] %.7f",
					s.Key, mode.Hz, m.omega/turn, []float64{strain.Tine, strain.Bar, strain.Translation, strain.Rotation})
			}
			p := dissipationDB(s.Loss, strain, m.omega, a.mechanical, dt)
			if err := p.total() - kit.DB20(a.mechanical/b.mechanical); !(math.Abs(err) < 1e-9) {
				t.Fatal("inconsistent free decay", id, err)
			}
			by[id] = lossInterval{a, b, p, kit.DB20(a.inferred / b.inferred)}
		}
		t.Logf("loss 0.55 to %.2f s, %d strikes", .55+dt, len(by))
		for lo := 28; lo <= 64; lo += 12 {
			hi := min(lo+11, 71)
			reportLossGroup(t, by, lo, hi, 0)
			if lo == 28 {
				reportLossGroup(t, by, lo, hi, 41)
			}
			for k := lo; k <= hi; k++ {
				reportLossGroup(t, by, k, k, 0)
			}
		}
	}
}

func reportLossGroup(t *testing.T, by map[[2]int]lossInterval, lo, hi, rank int) {
	var values [10][]float64
	var belowLinear, belowSupport, belowTine, belowMount, belowRotation, belowTranslation int
	var linear, clearLinear, rankChange, intermediate calibrationPairs
	var nonPassive, outside, supportOver int
	for k := lo; k <= hi; k++ {
		for _, r := range []int{32, 35, 38, 41} {
			pair, ok := by[[2]int{k, r}]
			if !ok || rank != 0 && r != rank {
				continue
			}
			p, y := pair.parts, pair.observed
			support := p.bar + p.translation + p.rotation
			for i, x := range []float64{y, p.total(), p.tine, p.bar, p.translation, p.rotation, p.extra, p.linear(), y - p.linear(), y - p.total()} {
				values[i] = append(values[i], x)
			}
			if y < p.linear() {
				belowLinear++
			}
			if y < support {
				belowSupport++
			}
			if y < p.tine {
				belowTine++
			}
			if y < p.translation+p.rotation {
				belowMount++
			}
			if y < p.rotation {
				belowRotation++
			}
			if y < p.translation {
				belowTranslation++
			}
		}
		if rank != 0 {
			continue
		}
		a, ok := by[[2]int{k, 32}]
		b, strong := by[[2]int{k, 41}]
		if !ok || !strong {
			continue
		}
		if math.Abs(a.parts.linear()-b.parts.linear()) > 1e-10 {
			t.Fatal("rank-dependent linear loss", k)
		}
		rankChange.add(b.observed-a.observed, b.parts.extra-a.parts.extra)
		if d, valid := linearContrast(a.start.inferred, a.end.inferred, b.start.inferred, b.end.inferred); valid {
			linear.add(d, a.parts.linear())
			if d < 0 || b.observed < a.observed {
				nonPassive++
			}
			if d < a.parts.bar+a.parts.translation+a.parts.rotation {
				supportOver++
			}
			if a.clear() && b.clear() {
				clearLinear.add(d, a.parts.linear())
			}
			for _, r := range []int{35, 38} {
				if c, ok := by[[2]int{k, r}]; ok {
					if c.start.inferred < a.start.inferred || c.start.inferred > b.start.inferred {
						outside++
						continue
					}
					last := intermediateEnd(a.start.inferred, a.end.inferred, b.start.inferred, b.end.inferred, c.start.inferred)
					intermediate.add(c.observed, kit.DB20(c.start.inferred/last))
				}
			}
		}
	}
	if len(values[0]) == 0 {
		return
	}
	var median [10]float64
	for i, v := range values {
		median[i] = kit.Median(v)
	}
	t.Logf("MIDI %d-%d rank %d n %d loss dB [obs model tine bar trans rot extra linear obs-linear obs-model] %.4f below linear/support/tine/mount/rot/trans %d/%d/%d/%d/%d/%d", lo, hi, rank, len(values[0]), median, belowLinear, belowSupport, belowTine, belowMount, belowRotation, belowTranslation)
	if hi-lo > 3 {
		rankChange.report(t, "extra attenuation 41 minus 32")
		linear.report(t, "linear attenuation from ranks 32 and 41")
		clearLinear.report(t, "clear linear attenuation")
		intermediate.report(t, "intermediate attenuation")
		t.Logf("inconsistent with passivity %d support exceeds inferred linear %d outside launch interval %d", nonPassive, supportOver, outside)
	}
}

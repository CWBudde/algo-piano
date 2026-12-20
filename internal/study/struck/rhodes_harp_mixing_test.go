package struck

import (
	"math"
	"math/cmplx"
	"os"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestHarpMixingExpansion(t *testing.T) {
	p := coupledPickup{offset: .22, gap: .5, shortening: 120, linkage: .00055}
	for _, q := range []float64{-.002, 0, .001} {
		const u, r, w = .8, .00012, -.36
		z := mixingEMF(p, q, []float64{0, r}, []float64{u, w})
		exact := func(x float64) float64 {
			b := p.field(q+x*r, q)
			return -p.linkage * (b.sense[0]*(u+x*w) + b.sense[1]*u)
		}
		const h = 1e-4
		want := exact(0) + (exact(h)-exact(-h))/(2*h)
		if math.Abs(z.first-want) > 1e-10 || math.Abs(z.separate-exact(1)) > 1e-14 || z.base != exact(0) {
			t.Fatal(q, z, want)
		}
		zero := mixingEMF(p, q, []float64{0}, []float64{u})
		if zero.first != zero.base || zero.separate != zero.base {
			t.Fatal(zero)
		}
	}
}

func TestHarpMixingTones(t *testing.T) {
	p := coupledPickup{offset: .22, gap: .5, linkage: .00055}
	const a, b = 1350., 2375.
	measure := func(amp float64) float64 {
		cross := make([]float64, closureWidth)
		for i := range cross {
			u := turn * float64(i) / sr
			x, y := amp*math.Sin(a*u), amp*math.Sin(b*u)
			v, w := amp*turn*a*math.Cos(a*u), amp*turn*b*math.Cos(b*u)
			z := mixingEMF(p, 0, []float64{0, x, y}, []float64{0, v, w})
			cross[i] = -p.linkage*p.field(x+y, 0).sense[0]*(v+w) - z.separate
		}
		lo, hi := cmplx.Abs(closureTone(cross, b-a)), cmplx.Abs(closureTone(cross, b+a))
		if !(lo > 0 && math.Abs(hi/lo-(b+a)/(b-a)) < .001 && cmplx.Abs(closureTone(cross, a)) < .01*lo) {
			t.Fatal(lo, hi)
		}
		return hi
	}
	if scale := measure(1e-6) / measure(.5e-6); math.Abs(scale-4) > .001 {
		t.Fatal(scale)
	}
}

func TestHarpMixingTrajectory(t *testing.T) {
	a, f := syntheticHarpStrike()
	y := mixingTrace(a, f, 4)
	sys, _ := f.system(a, 4)
	ref := sys.render(a.s, 4, len(y.full)).audio
	if !slices.Equal(ref, y.full) || !(kit.RMS(kit.Sub(y.full, y.first)) > 0) {
		t.Fatal("changed motion or no nonlinear correction")
	}
	// With one higher displacement all its nonlinear terms belong
	// to the separate response, including the circuit dynamics.
	for j := 2; j < len(f.contact.primary); j++ {
		f.contact.primary[j] = 0
	}
	one := mixingTrace(a, f, 4)
	if !(kit.RMS(kit.Sub(one.full, one.separate)) < 1e-10*kit.RMS(one.full)) {
		t.Fatal("spurious cross-mode voltage")
	}
}

func TestHarpMixingGain(t *testing.T) {
	x := make([]float64, 2*closureWidth)
	for i := range x {
		u := turn * float64(i) / sr
		x[i] = math.Sin(250*u) + .1*math.Sin(3000*u) + .02*math.Sin(4125*u)
	}
	collect := familyCollector(59, branchTarget)
	sim := collect(x)
	y := mixingSignals{base: kit.Scaled(x, .8), first: kit.Scaled(x, .9), separate: kit.Scaled(x, .95), full: x}
	power := etiPowerWindow(closureWidth, mixingFFT)
	for _, gain := range []float64{.01, -3} {
		rec := collect(kit.Scaled(x, gain))
		bands := mixingBands(power, rec, sim, y, 0)
		for _, s := range bands {
			if !(s[6] < -250 && math.Abs(s[3]-s[1]+20) < 1e-8 && math.Abs(s[7]-s[3]) < 1e-8) {
				t.Fatal(gain, s)
			}
		}
		if !(bands[1][0] < bands[0][0]-12) {
			t.Fatal("harmonic mask", bands)
		}
	}
}

type mixingVoltages struct{ base, first, separate, slope float64 }

// Keep the fundamental nonlinear. Expand flux in the remaining
// displacements, then take its time derivative, including the changing
// slope along the fundamental. q already includes geometric retraction.
func mixingEMF(p coupledPickup, q float64, x, v []float64) (z mixingVoltages) {
	u := v[0]
	b := p.field(q, q)
	z.slope = p.linkage * b.sense[0]
	z.base = -p.linkage * (b.sense[0]*u + b.sense[1]*u)
	const h = coupledWidth * 1e-5
	ds := (p.field(q+h, q+h).sense[0] - p.field(q-h, q-h).sense[0]) / (2 * h)
	z.first = z.base - z.slope*kit.Sum(v[1:]) - p.linkage*ds*u*kit.Sum(x[1:])
	// Each higher mode gets the exact field in the presence of the
	// fundamental alone. Subtract the common voltage once per increment.
	z.separate = z.base
	for j := 1; j < len(x); j++ {
		if x[j] == 0 && v[j] == 0 {
			continue
		}
		a := p.field(q+x[j], q)
		z.separate += -p.linkage*(a.sense[0]*(u+v[j])+a.sense[1]*u) - z.base
	}
	return
}

type mixingSignals struct {
	base, first, separate, full []float64
	slope                       [2][]float64
}

// Only the full signal drives the mechanical feedback. All observations
// share the midpoint positions, velocities, polarity and electrical load.
func mixingTrace(a siTarget, f strikeFork, sub int) (y mixingSignals) {
	sys, _ := f.system(a, sub)
	p := sys.k.pickup
	q := make([]float64, len(sys.modes))
	probe := attackProbe{velocity: make([]float64, len(q))}
	for _, x := range []*[]float64{&y.base, &y.first, &y.separate, &y.full, &y.slope[0], &y.slope[1]} {
		*x = make([]float64, 2*closureWidth)
	}
	sign := 1.
	if a.s.Voice.m.Tine.Base.Orbit.Fields["both"].reversed {
		sign = -1
	}
	var circuits [3]coupledCircuit
	outputs := [4][]float64{y.base, y.first, y.separate, y.full}
	for i := range y.full {
		var sums [4]float64
		for range sub {
			for j := 1; j < len(q); j++ {
				m := &sys.modes[j]
				q[j] = sys.speed * sys.weights[j] * (m.free.qq*m.q + m.free.qv*m.v)
			}
			sums[3] += sys.observedStep(&probe)
			z := mixingEMF(p, probe.fund, q, probe.velocity)
			y.slope[0][i] += z.slope / float64(sub)
			y.slope[1][i] += p.linkage * p.field(probe.tip, probe.fund).sense[0] / float64(sub)
			for j, e := range [3]float64{z.base, z.first, z.separate} {
				_, line := circuits[j].advance(sys.n, e, sys.dt)
				sums[j] += 10000 * line
			}
		}
		for j, x := range outputs {
			x[i] = sign * sums[j] / float64(sub)
		}
	}
	for _, x := range outputs {
		lowCircuit{hp: true}.apply(x, x)
	}
	return
}

// Use the same frequency bins and one opening RMS per strike for all
// readouts. The second row excludes the harmonics of both pitches.
const mixingFFT = 8192

func mixingBands(power func([]float64) []float64, rec, sim stageStrike, y mixingSignals, window int) [2][9]float64 {
	start := window * closureWidth
	rr, srms := kit.RMS(rec.x[:opening]), kit.RMS(y.full[:opening])
	signals := [][]float64{rec.x, y.full, y.first, y.separate, kit.Sub(y.full, y.base), kit.Sub(y.full, y.first), kit.Sub(y.separate, y.first), kit.Sub(y.full, y.separate)}
	var bins [8][]float64
	for j, x := range signals {
		bins[j] = slices.Clone(power(x[start:]))
	}
	var sums [2][9]float64
	for i := range bins[0] {
		hz := float64(i) * sr / mixingFFT
		if hz < 2000 || hz > 6000 {
			continue
		}
		off := true
		for _, pitch := range []float64{rec.frames[window].Pitch, sim.frames[window].Pitch} {
			if math.Abs(hz-math.Round(hz/pitch)*pitch) < 2.5*sr/closureWidth {
				off = false
			}
		}
		for j := range sums {
			if j == 1 && !off {
				continue
			}
			s := &sums[j]
			ref := math.Sqrt(bins[0][i]) / rr
			s[0] += ref * ref
			s[1] += bins[1][i] / (srms * srms)
			for h, b := range bins[4:] {
				s[2+h] += b[i] / (srms * srms)
			}
			for h, b := range bins[1:4] {
				d := math.Sqrt(b[i])/srms - ref
				s[6+h] += d * d
			}
		}
	}
	for j, s := range sums {
		// Recorded and full levels, higher-mode contribution, total,
		// self and cross corrections, then magnitude errors vs recording.
		for i, v := range s {
			sums[j][i] = 10 * math.Log10(max(1e-30, v))
		}
	}
	return sums
}

// Compare contributions at both measured frequencies, even when the
// simulator fails the peak gate. Do not align or fit phases to ETI.
func mixingPair(y mixingSignals, x []float64, a, b float64) (db [6]float64) {
	rms := kit.RMS(y.full[:opening])
	for j, v := range [][]float64{x, y.full, y.first, kit.Sub(y.full, y.first), kit.Sub(y.separate, y.first), kit.Sub(y.full, y.separate)} {
		gain := rms
		if j == 0 {
			gain = kit.RMS(x[:opening])
		}
		w := v[:closureWidth]
		db[j] = kit.DB20(math.Sqrt2 * math.Hypot(cmplx.Abs(closureTone(w, a)), cmplx.Abs(closureTone(w, b))) / (.42 * (closureWidth - 1) * gain))
	}
	return
}

// Subtract within a strike before taking the median across keys and ranks.
type mixingPanel [11][13][2][2][9]float64

func (panel *mixingPanel) report(t *testing.T, model int) {
	for w := range 2 {
		for mask := range 2 {
			var excess, total, self, cross, change, held, hard []float64
			for _, key := range panel {
				for j, row := range key {
					s := row[w][mask]
					if !kit.Finite(s[:]) || s[0] == 0 && s[1] == 0 {
						t.Fatalf("invalid or missing measurement %v", s)
					}
					excess = append(excess, s[1]-s[0])
					total = append(total, s[3]-s[1])
					self = append(self, s[4]-s[1])
					cross = append(cross, s[5]-s[1])
					change = append(change, s[6]-s[7])
					if familyHeld(j + 30) {
						held = append(held, s[6]-s[7])
					}
					if j+30 >= 38 {
						hard = append(hard, s[6]-s[7])
					}
				}
			}
			t.Logf("model %d window %d mask %d dB excess %.3f total %.3f self %.3f cross %.3f error change %.4f reserved %.4f high %.4f",
				model, w, mask, kit.Median(excess), kit.Median(total), kit.Median(self), kit.Median(cross), kit.Median(change), kit.Median(held), kit.Median(hard))
		}
	}
}

func TestLowHarpMixing(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("LOW_ZIP") == "" || os.Getenv("HARP_MIXING") != "1" {
		t.Skip()
	}
	params, law := circuitParams(root)
	byKey, read := stagePanel(t, root)
	ref := strikeReference(params, law, 61, false)[1]
	var panels [2]mixingPanel
	t.Log("key rank model substeps | bands: window mask [ETI full higher correction self cross errorFull errorFirst errorSeparate]")
	t.Log("gates: lower and upper [ETI first separate full] | pair/upper: [ETI full first correction self cross] | probe: slope reserved score error")
	kit.Parallel(11, 4, func(i int) {
		k := 53 + i
		models := strikeReference(params, law, k, false)
		target := lowerTarget(ref, models[1])
		collect := familyCollector(k, target)
		rec := familyRecordings(byKey[i], read, collect)
		power := etiPowerWindow(closureWidth, mixingFFT)
		for h, model := range models {
			for j, a := range byKey[i] {
				rank := a.s.Rank
				r := rec[j]
				rf := r.frames[0]
				for _, sub := range []int{4, 8} {
					if sub == 8 && rank != 41 {
						continue
					}
					y := mixingTrace(a, model, sub)
					sim := collect(etiReference.voltage(y.full))
					for w := range 2 {
						bands := mixingBands(power, r, sim, y, w)
						if sub == 4 {
							panels[h][i][j][w] = bands
						}
						for mask, s := range bands {
							t.Logf("bands %d %d %d %d %d %d %.6f", k, rank, h, sub, w, mask, s)
						}
					}
					var lower, upper [4]bool
					for m, frame := range []harpFrame{rf, collect(y.first).frames[0], collect(y.separate).frames[0], sim.frames[0]} {
						lower[m] = lowerMatch(frame, target).both
						_, upper[m] = branchHits(frame, target)
					}
					t.Logf("gates %d %d %d %d %t %t", k, rank, h, sub, lower, upper)
					if p := lowerMatch(rf, target); p.both {
						t.Logf("pair %d %d %d %d %.4f", k, rank, h, sub, mixingPair(y, r.x, p.lo.Hz, p.hi.Hz))
					}
					if k == 61 && upper[0] {
						t.Logf("upper %d %d %d %d %.4f", k, rank, h, sub, mixingPair(y, r.x, target+rf.Pitch, target+2*rf.Pitch))
					}
					// Freeze the source positions from the previous lower companion
					// study. The only change is the trajectory used for the flux slope.
					lo, found := nearbyPeak(recurringLines(rf), target-2*rf.Pitch, 12)
					source, selected := map[int]int{60: 0, 61: 1, 62: -1}[k]
					if !found || !selected {
						continue
					}
					center := lo.Hz + rf.Pitch
					x := lowerRead(r.x[:closureWidth], center, rf.Pitch)
					for m, slope := range y.slope {
						g := lowerWideSlope(slope[:closureWidth], sim.x[:closureWidth], sim.frames[0].Pitch).local()
						v := g.pattern(center, rf.Pitch, source)
						_, score := lowerProjection(x, v, -1)
						t.Logf("probe %d %d %d %d %d %t %.6f %.6f", k, rank, h, sub, m, familyHeld(rank), score, lowerError(x, v))
					}
				}
			}
		}
	})
	for h := range panels {
		panels[h].report(t, h)
	}
}

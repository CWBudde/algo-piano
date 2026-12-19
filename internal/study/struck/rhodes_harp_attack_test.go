package struck

import (
	"math"
	"os"
	"testing"

	algofft "github.com/cwbudde/algo-fft"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func syntheticHarpStrike() (siTarget, strikeFork) {
	const k = 55
	p := pilotParams{Mount: 395000, SpringLocation: .85, SpringGrams: .162, Strike: .37, Width: .03}
	v, m, q := pilotVoice(k, p, 24)
	v.relax = &relaxTip{.9, .0001}
	law := m.Models["both"]
	law.Exponent = 1.5
	m.Models["both"] = law
	s := lowStrike{Key: k, Rank: 41, Voice: stagedVoice{v: v, m: m, q: q}, Loss: modeLoss{Translation: 1, Rotation: .39, Tine110: .15, Bar: 1, Energy: 256}}
	a := siTarget{s: s, key: coupledKey{pickup: coupledPickup{offset: .22, gap: .5, energy: 42e-6, linkage: .00055}}, scale: 118, zone: 1}
	f := makeStrikeFork(pilotAssembly(k, p), k, 24, p.Strike, s.Loss)
	return a, f
}

func TestHarpAttackTrace(t *testing.T) {
	a, f := syntheticHarpStrike()
	s := a.s
	for _, sub := range []int{4, 8} {
		sys, h := f.system(a, sub)
		v0 := h.v
		trace := traceAttack(sys, h, sub)
		other, _ := f.system(a, sub)
		ref := other.render(s, sub, opening).audio
		if s.Voice.m.Tine.Base.Orbit.Fields["both"].reversed {
			for i := range ref {
				ref[i] *= -1
			}
		}
		if !(kit.RMS(kit.Sub(trace.output, ref))/kit.RMS(ref) < 1e-12) {
			t.Fatal("probe perturbed trajectory")
		}
		if !(math.Abs(kit.Sum(trace.force)/sr-h.mass*(v0-h.v)) < 1e-12) {
			t.Fatal("impulse mismatch")
		}
		if !(trace.emfError < 1e-10 && trace.lineError < 1e-10) {
			t.Fatal("voltage reconstruction", trace.emfError, trace.lineError)
		}
	}
}

func TestHarpAttackSpectrum(t *testing.T) {
	band := attackSpectrum()
	x := make([]float64, sr/10)
	x[0] = 1
	if !(band(x) > 0) {
		t.Fatal("missed onset")
	}
	for i := range x {
		x[i] = math.Sin(turn * 3000 * float64(i) / sr)
	}
	if power := band(x); !(math.Abs(power-.5) < 1e-3) {
		t.Fatal(power)
	}
	for i := range x {
		x[i] = math.Sin(turn * 300 * float64(i) / sr)
	}
	// A hard start has real broadband content. Check rejection on
	// the same 300 Hz tone with a smooth onset as well.
	hard := band(x)
	for i := range sr / 50 {
		x[i] *= .5 * (1 - math.Cos(math.Pi*float64(i)/(sr/50-1)))
	}
	if soft := band(x); !(soft < 1e-10 && soft < hard && hard < 1e-5) {
		t.Fatal(hard, soft)
	}
}

// All velocities are vertical contributions at the tip, in m/s.
type attackProbe struct {
	tip, fund, emf float64
	velocity       []float64
}

type attackTrace struct {
	force, tip, velocity, emf, output []float64
	primary, rest                     []float64
	modes                             [][]float64
	emfError, lineError               float64
}

// The diagnostic channels never change the motion. Decompose the
// induced voltage along the actual trajectory into a fundamental
// flux derivative and the remainder, including cross terms. Running
// both through the linear load must reproduce the line voltage.
func traceAttack(sys *coupledSystem, h *siHammer, sub int) attackTrace {
	const count = sr / 10
	buf := func() []float64 { return make([]float64, count) }
	a := attackTrace{force: buf(), tip: buf(), velocity: buf(), emf: buf(), output: make([]float64, opening), primary: buf(), rest: buf(), modes: make([][]float64, len(sys.modes))}
	for i := range a.modes {
		a.modes[i] = buf()
	}
	probe := attackProbe{velocity: make([]float64, len(sys.modes))}
	p := sys.k.pickup
	var main, residual coupledCircuit
	var emfEnergy, lineEnergy float64
	for i := range a.output {
		var line float64
		for range sub {
			if i >= count {
				line += sys.step()
				continue
			}
			v0 := h.v
			y := sys.observedStep(&probe)
			line += y
			a.force[i] += h.mass * (v0 - h.v) / sys.dt / float64(sub)
			a.tip[i] += probe.tip / float64(sub)
			a.emf[i] += probe.emf / float64(sub)
			var vel float64
			for j, v := range probe.velocity {
				a.modes[j][i] += v / float64(sub)
				vel += v
			}
			a.velocity[i] += vel / float64(sub)
			f := p.field(probe.tip, probe.fund)
			e := -p.linkage * (f.sense[0]*vel + f.sense[1]*probe.velocity[0])
			f0 := p.field(probe.fund, probe.fund)
			e0 := -p.linkage * (f0.sense[0] + f0.sense[1]) * probe.velocity[0]
			_, x0 := main.advance(sys.n, e0, sys.dt)
			_, xr := residual.advance(sys.n, e-e0, sys.dt)
			a.primary[i] += 10000 * x0 / float64(sub)
			a.rest[i] += 10000 * xr / float64(sub)
			a.emfError += math.Pow(probe.emf-e, 2)
			a.lineError += math.Pow(y-10000*(x0+xr), 2)
			emfEnergy += probe.emf * probe.emf
			lineEnergy += y * y
		}
		a.output[i] = line / float64(sub)
	}
	a.emfError = math.Sqrt(a.emfError / emfEnergy)
	a.lineError = math.Sqrt(a.lineError / lineEnergy)
	kit.Assert(sys.hammer == nil && h.v < 0 && h.active > 0 && a.emfError < 1e-10 && a.lineError < 1e-10, "invalid attack trace")
	for _, x := range [][]float64{a.output, a.primary, a.rest} {
		lowCircuit{hp: true}.apply(x, x)
	}
	return a
}

// Preserve the force impulse at time zero. Only taper the last
// 20 ms of the 100 ms trace. Integrate [2,6) kHz at 48 kHz.
func attackSpectrum() func([]float64) float64 {
	const n = 8192
	w := make([]float64, sr/10)
	for i := range w {
		w[i] = 1
		if i >= sr*8/100 {
			w[i] = .5 * (1 + math.Cos(math.Pi*float64(i-sr*8/100)/(sr/50-1)))
		}
	}
	plan := kit.Must(algofft.NewPlanReal64(n))
	var buf [n]float64
	var bins [n/2 + 1]complex128
	scale := 2 / (float64(n) * kit.Energy(w))
	return func(x []float64) float64 {
		for i, q := range w {
			buf[i] = q * x[i]
		}
		clear(buf[len(w):])
		kit.Check(plan.Forward(bins[:], buf[:]))
		var power float64
		for _, z := range bins[(2000*n+sr-1)/sr : 6000*n/sr] {
			power += real(z)*real(z) + imag(z)*imag(z)
		}
		return scale * power
	}
}

// RMS in 2–6 kHz before any gain matching. Log changes between
// geometries are meaningful within each channel, not across units.
type attackReadout struct {
	force, displacement, velocity, emf, output, opening, oldMetric float64
	fundamental, other, cross                                      float64
	peak, impulse, dominant, modeShare, tine, partialForce         float64
}

func attackRead(a attackTrace, sys *coupledSystem, h *siHammer, band func([]float64) float64) attackReadout {
	db := func(x []float64) float64 { return kit.DB20(math.Sqrt(band(x))) }
	r := attackReadout{force: db(a.force), displacement: db(a.tip), velocity: db(a.velocity), emf: db(a.emf), output: db(a.output), opening: kit.DB20(kit.RMS(a.output)), peak: h.peak, impulse: kit.Sum(a.force) / sr}
	r.oldMetric = attackHann(a.output)
	total := band(a.output)
	r.fundamental = band(a.primary) / total
	r.other = band(a.rest) / total
	r.cross = 1 - r.fundamental - r.other
	var peak, sum float64
	for i, x := range a.modes {
		p := band(x)
		sum += p
		if p > peak {
			peak = p
			r.dominant = sys.modes[i].omega / turn
		}
	}
	r.modeShare = peak / sum
	r.partialForce = attackFourier(a.force, r.dominant)
	return r
}

// Force spectrum at a particular modal frequency. Express amplitude
// relative to the zero-frequency impulse for the same strike.
func attackFourier(force []float64, hz float64) float64 {
	var re, im float64
	for i, v := range force {
		if v == 0 {
			continue
		}
		s, c := math.Sincos(turn * float64(i) * hz / sr)
		re += v * c
		im += v * s
	}
	return kit.DB20(math.Hypot(re, im) / kit.Sum(force))
}

func attackHann(x []float64) float64 {
	p := etiPowerWindow(4096, 4096)(x)
	return kit.DB20(math.Sqrt(kit.Sum(p[171:512]) / kit.Power(x[:opening])))
}

type attackPair struct {
	key, rank                                     int
	stages                                        [2]attackReadout
	ref, refHann, forceAtOld, emfError, lineError float64
}

func captureAttack(target siTarget, read func(lowStrike) []float64, models [2]strikeFork, sub int) attackPair {
	s := target.s
	band := attackSpectrum()
	rec := read(s)
	r := attackPair{key: s.Key, rank: s.Rank, ref: kit.DB20(math.Sqrt(band(rec) / kit.Power(rec[:opening]))), refHann: attackHann(rec)}
	for j, f := range models {
		if j == 1 && models[0].pole == f.pole {
			r.stages[1] = r.stages[0]
			r.forceAtOld = r.stages[0].partialForce
			break
		}
		sys, h := f.system(target, sub)
		v0 := h.v
		a := traceAttack(sys, h, sub)
		b := attackRead(a, sys, h, band)
		for i, m := range sys.modes {
			if m.omega/turn == b.dominant {
				b.tine = f.contact.modes[i].strain.Tine
				break
			}
		}
		kit.Assert(math.Abs(b.impulse-h.mass*(v0-h.v)) < 1e-12 && h.depth < impactReference*math.Pow(impactLimit/h.tip.Law.Width, 2), "invalid impulse or depth")
		r.stages[j] = b
		r.emfError = max(r.emfError, a.emfError)
		r.lineError = max(r.lineError, a.lineError)
		if j == 1 {
			r.forceAtOld = attackFourier(a.force, r.stages[0].dominant)
		}
	}
	return r
}

func reportAttack(t *testing.T, rows []attackPair, lo, hi, rank int) {
	t.Helper()
	var delta [11][]float64
	var share [2][5][]float64
	var measured, hann strikeMetric
	var maxEmf, maxLine float64
	for _, r := range rows {
		if r.key < lo || r.key > hi || rank != 0 && r.rank != rank {
			continue
		}
		a, b := r.stages[0], r.stages[1]
		maxEmf, maxLine = max(maxEmf, r.emfError), max(maxLine, r.lineError)
		measured.add(r.ref, a.output-a.opening, b.output-b.opening)
		hann.add(r.refHann, a.oldMetric, b.oldMetric)
		step := [...]float64{b.force - a.force, b.displacement - a.displacement, b.velocity - a.velocity, b.emf - a.emf, b.output - a.output, b.opening - a.opening, b.output - a.output - (b.opening - a.opening), b.oldMetric - a.oldMetric, kit.DB20(b.impulse / a.impulse), r.forceAtOld - a.partialForce, b.partialForce - a.partialForce}
		for j, d := range step {
			kit.Assert(!math.IsNaN(d) && !math.IsInf(d, 0), "invalid spectrum")
			delta[j] = append(delta[j], d)
		}
		for j, m := range r.stages {
			for l, x := range []float64{m.fundamental, m.other, m.cross, m.modeShare, m.tine} {
				share[j][l] = append(share[j][l], 100*x)
			}
		}
		if lo == 53 && hi == 63 && rank == 41 {
			t.Logf("key %d delta %.3f top Hz %.2f to %.2f share %.3f to %.3f tine %.3f to %.3f peak N %.2f to %.2f primary %.3f to %.3f", r.key, step, a.dominant, b.dominant, a.modeShare, b.modeShare, a.tine, b.tine, a.peak, b.peak, a.fundamental, b.fundamental)
		}
	}
	var means, medians [11]float64
	var rises [11]int
	for j, values := range delta {
		means[j], medians[j] = kit.Sum(values)/float64(len(values)), kit.Median(values)
		for _, v := range values {
			if v > 0 {
				rises[j]++
			}
		}
	}
	t.Logf("MIDI %d-%d rank %d n %d reconstruction %.3g %.3g", lo, hi, rank, len(delta[0]), maxEmf, maxLine)
	t.Logf("dB force displacement velocity emf output opening normalized Hann impulse forceOld forceOwn: mean %.4f median %.4f rises %v", means, medians, rises)
	for j, ch := range share {
		var m [5]float64
		for i, v := range ch {
			m[i] = kit.Median(v)
		}
		t.Logf("geometry %d median percent primary other cross topMode tine %.3f", j, m)
	}
	measured.report(t, "100ms")
	hann.report(t, "Hann")
}

func TestLowHarpAttack(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_ATTACK") != "1" {
		t.Skip()
	}
	p, law := circuitParams(root)
	_, held, read := siPanel(t, root, true)
	var models [36][2]strikeFork
	kit.Parallel(36, 4, func(i int) { models[i] = strikeReference(p, law, i+28, false) })
	rows := make([]attackPair, len(held))
	kit.Parallel(len(rows), 4, func(i int) {
		a := held[i]
		rows[i] = captureAttack(a, read, models[a.s.Key-28], 4)
	})
	for _, span := range [][2]int{{28, 49}, {50, 51}, {52, 52}, {53, 56}, {57, 63}, {53, 63}} {
		for _, rank := range []int{0, 32, 35, 38, 41} {
			if rank != 0 && rank != 41 && span[0] != 53 {
				continue
			}
			reportAttack(t, rows, span[0], span[1], rank)
		}
	}
	var hard []siTarget
	for _, a := range held {
		if a.s.Key >= 53 && a.s.Rank == 41 {
			hard = append(hard, a)
		}
	}
	if len(hard) != 11 {
		t.Fatal(len(hard))
	}
	for _, fine := range []bool{false, true} {
		sub := 8
		if fine {
			sub = 4
		}
		t.Logf("fine mesh %t substeps %d", fine, sub)
		check := make([]attackPair, len(hard))
		kit.Parallel(len(check), 4, func(i int) {
			a := hard[i]
			model := models[a.s.Key-28]
			if fine {
				model = strikeReference(p, law, a.s.Key, true)
			}
			check[i] = captureAttack(a, read, model, sub)
		})
		reportAttack(t, check, 53, 63, 41)
	}
}

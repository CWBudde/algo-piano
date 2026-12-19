package struck

import (
	"math"
	"os"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestHarpReplay(t *testing.T) {
	a, f := syntheticHarpStrike()
	for _, sub := range []int{4, 8} {
		sys, h := f.system(a, sub)
		start := h.v
		rec := recordPatch(h)
		sys.hammer = rec
		ref := make([]float64, sub*sr/10)
		for i := range ref {
			ref[i] = sys.step()
		}
		var total float64
		for _, p := range rec.frames {
			if p.j != 0 && math.Abs(kit.Sum(p.coeff[:])-1) > 1e-12 {
				t.Fatal("patch is not normalized")
			}
			total += p.j
		}
		if !(total > 0 && math.Abs(total-h.mass*(start-h.v)) < 1e-12) {
			t.Fatal("wrong total impulse")
		}
		replay, _ := f.system(a, sub)
		replay.hammer = rec.project(f, replay)
		y := make([]float64, len(ref))
		for i := range y {
			y[i] = replay.step()
		}
		if d := kit.RMS(kit.Sub(y, ref)) / kit.RMS(ref); !(d < 1e-10) {
			t.Fatal("self replay", d)
		}
	}
}

func TestHarpReplayDecay(t *testing.T) {
	// Check the energy coordinate at arbitrary phase against the exact
	// free transition, then the projected power and decay integral.
	const mass, dt = .0007, .05
	for _, rate := range []float64{0, 4, 130} {
		m := forkCoordinate{q: .0001, v: -.37, omega: turn * 3471, decay: rate}
		start := replayAmplitude2(m, mass)
		a := forkTransition(m.omega, rate, dt)
		m.q, m.v = a.qq*m.q+a.qv*m.v, a.vq*m.q+a.vv*m.v
		end := replayAmplitude2(m, mass)
		if !(math.Abs(end/start-math.Exp(-2*dt*rate)) < 1e-12) {
			t.Fatal("free energy", rate, start, end)
		}
		x := replayMode{hz: 3471, tip: 7, rate: rate, launch: start, later: end}
		o := replayOutput{modes: []replayMode{{}, x, {hz: 1800, launch: 1}}}
		g := o.group(2000, 6000, kit.Power)
		want := 1.
		if rate != 0 {
			want = (1 - math.Exp(-.2*rate)) / (.2 * rate)
		}
		if !(g.count == 1 && g.projected == 49*start && g.later == 49*end && math.Abs(g.linear/g.projected-want) < 1e-12) {
			t.Fatal("tip projection", rate, g)
		}
	}
}

func TestHarpReplayInterference(t *testing.T) {
	x := make([]float64, sr/10)
	for i := range x {
		x[i] = math.Sin(turn * 3000 * float64(i) / sr)
	}
	band := attackSpectrum()
	m := replayMode{hz: 3000, velocity: x, power: band(x)}
	for _, sign := range []float64{-1, 1} {
		other := m
		other.velocity = make([]float64, len(x))
		for i, v := range x {
			other.velocity[i] = sign * v
		}
		o := replayOutput{modes: []replayMode{{}, m, other}}
		g := o.group(2000, 6000, band)
		if !(math.Abs(g.coherent/g.individual-(1+sign)) < 1e-12) {
			t.Fatal(sign, g)
		}
	}
}

type patchFrame struct {
	j     float64
	coeff [impactSteps + 1]float64
}

type patchRecord struct {
	h      *siHammer
	tip    impactContact
	coords []forkCoordinate
	frames []patchFrame
}

// Append a unit probe for each sampled pressure patch to the contact
// Jacobian. Its zero displacement leaves indentation, radius interpolation
// and the derivative of the moving patch unchanged. The resulting shapes
// give the coefficients of the pressure rows for any receiving fork.
func recordPatch(h *siHammer) *patchRecord {
	n := len(h.tip.Shapes[0])
	p := &patchRecord{h: h, coords: make([]forkCoordinate, n+impactSteps+1)}
	p.tip.Law = h.tip.Law
	for i, r := range h.tip.Shapes {
		row := make([]float64, len(p.coords))
		copy(row, r)
		row[n+i] = 1
		p.tip.Shapes = append(p.tip.Shapes, row)
	}
	return p
}

func (p *patchRecord) hit(m []forkCoordinate, q, jac, dt float64) bool {
	h := p.h
	v, x := h.v, h.x+.5*dt*h.v
	copy(p.coords, m)
	p.coords[0].q = q
	active := h.hit(m, q, jac, dt)
	f := patchFrame{j: h.mass * (v - h.v)}
	if f.j > 0 {
		p.tip.gradient(p.coords, x)
		for i := range f.coeff {
			f.coeff[i] = p.coords[len(m)+i].shape
		}
		kit.Assert(math.Abs(kit.Sum(f.coeff[:])-1) < 1e-12, "patch lost force")
	}
	p.frames = append(p.frames, f)
	return active
}

type patchReplay struct {
	kicks [][]float64
	at    int
}

// Freeze physical impulse and spatial distribution. Recompute the modal
// projection, mass and fundamental shortening Jacobian on the receiver.
func (p *patchRecord) project(f strikeFork, sys *coupledSystem) *patchReplay {
	r := &patchReplay{}
	for _, frame := range p.frames {
		dv := make([]float64, len(sys.modes))
		for j, w := range frame.coeff {
			if w == 0 {
				continue
			}
			for i, x := range f.contact.pressure[j] {
				dv[i] += w * x
			}
		}
		for i := range dv {
			dv[i] *= frame.j / sys.k.mass
		}
		r.kicks = append(r.kicks, dv)
	}
	return r
}

func (r *patchReplay) hit(m []forkCoordinate, _, jac, _ float64) bool {
	d := r.kicks[r.at]
	m[0].v += d[0] * jac
	for i := 1; i < len(m); i++ {
		m[i].v += d[i]
	}
	r.at++
	return r.at < len(r.kicks)
}

type replayMode struct {
	hz, tip, rate, launch, later, power, drive float64
	velocity                                   []float64
}

type replayOutput struct {
	modes                              []replayMode
	band, line, relativeError, release float64
}

// A² is twice modal energy in the phase-independent damped coordinates
// used by the loss law. Multiplying by the squared mass-normalized tip
// shape converts A² to squared tip velocity amplitude for a free mode.
func replayAmplitude2(m forkCoordinate, mass float64) float64 {
	v, u := m.v+m.decay*m.q, m.omega*m.q
	return mass * (v*v + u*u)
}

func capturePatch(f strikeFork, a siTarget, sub int) (*patchRecord, []float64) {
	sys, h := f.system(a, sub)
	rec := recordPatch(h)
	sys.hammer = rec
	line := make([]float64, sub*sr/10)
	for i := range line {
		line[i] = sys.step()
	}
	kit.Assert(sys.hammer == nil && h.v < 0, "incomplete contact")
	for len(rec.frames) > 0 && rec.frames[len(rec.frames)-1].j == 0 {
		rec.frames = rec.frames[:len(rec.frames)-1]
	}
	kit.Assert(len(rec.frames) > 0 && len(rec.frames) < len(line)/2, "invalid contact duration")
	return rec, line
}

func replayPatch(f strikeFork, a siTarget, sub int, p *patchRecord, ref []float64, band func([]float64) float64) replayOutput {
	sys, _ := f.system(a, sub)
	r := p.project(f, sys)
	sys.hammer = r
	end := len(r.kicks)
	out := replayOutput{modes: make([]replayMode, len(sys.modes)), release: float64(end) * sys.dt}
	probe := attackProbe{velocity: make([]float64, len(sys.modes))}
	const n = sr / 10
	tip, line := make([]float64, n), make([]float64, n)
	for j, m := range sys.modes {
		v := &out.modes[j]
		v.hz, v.tip, v.rate = m.omega/turn, f.contact.modes[j].Tip, m.decay
		v.velocity = make([]float64, n)
		// Undamped equivalent modal impulse at this eigenfrequency.
		var re, im float64
		for i, d := range r.kicks {
			s, c := math.Sincos(float64(i) * m.omega * sys.dt)
			re += d[j] * c
			im += d[j] * s
		}
		v.drive = (re*re + im*im) * sys.k.mass
	}
	var err, energy float64
	for i := range n * sub {
		x := sys.observedStep(&probe)
		if ref != nil {
			diff := x - ref[i]
			err += diff * diff
			energy += ref[i] * ref[i]
		}
		line[i/sub] += x / float64(sub)
		for j, u := range probe.velocity {
			dv := u / float64(sub)
			tip[i/sub] += dv
			out.modes[j].velocity[i/sub] += dv
		}
		if i+1 == end || i+1 == end+sub*sr/20 {
			for j, m := range sys.modes {
				e := replayAmplitude2(m, sys.k.mass)
				if i+1 == end {
					out.modes[j].launch = e
				} else {
					out.modes[j].later = e
				}
			}
		}
	}
	if ref != nil {
		out.relativeError = math.Sqrt(err / energy)
		kit.Assert(out.relativeError < 1e-9, "self replay failed")
	}
	lowCircuit{hp: true}.apply(line, line)
	out.band, out.line = band(tip), band(line)
	for j := range out.modes {
		v := &out.modes[j]
		v.power = band(v.velocity)
	}
	return out
}

type replayGroup struct {
	drive, launch, projected, later, linear, individual, coherent, largest float64
	count                                                                  int
}

// Group by the same frequency limits on both receivers. Sum amplitudes
// before spectral analysis for the coherent result. Separately compute
// the independent modal powers to retain the signed effect of beating.
func (o replayOutput) group(lo, hi float64, band func([]float64) float64) replayGroup {
	sum := make([]float64, sr/10)
	var g replayGroup
	for _, m := range o.modes[1:] {
		if m.hz < lo || m.hz >= hi {
			continue
		}
		g.count++
		g.drive += m.drive
		g.launch += m.launch
		p := m.tip * m.tip * m.launch
		g.projected += p
		g.later += m.tip * m.tip * m.later
		g.largest = max(g.largest, p)
		// Average squared free envelope from lift-off to 100 ms under
		// the existing linear loss. Keep the actual coupled traces intact.
		z := 2 * m.rate * (.1 - o.release)
		attenuation := 1.
		if z > 0 {
			attenuation = -math.Expm1(-z) / z
		}
		g.linear += p * attenuation
		g.individual += m.power
		for i, x := range m.velocity {
			sum[i] += x
		}
	}
	g.coherent = band(sum)
	return g
}

// Changes in the first seven factors telescope to the change in total
// tip power. The factor of two converts RMS power to squared amplitude.
// The linear free-envelope estimate is a diagnostic only. The remainder
// includes onset, taper, nonlinear loss, feedback and band edges.
func (g replayGroup) factors(o replayOutput) [10]float64 {
	return [10]float64{g.drive, g.launch / g.drive, g.projected / g.launch, g.linear / g.projected,
		2 * g.individual / g.linear, g.coherent / g.individual, o.band / g.coherent, o.band, o.line, g.later / g.projected}
}

type replayPair struct {
	key, rank               int
	tip, line, self, center float64
	groups                  [2][2]replayGroup
	factors                 [2][10]float64
}

func replayCompare(t *testing.T, a siTarget, models [2]strikeFork, source, sub int, detail bool) replayPair {
	band := attackSpectrum()
	p, ref := capturePatch(models[source], a, sub)
	r := replayPair{key: a.s.Key, rank: a.s.Rank}
	// The retuned fork's largest vertical tip shape above 3 kHz
	// identifies the upper tine resonance even if a lower mode wins.
	var largest float64
	for _, m := range models[1].contact.modes {
		if m.Hz > 3000 && m.Tip > largest {
			r.center, largest = m.Hz, m.Tip
		}
	}
	var prev [2][10]float64
	for i, f := range models {
		var check []float64
		if i == source {
			check = ref
		}
		o := replayPatch(f, a, sub, p, check, band)
		r.self = max(r.self, o.relativeError)
		if i == source {
			r.tip, r.line = o.band, o.line
		}
		if r.key < 53 {
			continue
		}
		kit.Assert(r.center > 3000, "missing high mode")
		for k, limits := range [][2]float64{{2000, 6000}, {.95 * r.center, 1.05 * r.center}} {
			g := o.group(limits[0], limits[1], band)
			r.groups[k][i] = g
			now := g.factors(o)
			if i == 0 {
				prev[k] = now
				continue
			}
			for j, x := range now {
				d := 10 * math.Log10(x/prev[k][j])
				kit.Assert(!math.IsNaN(d) && !math.IsInf(d, 0), "invalid replay factor")
				r.factors[k][j] = d
			}
			kit.Assert(math.Abs(kit.Sum(r.factors[k][:7])-r.factors[k][7]) < 1e-9, "factor mismatch")
		}
		if detail && r.rank == 41 && source == 0 {
			for _, m := range o.modes {
				if m.hz >= 2000 && m.power > o.band*.0001 {
					t.Logf("mode key %d geom %d Hz %.2f drive %.5g launch %.5g tip %.3f decay %.3f fall50 %.3f relativePower %.4f", r.key, i, m.hz, m.drive, m.launch, m.tip, m.rate, 10*math.Log10(m.launch/m.later), m.power/o.band)
				}
			}
		}
	}
	return r
}

func reportReplay(t *testing.T, rows [][2]replayPair, lo, hi, rank int) {
	t.Helper()
	var maxError float64
	var native, check []float64
	for _, row := range rows {
		a, b := row[0], row[1]
		if a.key < lo || a.key > hi || rank != 0 && a.rank != rank {
			continue
		}
		maxError = max(maxError, a.self, b.self)
		native = append(native, 10*math.Log10(b.tip/a.tip))
		check = append(check, 10*math.Log10(b.line/a.line))
	}
	t.Logf("keys %d-%d rank %d n %d self %.3g native tip %.4f line %.4f", lo, hi, rank, len(native), maxError, kit.Median(native), kit.Median(check))
	if lo < 53 {
		return
	}
	for source := range 2 {
		for group := range 2 {
			var values [10][]float64
			var stats [4][]float64
			var pos [10]int
			for _, row := range rows {
				r := row[source]
				if r.key < lo || r.key > hi || rank != 0 && r.rank != rank {
					continue
				}
				d := r.factors[group]
				for j, x := range d {
					values[j] = append(values[j], x)
					if x > 0 {
						pos[j]++
					}
				}
				for j, g := range r.groups[group] {
					stats[j] = append(stats[j], 100*g.largest/g.projected)
					stats[j+2] = append(stats[j+2], 10*math.Log10(g.projected/g.later))
				}
				if lo == 53 && hi == 63 && rank == 41 && source == 0 && group == 1 {
					t.Logf("key %d center %.2f delta %.3f", r.key, r.center, d)
				}
			}
			var mean, med [10]float64
			for j, x := range values {
				mean[j] = kit.Sum(x) / float64(len(x))
				med[j] = kit.Median(x)
			}
			var levels [4]float64
			for j, x := range stats {
				levels[j] = kit.Median(x)
			}
			t.Logf("src %d band %d mean %.4f med %.4f rises %v share and fall %.3f", source, group, mean, med, pos, levels)
		}
	}
}

func TestLowHarpReplay(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_REPLAY") != "1" {
		t.Skip()
	}
	p, law := circuitParams(root)
	_, held, _ := siPanel(t, root, true)
	var models [36][2]strikeFork
	kit.Parallel(36, 4, func(i int) { models[i] = strikeReference(p, law, i+28, false) })
	run := func(panel []siTarget, sub int, fine bool) [][2]replayPair {
		t.Logf("substeps %d fine %v. dB drive release projection linear remainder interference outside tip line retention50", sub, fine)
		rows := make([][2]replayPair, len(panel))
		kit.Parallel(len(rows), 4, func(i int) {
			a := panel[i]
			f := models[a.s.Key-28]
			if fine {
				f = strikeReference(p, law, a.s.Key, true)
			}
			rows[i][0] = replayCompare(t, a, f, 0, sub, len(panel) == 144)
			if f[0].pole == f[1].pole {
				rows[i][1] = rows[i][0]
				return
			}
			rows[i][1] = replayCompare(t, a, f, 1, sub, false)
		})
		return rows
	}
	rows := run(held, 4, false)
	for _, span := range [][2]int{{28, 49}, {50, 51}, {52, 52}, {53, 56}, {57, 63}, {53, 63}} {
		reportReplay(t, rows, span[0], span[1], 0)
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
	reportReplay(t, rows, 53, 63, 41)
	reportReplay(t, run(hard, 8, false), 53, 63, 41)
	reportReplay(t, run(hard, 4, true), 53, 63, 41)
}

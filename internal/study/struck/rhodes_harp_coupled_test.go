package struck

import (
	"math"
	"math/cmplx"
	"os"
	"testing"

	algofft "github.com/cwbudde/algo-fft"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestHarpCoupledCircuit(t *testing.T) {
	for _, n := range []float64{3, 4} {
		var c coupledCircuit
		const dt = 1. / (4 * sr)
		var work, heat float64
		for i := range 4000 {
			e := math.Cos(turn * 1243 * float64(i) * dt)
			current, load := c.advance(n, e, dt)
			work += dt * e * current
			heat += dt * (coilR*math.Pow(current-load/n, 2)/(1-1/n) + harpR*load*load)
		}
		stored := .5 * (coilL*c.local*c.local/(1-1/n) + harpL*c.line*c.line)
		if !(heat > 0 && math.Abs((work-heat-stored)/work) < 1e-12) {
			t.Fatal(n, work, heat, stored)
		}
	}
}

func TestHarpCoupledField(t *testing.T) {
	p := coupledPickup{offset: .28, gap: .5, shortening: 12, energy: 42e-6, linkage: .00035}
	for _, x := range []float64{-.01, -.001, 0, .004, .013} {
		for _, current := range []float64{0, .0001, -.002} {
			a := p.field(x, .9*x)
			for i := range 2 {
				const h = 1e-8
				value := func(d float64) float64 {
					v := p.field(x+float64(1-i)*d, .9*x+float64(i)*d)
					return p.energy*v.power + current*p.linkage*v.axial
				}
				want := (value(h) - value(-h)) / (2 * h)
				got := p.energy*a.gradient[i] + current*p.linkage*a.sense[i]
				if !(math.Abs(got-want) < 1e-10) {
					t.Fatal(x, i, current, got, want)
				}
			}
		}
	}
}

const (
	coilR        = 180.
	harpR        = 10000 + harpFactor*coilR
	harpL        = .9
	coilL        = harpL / harpFactor
	coupledWidth = ridgeWidth * rhodesInch
)

// Separate the excited coil's circulating current from the series
// current through the load. Only the latter reaches the output jack.
type coupledCircuit struct{ local, line float64 }

func (c coupledCircuit) midpoint(n, e, dt float64) (local, line float64) {
	return (2*coilL*c.local + dt*(1-1/n)*e) / (2*coilL + dt*coilR),
		(2*harpL*c.line + dt*e/n) / (2*harpL + dt*harpR)
}

func (c *coupledCircuit) advance(n, e, dt float64) (float64, float64) {
	a, b := c.midpoint(n, e, dt)
	c.local, c.line = 2*a-c.local, 2*b-c.line
	return a + b/n, b
}

type coupledPickup struct {
	offset, gap                 float64 // in half widths
	shortening, energy, linkage float64 // 1/m, J, Wb turns
}
type coupledField struct {
	power, axial    float64
	gradient, sense [2]float64 // partials w.r.t. total tip and fundamental (m)
}

func (p coupledPickup) field(tip, fund float64) coupledField {
	b, d := restoringField(p.offset+tip/coupledWidth, p.gap+.5*p.shortening*fund*fund/coupledWidth)
	f := coupledField{power: real(b * cmplx.Conj(b)), axial: real(b)}
	for i, dz := range [2]complex128{1i, complex(p.shortening*fund, 0)} {
		v := d * dz / coupledWidth
		f.gradient[i] = 2 * real(cmplx.Conj(b)*v)
		f.sense[i] = real(v)
	}
	return f
}

func coupledGroup(k int) float64 {
	if k < 32 {
		return 4
	}
	return 3
}

// Estimate electrical log-amplitude loss per squared linkage from
// sinusoidal tip motion. In the actual solver the circuit runs in time.
func coupledLoss() func(coupledPickup, float64, float64, float64, float64) float64 {
	const size = 512
	plan := kit.Must(algofft.NewPlanReal64(size))
	var x [size]float64
	var bins [size/2 + 1]complex128
	return func(p coupledPickup, n, mass, hz, amp float64) float64 {
		for i := range x {
			q := amp * math.Cos(turn*float64(i)/size)
			x[i] = p.field(q, q).axial
		}
		kit.Check(plan.Forward(bins[:], x[:]))
		var power float64
		for h := 1; h < size/2; h++ {
			w := turn * hz * float64(h)
			y := (1-1/n)*coilR/(coilR*coilR+w*w*coilL*coilL) + harpR/((harpR*harpR+w*w*harpL*harpL)*n*n)
			v := 2 * float64(h) * cmplx.Abs(bins[h]) / size
			power += .5 * v * v * y
		}
		return power / (mass * amp * amp)
	}
}

type coupledKey struct {
	pickup coupledPickup
	shape  restoringShape
	mass   float64
}
type coupledFit struct {
	keys         [36]coupledKey
	speed        float64
	observations *restoringPanel
}

func calibrateCoupled(t *testing.T, root string, panel []lowStrike, raw []cycleFrame) coupledFit {
	params, _ := circuitParams(root)
	var fit coupledFit
	var shapes [36]restoringShape
	kit.Parallel(36, 4, func(i int) {
		k := i + 28
		v, _, _, pos := params.voice(k, 48)
		_, a := params.tuneFrame(k)
		a.SpringPosition = pos
		m := v.modes[0].assemblyMode
		shapes[i] = restoringBeam(a, m)
		fit.keys[i].shape = shapes[i]
		fit.keys[i].mass = 1 / (m.Tip * m.Tip)
	})
	chain := cycleChain{lowCircuit: lowCircuit{l: harpL, hp: true}}
	data, scales := restoringData(correctCyclePanel(raw, chain), shapes[:], .0625)
	fit.observations = data
	energy, count := restoringFit(data.changes(0, 8))
	for i, r := range scales {
		p := r.position
		fit.keys[i].pickup = coupledPickup{offset: p.offset / ridgeWidth, gap: p.gap / ridgeWidth, shortening: shapes[i].shortening, energy: energy}
	}
	var speed []float64
	var xx, xy float64
	loss := coupledLoss()
	for _, s := range panel {
		if s.Split != "train" || s.Key >= 52 || s.Rank < 30 {
			continue
		}
		row := &data[s.Key-28][s.Rank]
		a, b := row.points[0], row.points[8]
		if !a.clear || !b.clear {
			continue
		}
		tr, _ := lowMechanical(s, 0)
		first := mechanicalEnvelope(tr.Handoff, .55)
		last := mechanicalEnvelope(tr.Handoff, 2.15)
		speed = append(speed, a.excursion*rhodesInch/first)
		residual := math.Log(a.excursion/b.excursion) - math.Log(first/last)
		key := fit.keys[s.Key-28]
		var x float64
		for i := range 8 {
			amp := a.excursion * rhodesInch * math.Pow(b.excursion/a.excursion, (float64(i)+.5)/8)
			x += .2 * loss(key.pickup, coupledGroup(s.Key), key.mass, kit.PitchHz(s.Key), amp)
		}
		xx += x * x
		xy += x * residual
	}
	if count != len(speed) || count == 0 || !(xx > 0 && energy > 0) {
		t.Fatal(count, len(speed), xx, energy)
	}
	fit.speed = kit.Median(speed)
	// Linear induced moment, uniform axial coil field. Even if the
	// entire inductance participated, D² cannot exceed 2 E L_coil.
	link := math.Sqrt(min(2*energy*coilL, max(0., xy/xx)))
	t.Logf("training %d U %.5f E %.8g linkage² estimate %.8g limit %.8g linkage %.8g", count, fit.speed, energy, xy/xx, 2*energy*coilL, link)
	for i := range fit.keys {
		fit.keys[i].pickup.linkage = link
	}
	return fit
}

func TestLowHarpCoupled(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_COUPLED") != "1" {
		t.Skip()
	}
	panel := harpStrikes(root, transferPanel())
	frames := readCyclePanel(t)
	fit := calibrateCoupled(t, root, panel, frames)
	if !(fit.speed > 0) {
		t.Fatal("no scale")
	}
	evaluateCoupled(t, panel, fit)
}

func TestHarpCoupledBalance(t *testing.T) {
	// Two modes and a retracting tip. Without mechanical loss, all
	// removed energy must reach the two resistive paths or remain stored.
	run := func(sub int) float64 {
		k := coupledKey{mass: .0007, pickup: coupledPickup{offset: .22, gap: .5, shortening: 12, energy: 42e-6, linkage: .00055}, shape: restoringShape{elastic: 12, inertia: 10}}
		m := []forkCoordinate{{omega: turn * 55, v: 1.9}, {omega: turn * 725, v: -.25}}
		w := []float64{1, -.8}
		dt := 1. / float64(sr*sub)
		s := newCoupled(k, 1, 3, dt, m, w, true)
		total := func() float64 {
			a, b, _ := s.position()
			p := k.pickup
			f := p.field(a, b)
			v := -p.energy * (f.power - s.rest.power - a*s.rest.gradient[0])
			for _, r := range m {
				v += k.mass * .5 * (r.v*r.v + r.omega*r.omega*r.q*r.q)
			}
			v += k.mass * s.cubic * math.Pow(m[0].q, 4) / 4
			return v + .5*(coilL*s.c.local*s.c.local/(1-1/s.n)+harpL*s.c.line*s.c.line) + s.heat
		}
		start := total()
		var worst float64
		for range sub * sr / 8 {
			s.step()
			worst = max(worst, math.Abs(total()/start-1))
		}
		if !(s.heat > 1e-5*start) {
			t.Fatal("no current loss")
		}
		return worst
	}
	a, b := run(2), run(4)
	if !(b < 2e-6 && b < a*.35) {
		t.Fatal("energy or convergence", a, b)
	}
}

// Constant modal masses in the solver's launch units. For the primary
// mode use u = integral sqrt(1+Bq²/M) dq to fourth order in energy.
// q = u - B u³/(6M), dV/du = k[u + 8/3 (elastic-inertia) u³].
type coupledSystem struct {
	hammer interface {
		hit([]forkCoordinate, float64, float64, float64) bool
	}
	k                            coupledKey
	speed, n, dt, cubic, retract float64
	modes                        []forkCoordinate
	weights                      []float64
	rest                         coupledField
	feedback                     bool
	c                            coupledCircuit
	heat                         float64
}

func newCoupled(k coupledKey, speed, n, dt float64, m []forkCoordinate, w []float64, feedback bool) *coupledSystem {
	s := &coupledSystem{k: k, speed: speed, n: n, dt: dt, modes: m, weights: w, feedback: feedback}
	for i, r := range m {
		m[i].free = forkTransition(r.omega, r.decay, dt/2)
	}
	s.rest = k.pickup.field(0, 0)
	s.retract = 2. / 3 * k.shape.inertia * speed * speed
	s.cubic = 8. / 3 * (k.shape.elastic - k.shape.inertia) * speed * speed * m[0].omega * m[0].omega
	return s
}

func (s *coupledSystem) position() (tip, fund, jac float64) {
	u := s.modes[0].q
	d := s.retract * u * u
	fund = u * (1 - d)
	tip = fund
	for i := 1; i < len(s.modes); i++ {
		tip += s.weights[i] * s.modes[i].q
	}
	return tip * s.speed, fund * s.speed, 1 - 3*d
}

// Split the exact damped linear flow from the nonlinear kick. Solve
// the reciprocal current impulse implicitly at fixed configuration.
// e = -grad(lambda).v_mid and F = i grad(lambda) use the same gradient.
func (s *coupledSystem) step() float64 {
	return s.observedStep(nil)
}

// An optional probe reads the same midpoint velocities as the
// reciprocal EMF calculation. It never feeds back into the state.
func (s *coupledSystem) observedStep(probe *attackProbe) float64 {
	for i := range s.modes {
		r := &s.modes[i]
		a := r.free
		r.q, r.v = a.qq*r.q+a.qv*r.v, a.vq*r.q+a.vv*r.v
	}
	x, q, jac := s.position()
	if s.hammer != nil {
		if !s.hammer.hit(s.modes, q/s.speed, jac, s.dt) {
			s.hammer = nil
		}
	}
	p := s.k.pickup
	f := p.field(x, q)
	dt, m := s.dt, s.k.mass
	factor := dt / (m * s.speed)
	force := factor * p.energy * (f.gradient[0] - s.rest.gradient[0])
	axial := factor * p.energy * f.gradient[1]
	if !s.feedback {
		force, axial = 0, 0
	}
	u := s.modes[0].q
	var emf, norm float64
	for i := range s.modes {
		r := &s.modes[i]
		g := s.weights[i] * force
		l := p.linkage * s.weights[i] * f.sense[0]
		if i == 0 {
			g = (force+axial)*jac - dt*s.cubic*u*u*u
			l = p.linkage * (f.sense[0] + f.sense[1]) * jac
		}
		// Existing energy-dependent modal attenuation in velocity form.
		v := r.v + r.decay*r.q
		a := r.omega * r.q
		g -= 2 * dt * r.energyLoss * (v*v + a*a) * r.v
		r.v += g
		if probe != nil {
			probe.velocity[i] = r.v - .5*g
		}
		emf -= l * s.speed * (r.v - .5*g)
		norm += l * l
	}
	if s.feedback {
		// Midpoint current is affine in emf. Closing the mechanical
		// loop adds dt*||grad(lambda)||²/(2M) times that current.
		local, line := s.c.midpoint(s.n, 0, dt)
		y := dt * ((1-1/s.n)/(2*coilL+dt*coilR) + 1/(s.n*s.n*(2*harpL+dt*harpR)))
		z := .5 * dt * norm / m
		emf = (emf - z*(local+line/s.n)) / (1 + z*y)
	}
	current, line := s.c.advance(s.n, emf, dt)
	local := current - line/s.n
	s.heat += dt * (coilR*local*local/(1-1/s.n) + harpR*line*line)
	if !s.feedback {
		current = 0
	}
	impulse := current * factor * p.linkage
	if probe != nil {
		probe.tip, probe.fund, probe.emf = x, q, emf
	}
	for i := range s.modes {
		r := &s.modes[i]
		l := s.weights[i] * f.sense[0]
		if i == 0 {
			l = (f.sense[0] + f.sense[1]) * jac
		}
		if probe != nil {
			gain := s.weights[i]
			if i == 0 {
				gain = jac
			}
			probe.velocity[i] = gain * s.speed * (probe.velocity[i] + .5*impulse*l)
		}
		r.v += impulse * l
		a := r.free
		r.q, r.v = a.qq*r.q+a.qv*r.v, a.vq*r.q+a.vv*r.v
	}
	return 10000 * line
}

func TestHarpCoupledStrike(t *testing.T) {
	v, m, q := pilotVoice(29, pilotParameters(make([]float64, 11)), 48)
	v.relax = &relaxTip{.75, .0003}
	v.hammerMass = .25
	law := m.Models["both"]
	law.Exponent = 1.5
	m.Models["both"] = law
	s := lowStrike{Key: 29, Rank: 41, Voice: stagedVoice{v: v, m: m, q: q}, Loss: modeLoss{Tine110: .15, Bar: 1}}
	k := coupledKey{mass: 1 / (v.modes[0].Tip * v.modes[0].Tip), pickup: coupledPickup{offset: .22, gap: .5, shortening: 12, energy: 42e-6, linkage: .00055}}
	a := k.strike(s, 55, 4, sr/5, true)
	b := k.strike(s, 55, 8, sr/5, true)
	if !(a.heat > 0 && a.peak > 0 && kit.RMS(kit.Sub(a.audio, b.audio))/kit.RMS(b.audio) < .025) {
		t.Fatal(a.heat, a.peak, kit.RMS(kit.Sub(a.audio, b.audio))/kit.RMS(b.audio))
	}
}

// Same spreading contact and standard linear solid as advanceImpact.
// Apply the pressure gradient to the physical primary displacement.
type coupledHammer struct {
	tip            impactContact
	history        relaxState
	x, v, hardness float64
}

func (h *coupledHammer) hit(m []forkCoordinate, q, jac, dt float64) bool {
	h.x += .5 * dt * h.v
	u := m[0].q
	m[0].q = q
	d, gain := h.tip.gradient(m, h.x)
	m[0].q = u
	if d <= 0 {
		return false
	}
	gain *= h.history.step(*h.tip.relax, d, dt)
	if gain <= 0 {
		return false
	}
	impulse := dt * .25 * 5.5e7 * h.hardness * h.tip.Law.Stiffness * d * math.Sqrt(d) * gain
	h.v -= impulse / h.tip.hammerMass
	h.x += .5 * dt * h.v
	m[0].shape *= jac
	for i := range m {
		m[i].v += impulse * m[i].shape
	}
	return true
}

type coupledOutput struct {
	audio      []float64
	peak, heat float64
	excursion  float64
}

func coupledModes(s lowStrike) []forkCoordinate {
	v, m := s.Voice.v, s.Voice.m
	f := m.Tine.Base.Orbit.Fork
	launch := f.at(s.Rank)
	coords := make([]forkCoordinate, len(v.modes))
	for i, r := range v.modes {
		w := turn * r.Hz * launch.Hz / v.baseHz
		decay, loss := s.Loss.rates(w, r.strain)
		coords[i] = forkCoordinate{omega: w, decay: decay, energyLoss: loss}
	}
	return coords
}

func (k coupledKey) strike(s lowStrike, speed float64, sub, count int, feedback bool) coupledOutput {
	v, m := s.Voice.v, s.Voice.m
	f := m.Tine.Base.Orbit.Fork
	launch := f.at(s.Rank)
	coords := coupledModes(s)
	dt := 1 / float64(sr*sub)
	sys := newCoupled(k, speed, coupledGroup(s.Key), dt, coords, v.primary, feedback)
	tip := impactContact{Law: m.Models["both"], Shapes: v.pressure, relax: v.relax, hammerMass: v.hammerMass}
	kit.Assert(tip.relax != nil && tip.hammerMass > 0 && tip.Law.Exponent == 1.5 && v.angle == 0 && v.primary[0] == 1, "requires one-axis viscoelastic strike")
	sys.hammer = &coupledHammer{tip: tip, v: launch.Speed, hardness: f.Hardness}
	return sys.render(s, sub, count)
}

func (sys *coupledSystem) render(s lowStrike, sub, count int) coupledOutput {
	out := coupledOutput{audio: make([]float64, count)}
	sign := 1.
	if s.Voice.m.Tine.Base.Orbit.Fields["both"].reversed {
		sign = -1
	}
	// Physical half-range of the primary displacement over four cycles
	// centered at the same time as the first spectral inversion.
	half := int(math.Round(2 * sr / kit.PitchHz(s.Key)))
	const center = 55 * sr / 100
	var lo, hi float64
	for i := range out.audio {
		var sum float64
		for range sub {
			sum += sys.step()
		}
		out.audio[i] = sign * sum / float64(sub)
		out.peak = max(out.peak, math.Abs(sys.modes[0].q)*sys.speed)
		if i >= center-half && i < center+half {
			_, q, _ := sys.position()
			lo, hi = min(lo, q), max(hi, q)
		}
	}
	out.excursion = .5 * (hi - lo)
	kit.Assert(sys.hammer == nil && kit.Finite(out.audio) && 3*sys.retract*math.Pow(out.peak/sys.speed, 2) < 1, "invalid coupled trajectory")
	out.heat = sys.heat
	lowCircuit{hp: true}.apply(out.audio, out.audio)
	return out
}

type coupledMeasure struct {
	attack pilotFeatures
	glide  float64
	cycle  [3]cycleFrame
}

func measureCoupled(s lowStrike, x []float64) coupledMeasure {
	y := x[:min(len(x), pilotLength)]
	a := phaseBands(y, kit.PitchHz(s.Key))
	m := coupledMeasure{attack: panelAnalyzer()(y)}
	m.glide = 1200 * math.Log2(inspectHz(a, 2, .75, .9)/inspectHz(a, 2, .12, .22))
	for _, f := range cycleTake(s, x) {
		for i, tick := range []int{1, 33, 69} {
			if f.tick == tick {
				m.cycle[i] = f
			}
		}
	}
	return m
}

type coupledScore struct {
	key, rank  int
	obs        [3]coupledMeasure // recording, same sensor without forces, closed loop
	peak, heat float64
}

func evaluateCoupled(t *testing.T, panel []lowStrike, fit coupledFit) {
	read := harpReader(t)
	for _, lo := range []int{28, 40, 52} {
		var held []lowStrike
		for _, s := range panel {
			if s.Key >= lo && s.Key < lo+12 && s.Rank >= 30 && (s.Split == "rank" || s.Split == "both") {
				held = append(held, s)
			}
		}
		if len(held) != 48 {
			t.Fatal(lo, len(held))
		}
		rows := make([]coupledScore, len(held))
		kit.Parallel(len(rows), 5, func(i int) {
			s := held[i]
			key := fit.keys[s.Key-28]
			r := &rows[i]
			r.key, r.rank = s.Key, s.Rank
			r.obs[0] = measureCoupled(s, read(s))
			for j, feedback := range []bool{false, true} {
				out := key.strike(s, fit.speed, 4, 42*sr/10, feedback)
				r.obs[j+1] = measureCoupled(s, out.audio)
				if feedback {
					r.heat = out.heat
					r.peak = out.peak / nominalTine(s.Key)
					if s.Rank == 41 && s.Key == lo+1 {
						fine := key.strike(s, fit.speed, 8, 42*sr/10, true)
						t.Logf("step check key %d heat ratio %.7f relative waveform RMS %.6f", s.Key, out.heat/fine.heat, kit.RMS(kit.Sub(out.audio, fine.audio))/kit.RMS(fine.audio))
					}
				}
			}
		})
		reportCoupled(t, lo, 0, rows)
		if lo == 28 {
			reportCoupled(t, lo, 41, rows)
		}
	}
}

func reportCoupled(t *testing.T, lo, rank int, rows []coupledScore) {
	var heat, peak []float64
	var attack [2][]float64
	var wins int
	for _, r := range rows {
		if rank != 0 && r.rank != rank {
			continue
		}
		heat = append(heat, r.heat*1e6)
		peak = append(peak, r.peak)
		for j := range attack {
			attack[j] = append(attack[j], pilotMetric(r.obs[0].attack, r.obs[j+1].attack).Attack)
		}
		if attack[1][len(heat)-1] < attack[0][len(heat)-1] {
			wins++
		}
	}
	t.Logf("from %d rank %d n %d heat %.3f uJ peak fraction %.4f attack %.3f %.3f wins %d", lo, rank, len(heat), kit.Median(heat), kit.Median(peak), kit.Median(attack[0]), kit.Median(attack[1]), wins)
	score := func(name string, fn func(coupledMeasure, bool) float64) {
		var y [3][]float64
		var err, bias [2][]float64
		var better, available int
		for _, r := range rows {
			if rank != 0 && r.rank != rank {
				continue
			}
			var v [3]float64
			for j, x := range r.obs {
				v[j] = fn(x, j == 0)
			}
			if kit.Finite(v[:1]) {
				available++
			}
			if !kit.Finite(v[:]) {
				continue
			}
			for j := range y {
				y[j] = append(y[j], v[j])
			}
			for j := range err {
				d := v[j+1] - v[0]
				err[j] = append(err[j], math.Abs(d))
				bias[j] = append(bias[j], d)
			}
			if math.Abs(v[2]-v[0]) < math.Abs(v[1]-v[0]) {
				better++
			}
		}
		t.Logf("%s n %d/%d recording/first/second %.3f %.3f %.3f abs %.3f %.3f bias %.3f %.3f wins %d", name, len(y[0]), available, kit.Median(y[0]), kit.Median(y[1]), kit.Median(y[2]), kit.Median(err[0]), kit.Median(err[1]), kit.Median(bias[0]), kit.Median(bias[1]), better)
	}
	score("attack glide", func(m coupledMeasure, _ bool) float64 { return m.glide })
	for j, end := range []string{"2.15", "3.95"} {
		score("pitch "+end, func(m coupledMeasure, _ bool) float64 {
			return 1200 * math.Log2(m.cycle[j+1].hz/m.cycle[0].hz)
		})
		for _, band := range []struct {
			name   string
			lo, hi int
		}{{"H6–12", 6, 12}, {"H13–24", 13, 24}} {
			score(band.name+" "+end, func(m coupledMeasure, ref bool) float64 {
				a, b := m.cycle[0], m.cycle[j+1]
				if ref && band.lo == 13 && (!a.highOK || !b.highOK) {
					return math.NaN()
				}
				return 10 * math.Log10(cyclePower(b.z, band.lo, band.hi)/cyclePower(a.z, band.lo, band.hi))
			})
		}
	}
}

// Cross-check the training loss coefficient against actual time-domain
// dissipation on a prescribed sinusoid. Discard the circuit transient.
func TestHarpCoupledLoss(t *testing.T) {
	const hz, mass, dt = 100., .0007, 1. / (4 * sr)
	loss := coupledLoss()
	p := coupledPickup{offset: .22, gap: .5, shortening: 12, linkage: .00055}
	for _, a := range []float64{.0002, .004, .015} {
		for _, n := range []float64{3, 4} {
			var c coupledCircuit
			var sum float64
			const samples = 4 * sr / 100
			for i := range 5 * samples {
				sn, cs := math.Sincos(turn * float64(i) / samples)
				f := p.field(a*cs, a*cs)
				emf := p.linkage * (f.sense[0] + f.sense[1]) * a * turn * hz * sn
				current, _ := c.advance(n, emf, dt)
				if i >= 4*samples {
					sum += emf * current
				}
			}
			want := loss(p, n, mass, hz, a) * p.linkage * p.linkage
			got := sum / (samples * mass * math.Pow(turn*hz*a, 2))
			if !(math.Abs(got/want-1) < .0004) {
				t.Fatal(n, a, got, want)
			}
		}
	}
}

// Compare the new free-running fundamental with the independent
// first-order estimate as the interaction strength tends to zero.
func TestHarpCoupledFrequency(t *testing.T) {
	const hz, mass, dt = 60., .0007, 1. / (4 * sr)
	const w = turn * hz
	const steps = 4 * sr / 60
	for _, amp := range []float64{.001, .005, .012} {
		k := coupledKey{mass: mass, pickup: coupledPickup{offset: .22, gap: .5, shortening: 12, energy: 1e-8}, shape: restoringShape{elastic: .003, inertia: .002}}
		m := []forkCoordinate{{omega: w, q: amp}}
		s := newCoupled(k, 1, 3, dt, m, []float64{1}, true)
		for range steps {
			s.step()
		}
		got := -math.Atan2(m[0].v/w, m[0].q) / turn
		p := k.pickup
		shift := restoringShift(amp/coupledWidth, func(q float64) float64 {
			return restoringForce(q, p.offset, p.gap, p.shortening*coupledWidth)
		}, 512)
		want := (k.shape.elastic-k.shape.inertia)*amp*amp + p.energy*shift/(mass*w*w*coupledWidth*coupledWidth)
		if !(math.Abs(got-want) < 1e-9) {
			t.Fatal(amp, got, want)
		}
	}
}

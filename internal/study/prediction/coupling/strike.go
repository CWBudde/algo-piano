package coupling

import (
	"math"

	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

// Audit reports joules. Work is net input to the wires and body. MaxResidual
// checks both their work balance and the hammer's independent energy balance.
type Audit struct {
	Input, Rebound, Work, FeltLoss, FeltStored, Stored, Lost, MaxResidual float64
	Potential                                                             float64 `json:",omitempty"` // signed hammer potential relative to first contact, J
}

type contact struct {
	springTerm
	surface                                              surfaceLaw
	count                                                int
	gradient, relax, rateSpeed, rateLoss, mass, speed, h float64
	depth                                                [3]float64
	face                                                 [3]float64
	mobility                                             [3][3]float64
}

// Calibrate the spring law at 0.5 mm, as in physical/felt.go. The stored
// potential for positive depth d is coefficient * sqrt(d)^power. The force
// exponent 2.5+HalfSteps/2 spans 1.5 to 4.5. Fits before the treble hammer
// law only searched 2 to 3.
func bareContact(h float64, k physical.CampaignKey, count, velocity int, impact float64) contact {
	if !(velocity >= 1 && velocity <= 127 && k.HalfSteps >= -2 && k.HalfSteps <= 4 && k.Stiffness > 0 && k.RateLoss >= 0 && k.RateLoss <= 1) {
		panic("invalid hammer")
	}
	c := contact{count: count, springTerm: springTerm{power: 7 + k.HalfSteps}, rateSpeed: 1, rateLoss: k.RateLoss, mass: k.Mass, h: h}
	c.coefficient = 2 * k.Stiffness * math.Pow(.0005, -.5*float64(k.HalfSteps)) / float64(c.power*count)
	if c.mass == 0 {
		c.mass = .008 * math.Pow(260/k.Hz, .15)
	}
	c.speed = impact
	if c.speed == 0 {
		if k.Top == 0 && k.Exponent == 0 {
			k.Top, k.Exponent = 4, 1
		}
		c.speed = k.Top * math.Pow(float64(velocity)/127, k.Exponent)
	}
	if !(c.speed > 0 && c.mass > 0) {
		panic("invalid launch")
	}
	if count == k.Count && count > 1 {
		gap := [3]float64{k.GapLeft, 0, k.GapRight}
		if count == 2 {
			gap[1] = k.GapRight
		}
		first := min(gap[0], gap[1], gap[count-1])
		for i := range count {
			c.depth[i] = first - gap[i]
		}
	}
	return c
}

func newContact(s *System, k physical.CampaignKey, start, count, velocity int, impact float64, f []float64) contact {
	c := bareContact(s.h, k, count, velocity, impact)
	// The system is still at rest. A unit probe on each wire gives its
	// simultaneous response on every wire, including shared body motion.
	for j := range count {
		f[start+j] = 1
		s.predict(f)
		for i := range count {
			c.mobility[i][j] = s.predictedVelocity(start+i) + c.h/c.mass
		}
		f[start+j] = 0
	}
	return c
}

// Use the secant of stored felt energy even when the step crosses
// separation. Factor the difference of powers near equal depths.
func (c *contact) load(i int, v float64) (force, dissipation float64) {
	a := c.depth[i]
	b := a + 2*c.h*v
	if max(a, b) <= 0 {
		return 0, 0
	}
	mean := c.elastic(a, b)
	// Use depth at the start of the step to keep the implicit
	// force monotone in relative velocity, including on separation.
	resistance := mean * c.rateLoss * v / (c.rateSpeed + c.gradient*max(a, 0.) + math.Abs(v))
	if c.relax > 0 {
		// The elastic force is nondecreasing. Its backward difference
		// has the sign of v, even across lift-off and the depth breakpoint.
		resistance = max(-mean, c.relax*(c.elastic(b, b)-c.elastic(a, a))/(2*c.h))
	}
	force, dissipation = mean+resistance, 2*c.h*resistance*v
	if c.face[i] != 0 {
		force *= c.face[i]
		dissipation *= c.face[i]
	}
	return
}

// Solve v = free - mobility * load(v) for up to three wires. The Jacobian
// is identity plus a positive definite mobility times a nonnegative diagonal.
// Its leading principal minors are positive, so no pivoting is needed.
func (c *contact) solve(free [3]float64) (force [3]float64, loss float64) {
	v := free
	for range 24 {
		var rhs, derivative [3]float64
		var jac [3][3]float64
		loss = 0
		for i := range c.count {
			x, d := c.load(i, v[i])
			force[i] = x
			loss += d
			eps := 1e-6 * (1 + math.Abs(v[i]))
			y, _ := c.load(i, v[i]+eps)
			derivative[i] = max(0., (y-x)/eps)
		}
		var err float64
		for i := range c.count {
			rhs[i] = free[i] - v[i]
			jac[i][i] = 1
			for j := range c.count {
				rhs[i] -= c.mobility[i][j] * force[j]
				jac[i][j] += c.mobility[i][j] * derivative[j]
			}
			err = max(err, math.Abs(rhs[i]))
		}
		if err < 1e-12 {
			return
		}
		for j := range c.count {
			for i := j + 1; i < c.count; i++ {
				a := jac[i][j] / jac[j][j]
				rhs[i] -= a * rhs[j]
				for k := j + 1; k < c.count; k++ {
					jac[i][k] -= a * jac[j][k]
				}
			}
		}
		for i := c.count - 1; i >= 0; i-- {
			for j := i + 1; j < c.count; j++ {
				rhs[i] -= jac[i][j] * rhs[j]
			}
			rhs[i] /= jac[i][i]
		}
		for i := range c.count {
			v[i] += rhs[i]
		}
	}
	return c.bracketContact(free)
}

// Strike renders a one-second strike at 48 kHz with the same panel and
// source convention as Impulse. Body is per-mode velocity in m/s. Force
// is total hammer load in N. Reaction is total struck-wire transverse
// force on the moving support in N. The hammer contacts each wire using
// passive elastic and rate terms, without the empirical memory blend.
func Strike(keys []physical.CampaignKey, source, velocity int, modes []Mode, shape [][]float64, receiverLoss float64) (body [][]float64, force, reaction []float64, audit Audit) {
	return runStrike(keys, source, velocity, modes, shape, receiverLoss, renderOptions{})
}

// StrikeSupport runs the same loaded mechanical system as StrikeLoaded.
// Skip storing the body velocity traces when only force and reaction are
// needed for repeated mechanical proposals. All body modes still evolve.
func StrikeSupport(keys []physical.CampaignKey, source, velocity int, modes []Mode, shape [][]float64, receiverLoss float64) (force, reaction []float64, audit Audit) {
	_, force, reaction, audit = runStrike(keys, source, velocity, modes, shape, receiverLoss, renderOptions{loaded: true, omitBody: true})
	return
}

// AttackMass returns the first 100 ms of a loaded unison strike with
// explicit group mass in kg. The last energy check falls on the last
// sample. Use the complete solve for determining the decay or score.
func AttackMass(k physical.CampaignKey, velocity int, modes []Mode, shape []float64, mass float64) (reaction []float64, audit Audit) {
	_, reaction, audit = AttackPanel([]physical.CampaignKey{k}, 0, velocity, modes, [][]float64{shape}, 0, []float64{mass})
	return
}

// AttackPanel returns the same 100 ms prefix with neighbouring unisons connected.
func AttackPanel(keys []physical.CampaignKey, source, velocity int, modes []Mode, shape [][]float64, loss float64, mass []float64) (hammer, reaction []float64, audit Audit) {
	_, hammer, reaction, audit = runStrike(keys, source, velocity, modes, shape, loss, renderOptions{loaded: true, omitBody: true, groupMass: mass, attack: true})
	return
}

// ImpactPanel drives the same loaded panel at an explicit first-contact
// speed in m/s. Downward acceleration applies during the collision and
// return to the release plane. Thereafter the hammer coasts away. We
// stop accounting potential at the first whole step below that plane.
// The output starts at contact. Free flight contributes only to latency.
func ImpactPanel(keys []physical.CampaignKey, source int, impact, gravity, gap float64, modes []Mode, shape [][]float64, loss float64, mass []float64, attack bool) (hammer, reaction []float64, audit Audit) {
	return (Surface{}).Impact(keys, source, impact, gravity, gap, modes, shape, loss, mass, attack)
}

type renderOptions struct {
	wireLoss               WireLoss
	surface                Surface
	impact, gravity, gap   float64
	attack                 bool
	groupMass              []float64
	loaded, omitBody, port bool
	direct                 bool // retain the original factorization for numerical comparisons
	observe                func(*System, int, int, int)
	partials               *PartialTrace
}

func runStrike(keys []physical.CampaignKey, source, velocity int, modes []Mode, shape [][]float64, receiverLoss float64, options renderOptions) (body [][]float64, force, reaction []float64, audit Audit) {
	s, start, count := options.wireLoss.panel(keys, source, modes, shape, receiverLoss, !options.direct, options.groupMass)
	if options.loaded {
		first := 0
		for i, k := range keys {
			n := wireCount(k.Key)
			if i == source && (first != start || n != count) {
				panic("invalid load alignment")
			}
			s.connectLoad(k, first, n)
			first += n
		}
	}
	f, v := make([]float64, len(s.wires)), make([]float64, len(s.wires))
	c := newContact(s, keys[source], start, count, velocity, options.impact, f)
	c.configure(options.surface)
	gravity := options.gravity
	var height float64
	samples := 48000
	if options.attack {
		samples = 4800
	}
	if !options.omitBody {
		body = make([][]float64, len(modes))
		for j := range body {
			body[j] = make([]float64, samples)
		}
	}
	force, reaction = make([]float64, samples), make([]float64, samples)
	audit.Input = .5 * c.mass * c.speed * c.speed
	for i := range force {
		s.predict(f)
		var free [3]float64
		for j := range count {
			free[j] = c.speed - c.h*gravity - s.predictedVelocity(start+j)
		}
		loads, loss := c.solve(free)
		audit.FeltLoss += loss
		total := loads[0] + loads[1] + loads[2]
		if total > 0 {
			copy(f[start:], loads[:count])
			s.predict(f)
			clear(f[start : start+count])
		}
		s.advance(v)
		if options.partials != nil {
			options.partials.record(s, i, start, count, loads)
		}
		if options.observe != nil {
			options.observe(s, i, start, count)
		}
		mid := c.speed - c.h*gravity - c.h*total/c.mass
		c.speed -= 2 * c.h * total / c.mass
		if gravity > 0 {
			c.speed -= 2 * c.h * gravity
			height += 2 * c.h * mid
			audit.Potential = c.mass * gravity * height
			if height <= -options.gap && c.speed < 0 {
				gravity = 0
			}
		}
		force[i] = total
		audit.FeltStored = 0
		for j := range count {
			c.depth[j] += 2 * c.h * (mid - v[start+j])
			stored := c.potential(c.depth[j])
			if c.face[j] != 0 {
				stored *= c.face[j]
			}
			audit.FeltStored += stored
			audit.Work += 2 * c.h * loads[j] * v[start+j]
			if options.port {
				reaction[i] += s.portForce(start+j, loads[j])
			} else {
				reaction[i] += s.Reaction(start + j)
			}
		}
		for j := range body {
			body[j][i] = s.BodyVelocity(j)
		}
		audit.Rebound = .5 * c.mass * c.speed * c.speed
		contactError := audit.Rebound + audit.Potential + audit.FeltStored + audit.FeltLoss + audit.Work - audit.Input
		audit.MaxResidual = max(audit.MaxResidual, math.Abs(contactError))
		if i%480 == 479 {
			audit.Stored, audit.Lost = s.Energy()
			mechanical := audit.Stored + audit.Lost - audit.Work
			audit.MaxResidual = max(audit.MaxResidual, math.Abs(mechanical), math.Abs(contactError+mechanical))
		}
	}
	return
}

package struck

import "math"

// forkParticipation is the clamped-free Euler-Bernoulli mode shape at x,
// normalized to +1 at the free tip. Mode zero is the fundamental. Use the
// measured frequencies separately to allow for loading by the tuning spring.
func forkParticipation(mode int, x float64) float64 {
	b := forkRoot(mode)
	s, c := math.Sincos(b)
	e := math.Exp(-b)
	den := 1 - e*e + 2*s*e
	sigma := (1 + e*e + 2*c*e) / den
	// Evaluate cosh(bx)-sigma*sinh(bx) without subtracting large terms.
	hyper := .5*(1+sigma)*math.Exp(-b*x) + (s-c-e)*math.Exp(-b*(1-x))/den
	u, v := math.Sincos(b * x)
	phi := .5 * (hyper - v + sigma*u)
	if mode%2 == 1 {
		return -phi
	}
	return phi
}

func forkRoot(mode int) float64 {
	b := (float64(mode) + .5) * math.Pi
	for range 5 {
		// cos(b) cosh(b) = -1
		sech := 1 / math.Cosh(b)
		b += (math.Cos(b) + sech) / (math.Sin(b) + sech*math.Tanh(b))
	}
	return b
}

// Free evolution of a damped modal oscillator.
// omega is the observed (damped) angular frequency.
type forkStep struct{ qq, qv, vq, vv float64 }

func forkTransition(omega, decay, dt float64) forkStep {
	r := math.Exp(-decay * dt)
	s, c := math.Sincos(omega * dt)
	p := r * s / omega
	return forkStep{r*c + decay*p, p, -(omega*omega + decay*decay) * p, r*c - decay*p}
}

type forkCoordinate struct {
	energyLoss                float64 // extra free decay per unit squared modal velocity
	q, v, shape, omega, decay float64
	free                      forkStep
}

// forkMotion returns tip displacement on a common dimensionless scale.
// The hammer moves freely after its initial launch. Each modal mass is one
// in tip coordinates. Mass ratio, stiffness and upper-mode damping are
// prototype assumptions, not measurements of the ETI instrument.
func forkMotion(hz float64, modes []float64, speed, hardness, position, damping float64) []float64 {
	return resonatorMotion(hz, modes, speed, hardness, position, damping, resonatorParams{}, nil)
}

// The normal-mode rotation maps the tine coordinate into two coupled
// modes. Both contact force and sensed displacement use the same
// projection. The conjugate tonebar coordinate is orthogonal to the tine.
func resonatorMotion(hz float64, modes []float64, speed, hardness, position, damping float64, p resonatorParams, contacts *int) []float64 {
	return tineMotion(hz, modes, speed, hardness, position, damping, p, contacts, nil, 6*sr)
}

func tineMotion(hz float64, modes []float64, speed, hardness, position, damping float64, p resonatorParams, contacts *int, profile []tineMode, samples int) []float64 {
	return impactMotion(hz, modes, speed, hardness, position, damping, p, contacts, profile, samples, nil)
}

func impactMotion(hz float64, modes []float64, speed, hardness, position, damping float64, p resonatorParams, contacts *int, profile []tineMode, samples int, tip *impactContact) []float64 {
	const dt = 1. / (sr * 4)
	coords := make([]forkCoordinate, len(modes)+1)
	for j := range coords {
		index := j
		f, d := hz, damping
		if j > 0 {
			f = modes[j-1]
			// A missing band must not renumber the remaining beam shapes.
			index = 1
			for _, threshold := range []float64{13, 29, 50} {
				if f/hz > threshold {
					index++
				}
			}
			// The first overtone dies rapidly in the soft E1/F1 openings.
			// Higher modes can remain audible after that initial bell fades.
			d += 3 + float64(index)
			if index == 1 {
				d += 6
			}
		}
		w := 2 * math.Pi * f
		coords[j] = forkCoordinate{shape: forkParticipation(index, position), omega: w, decay: d, free: forkTransition(w, d, dt)}
	}
	weights := make([]float64, len(coords))
	for j := range weights {
		weights[j] = 1
	}
	// In unit-mass coordinates both the contact participation and the
	// tip observation scale with inverse square root of effective mass.
	for i, mode := range profile {
		j := i + 1
		c := &coords[j]
		scale := 1 / math.Sqrt(mode.Mass)
		c.shape = mode.Contact * scale
		weights[j] = mode.Tip * scale
		c.decay = mode.Decay
		c.free = forkTransition(c.omega, c.decay, dt)
	}
	if p.Coupling > 0 {
		s, c := math.Sincos(p.Coupling * math.Pi / 180)
		bar := coords[0]
		bar.shape *= s
		bar.omega = 2 * math.Pi * p.BarHz
		bar.decay = p.BarLoss
		bar.free = forkTransition(bar.omega, bar.decay, dt)
		coords[0].shape *= c
		coords = append(coords, bar)
		weights[0] = c
		weights = append(weights, s)
	}
	var other, cross []float64
	if tip != nil && tip.support != nil {
		coords, weights, cross = tip.support.project(coords, weights, tip, dt)
		other = make([]float64, samples)
		tip.support.other = other
	}
	return advanceImpact(coords, weights, other, cross, speed, hardness, p, contacts, samples, tip)
}

// Shared contact integrator for the fitted and geometry-derived bases.
// The first coordinate is the primary fundamental. If other is present,
// the last coordinate is the perpendicular fundamental.
func advanceImpact(coords []forkCoordinate, weights, other, cross []float64, speed, hardness float64, p resonatorParams, contacts *int, samples int, tip *impactContact) []float64 {
	const referenceMass = .25
	// Changing hammer inertia alone must preserve the contact force law
	// and the displacement units seen by the pickup.
	mass := referenceMass
	if tip != nil && tip.hammerMass > 0 {
		mass = tip.hammerMass
	}
	sub := 4
	if tip != nil && tip.audit != nil && tip.audit.sub > 0 {
		sub = tip.audit.sub
		for i, m := range coords {
			coords[i].free = forkTransition(m.omega, m.decay, 1/float64(sr*sub))
		}
	}
	dt := 1 / float64(sr*sub)
	const stiffness = referenceMass * 5.5e7 // Hertz force coefficient per modal mass
	// Reference displacement for elastic reflection off a rigid support
	// at unit launch speed, projected at the nominal strike point.
	scale := coords[0].omega / (2 * referenceMass * forkParticipation(0, .18))
	out := make([]float64, samples)
	// A zero-length handoff request integrates contact only.
	handoffOnly := samples == 0 && tip != nil && tip.handoff != nil
	if handoffOnly {
		samples = sr / 10
	}
	hammer, velocity := 0., speed
	n := 0
	// Apply equal-and-opposite contact impulses followed by exact
	// free evolution. The hammer escapes on the first separation.
	var memory relaxState
	relaxing := tip != nil && tip.relax != nil
	if relaxing && (tip.Law.Exponent != 1.5 || tip.compliance != 0 || p.Recontact || p.TipLoss != 0 || tip.relax.ratio <= 0 || tip.relax.ratio > 1 || tip.relax.tau <= 0) {
		panic("invalid relaxing contact")
	}
	contact := true
	if contacts != nil {
		*contacts = 1
	}
	for ; n < samples && (n < sr/50 && (contact || p.Recontact) || tip != nil && contact && n < sr/10); n++ {
		if !handoffOnly {
			for j := range coords {
				out[n] += scale * weights[j] * coords[j].q
				if other != nil {
					other[n] += scale * cross[j] * coords[j].q
				}
			}
		}
		for range sub {
			compression, closing, gain := hammer, velocity, 1.
			if relaxing && contact && tip.Law.Width > 0 {
				compression, gain = tip.gradient(coords, hammer)
			} else {
				if tip != nil && tip.Law.Width > 0 {
					tip.spread(coords, hammer)
				}
				for j := range coords {
					compression -= coords[j].shape * coords[j].q
				}
			}
			for j := range coords {
				closing -= coords[j].shape * coords[j].v
			}
			if relaxing && contact && compression > 0 {
				gain *= memory.step(*tip.relax, compression, dt)
				if gain == 0 {
					contact = false
				}
			}
			if !contact && compression > 0 && p.Recontact {
				contact = true
				if contacts != nil {
					*contacts++
				}
			}
			if compression < 0 {
				contact = false
			}
			impulse := 0.
			if contact {
				if tip != nil && tip.compliance > 0 {
					compression = tip.indentation(compression)
				}
				impulse = dt * stiffness * hardness * compression * math.Sqrt(compression) * max(0., 1+p.TipLoss*closing)
				if tip != nil && compression > 0 {
					impulse *= tip.Law.Stiffness * gain
					if tip.Law.Exponent != 1.5 {
						impulse *= math.Pow(compression/impactReference, tip.Law.Exponent-1.5)
					}
					tip.DurationMS += 1000 * dt
					tip.Compression = max(tip.Compression, compression)
				}
			}
			if tip != nil && tip.trace != nil {
				tip.trace.impulses = append(tip.trace.impulses, impulse)
			}
			if tip != nil && tip.audit != nil && tip.audit.observe != nil {
				tip.audit.observe(coords, compression, closing, impulse)
			}
			velocity -= impulse / mass
			hammer += dt * velocity
			for j := range coords {
				m := &coords[j]
				m.v += m.shape * impulse
				a := m.free
				m.q, m.v = a.qq*m.q+a.qv*m.v, a.vq*m.q+a.vv*m.v
			}
		}
	}
	if tip != nil && tip.handoff != nil {
		tip.handoff.capture(coords, n, speed, velocity, mass)
		if handoffOnly {
			return out
		}
	}
	// After separation use the exact sampled second-order recurrence.
	for j, m := range coords {
		fundamental := j == 0 || (other != nil && j == len(coords)-1)
		ringImpact(out[n:], m, scale*weights[j], p, fundamental)
		if other != nil {
			ringImpact(other[n:], m, scale*cross[j], p, fundamental)
		}
	}
	return out
}

func ringImpact(out []float64, m forkCoordinate, gain float64, p resonatorParams, fundamental bool) {
	if gain == 0 {
		return
	}
	if m.energyLoss > 0 {
		ringEnergyLoss(out, m, gain)
		return
	}
	if fundamental && (p.Glide != 0 || p.ExtraLoss != 0) {
		resonatorFree(out, m, gain, p)
		return
	}
	a := forkTransition(m.omega, m.decay, 1./sr)
	trace, det := a.qq+a.vv, math.Exp(-2*m.decay/sr)
	q, next := gain*m.q, gain*(a.qq*m.q+a.qv*m.v)
	for i := 0; i < len(out); i++ {
		out[i] += q
		q, next = next, trace*next-det*q
	}
}

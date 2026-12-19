package physical

import "math"

// The average elastic force is the secant of stored felt energy, including
// the unloaded part of any step that crosses zero indentation. Its work
// telescopes from first touch to separation, even for nonlinear felt.
func (f felt) elasticMean(k, a, b float64) float64 {
	if a <= 0 && b <= 0 {
		return 0
	}
	if math.Abs(b-a) < 1e-6*max(a, b) {
		return f.forceAtSpeed(k, .5*(a+b), 0)
	}
	return (b*f.forceAtSpeed(k, b, 0) - a*f.forceAtSpeed(k, a, 0)) / ((3.5 + .5*float64(f.halfSteps)) * (b - a))
}

type compressionStep struct {
	law                        felt
	start, k, fs, relaxed, mix float64
}

func (c compressionStep) force(relative float64) (force, elastic float64) {
	end := c.start + relative/c.fs
	elastic = c.law.elasticMean(c.k, c.start, end)
	if elastic == 0 {
		return 0, 0
	}
	// The rate term always resists the actual change of compression.
	force = elastic * (1 + c.law.loss*relative/(1+math.Abs(relative)))
	if c.mix > 0 {
		d := .5 * (max(0., c.start) + max(0., end))
		force *= 1 + c.mix*(d-c.relaxed)/(d+c.relaxed)
	}
	return
}

// Solve all wires together. For midpoint hammer velocity, relative speed
// on wire i is free[i] - Y[i]*F[i] - A*sum(F), A = dt/(2*hammerMass).
// The Newton matrix is diagonal plus one shared hammer term. A bounded
// scalar solve below also covers a failed iteration near a contact edge.
type contactSystem struct {
	n       int
	a       float64
	steps   [3]compressionStep
	free, y [3]float64
}

func (c *contactSystem) solve() (force, elastic [3]float64) {
	v := c.free
	for range 10 {
		var total float64
		for j := range c.n {
			force[j], elastic[j] = c.steps[j].force(v[j])
			total += force[j]
		}
		var residual, inv [3]float64
		var err float64
		for j := range c.n {
			residual[j] = v[j] + c.y[j]*force[j] + c.a*total - c.free[j]
			err = max(err, math.Abs(residual[j]))
		}
		if err < 1e-12 {
			return
		}
		var num, den float64
		for j := range c.n {
			dv := 1e-6 * (1 + math.Abs(v[j]))
			f, _ := c.steps[j].force(v[j] + dv)
			slope := max(0., (f-force[j])/dv)
			inv[j] = 1 / (1 + c.y[j]*slope)
			num += slope * inv[j] * residual[j]
			den += slope * inv[j]
		}
		common := c.a * num / (1 + c.a*den)
		for j := range c.n {
			v[j] -= (residual[j] - common) * inv[j]
		}
	}
	return c.bracket()
}

func (c *contactSystem) bracket() (force, elastic [3]float64) {
	eval := func(slow float64) float64 {
		var total float64
		for j := range c.n {
			u := c.free[j] - slow
			f, _ := c.steps[j].force(u)
			lo, hi := u-c.y[j]*f, u
			for range 55 {
				v := .5 * (lo + hi)
				f, _ = c.steps[j].force(v)
				if v+c.y[j]*f > u {
					hi = v
				} else {
					lo = v
				}
			}
			force[j], elastic[j] = c.steps[j].force(.5 * (lo + hi))
			total += force[j]
		}
		return c.a * total
	}
	lo, hi := 0., eval(0)
	for range 55 {
		d := .5 * (lo + hi)
		if eval(d) > d {
			lo = d
		} else {
			hi = d
		}
	}
	return
}

// coupledContact advances the hammer once per wire update. Trial forces
// never mutate the strings or felt. The separate moderator study retains
// its series contact solver.
func (h *hammer3) coupledContact(law felt, stiffness, mass, speed, hammer float64, wire *[3]float64, b *bridgeGroup, rateHz int, elastic *[3]float64) (float64, float64, [3]float64) {
	fs := float64(rateHz)
	c := contactSystem{n: b.count, a: .5 / (mass * fs)}
	for j := range b.count {
		free, mob := b.wires[j].velocity()
		c.free[j], c.y[j] = speed-free, mob
		c.steps[j] = compressionStep{law, hammer - wire[j] - h.gap[j], stiffness / float64(b.count), fs, h.memory[j], h.mix}
	}
	forces, e := c.solve()
	if elastic != nil {
		*elastic = e
	}
	slow := c.a * (forces[0] + forces[1] + forces[2])
	if h.mix > 0 {
		// Subdivide only the internal relaxation along the solved path.
		n := max(1, h.steps)
		follow := 1 / (1 + .0003*fs*float64(n))
		for j := range b.count {
			inc := (c.free[j] - slow - c.y[j]*forces[j]) / (fs * float64(n))
			for sub := 1; sub <= n; sub++ {
				d := max(0., c.steps[j].start+float64(sub)*inc)
				h.memory[j] += follow * (d - h.memory[j])
			}
		}
	}
	return speed - 2*slow, hammer + (speed-slow)/fs, forces
}

package coupling

import (
	"fmt"
	"math"

	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

// Surface specifies a shallow compression law for all wires of a hammer.
// Depth is in metres. Below Depth, the leading force power is 1 (linear)
// or 1.5 (rounded). The zero value keeps the calibrated law. RateSpeed
// is the positive speed scale of the passive rate loss in m/s (default 1).
type Surface struct {
	Depth     float64
	Rounded   bool
	RateSpeed float64
	// Positive Relax replaces rate loss by a unilateral viscous term
	// proportional to the time derivative of the elastic force (seconds).
	Relax float64
	// Gradient adds a depth-dependent speed scale (1/s), so the loss
	// saturates at smaller velocities near first contact.
	Gradient float64
	// Face scales the force at each contact for the same indentation.
	// The zero array retains uniform felt. Omit it in legacy checkpoints.
	Face [3]float64 `json:",omitzero"`
}

type springTerm struct {
	power       int // twice the exponent of stored energy
	coefficient float64
}

func (s springTerm) energy(d float64) float64 {
	return s.coefficient * math.Pow(max(0., d), .5*float64(s.power))
}

// Evaluate the divided difference without subtracting nearly equal energies.
func (s springTerm) mean(a, b float64) float64 {
	if min(a, b) <= 0 {
		if max(a, b) <= 0 {
			return 0
		}
		return (s.energy(b) - s.energy(a)) / (b - a)
	}
	x, y := math.Sqrt(a), math.Sqrt(b)
	sum, p := 1., 1.
	for j := 1; j < s.power; j++ {
		p *= y
		sum = sum*x + p
	}
	return s.coefficient * sum / (x + y)
}

type surfaceLaw struct {
	depth, offset float64
	low, high     springTerm
}

// Match force and tangent at D by taking a positive combination of
// x^q and x^(p+1), x=d/D, with weighted mean exponent p. Continue
// stored energy above D with a constant offset. No new energy source.
func (c *contact) configure(s Surface) {
	c.face = s.Face
	if c.face != ([3]float64{}) {
		for i := range c.count {
			if !(c.face[i] > 0 && c.face[i] < math.Inf(1)) {
				panic("invalid face stiffness")
			}
		}
	}
	if !(s.Gradient >= 0 && s.Gradient <= 1e5 && s.Depth >= 0 && s.Depth <= .0005 && s.RateSpeed >= 0 && s.RateSpeed <= 1 && s.Relax >= 0 && s.Relax <= .001 && (s.Relax == 0 || (s.RateSpeed == 0 && s.Gradient == 0))) {
		panic("invalid hammer surface")
	}
	c.gradient = s.Gradient
	c.relax = s.Relax
	c.rateSpeed = s.RateSpeed
	if c.rateSpeed == 0 {
		c.rateSpeed = 1
	}
	d := s.Depth
	if d == 0 {
		return
	}
	q := 1.
	if s.Rounded {
		q = 1.5
	}
	p := float64(c.power)/2 - 1
	u := c.energy(d)
	term := func(exponent, weight float64) springTerm {
		return springTerm{int(2 * (exponent + 1)), weight * u * (p + 1) / (exponent + 1) / math.Pow(d, exponent+1)}
	}
	w := 1 / (p + 1 - q)
	l := surfaceLaw{depth: d, low: term(q, w), high: term(p+1, 1-w)}
	l.offset = l.energy(d) - u
	c.surface = l
}

func (s surfaceLaw) energy(d float64) float64  { return s.low.energy(d) + s.high.energy(d) }
func (s surfaceLaw) mean(a, b float64) float64 { return s.low.mean(a, b) + s.high.mean(a, b) }

func (c *contact) potential(d float64) float64 {
	if d <= 0 {
		return 0
	}
	if d < c.surface.depth {
		return c.surface.energy(d)
	}
	return c.energy(d) + c.surface.offset
}

func (c *contact) elastic(a, b float64) float64 {
	d := c.surface.depth
	if d == 0 || min(a, b) >= d {
		return c.mean(a, b)
	}
	if max(a, b) <= d {
		return c.surface.mean(a, b)
	}
	lo, hi := min(a, b), max(a, b)
	return ((d-lo)*c.surface.mean(lo, d) + (hi-d)*c.mean(d, hi)) / (hi - lo)
}

// Impact simulates the same coupled strike as ImpactPanel with the
// shallow-compression and loss options specified by the receiver.
func (s Surface) Impact(keys []physical.CampaignKey, source int, impact, gravity, gap float64, modes []Mode, shape [][]float64, loss float64, mass []float64, attack bool) (hammer, reaction []float64, audit Audit) {
	return WireLoss{}.Impact(s, keys, source, impact, gravity, gap, modes, shape, loss, mass, attack)
}

// Impact includes the individual wire losses in the direct energy audit.
func (wire WireLoss) Impact(s Surface, keys []physical.CampaignKey, source int, impact, gravity, gap float64, modes []Mode, shape [][]float64, loss float64, mass []float64, attack bool) (hammer, reaction []float64, audit Audit) {
	return wire.impact(s, keys, source, impact, gravity, gap, modes, shape, loss, mass, attack, nil)
}

func (wire WireLoss) impact(s Surface, keys []physical.CampaignKey, source int, impact, gravity, gap float64, modes []Mode, shape [][]float64, loss float64, mass []float64, attack bool, trace *PartialTrace) (hammer, reaction []float64, audit Audit) {
	if !(impact > 0 && gravity >= 0 && gap >= 0) || math.IsInf(impact+gravity+gap, 1) {
		panic("invalid hammer trajectory")
	}
	_, hammer, reaction, audit = runStrike(keys, source, 127, modes, shape, loss, renderOptions{loaded: true, omitBody: true, groupMass: mass, attack: attack, impact: impact, gravity: gravity, gap: gap, surface: s, wireLoss: wire, partials: trace})
	return
}

// bracketContact is the fallback for very stiff velocity dependence.
// Freeze the other wires, then solve the strictly increasing scalar
// residual between the velocity at the free load and free velocity. Check the simultaneous
// residual after every complete pass. The original tolerance still applies.
func (c *contact) bracketContact(free [3]float64) (force [3]float64, loss float64) {
	var v [3]float64
	for range 128 {
		loss = 0
		for i := range c.count {
			target := free[i]
			for j := range c.count {
				if j != i {
					target -= c.mobility[i][j] * force[j]
				}
			}
			hi := target
			f0, _ := c.load(i, hi)
			// Even if the step ends outside contact, release work
			// from positive initial compression keeps the mean force
			// nonzero. Monotonicity gives a lower bound using f(hi).
			lo := hi - c.mobility[i][i]*f0
			for range 64 {
				mid := lo + (hi-lo)*.5
				if mid == lo || mid == hi {
					break
				}
				f, _ := c.load(i, mid)
				if mid+c.mobility[i][i]*f > target {
					hi = mid
				} else {
					lo = mid
				}
			}
			v[i] = hi
			var d float64
			force[i], d = c.load(i, hi)
			loss += d
		}
		var err float64
		for i := range c.count {
			r := free[i] - v[i]
			for j := range c.count {
				r -= c.mobility[i][j] * force[j]
			}
			err = max(err, math.Abs(r))
		}
		if err < 1e-12 {
			return
		}
	}
	panic(fmt.Sprintf("hammer contact did not converge %+v %v %v %v", c, free, v, force))
}

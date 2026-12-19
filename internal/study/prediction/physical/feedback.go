package physical

import "math"

// ContactProbe describes one isolated strike. No measurements from the
// held strike are available to the mechanics.
type ContactProbe struct {
	Key, Velocity, Wires, Steps, Episodes                   int
	Stage, Solver                                           string
	Hz, Loss, Memory, Width, Mass, Launch, Exit             float64
	Impulse, Peak, ActiveMS, LastMS, MaxMotion, MaxVelocity float64
	Signal                                                  []float64
}

// Solve F = F_felt(d, hammerSpeed - freeVelocity - mobility*F).
// For the guide, part of the local velocity comes from this same force.
// The RHS is nonincreasing and its value at zero is an upper bound.
// Both solvers expose the work velocity over this force step.
func (f felt) contactForce(k, depth, relative, mobility, scale float64) float64 {
	hi := scale * f.forceAtSpeed(k, depth, relative)
	if mobility == 0 || hi == 0 || f.loss == 0 {
		return hi
	}
	lo := 0.
	for range 40 {
		mid := (lo + hi) * .5
		if mid < scale*f.forceAtSpeed(k, depth, relative-mobility*mid) {
			lo = mid
		} else {
			hi = mid
		}
	}
	return .5 * (lo + hi)
}

type contactCase struct {
	name                              string
	fast, fixed, relative, difference bool
}

var feedbackCases = []contactCase{
	{name: "native"},
	{name: "fixed", fixed: true},
	{name: "position"},
	{name: "difference", difference: true},
	{name: "relative", relative: true},
	{name: "position4", fast: true},
	{name: "difference4", fast: true, difference: true},
	{name: "relative4", fast: true, relative: true},
}

func (m keyMechanics) feedbackStrike(v int, wave bool, c contactCase) ContactProbe {
	return m.feedbackLoad(v, wave, c, nil)
}

func (m keyMechanics) feedbackLoad(v int, wave bool, c contactCase, forceTrace []float64) ContactProbe {
	if m.moderator != 0 || m.axis.exchange != 0 {
		panic("expected ordinary hammer and single-axis wires")
	}
	fs, n := float64(rate), rate
	if c.fast {
		fs, n = fastRate, fastRate+len(lowpass)/2
	}
	h := m.hammer
	h.gap = m.wires.gap
	b := m.portsAt(wave, m.strength, h.width, fs)
	k := m.s.stiffness / float64(b.count)
	speed, hammer := m.curve.speed(v), 0.
	p := ContactProbe{Velocity: v, Wires: b.count, Steps: 1, Stage: c.name, Hz: m.s.hz, Loss: m.law.loss, Memory: h.mix, Width: h.width, Mass: h.massAt(m.s.hz), Launch: speed}
	if c.name == "native" {
		p.Steps = max(1, h.steps)
	}
	var wire, prev, force [3]float64
	active := false
	raw := make([]float64, n)
	for i := range raw {
		var load float64
		if c.name == "native" {
			speed, hammer, force = h.coupledContact(m.law, m.s.stiffness, p.Mass, speed, hammer, &wire, b, rate, nil)
			load = force[0] + force[1] + force[2]
		} else {
			for j := range b.count {
				x := wire[j]
				if c.fixed {
					x = 0
				}
				depth := max(0., hammer-x-h.gap[j])
				rel, mobility := speed, 0.
				if c.relative && depth > 0 {
					free, mob := b.wires[j].velocity()
					rel, mobility = speed-free, mob
				} else if c.difference {
					rel = (depth - prev[j]) * fs
				}
				prev[j] = depth
				scale := 1.
				if h.mix > 0 {
					if depth > 0 {
						scale += h.mix * (depth - h.memory[j]) / (depth + h.memory[j])
					}
					h.memory[j] += (depth - h.memory[j]) / (1 + .0003*fs)
				}
				force[j] = m.law.contactForce(k, depth, rel, mobility, scale)
				load += force[j]
			}
			speed -= load / (p.Mass * fs)
			hammer += speed / fs
		}
		if load > 0 {
			if !active {
				p.Episodes++
			}
			p.ActiveMS += 1000 / fs
			p.LastMS = float64(i+1) * 1000 / fs
			p.Impulse += load / fs
			p.Peak = max(p.Peak, load)
			for j := range b.count {
				if force[j] > 0 {
					free, mob := b.wires[j].velocity()
					p.MaxVelocity = max(p.MaxVelocity, math.Abs(free+mob*force[j]))
					p.MaxMotion = max(p.MaxMotion, math.Abs(wire[j]))
				}
			}
		}
		if forceTrace != nil {
			forceTrace[i] = load
		}
		active = load > 0
		raw[i] = b.step(force, &wire)
	}
	p.Exit = speed
	if !(p.Impulse > 0 && math.Abs(p.Impulse-p.Mass*(p.Launch-p.Exit)) < 1e-10) {
		panic("invalid contact impulse")
	}
	p.Signal = raw
	if c.fast {
		p.Signal = downsample(raw, rate)
	}
	return p
}

func traceFeedback(key int, m keyMechanics, b board3, v int, observe func(ContactProbe)) {
	for _, c := range feedbackCases {
		for j, name := range []string{"modal", "dwg"} {
			p := m.feedbackStrike(v, j == 1, c)
			p.Key, p.Solver = key, name
			p.Signal = b.apply(p.Signal)
			observe(p)
		}
	}
}

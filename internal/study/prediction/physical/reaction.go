package physical

// Reaction returns the original dry signal, estimated transverse force
// on a fixed bridge (N) and total hammer force (N) from one strike.
// The observer leaves feedback, contact and the mechanical energy balance
// unchanged. This is a fixed-support proxy, not a loaded bridge solution.
func (c CampaignKey) Reaction(v int, wave bool) (legacy, reaction, force []float64) {
	m := c.mechanics()
	reaction = make([]float64, rate)
	force = make([]float64, rate)
	legacy = m.traceBridge(v, rate, wave, m.strength, m.hammer, force, nil, func(b *bridgeGroup) {
		m.observeReaction(b, wave, reaction)
	})
	return
}

func (g group) observeReaction(b *bridgeGroup, wave bool, dst []float64) {
	mass := g.wireGroupMass() / float64(b.count)
	for j := range b.count {
		s := g.bridgeWire(j)
		port := b.wires[j]
		i := 0
		if wave {
			// The guide uses impedance 2 M f1. A fixed reflection doubles
			// incident force. Propagate from the edge of the footprint at the
			// nominal speed, retaining the solver's lumped dispersion and loss
			// on the returning wave. This tap cannot affect the feedback delay.
			line := delay(port.travel)
			b.wires[j].advance = func(f float64) (float64, float64) {
				x, out := port.advance(f)
				dst[i] += 4 * mass * s.hz * line.buf[line.index]
				line.push(out)
				i++
				return x, out
			}
			continue
		}
		// For displacement q_n sin(n pi x/L), evaluate -T dy/dx at L.
		// T/L = 4 M f1²/(1+B), and mode.x = 2 pi f_n q_n. This keeps
		// only the tension component, omitting bending shear at the support.
		weight := make([]float64, len(port.modes))
		for k := range weight {
			n := float64(k + 1)
			weight[k] = float64(1-2*(k%2)) * 2 * mass * s.hz / (1 + s.b) * (n * s.hz / s.partial(n))
		}
		b.wires[j].advance = func(f float64) (float64, float64) {
			x, out := port.advance(f)
			var load float64
			for k, w := range weight {
				load += w * port.modes[k].x
			}
			dst[i] += load
			i++
			return x, out
		}
	}
}

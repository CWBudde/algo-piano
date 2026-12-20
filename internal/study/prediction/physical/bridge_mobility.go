package physical

// MobilityProbe records the seven mechanical port midpoints, the D7
// reaction and the two mode velocities. Only the diagnostic replay
// allocates these channels. All state evolves in the usual scatter().
type MobilityProbe struct {
	Coefficients       [][2]float64
	FinalP, FinalQ     [2]float64
	traces             [][]float64
	primary, secondary float64
}

func (m *MobilityProbe) record(b *sympatheticBridge, i, receiver int) {
	n, o := len(b.keys)/2, b.osc
	if i == 0 {
		m.primary, m.secondary = projection(b.oscRatio())
		m.Coefficients = make([][2]float64, n)
		m.traces = make([][]float64, n+3)
		for k := range m.traces {
			m.traces[k] = make([]float64, rate)
		}
		for j := range n {
			w := b.keys[j].weight / m.primary
			m.Coefficients[j] = [2]float64{w * o.g, w * o.second.g}
			if o.spatial != nil {
				c := o.spatial[j]
				m.Coefficients[j] = [2]float64{c.first / m.primary, c.second / m.primary}
			}
		}
	}
	for j := range n {
		a, z := &b.keys[j], &b.keys[n+j]
		m.traces[j][i] = .5 * (m.primary*(a.incident+a.outgoing) + m.secondary*(z.incident+z.outgoing))
	}
	e := b.keys[receiver].weight * o.effort
	if o.spatial != nil {
		e = o.spatial[receiver].effort
	}
	m.traces[n][i] = e / m.primary
	m.traces[n+1][i] = .5 * (m.FinalP[0] + o.p)
	m.traces[n+2][i] = .5 * (m.FinalP[1] + o.second.p)
	m.FinalP = [2]float64{o.p, o.second.p}
	m.FinalQ = [2]float64{o.q, o.second.q}
}

func (b *sympatheticBridge) oscRatio() float64 {
	return b.keys[len(b.keys)/2].weight / b.keys[0].weight
}

// Replay the archived pair, spatial, joint and fixed-reference fits
// on identical medium and loud strikes. No fitting or model selection.
func traceBridgeMobility(keys []fittedKey, board board3, held int, panel []keyMechanics, receiver int, cfg Refinement) {
	seed := cfg.PolarSeed[98]
	for _, k := range cfg.PolarSeed {
		if k.Axis != seed.Axis || k.Tensions != seed.Tensions || k.Direction != seed.Direction {
			panic("inconsistent mobility seed")
		}
	}
	model := restoreTensions(restoreJoint(keys, panel, cfg.PolarSeed), receiver, seed.Tensions)
	uniform := seed.Pair
	uniform.Shape = SpatialProbe{}
	for stage, bridge := range []ReactiveProbe{uniform, seed.Pair, seed.PreviousPair, seed.FixedPair} {
		excitation := cfg.SympatheticMode == "d7-excitation"
		if excitation && stage+3 != 6 {
			continue
		}
		for i, k := range keys {
			if i == receiver {
				continue
			}
			for _, v := range []int{80, 127} {
				for j, name := range []string{"modal", "dwg"} {
					a, r := seed.Axis, bridge
					a.DirectionProbe = &seed.Direction
					t := &TransferProbe{}
					if excitation {
						t.ExcitationProbe = newExcitationProbe(model.panel, i, j == 1, a, r)
					} else {
						t.MobilityProbe = &MobilityProbe{}
					}
					p := observedStrike(model.panel, i, receiver, v, j == 1, 0, &r, &a, t)
					p.Key, p.Held, p.Solver = k.Key, held, name
					p.Total, p.Receiver = board.apply(p.Total), board.apply(p.Receiver)
					p.BridgeFitProbe = &BridgeFitProbe{Stage: stage + 3, PairProbe: pairProbe(r, t), SpatialProbe: &r.Shape}
					if excitation {
						t.Streams = t.ExcitationProbe.traces
					} else {
						t.Streams = t.MobilityProbe.traces
					}
					cfg.TraceSympathetic(p)
				}
			}
		}
	}
}

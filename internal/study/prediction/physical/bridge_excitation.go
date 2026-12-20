package physical

import "math"

// ExcitationProbe decomposes the linear string response to the actual,
// nonlinear contact forces. No probe signal feeds the strike. Cut each
// struck wire immediately after scattering. For a guide this is the
// bridgeward wave, for Modal the signed velocity projection (no delay).
type ExcitationProbe struct {
	ActiveWires                                         int
	LaunchWork, FirstWork, AllReturnWork, MaxSpeedError float64
	traces                                              [][]float64
	first                                               sympatheticBridge
	returned, check                                     sympatheticKey
	primary, secondary                                  float64
}

func newExcitationProbe(panel []keyMechanics, active int, wave bool, a DualAxisProbe, r ReactiveProbe) *ExcitationProbe {
	x := &ExcitationProbe{traces: make([][]float64, 8)}
	for j := range x.traces {
		x.traces[j] = make([]float64, rate)
	}
	x.first = makeStringBridge(panel, wave, 0, &a)
	x.first.connect(&r)
	x.primary, x.secondary = projection(x.first.oscRatio())
	x.returned.init(panel[active], wave)
	x.check.init(panel[active], wave)
	x.ActiveWires = x.returned.port.count
	return x
}

// Set each wire's outgoing signed sum to the requested value. For
// Modal the correction acts equally on each signed modal coordinate.
// All motion orthogonal to that projection stays in the wire.
func setReturn(k *sympatheticKey, j int, value float64) {
	w := k.port.wires[j]
	w.reflect((value - k.raw[j]) / float64(w.dim))
}

func reflectedSum(k *sympatheticKey, j int) float64 {
	return k.raw[j] + float64(k.port.wires[j].dim)*(k.outgoing-k.incident)*k.write[j]
}

func (x *ExcitationProbe) record(b *sympatheticBridge, i, active int) {
	n := len(b.keys) / 2
	k, side := &b.keys[active], &b.keys[active+n]
	first := &x.first.keys[active]
	var force [3]float64
	for j := range k.port.count {
		force[j] = k.meter.wires[j].applied
		x.traces[j][i] = force[j]
	}
	// All other incident coordinates in the shadow bridge stay zero.
	// Keep every local filter and both bridge resonances dynamic.
	first.advance(force)
	x.first.osc.scatter(x.first.keys)
	x.returned.advance([3]float64{})
	x.check.advance([3]float64{})
	for j := range k.port.count {
		setReturn(first, j, 0)
		setReturn(&x.returned, j, reflectedSum(first, j))
		setReturn(&x.check, j, reflectedSum(k, j))
		v := first.meter.wires[j].speed
		u := x.returned.meter.wires[j].speed
		z := x.check.meter.wires[j].speed
		x.MaxSpeedError = max(x.MaxSpeedError, math.Abs(k.meter.wires[j].speed-v-z))
		x.LaunchWork += force[j] * v / rate
		x.FirstWork += force[j] * u / rate
		x.AllReturnWork += force[j] * z / rate
		x.traces[5][i] += u / float64(k.port.count)
		x.traces[6][i] += z / float64(k.port.count)
	}
	x.traces[3][i] = x.primary * first.incident
	x.traces[4][i] = x.primary*first.outgoing + x.secondary*x.first.keys[active+n].outgoing
	x.traces[7][i] = .5 * (x.primary*(k.incident+k.outgoing) + x.secondary*(side.incident+side.outgoing))
}

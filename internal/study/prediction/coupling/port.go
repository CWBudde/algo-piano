package coupling

import "github.com/cwbudde/algo-piano/internal/study/prediction/physical"

// StrikePort returns the total hammer load and the work-conjugate force
// exerted on the bare body by the struck unison, both in N. The mechanical
// update matches StrikeMass with explicit group masses, or StrikeSupport
// if groupMass is nil. A positive force pushes the endpoint in the positive
// direction. Other unisons also drive the body but are excluded here.
func StrikePort(keys []physical.CampaignKey, source, velocity int, modes []Mode, shape [][]float64, receiverLoss float64, groupMass []float64) (hammer, port []float64, audit Audit) {
	if groupMass != nil && len(groupMass) != len(keys) {
		panic("wrong group mass count")
	}
	_, hammer, port, audit = runStrike(keys, source, velocity, modes, shape, receiverLoss, renderOptions{loaded: true, omitBody: true, groupMass: groupMass, port: true})
	return
}

// Called after advancing, before any new prediction. The stored increments
// dv are half the velocity change in the midpoint step. The split common
// load changes relative velocities afterwards, leaving dv and all body
// states untouched. It has no separate force doing work on the bare body.
func (s *System) portForce(i int, hammer float64) float64 {
	z := &s.wires[i]
	var displacement, dv float64
	for j, shape := range z.shape {
		b := &s.body[j]
		displacement += shape * (b.x - s.h*(b.v-b.dv))
		dv += shape * b.dv
	}
	momentum := z.mass * dv
	for j := range z.modes {
		m := &z.modes[j]
		momentum += m.cross * m.dv
	}
	return z.position*hammer - z.stiffness*displacement - momentum/s.h
}

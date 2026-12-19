package physical

import "math"

// hammer3 belongs to one strike. The bridge solver distributes forces over
// width (fraction of speaking length). Width and felt constants are hypotheses.
// memory tracks relaxed indentation at each wire independently.
type hammer3 struct {
	massKg    float64 // zero selects the pitch-dependent estimate
	gap       [3]float64
	moderator float64
	width     float64
	steps     int
	mix       float64
	memory    [3]float64
}

func hammers3() []hammer3 {
	return []hammer3{
		{},
		{steps: 4},
		{steps: 4, width: .008},
		{steps: 4, width: .008, mix: .35},
		{steps: 4, width: .024, mix: .35},
	}
}

// The separate moderator and fixed-wire controls use this original
// update. Only hammer motion and relaxation are substepped. The string is
// stationary during the four updates. Use the same audio-rate indentation
// history for the existing velocity term as the previous pilot. Return
// mean force, preserving the total impulse on each string.
func (h *hammer3) contact(law felt, stiffness, hammerMass, speed, hammer float64, wire, prev *[3]float64, n int) (nextSpeed, nextHammer float64, forces [3]float64) {
	steps := max(1, h.steps)
	freq := float64(steps * rate)
	k := stiffness / float64(n)
	// Backward Euler relaxation with a 0.3 ms time constant.
	follow := 1 / (1 + .0003*freq)
	history := *prev
	for sub := range steps {
		var load float64
		for j := range n {
			depth := max(0., hammer-wire[j]-h.gap[j])
			if h.moderator > 0 && depth > 0 {
				depth = h.hammerDepth(law, k, depth, history[j], h.memory[j], n)
			}
			f := h.force(law, k, depth, history[j], h.memory[j])
			if h.mix > 0 {
				h.memory[j] += follow * (depth - h.memory[j])
			}
			if sub == 0 {
				prev[j] = depth
			}
			load += f
			forces[j] += f / float64(steps)
		}
		speed -= load / (hammerMass * freq)
		hammer += speed / freq
	}
	return speed, hammer, forces
}

// Pure trial force. Commit the hammer's memory only after the series
// contact has converged, using just the hammer's share of indentation.
func (h *hammer3) force(law felt, k, depth, previous, relaxed float64) float64 {
	f := law.force(k, depth, previous)
	if h.mix > 0 && depth > 0 {
		f *= 1 + h.mix*(depth-relaxed)/(depth+relaxed)
	}
	return f
}

func (h hammer3) massAt(hz float64) float64 {
	if h.massKg != 0 {
		return h.massKg
	}
	return .008 * math.Pow(260/hz, .15)
}

package physical

// Replay the two archived MIDI 70 calibrations fitted on pp and mf only.
// Each bit substitutes one setting from the corrected fit. No search uses
// the results of these interventions.
const (
	bbUnison = 1 << iota
	bbBridge
	bbDamping
	bbStiffness
	bbCases
)

func bb4Mechanics(mask int) keyMechanics {
	for _, r := range contactPanel {
		if r.held != 127 || r.key != 70 {
			continue
		}
		m := r.mechanics()
		if mask&bbUnison != 0 {
			m.count, m.cents = 2, 1.65
		}
		if mask&bbBridge != 0 {
			m.strength = 2
		}
		if mask&bbDamping != 0 {
			m.s.loss = .6055084100037791
		}
		if mask&bbStiffness != 0 {
			m.s.stiffness = 1.7333564045239022e9
		}
		return m
	}
	panic("missing frozen B-flat calibration")
}

// BB4Contact compares all combinations on the common final soundboard.
// Also replay the two leading unison choices at the earlier selection
// step, before the second stiffness search and board refinement.
func BB4Contact(v int, observe func(mask int, stiffness float64, p DecayProbe)) {
	emit := func(stage string, mask int, m keyMechanics, b board3) {
		emitDecay(70, m, b, v, stage, func(p DecayProbe) {
			observe(mask, m.s.stiffness, p)
		})
	}
	for mask := range bbCases {
		emit("final", mask, bb4Mechanics(mask), contactBoards[127])
	}
	if v == 127 {
		return
	}
	initial := board3{low: 240, high: 3200, decay: .25, weights: [8]float64{3, 0, 3, 3, 1.5}}
	for _, mask := range []int{0, bbUnison | bbBridge} {
		m := bb4Mechanics(mask)
		m.s.loss, m.s.stiffness, m.damping.weight = .8555084100037791, 4e9, .25
		emit("selection", mask, m, initial)
	}
}

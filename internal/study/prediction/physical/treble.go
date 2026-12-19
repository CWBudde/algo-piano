package physical

// DecayProbe contains one diagnostic strike. Interventions are applied
// after calibration and cannot feed into fitting or change the control.
type DecayProbe struct {
	Endpoints                                   *EndpointTrace
	Key, Velocity, Wires, Lag                   int
	Hz, B, Base, Slope, Weight, Cents, Strength float64
	Stage, Solver                               string
	Signal, Moment                              []float64
}

func traceDecay(panel []fittedKey, b board3, v int, observe func(DecayProbe)) {
	for _, k := range panel {
		if k.Key < 60 {
			continue
		}
		for _, stage := range []string{"combined", "no_slope", "no_filter", "flat_loss", "no_detune", "no_bridge", "no_both", "dry", "bridge_2", "unison_3"} {
			m := k.mechanics()
			switch stage {
			case "no_slope", "flat_loss":
				m.s.slope = 0
			case "no_detune", "no_both":
				m.cents = 0
			case "bridge_2":
				m.strength = 2
			case "unison_3":
				m.count, m.cents = 3, 1.65
			}
			if stage == "no_filter" || stage == "flat_loss" {
				m.damping = lossShape{}
			}
			if stage == "no_bridge" || stage == "no_both" {
				m.strength = 0
			}
			emitDecay(k.Key, m, b, v, stage, observe)
		}
	}
}

func emitDecay(key int, m keyMechanics, b board3, v int, stage string, observe func(DecayProbe)) {
	for j, solver := range []string{"modal", "dwg"} {
		var moment []float64
		if stage == "mic-radiation" {
			moment = make([]float64, 2*rate)
		}
		x := m.traceOutputs(v, 2*rate, j == 1, m.strength, m.hammer, nil, nil, moment)
		if moment != nil {
			moment = b.apply(moment)
		}
		if stage != "dry" {
			x = b.apply(x)
		}
		observe(DecayProbe{Key: key, Velocity: v, Wires: m.count, Lag: m.damping.lag, Hz: m.s.hz, B: m.s.b, Base: m.s.loss, Slope: m.s.slope, Weight: m.damping.weight, Cents: m.cents, Strength: m.strength, Stage: stage, Solver: solver, Signal: x, Moment: moment})
	}
}

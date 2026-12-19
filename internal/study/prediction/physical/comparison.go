package physical

// CompareObjectives isolates two changes against the unregularized joint fit.
// Decay replays the full joint search from its original initialization.
// Radiation retains the final baseline mechanics, including the hammer.
func CompareObjectives(keys []TrainingKey, target int) ([][3]JointResult, [3]string, error) {
	var reports [3]string
	_, start, initial, err := sequential(keys, target)
	if err != nil {
		return nil, reports, err
	}
	control, b := optimizeJoint(start, initial, nil, 0)
	decay, d := optimizeDecay(start, initial)
	radiation, description := optimizeRadiation(control, b)
	reports = [3]string{b.String(), d.String(), description}
	out := make([][3]JointResult, len(start))
	for arm, apply := range []func([]float64) []float64{b.apply, d.apply, radiation} {
		panel := control
		if arm == 1 {
			panel = decay
		}
		for i, k := range panel {
			out[i][arm] = JointResult{
				Estimate:  k.mechanics().predictWith(target, apply),
				Stiffness: k.s.stiffness, Position: k.s.position,
				TrainError: k.cost(k.strength, k.hammer, apply, false) / float64(2*len(k.Vel)),
			}
		}
	}
	return out, reports, nil
}

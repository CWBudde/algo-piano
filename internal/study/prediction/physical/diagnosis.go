package physical

// Trace the existing joint model at three points without changing its inputs.
type Trace struct {
	Hz, B, Position, Stiffness, Width, FeltLoss, ContactMS, PeakN float64
	ExponentSteps, Wires, Contacts                                int
	Dry, Wet                                                      []float64
	Sensitivity                                                   [7]float64
}

func (k fittedKey) trace(v int, wave bool, board board3) Trace {
	h := hammers3()[k.hammer]
	force := make([]float64, rate)
	t := Trace{Hz: k.s.hz, B: k.s.b, Position: k.s.position, Stiffness: k.s.stiffness, Width: h.width, FeltLoss: k.law.loss, ExponentSteps: k.law.halfSteps, Wires: k.count}
	t.Dry = k.coupledTrace(v, rate, wave, k.strength, h, force)
	for i, f := range force {
		t.PeakN = max(t.PeakN, f)
		if f > 0 {
			t.ContactMS += 1000. / rate
			if i == 0 || force[i-1] == 0 {
				t.Contacts++
			}
		}
	}
	t.Wet = board.apply(t.Dry)
	return t
}

func TraceBass(keys []TrainingKey, target int, brightness func([]float64) float64) (map[int][2]Trace, error) {
	_, start, initial, err := sequential(keys, target)
	if err != nil {
		return nil, err
	}
	control, b := optimizeJoint(start, initial, nil, 0)
	out := map[int][2]Trace{}
	for _, k := range control {
		if k.Key == 39 || k.Key == 40 {
			// Diagnostic intervention only. Copy one block from the adjacent
			// training fit, keeping every other parameter fixed. Retain only the
			// resulting brightness difference, never a playable model or clip.
			for _, other := range control {
				if other.Key != 79-k.Key {
					continue
				}
				var pair [2]Trace
				for j := range pair {
					t := k.trace(target, j == 1, b)
					base := brightness(t.Wet)
					for n := range t.Sensitivity {
						a := k
						h := hammers3()[a.hammer]
						switch n {
						case 0:
							a.s.stiffness = other.s.stiffness
						case 1:
							a.s.position = other.s.position
						case 2:
							h.width = hammers3()[other.hammer].width
						case 3:
							a.law = other.law
							old := h.width
							h = hammers3()[other.hammer]
							h.width = old
						case 4:
							a.count, a.cents = other.count, other.cents
						case 5:
							a.s.b = other.s.b
						case 6:
							a.strength = other.strength
						}
						t.Sensitivity[n] = brightness(b.apply(a.coupled(target, 6144, j == 1, a.strength, h))) - base
					}
					pair[j] = t
				}
				out[k.Key] = pair
			}
		}
	}
	return out, nil
}

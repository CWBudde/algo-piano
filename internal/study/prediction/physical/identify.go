package physical

// Estimate holds the effective mechanical parameters and the two predictions.
type Estimate struct {
	Base, Weight, Cents, Strength float64
	Lag, Count                    int
	Audio                         [2][]float64
}

type fittedKey struct {
	selected
	hammer int
}

func (k fittedKey) predict(target int, b board3) Estimate {
	return k.mechanics().predictWith(target, b.apply)
}

// keyMechanics is the complete per-key input for an isolated strike.
// Training audio, velocity labels and calibration losses stay in fittedKey.
type keyMechanics struct {
	group
	strength float64
	hammer   hammer3
}

func (k fittedKey) mechanics() keyMechanics {
	return keyMechanics{group: k.group, strength: k.strength, hammer: hammers3()[k.hammer]}
}

func (k keyMechanics) predictWith(target int, apply func([]float64) []float64) Estimate {
	e := Estimate{Base: k.s.loss, Weight: k.damping.weight, Lag: k.damping.lag, Count: k.count, Cents: k.cents, Strength: k.strength}
	for j := range 2 {
		e.Audio[j] = apply(k.coupled(target, rate, j == 1, k.strength, k.hammer))
	}
	return e
}

// Reuse the dry strikes. Evaluate each causal board with the actual frame
// metric, including transients and normalization, across every training key.
func timeBoard(keys []fittedKey, b board3) board3 {
	return timeBoardWith(keys, b, func(i, l int, y []float64) float64 { score, _ := keys[i].Loss(l, y); return score })
}

type trainingStrike struct {
	key, layer int
	dry        []float64
}

func dryStrikes(keys []fittedKey) []trainingStrike {
	var dry []trainingStrike
	for i, k := range keys {
		for layer, v := range k.Vel {
			for j := range 2 {
				dry = append(dry, trainingStrike{i, layer, k.coupled(v, rate, j == 1, k.strength, hammers3()[k.hammer])})
			}
		}
	}
	return dry
}

func timeBoardWith(keys []fittedKey, b board3, loss func(int, int, []float64) float64) board3 {
	dry := dryStrikes(keys)
	cost := func(t board3) float64 {
		var total float64
		for _, d := range dry {
			total += loss(d.key, d.layer, t.apply(d.dry))
		}
		return total
	}
	if b == (board3{}) {
		b = board3{low: 55, high: 6000, decay: 1}
	}
	best := cost(b)
	try := func(t board3) {
		if t != b {
			if c := cost(t); c < best {
				b, best = t, c
			}
		}
	}
	for _, hi := range []float64{1200, 1800, 3200, 6000, 10000, 16000} {
		t := b
		t.high = hi
		try(t)
	}
	for _, lo := range []float64{25, 55, 100, 160, 240} {
		t := b
		t.low = lo
		try(t)
	}
	for _, scale := range []float64{.25, .5, 1, 1.5} {
		t := b
		t.decay = scale
		try(t)
	}
	for i := range b.weights {
		for _, w := range []float64{0, .35, .75, 1.5, 3} {
			t := b
			t.weights[i] = w
			try(t)
		}
	}
	return b
}

func jointUnison(k fittedKey, b board3) fittedKey {
	return selectUnison(k, b, 1)
}

func selectUnison(k fittedKey, b board3, minCount int) fittedKey {
	if k.count < minCount {
		k.count, k.cents = minCount, .85
	}
	best := k.cost(k.strength, k.hammer, b.apply, false)
	chosen := k
	for n := minCount; n <= 3; n++ {
		for _, c := range []float64{0, .35, .85, 1.65, 3} {
			if (n == 1) != (c == 0) {
				continue
			}
			k.count, k.cents = n, c
			for _, strength := range []float64{0, .25, 1, 2} {
				if score := k.cost(strength, k.hammer, b.apply, false); score < best {
					best, chosen = score, k
					chosen.strength = strength
				}
			}
		}
	}
	return chosen
}

// Identify holds contact fixed throughout. No target samples are available.
func Identify(keys []TrainingKey, target int) ([][4]Estimate, string, error) {
	out, _, b, err := sequential(keys, target)
	return out, b.String(), err
}

func sequential(keys []TrainingKey, target int) ([][4]Estimate, []fittedKey, board3, error) {
	var panel []fittedKey
	var b board3
	_, _, err := fitShared(keys, target, func(s []selected, board board3, p []Prediction) {
		b = board
		for i, k := range s {
			panel = append(panel, fittedKey{k, p[i].Hammer})
		}
	})
	if err != nil {
		return nil, nil, b, err
	}
	out := make([][4]Estimate, len(panel))
	for i, k := range panel {
		out[i][0] = k.predict(target, b)
		k.group = fitLoss(k.group, observations(k.s, k.Train))
		panel[i] = k
		out[i][1] = k.predict(target, b)
	}
	b = timeBoard(panel, b)
	for i, k := range panel {
		out[i][2] = k.predict(target, b)
		panel[i] = jointUnison(k, b)
		out[i][3] = panel[i].predict(target, b)
	}
	return out, panel, b, nil
}

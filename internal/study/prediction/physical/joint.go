package physical

import (
	"fmt"
	"math"
	"slices"
)

// Compare the decay of corresponding partials, since a lag in samples
// represents a different fraction of a period on each note.
func contrast(a, b group) float64 {
	decay := func(g group, n float64) float64 {
		f := g.s.partial(n)
		return g.s.loss + g.s.slope*f*f/1e6 + g.damping.loss(f, g.s.hz)
	}
	sq := func(x float64) float64 { return x * x }
	d := sq(math.Log2(a.s.stiffness/b.s.stiffness)/2) + sq((a.s.position-b.s.position)/.025)
	for n := 1.; n <= 4; n++ {
		d += .25 * sq(math.Log2(decay(a, n)/decay(b, n)))
	}
	return d
}

func anchors(neighbors []TrainingKey, target int) (map[int]group, error) {
	m := map[int]group{}
	for _, k := range neighbors {
		if slices.Contains(k.Vel, target) {
			return nil, fmt.Errorf("neighbor %d contains held velocity", k.Key)
		}
		s, err := fitString(k.Key, k.Vel, k.Train, target)
		if err != nil {
			return nil, err
		}
		m[k.Key] = fitLoss(group{s: s}, observations(s, k.Train))
	}
	return m, nil
}

// Each coordinate uses all training strikes and both solvers.
// Keep the original value on ties. The board step uses the same spectral
// objective, since the neighbor penalty is independent of radiation.
func refine(k fittedKey, b board3, adj []group, lambda, step float64) fittedKey {
	score := func(t fittedKey) float64 {
		value := t.cost(t.strength, t.hammer, b.apply, false) / float64(2*len(t.Vel))
		for _, a := range adj {
			value += lambda * contrast(t.group, a)
		}
		return value
	}
	return refineWith(k, step, score)
}

func refineWith(k fittedKey, step float64, score func(fittedKey) float64) fittedKey {
	return refineBounded(k, step, 0, score)
}
func refineBounded(k fittedKey, step, center float64, score func(fittedKey) float64) fittedKey {
	best := score(k)
	try := func(t fittedKey) {
		if t.group == k.group {
			return
		}
		if c := score(t); c < best {
			k, best = t, c
		}
	}
	// Change base and shape together to escape the constant-decay solution.
	seed := k
	for _, scale := range []float64{0, .5, 1, 1.5} {
		for _, shift := range []float64{-1, 0, 1} {
			t := seed
			t.damping.weight = max(-4., min(4., seed.damping.weight*scale))
			t.s.loss = max(.15, min(12., seed.s.loss+math.Abs(seed.damping.weight)-math.Abs(t.damping.weight)+shift*step))
			try(t)
		}
	}
	seed = k
	for _, d := range []float64{-1, 0, 1} {
		for _, p := range []float64{-1, 0, 1} {
			t := seed
			span := 2.0
			if center > 0 {
				span = .5
			}
			t.s.stiffness = boundStiffness(seed.s.stiffness*math.Exp2(span*step*d), center)
			t.s.position = max(.09, min(.165, seed.s.position+.025*step*p))
			try(t)
		}
	}
	return k
}

type JointResult struct {
	Estimate
	Stiffness, Position, TrainError, Contrast float64
}

// Joint compares two equally budgeted searches from the same sequential fit.
func Joint(keys, neighbors []TrainingKey, target int) ([][3]JointResult, [3]string, error) {
	var boards [3]string
	priors, err := anchors(neighbors, target)
	if err != nil {
		return nil, boards, err
	}
	_, start, initial, err := sequential(keys, target)
	if err != nil {
		return nil, boards, err
	}
	out := make([][3]JointResult, len(start))
	adjacent := make(map[int][]group)
	for _, k := range start {
		for _, n := range []int{k.Key - 1, k.Key + 1} {
			if g, ok := priors[n]; ok {
				adjacent[k.Key] = append(adjacent[k.Key], g)
			}
		}
		if len(adjacent[k.Key]) == 0 {
			return nil, boards, fmt.Errorf("no neighbor for %d", k.Key)
		}
	}
	for arm, lambda := range []float64{0, 0, .005} {
		panel, b := start, initial
		if arm != 0 {
			panel, b = optimizeJoint(start, initial, adjacent, lambda)
		}
		boards[arm] = b.String()
		for i, k := range panel {
			r := &out[i][arm]
			r.Estimate = k.predict(target, b)
			r.Stiffness, r.Position = k.s.stiffness, k.s.position
			r.TrainError = k.cost(k.strength, k.hammer, b.apply, false) / float64(2*len(k.Vel))
			for _, a := range adjacent[k.Key] {
				r.Contrast += contrast(k.group, a)
			}
		}
	}
	return out, boards, nil
}

func optimizeJoint(start []fittedKey, initial board3, adjacent map[int][]group, lambda float64) ([]fittedKey, board3) {
	panel, b := slices.Clone(start), initial
	for _, step := range []float64{1, .5} {
		for i, k := range panel {
			panel[i] = refine(k, b, adjacent[k.Key], lambda, step)
		}
		b = timeBoard(panel, b)
	}
	return panel, b
}

package physical

import (
	"fmt"
	"math"
)

// TrainingKey contains no target samples. Each fold excludes the same dynamic
// from every key, including all responses used to identify the shared board.
type TrainingKey struct {
	Key   int
	Vel   []int
	Train [][]float64
	Loss  func(int, []float64) (float64, float64)
}

type Prediction struct {
	Strength float64
	Hammer   int
	// [stage][solver], 2 seconds at 48 kHz
	Audio [4][2][]float64
}

type selected struct {
	TrainingKey
	group
	local    body
	strength float64
}

// cost compares both solvers on all observed velocities.
func (s selected) cost(strength float64, h int, radiate func([]float64) []float64, attack bool) float64 {
	var total float64
	for i, v := range s.Vel {
		for j := range 2 {
			x := s.coupled(v, rate, j == 1, strength, hammers3()[h])
			overall, start := s.Loss(i, radiate(x))
			total += overall
			if attack {
				total += start
			}
		}
	}
	return total
}

// FitShared repeats the prior training procedure, then estimates feedback,
// one radiation response for the panel and finally contact on each key.
func FitShared(keys []TrainingKey, target int) ([]Prediction, string, error) {
	return fitShared(keys, target, nil)
}

func fitShared(keys []TrainingKey, target int, capture func([]selected, board3, []Prediction)) ([]Prediction, string, error) {
	if len(keys) == 0 {
		return nil, "", fmt.Errorf("empty panel")
	}
	fitted := make([]selected, len(keys))
	var refs, dry [][]float64
	for i, k := range keys {
		for _, v := range k.Vel {
			if v == target {
				return nil, "", fmt.Errorf("training contains target velocity %d", target)
			}
		}
		s := selected{TrainingKey: k}
		err := selectStages(k.Key, k.Vel, k.Train, target, k.Loss, func(name string, g group, b, f int) {
			if name == "contact" {
				s.group = g
				s.local = bodies()[b]
			}
		})
		if err != nil {
			return nil, "", err
		}
		best := math.Inf(1)
		for _, strength := range []float64{0, .25, 1, 2} {
			if c := s.cost(strength, 0, s.local.apply, false); c < best {
				best, s.strength = c, strength
			}
		}
		if !finiteCost(best) {
			return nil, "", fmt.Errorf("no stable bridge for key %d", k.Key)
		}
		fitted[i] = s
		for l, v := range k.Vel {
			for j := range 2 {
				refs = append(refs, k.Train[l])
				dry = append(dry, s.coupled(v, rate, j == 1, s.strength, hammer3{}))
			}
		}
	}
	board := fitBoard3(refs, dry)
	out := make([]Prediction, len(keys))
	for i, s := range fitted {
		p := &out[i]
		p.Strength = s.strength
		best := math.Inf(1)
		for h := range hammers3() {
			if c := s.cost(s.strength, h, board.apply, true); c < best {
				best, p.Hammer = c, h
			}
		}
		if !finiteCost(best) {
			return nil, "", fmt.Errorf("no stable hammer for key %d", s.Key)
		}
		for j := range 2 {
			x := s.coupled(target, 2*rate, j == 1, s.strength, hammer3{})
			p.Audio[0][j] = s.local.apply(s.render(target, 2*rate, j == 1))
			p.Audio[1][j] = s.local.apply(x)
			p.Audio[2][j] = board.apply(x)
			p.Audio[3][j] = board.apply(s.coupled(target, 2*rate, j == 1, s.strength, hammers3()[p.Hammer]))
		}
	}
	if capture != nil {
		capture(fitted, board, out)
	}
	return out, board.String(), nil
}

func finiteCost(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }

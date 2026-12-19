package physical

import (
	"fmt"
	"math"
	"slices"
)

type g6Cost struct{ spectral, mic float64 }

func (c g6Cost) value(guided bool) float64 {
	if guided {
		return .5 * (c.spectral + c.mic)
	}
	return c.spectral
}

func validG6Tuning(m keyMechanics) bool {
	for j := range 3 {
		if math.Abs(m.offset(j)) > 6.000001 || (j > 0 && m.offset(j)-m.offset(j-1) < .249999) {
			return false
		}
	}
	return true
}

type g6Selection struct {
	stage string
	m     keyMechanics
	cost  g6Cost
}

// Both criteria choose from the union of all trials. Store only scalar
// scores. No waveforms, predicted strikes or target data enter the cache.
func searchG6Joint(base keyMechanics, score func(keyMechanics) g6Cost) ([]g6Selection, int) {
	if !validG6Tuning(base) || base.count != 3 || base.wires.gap != [3]float64{} {
		panic("invalid joint starting point")
	}
	cache := map[wireFit]g6Cost{}
	var pool []keyMechanics
	evaluate := func(m keyMechanics) g6Cost {
		if c, ok := cache[m.wires]; ok {
			return c
		}
		if !validG6Tuning(m) {
			panic("unordered G6 unison")
		}
		c := score(m)
		if math.IsNaN(c.spectral+c.mic) || math.IsInf(c.spectral+c.mic, 0) {
			panic("invalid G6 score")
		}
		cache[m.wires] = c
		pool = append(pool, m)
		return c
	}
	choose := func(guided, low bool) keyMechanics {
		var best keyMechanics
		value := math.Inf(1)
		for _, m := range pool {
			if low && m.offset(0) > -3.5 {
				continue
			}
			if v := cache[m.wires].value(guided); v < value {
				value, best = v, m
			}
		}
		if math.IsInf(value, 1) {
			panic("empty G6 search")
		}
		return best
	}
	objective := func(guided bool) func(keyMechanics) float64 {
		return func(m keyMechanics) float64 { return evaluate(m).value(guided) }
	}
	// Keep both original baselines, including the 37 clearance choices.
	evaluate(base)
	gaps, _ := searchWires(base, "tuned_contact", objective(false))
	for _, low := range []float64{-6, -5, -4, -3, -2, -1} {
		m := base
		m.wires.shift[0] += low - m.offset(0)
		if validG6Tuning(m) {
			searchWires(m, "tuned_contact", objective(false))
		}
	}
	// Coarse ordered triples around the training-only string estimate.
	for _, low := range []float64{-6, -4, -2, -1} {
		for _, mid := range []float64{-2, -1, 0, 1} {
			for _, high := range []float64{1, 2, 4, 6} {
				m := gaps
				for i, cents := range [3]float64{low, mid, high} {
					m.wires.shift[i] += cents - m.offset(i)
				}
				if validG6Tuning(m) {
					evaluate(m)
				}
			}
		}
	}
	// Seed each objective from the same pool, including a wide unison
	// even when narrow tunings have a better initial score.
	seeds := [2][2]keyMechanics{{choose(false, false), choose(false, true)}, {choose(true, false), choose(true, true)}}
	for i, starts := range seeds {
		loss := objective(i == 1)
		for _, m := range starts {
			for _, steps := range [][]float64{{1, .5, .25}, {.25, .125, .0625}} {
				for _, step := range steps {
					for range 2 {
						old := m
						for j := range 3 {
							seed := m
							for _, sign := range []float64{-1, 1} {
								t := seed
								t.wires.shift[j] += sign * step
								if validG6Tuning(t) && loss(t) < loss(m) {
									m = t
								}
							}
						}
						if old == m {
							break
						}
					}
				}
				m, _ = searchWires(m, "tuned_contact", loss)
			}
		}
	}
	var selected []g6Selection
	for i, m := range []keyMechanics{base, gaps, choose(false, false), choose(true, false)} {
		selected = append(selected, g6Selection{[]string{"bounded", "gaps", "joint", "joint_mic"}[i], m, cache[m.wires]})
	}
	return selected, len(pool)
}

func jointG6(k fittedKey, base keyMechanics, b board3, target int, spectral Objective, mic func(int, *EndpointTrace) float64, observe func(DecayProbe)) string {
	if k.Key != 91 || len(k.Vel) != 2 || slices.Contains(k.Vel, target) || mic == nil {
		panic("invalid G6 joint fold")
	}
	selected, count := searchG6Joint(base, func(m keyMechanics) g6Cost {
		var c g6Cost
		for i, v := range k.Vel {
			for j := range 2 {
				t := m.endpoints(v, j == 1, rate)
				e, _ := spectral(i, b.apply(t.Mean))
				c.spectral += .25 * e
				c.mic += .25 * mic(i, t)
			}
		}
		return c
	})
	report := fmt.Sprintf(" center=%.8f trials=%d", base.s.hz, count)
	for _, r := range selected {
		m := r.m
		report += fmt.Sprintf("\n%d %s offsets=%.5f gaps_um=%.0f spectral=%.9f microphones=%.9f", target, r.stage, [3]float64{m.offset(0), m.offset(1), m.offset(2)}, gapMicrons(m), r.cost.spectral, r.cost.mic)
		emitG6Wires(k, m, b, target, r.stage, observe)
	}
	return report
}

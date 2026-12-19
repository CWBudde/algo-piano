package physical

import (
	"math"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// TensionProbe describes all D7 wires, even when a neighbor is struck.
// Wire values are cents from the frozen group center. Tensions are
// ratios to each wire's original tension. An absent third wire is zero.
type TensionProbe struct {
	Wire1, Wire2, Wire3, Tension1, Tension2, Tension3, ShapeCost float64
}

// At fixed mass, length and bending rigidity, the squared frequency
// of partial n is proportional to n² (T + n² C), with B=C/T.
// Both directions of one wire get exactly the same tension change.
func retension(s stringFit, ratio float64) stringFit {
	if !(ratio > 0) {
		panic("expected positive tension ratio")
	}
	s.hz *= math.Sqrt((ratio + s.b) / (1 + s.b))
	s.b /= ratio
	return s
}

func wireSettings(m keyMechanics) *TensionProbe {
	var cents, ratios [3]float64
	for j := range m.count {
		r := m.wires.tension[j]
		if r == 0 {
			r = 1
		}
		ratios[j] = r
		cents[j] = m.offset(j) + 600*math.Log2((r+m.s.b)/(1+m.s.b))
	}
	return &TensionProbe{Wire1: cents[0], Wire2: cents[1], Wire3: cents[2], Tension1: ratios[0], Tension2: ratios[1], Tension3: ratios[2]}
}

func tensionSetting(m keyMechanics, cents [3]float64) keyMechanics {
	for j := range m.count {
		m.wires.tension[j] = (1+m.s.b)*math.Exp2((cents[j]-m.offset(j))/600) - m.s.b
	}
	return m
}

// Give direct D7 strikes and eligible neighbor strikes equal weight
// in the extra shape term. Avoid fitting the recorded background at pp.
func (s *jointBridgeStudy) shapeCost(i, l int, pred BridgeBands) float64 {
	weight := s.remoteWeight
	if i == s.receiver {
		weight = float64(len(s.targets))
	} else if s.targets[i].key.Vel[l] == 32 {
		return 0
	}
	var d float64
	for j, x := range s.refs[i][l].shape {
		delta := pred.shape[j] - x
		d += delta * delta
	}
	return .125 * weight * math.Sqrt(d)
}

func (s *jointBridgeStudy) tensionScore(model bridgeModel, axis DualAxisProbe) float64 {
	total, _, _ := s.scoreWithTail(model, axis, nil)
	return total
}

func (s *jointBridgeStudy) scoreWithTail(model bridgeModel, axis DualAxisProbe, targets tailTargets) (float64, float64, tailScores) {
	var total float64
	groups := map[[2]int][][]complex128{}
	for i, t := range s.targets {
		for l, v := range t.key.Vel {
			for j := range 2 {
				a, r := axis, model.bridge
				p := axisStrike(model.panel, i, s.receiver, v, j == 1, 0, &r, &a)
				y := s.board.apply(p.Total)
				if _, ok := targets[v]; ok && i != s.receiver {
					id := [2]int{v, j}
					groups[id] = append(groups[id], tailBand(y))
				}
				pred := bridgeBands(y, nil)
				total += s.costBands(i, l, j, y, pred).JointCost + s.shapeCost(i, l, pred)
			}
		}
	}
	if targets == nil {
		return total, 0, nil
	}
	var penalty float64
	stats := tailScores{}
	for _, v := range s.targets[s.receiver].key.Vel {
		target, ok := targets[v]
		if !ok {
			continue
		}
		for j := range 2 {
			id := [2]int{v, j}
			if len(groups[id]) != len(s.targets)-1 {
				panic("missing D7 model neighbors")
			}
			tail := tailThree(groups[id])
			c := tailWeight * s.remoteWeight * math.Abs(target-tail)
			stats[id] = ComplexityProbe{tail, target, c}
			penalty += float64(len(groups[id])) * c
		}
	}
	return total, penalty, stats
}

func tensionGrid(n int) [][3]float64 {
	var grid [][3]float64
	for a := -12.; a <= 12; a += 6 {
		for b := a; b <= 12; b += 6 {
			if n == 2 {
				grid = append(grid, [3]float64{a, b})
				continue
			}
			for c := b; c <= 12; c += 6 {
				grid = append(grid, [3]float64{a, b, c})
			}
		}
	}
	return grid
}

// Wires have identical masses, hammer clearance and bridge projection.
// Sort pitches to avoid evaluating permutations of the same unison.
func searchTensions(initial [3]float64, n int, score func([3]float64) float64) [3]float64 {
	if n != 2 && n != 3 {
		panic("expected a D7 unison")
	}
	best, cost := initial, score(initial)
	batch := func(options [][3]float64) {
		scores := make([]float64, len(options))
		kit.Parallel(len(options), 2, func(i int) { scores[i] = score(options[i]) })
		for i, v := range scores {
			if v < cost {
				best, cost = options[i], v
			}
		}
	}
	batch(tensionGrid(n))
	for _, step := range []float64{3, 1.5, .75, .375, .1875} {
		var options [][3]float64
		for j := range n {
			for _, sign := range []float64{-1, 1} {
				trial := best
				trial[j] += sign * step
				if math.Abs(trial[j]) > 12 {
					continue
				}
				slices.Sort(trial[:n])
				if !slices.Contains(options, trial) {
					options = append(options, trial)
				}
			}
		}
		batch(options)
	}
	return best
}

func (s *jointBridgeStudy) fitTension(model bridgeModel, axis DualAxisProbe) bridgeModel {
	m := model.panel[s.receiver]
	var initial [3]float64
	for i := range m.count {
		initial[i] = m.offset(i)
	}
	best := searchTensions(initial, m.count, func(offsets [3]float64) float64 {
		trial := model
		trial.panel = slices.Clone(model.panel)
		trial.panel[s.receiver] = tensionSetting(m, offsets)
		return s.tensionScore(trial, axis)
	})
	model.panel = slices.Clone(model.panel)
	model.panel[s.receiver] = tensionSetting(m, best)
	return model
}

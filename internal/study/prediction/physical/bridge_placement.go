package physical

import (
	"math"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// PlacementScore is a training-only measurement. Decay, peak and spectral
// error use every training strike. Transfer and ratio exclude direct D7
// and soft neighbors. Transfer uses the isolated main peak as reference.
type PlacementScore struct {
	Frequency, Frequency2                  float64
	Transfer, Ratio, Decay, Peak, Spectral float64
}

func (s *jointBridgeStudy) placementScore(model bridgeModel, axis DualAxisProbe) PlacementScore {
	var result PlacementScore
	for i, t := range s.targets {
		for l, v := range t.key.Vel {
			for j := range 2 {
				a, r := axis, model.bridge
				p := axisStrike(model.panel, i, s.receiver, v, j == 1, 0, &r, &a)
				y := s.board.apply(p.Total)
				pred := bridgeBands(y, nil)
				level := s.levelProbe(i, l, j, pred)
				spectral, _ := t.key.Loss(l, y)
				result.Spectral += spectral
				result.Peak += math.Abs(level.TrainingPeakDB)
				result.Decay += math.Abs(pred.main.decay - s.refs[i][l].main.decay)
				result.Transfer += level.FixedLevelCost / remoteLevelWeight
				result.Ratio += math.Abs(level.TrainingRatioErrorDB) * s.remoteWeight
			}
		}
	}
	n := float64(len(s.targets) * 4)
	result.Spectral /= n
	result.Peak /= n
	result.Decay /= n
	result.Transfer /= n
	result.Ratio /= n
	return result
}

func (r ReactiveProbe) placed(first, second float64) ReactiveProbe {
	if r.Frequency != first {
		r.Trial = 61
	}
	r.Frequency, r.Second.Frequency = first, second
	return r
}

// Sample both assignments since the resonances have different masses,
// Qs and shapes. Keep the unmodified pair first to break ties. Refine
// only the training optimum that preserves mean main-band decay error.
func profilePlacement(seed ReactiveProbe, score func(ReactiveProbe) PlacementScore) (ReactiveProbe, []PlacementScore) {
	if seed.Second.Mass <= 0 {
		panic("expected two bridge modes")
	}
	var rows []PlacementScore
	seen := map[[2]float64]bool{}
	best := 0
	grid := func(first, second []float64) {
		start := len(rows)
		for _, f := range first {
			for _, g := range second {
				key := [2]float64{f, g}
				if f < 1800 || f > 3000 || g < 1800 || g > 3000 || seen[key] {
					continue
				}
				seen[key] = true
				rows = append(rows, PlacementScore{Frequency: f, Frequency2: g})
			}
		}
		kit.Parallel(len(rows)-start, 3, func(i int) {
			p := &rows[start+i]
			f, g := p.Frequency, p.Frequency2
			*p = score(seed.placed(f, g))
			p.Frequency, p.Frequency2 = f, g
		})
		for i := start; i < len(rows); i++ {
			r := rows[i]
			if !(r.Decay >= 0 && r.Decay < math.Inf(1) && r.Transfer >= 0 && r.Transfer < math.Inf(1)) {
				panic("invalid placement score")
			}
			if r.Decay <= rows[0].Decay && r.Transfer < rows[best].Transfer {
				best = i
			}
		}
	}
	points := []float64{1800, 1900, 2000, 2100, 2200, 2300, 2325, 2350, 2375, 2400, 2425, 2450, 2500, 2600, 2700, 2800, 2900, 3000}
	grid(append([]float64{seed.Frequency}, points...), append([]float64{seed.Second.Frequency}, points...))
	for _, step := range []float64{25, 6.25} {
		around := func(f float64) []float64 { return []float64{f - 2*step, f - step, f, f + step, f + 2*step} }
		grid(around(rows[best].Frequency), around(rows[best].Frequency2))
	}
	r := rows[best]
	return seed.placed(r.Frequency, r.Frequency2), rows
}

func (s *jointBridgeStudy) fitPlacement(model bridgeModel, axis DualAxisProbe) ([]bridgeModel, []tailScores, []PlacementScore) {
	chosen := model
	var profile []PlacementScore
	chosen.bridge, profile = profilePlacement(model.bridge, func(r ReactiveProbe) PlacementScore {
		trial := model
		trial.bridge = r
		return s.placementScore(trial, axis)
	})
	// Tail statistics are reported only after selection.
	targets := s.tailTargets()
	models := []bridgeModel{model, chosen}
	pooled := make([]tailScores, len(models))
	for i, m := range models {
		_, _, pooled[i] = s.scoreWithTail(m, axis, targets)
	}
	return models, pooled, profile
}

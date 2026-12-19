package physical

import (
	"fmt"
	"math"
	"slices"
)

// Each velocity excites the same geometry. Cache the three linear
// responses only for the current training configuration.
type g6Drives struct {
	mean           []float64
	flat, resonant [2][]float64 // transverse mean and primary moment
}

func (m keyMechanics) g6Drives(b board3, velocity int, wave bool) g6Drives {
	if m.count != 3 || m.axis.radiation != 0 || b.decay <= 0 {
		panic("invalid G6 radiation setup")
	}
	side, moment := make([]float64, rate), make([]float64, rate)
	primary := m.traceBridge(velocity, rate, wave, m.strength, m.hammer, nil, nil, func(p *bridgeGroup) {
		p.observeMoment(moment)
		p.transverse = side
	})
	d := g6Drives{mean: b.apply(primary)}
	// Use only the existing highest board mode, including its calibrated
	// gain and decay, with no direct path or independent fitted pole.
	mode := b
	clear(mode.weights[:len(mode.weights)-1])
	for i, x := range [][]float64{side, moment} {
		d.flat[i] = b.apply(x)
		d.resonant[i] = mode.radiate(x, make([]float64, rate))
	}
	return d
}

type g6Mix struct {
	side, rock float64
	resonant   bool
}

func (d g6Drives) mix(m g6Mix) []float64 {
	paths := d.flat
	if m.resonant {
		paths = d.resonant
	}
	y := slices.Clone(d.mean)
	for i := range y {
		y[i] += m.side*paths[0][i] + m.rock*paths[1][i]
	}
	return y
}

type g6RadiationFit struct {
	axis polarization
	mix  g6Mix
	cost float64
}

// Equal-size flat and resonant grids. Include bypasses and favor the
// simplest setting on exact ties. No velocity-specific gain or phase.
func fitG6Radiation(scoreFor func(polarization) func(g6Mix) float64) map[string]g6RadiationFit {
	best := map[string]g6RadiationFit{}
	axes := []polarization{{}}
	for _, r := range []float64{.45, 2, 6} {
		for _, c := range []float64{0, -2, 2, -4, 4} {
			for _, loss := range []float64{1, .35} {
				axes = append(axes, polarization{exchange: r, cents: c, lossScale: loss})
			}
		}
	}
	gains := []float64{0, .5, -.5, 1, -1}
	for _, p := range axes {
		score := scoreFor(p)
		save := func(stage string, trial g6RadiationFit) {
			if math.IsNaN(trial.cost) || math.IsInf(trial.cost, 0) {
				panic("invalid G6 radiation score")
			}
			if prev, ok := best[stage]; !ok || trial.cost < prev.cost {
				best[stage] = trial
			}
		}
		for _, s := range gains {
			if p.exchange == 0 && s != 0 {
				continue
			}
			for _, r := range gains {
				for _, res := range []bool{false, true} {
					mix := g6Mix{s, r, res}
					trial := g6RadiationFit{p, mix, score(mix)}
					if res {
						save("combined", trial)
						if p.exchange == 0 {
							save("rock", trial)
						}
					} else {
						save("flat", trial)
						if r == 0 {
							save("axis", trial)
							if p.exchange == 0 {
								save("gaps", trial)
							}
						}
					}
				}
			}
		}
	}
	return best
}

func radiationG6(k fittedKey, m keyMechanics, b board3, held int, spectral Objective, observe func(DecayProbe), audit func(int, float64, []float64) float64) string {
	if k.Key != 91 || len(k.Vel) != 2 || slices.Contains(k.Vel, held) {
		panic("invalid G6 radiation fold")
	}
	best := fitG6Radiation(func(p polarization) func(g6Mix) float64 {
		m.axis = p
		var sources [4]g6Drives
		for i, v := range k.Vel {
			for j := range 2 {
				sources[2*i+j] = m.g6Drives(b, v, j == 1)
			}
		}
		return func(mix g6Mix) float64 {
			var total float64
			for i, d := range sources {
				e, _ := spectral(i/2, d.mix(mix))
				total += e
			}
			return total / float64(len(sources))
		}
	})
	report := fmt.Sprintf(" gaps_um=%.0f strength=%g offsets=%.5f", gapMicrons(m), m.strength, [3]float64{m.offset(0), m.offset(1), m.offset(2)})
	// The following ablation keeps the combined winner's mechanics and
	// coefficients identical, changing only the radiation path.
	swapped := best["combined"]
	swapped.mix.resonant = false
	best["swap_flat"] = swapped
	for _, stage := range []string{"gaps", "axis", "rock", "flat", "combined", "swap_flat"} {
		t := best[stage]
		m.axis = t.axis
		var train float64
		for i, v := range []int{k.Vel[0], k.Vel[1], held} {
			for j, name := range []string{"modal", "dwg"} {
				y := m.g6Drives(b, v, j == 1).mix(t.mix)
				if v != held {
					e, _ := spectral(i, y)
					train += .25 * e
				}
				observe(DecayProbe{Key: 91, Velocity: v, Hz: m.s.hz, Strength: m.strength, Stage: stage, Solver: name, Signal: y})
			}
		}
		if stage != "swap_flat" && math.Abs(train-t.cost) > 1e-10 {
			panic("G6 training replay mismatch")
		}
		report += fmt.Sprintf("\n%d %s exchange=%g cents=%g loss=%g side=%g rock=%g resonant=%t train=%.9f", held, stage, t.axis.exchange, t.axis.cents, t.axis.lossScale, t.mix.side, t.mix.rock, t.mix.resonant, train)
	}
	// Only after predictions have been emitted, measure the best possible
	// worst error across the three velocities on this very same grid.
	// These measurements cannot feed back into the selection.
	return report + auditG6Radiation(m, b, held, audit)
}

func auditG6Radiation(m keyMechanics, b board3, held int, audit func(int, float64, []float64) float64) string {
	type limits struct {
		n     int
		worst [3]float64 // Modal, DWG and both using a shared setting
	}
	limit := limits{worst: [3]float64{math.Inf(1), math.Inf(1), math.Inf(1)}}
	bounds := map[bool]*limits{false: &limit, true: {worst: limit.worst}}
	fitG6Radiation(func(p polarization) func(g6Mix) float64 {
		m.axis = p
		velocities := [3]int{32, 80, 127}
		var sources [3][2]g6Drives
		for i, v := range velocities {
			for j := range 2 {
				sources[i][j] = m.g6Drives(b, v, j == 1)
			}
		}
		return func(mix g6Mix) float64 {
			var worst [3]float64
			for i, v := range velocities {
				for j, d := range sources[i] {
					err := math.Abs(audit(v, m.s.hz, d.mix(mix)))
					worst[j] = max(worst[j], err)
				}
			}
			worst[2] = max(worst[0], worst[1])
			l := bounds[mix.resonant]
			l.n++
			for j, e := range worst {
				l.worst[j] = min(l.worst[j], e)
			}
			return worst[2]
		}
	})
	report := ""
	for _, res := range []bool{false, true} {
		l := bounds[res]
		report += fmt.Sprintf("\n%d audit resonant=%t count=%d min_worst_db=%.7f", held, res, l.n, l.worst)
	}
	return report
}

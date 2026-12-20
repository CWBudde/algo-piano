package physical

import (
	"math"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// BridgeFitProbe describes the struck key. The ordinary sympathetic
// fields (Hz, Cents, Loss, ...) describe the D7 receiver.
type BridgeFitProbe struct {
	Profile []PlacementScore `json:",omitempty"`
	*PairProbe
	*SpatialProbe
	*LevelProbe
	*ComplexityProbe
	*TensionProbe
	*JointBridgeCost
	Stage                                          int // disconnected, frozen connected, recalibrated connected, joint
	StringHz, ShiftCents, DampingScale, StringLoss float64
	HammerKg, UnisonKg, TrainCost                  float64
}

// The previous joint selection used only the available mf/ff training
// neighbors. The analysis checks these IDs against the archived grid.
func fixedBridge(held int) ReactiveProbe {
	var id int
	switch held {
	case 32:
		id = 21
	case 80:
		id = 45
	case 127:
		id = 23
	default:
		panic("unknown D7 fold")
	}
	return reactiveGrid()[id]
}

type stringAdjustment struct{ cents, scale float64 }

func (a stringAdjustment) apply(m keyMechanics) keyMechanics {
	// Tuning changes the string's fundamental, not either physical mass.
	m.hammer.massKg = m.hammer.massAt(m.s.hz)
	m.stringMassKg = m.wireGroupMass()
	m.s.hz *= math.Exp2(a.cents / 1200)
	m.s.loss *= a.scale
	m.s.slope *= a.scale
	m.damping.weight *= a.scale
	return m
}

type mainBand struct{ hz, decay float64 }

// Locate the opening peak in the treble and track power in the same
// 100 Hz band through the next 400 ms. No absolute calibration needed.
func measureMain(x []float64) mainBand { return bridgeBands(x, nil).main }

func bridgeBands(x, right []float64) BridgeBands {
	const n = 65536
	const bin = float64(rate) / n
	const width = rate * 2 / 5
	w := kit.Hann(width)
	p := kit.PaddedSpectrum(x[:width], w, n)
	q := kit.PaddedSpectrum(x[width:2*width], w, n)
	if right != nil {
		pr := kit.PaddedSpectrum(right[:width], w, n)
		qr := kit.PaddedSpectrum(right[width:2*width], w, n)
		for j := range p {
			p[j] += pr[j]
			q[j] += qr[j]
		}
	}
	i := int(math.Ceil(1200 / bin))
	for j := i + 1; float64(j)*bin < 3400; j++ {
		if p[j] > p[i] {
			i = j
		}
	}
	// Three-bin parabolic interpolation around the maximum.
	offset := .5 * (p[i-1] - p[i+1]) / max(1e-30, 2*p[i]-p[i-1]-p[i+1])
	hz := (float64(i) - kit.Clip(offset, -.5, .5)) * bin
	lo, hi := int(math.Ceil((hz-50)/bin)), int(math.Floor((hz+50)/bin))+1
	main := mainBand{hz, 10 * math.Log10(max(kit.Sum(q[lo:hi]), 1e-30)/max(kit.Sum(p[lo:hi]), 1e-30))}
	lo, hi = int(math.Ceil(2351/bin)), int(math.Floor(2399/bin))+1
	power := max(kit.Sum(p[lo:hi]), 1e-30)
	shape := kit.Map(p[lo:hi], func(x float64) float64 { return math.Sqrt(x / power) })
	bandPeak := slices.Max(p[lo:hi])
	return BridgeBands{shape: shape, main: main, peak: p[i], bandPeak: bandPeak, level: 10 * math.Log10(max(1e-30, bandPeak)/max(1e-30, p[i])), decay: 10 * math.Log10(max(kit.Sum(q[lo:hi]), 1e-30)/max(kit.Sum(p[lo:hi]), 1e-30))}
}

type bridgeTarget struct {
	key   fittedKey
	bands []mainBand
}

func bridgeTargets(keys []fittedKey, held int) []bridgeTarget {
	out := make([]bridgeTarget, len(keys))
	for i, k := range keys {
		if len(k.Train) != len(k.Vel) || len(k.Vel) != 2 || slices.Contains(k.Vel, held) {
			panic("invalid D7 training split")
		}
		out[i] = bridgeTarget{k, kit.Map(k.Train, measureMain)}
	}
	return out
}

func (t bridgeTarget) cost(layer int, y []float64) float64 {
	score, _ := t.key.Loss(layer, y)
	ref, pred := t.bands[layer], measureMain(y)
	return score + .02*math.Abs(1200*math.Log2(pred.hz/ref.hz)) + .01*math.Abs(pred.decay-ref.decay)
}

// At each local search step strike the key being adjusted, with all
// other keys live. Check the complete training panel after each sweep.
func fitBridgeStrings(panel []keyMechanics, receiver int, board board3, targets []bridgeTarget, bridge ReactiveProbe) []stringAdjustment {
	original := slices.Clone(panel)
	settings := make([]stringAdjustment, len(panel))
	for i := range settings {
		settings[i].scale = 1
	}
	score := func(i int) float64 {
		var sum float64
		for layer, v := range targets[i].key.Vel {
			for j := range 2 {
				r := bridge
				p := bridgeStrike(panel, i, receiver, v, j == 1, 0, &r)
				sum += targets[i].cost(layer, board.apply(p.Total))
			}
		}
		return sum
	}
	return adjustStrings(panel, original, settings, score, 0, 2)
}

func adjustStrings(panel, original []keyMechanics, settings []stringAdjustment, score func(int) float64, first, sweeps int) []stringAdjustment {
	total := func() float64 {
		var sum float64
		for i := range panel {
			sum += score(i)
		}
		return sum
	}
	best := total()
	for sweep := first; sweep < sweeps; sweep++ {
		start := slices.Clone(settings)
		for index := range panel {
			i := index
			if sweep == 1 {
				i = len(panel) - 1 - index
			}
			choice, value := settings[i], score(i)
			try := func(a stringAdjustment) {
				if a == choice || math.Abs(a.cents) > 16 || a.scale < .125 || a.scale > 1.5 {
					return
				}
				panel[i] = a.apply(original[i])
				if candidate := score(i); candidate < value {
					choice, value = a, candidate
				}
			}
			if sweep == 0 {
				for c := -16.; c <= 16; c += 4 {
					try(stringAdjustment{c, 1})
				}
				for _, scale := range []float64{.125, .25, .5, .75, 1, 1.25, 1.5} {
					try(stringAdjustment{choice.cents, scale})
				}
			}
			for _, step := range []float64{2, 1, .5, .25} {
				base := choice
				for _, sign := range []float64{-1, 1} {
					try(stringAdjustment{base.cents + sign*step, base.scale})
				}
				base = choice
				for _, sign := range []float64{-1, 1} {
					try(stringAdjustment{base.cents, base.scale + sign*step/16})
				}
			}
			settings[i] = choice
			panel[i] = choice.apply(original[i])
		}
		if result := total(); result < best {
			best = result
		} else {
			settings = start
			for i, a := range settings {
				panel[i] = a.apply(original[i])
			}
		}
	}
	return settings
}

func traceBridgeRefit(keys []fittedKey, board board3, held int, panel []keyMechanics, receiver int, cfg Refinement) {
	bridge := fixedBridge(held)
	targets := bridgeTargets(keys, held)
	var study *jointBridgeStudy
	var models []bridgeModel
	var polar *DualAxisProbe
	var directions []DirectionProbe
	var tails map[DirectionProbe]tailScores
	var pooled []tailScores
	var profile []PlacementScore
	placement := cfg.SympatheticMode == "d7-placement"
	level := placement || cfg.SympatheticMode == "d7-level"
	spatial := level || cfg.SympatheticMode == "d7-spatial" || cfg.SympatheticMode == "d7-spatial-joint"
	pair := cfg.SympatheticMode == "d7-pair" || spatial
	unison := cfg.SympatheticMode == "d7-unison" || pair
	complexity := cfg.SympatheticMode == "d7-complexity" || unison
	directional := cfg.SympatheticMode == "d7-direction" || complexity
	tension := cfg.SympatheticMode == "d7-tension" || directional
	if cfg.SympatheticMode == "d7-polar" || tension {
		study = newJointStudy(panel, receiver, board, targets, cfg.BridgeTraining)
		joint := restoreJoint(keys, panel, cfg.PolarSeed)
		models = []bridgeModel{{panel, nil, ReactiveProbe{}}, joint, joint}
		if tension {
			axis := cfg.PolarSeed[98].Axis
			for _, seed := range cfg.PolarSeed {
				if axis != seed.Axis || seed.Tensions != cfg.PolarSeed[98].Tensions || seed.Direction != cfg.PolarSeed[98].Direction {
					panic("expected shared polarization")
				}
			}
			polar = &axis
			if directional {
				tuned := restoreTensions(joint, receiver, cfg.PolarSeed[98].Tensions)
				if !pair {
					models = append(models, tuned)
				}
				if pair {
					cfgDirection := cfg.PolarSeed[98].Direction
					axis.DirectionProbe = &cfgDirection
					var fitted []bridgeModel
					if placement {
						tuned.bridge = cfg.PolarSeed[98].FixedPair
						fitted, pooled, profile = study.fitPlacement(tuned, axis)
					} else {
						if spatial {
							tuned.bridge = cfg.PolarSeed[98].Pair
						}
						fitted, pooled = study.fitPair(tuned, axis, cfg.SympatheticMode, cfg.PolarSeed[98].PreviousPair)
					}
					models = append(models, fitted...)
				} else if unison {
					seed := cfg.PolarSeed[98].Direction
					model, d, stats := study.fitUnison(tuned, axis, seed)
					pooled = stats
					directions = []DirectionProbe{seed, d}
					models = append(models, tuned, model)
				} else if complexity {
					directions, tails = study.fitComplexity(tuned, axis)
				} else {
					selected := searchDirections(axis.Ratio, func(d DirectionProbe) float64 {
						a := axis
						a.DirectionProbe = &d
						return study.tensionScore(tuned, a)
					})
					directions = selected[:]
				}
				if !unison {
					for range directions {
						models = append(models, tuned)
					}
				}
			} else {
				models = append(models, study.fitTension(joint, axis))
			}
		} else {
			polar = study.fitAxes(joint)
		}
	} else {
		adjusted := slices.Clone(panel)
		settings := fitBridgeStrings(adjusted, receiver, board, targets, bridge)
		models = []bridgeModel{{panel, nil, ReactiveProbe{}}, {panel, nil, bridge}, {adjusted, settings, bridge}}

		if cfg.SympatheticMode == "d7-joint" {
			study = newJointStudy(panel, receiver, board, targets, cfg.BridgeTraining)
			models = append(models, study.fit(models[2]))
		}
	}
	for i, k := range keys {
		for _, v := range []int{32, 80, 127} {
			for j, name := range []string{"modal", "dwg"} {
				for stage, state := range models {
					if placement && (stage == 1 || stage == 2) {
						continue
					}
					r, model := state.bridge, state.panel
					var axis *DualAxisProbe
					if polar != nil && stage >= 2 {
						copyAxis := *polar
						axis = &copyAxis
						if pair && stage == 2 {
							axis.DirectionProbe = nil
						}
						if directional && !pair && stage >= 4 {
							axis.DirectionProbe = &directions[stage-4]
						}
					}
					var meter *TransferProbe
					if pair && stage >= 3 && i != receiver {
						meter = &TransferProbe{}
					}
					p := observedStrike(model, i, receiver, v, j == 1, 0, &r, axis, meter)
					p.TransferProbe = nil
					if polar != nil && stage < 2 {
						p.DualAxisProbe = &DualAxisProbe{}
					}
					if directional && (stage < 3 || (!pair && stage == 3)) {
						p.DirectionProbe = &DirectionProbe{p.Ratio, p.Ratio}
					}
					p.Key, p.Solver, p.Held = k.Key, name, held
					p.Total, p.Receiver = board.apply(p.Total), board.apply(p.Receiver)
					m := model[i]
					fit := &BridgeFitProbe{Stage: stage, StringHz: m.s.hz, DampingScale: 1,
						HammerKg: m.hammer.massAt(m.s.hz), UnisonKg: m.wireGroupMass(),
						StringLoss: m.s.loss + m.s.slope*m.s.hz*m.s.hz/1e6 + m.damping.loss(m.s.hz, m.s.hz)}
					if level {
						fit.LevelProbe = &LevelProbe{}
					}
					if pair {
						fit.PairProbe = pairProbe(r, meter)
						if spatial {
							fit.SpatialProbe = &r.Shape
						}
					}
					if complexity {
						var score ComplexityProbe
						if stage >= 3 && i != receiver {
							if unison {
								score = pooled[stage-3][[2]int{v, j}]
							} else {
								score = tails[*p.DirectionProbe][[2]int{v, j}]
							}
						}
						fit.ComplexityProbe = &score
					}
					if state.settings != nil {
						fit.ShiftCents, fit.DampingScale = state.settings[i].cents, state.settings[i].scale
					}
					if tension {
						fit.TensionProbe = wireSettings(model[receiver])
					}
					if layer := slices.Index(k.Vel, v); layer >= 0 {
						fit.TrainCost = targets[i].cost(layer, p.Total)
						if study != nil {
							pred := bridgeBands(p.Total, nil)
							c := study.costBands(i, layer, j, p.Total, pred)
							if level {
								*fit.LevelProbe = study.levelProbe(i, layer, j, pred)
							}
							if tension {
								fit.ShapeCost = study.shapeCost(i, layer, pred)
							}
							fit.JointBridgeCost = &c
						}
					}
					if level && held == 127 && v == held && k.Key == 96 && stage >= 3 {
						fit.recordC7(meter)
					}
					if study != nil && fit.JointBridgeCost == nil {
						fit.JointBridgeCost = &JointBridgeCost{}
					}
					// Reuse stage 6 of the level study and report the new placement as 7.
					if placement && stage >= 3 {
						fit.Stage = stage + 3
						if fit.Stage == 7 && profile != nil {
							fit.Profile = profile
							profile = nil
						}
					}
					p.BridgeFitProbe = fit
					cfg.TraceSympathetic(p)
				}
			}
		}
	}
}

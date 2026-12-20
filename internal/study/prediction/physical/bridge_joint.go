package physical

import (
	"math"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// BridgeBands keeps only gain-independent targets for the training
// microphones. peak is used for model-to-model comparisons only.
type BridgeBands struct {
	shape                        []float64
	main                         mainBand
	peak, bandPeak, level, decay float64
}

func StereoBridgeBands(left, right []float64) BridgeBands { return bridgeBands(left, right) }

type bridgeModel struct {
	panel    []keyMechanics
	settings []stringAdjustment
	bridge   ReactiveProbe
}

// JointBridgeCost lists the weighted terms of the common objective.
// Held rows have zero cost and are never passed to the optimizer.
type JointBridgeCost struct {
	Spectral, Pitch, Sustain, PeakChange, RemoteLevel, RemoteDecay, JointCost float64
}

type jointBridgeStudy struct {
	original     []keyMechanics
	receiver     int
	board        board3
	targets      []bridgeTarget
	refs         [][2]BridgeBands
	opening      [][2][2]float64
	remoteWeight float64
	fixedOpening bool
}

func newJointStudy(panel []keyMechanics, receiver int, board board3, targets []bridgeTarget, refs map[[2]int]BridgeBands) *jointBridgeStudy {
	s := &jointBridgeStudy{original: panel, receiver: receiver, board: board, targets: targets,
		refs: make([][2]BridgeBands, len(panel)), opening: make([][2][2]float64, len(panel))}
	if len(refs) != len(panel)*2 {
		panic("expected only D7 training strikes")
	}
	var n int
	for i, t := range targets {
		for l, v := range t.key.Vel {
			ref, ok := refs[[2]int{t.key.Key, v}]
			if !ok || !(ref.main.hz > 0 && ref.peak > 0) {
				panic("missing stereo bridge reference")
			}
			s.refs[i][l] = ref
			if i != receiver && v != 32 {
				n++
			}
			for j := range 2 {
				p := sympatheticStrike(panel, i, receiver, v, j == 1, 0)
				s.opening[i][l][j] = bridgeBands(board.apply(p.Total), nil).peak
			}
		}
	}
	if n == 0 {
		panic("missing sympathetic training strikes")
	}
	s.remoteWeight = float64(2*len(panel)) / float64(n)
	return s
}

func (s *jointBridgeStudy) cost(i, l, j int, y []float64) JointBridgeCost {
	return s.costBands(i, l, j, y, bridgeBands(y, nil))
}

const remoteLevelWeight = .012

func (s *jointBridgeStudy) costBands(i, l, j int, y []float64, pred BridgeBands) JointBridgeCost {
	t := s.targets[i]
	ref := s.refs[i][l]
	var c JointBridgeCost
	c.Spectral, _ = t.key.Loss(l, y)
	c.Pitch = .02 * math.Abs(1200*math.Log2(pred.main.hz/ref.main.hz))
	c.Sustain = .02 * math.Abs(pred.main.decay-ref.main.decay)
	c.PeakChange = .005 * math.Abs(10*math.Log10(max(1e-30, pred.peak)/s.opening[i][l][j]))
	if i != s.receiver && t.key.Vel[l] != 32 {
		if s.fixedOpening {
			c.RemoteLevel = s.levelProbe(i, l, j, pred).FixedLevelCost
		} else {
			c.RemoteLevel = remoteLevelWeight * s.remoteWeight * math.Abs(pred.level-ref.level)
		}
		c.RemoteDecay = .006 * s.remoteWeight * math.Abs(pred.decay-ref.decay)
	}
	c.JointCost = c.Spectral + c.Pitch + c.Sustain + c.PeakChange + c.RemoteLevel + c.RemoteDecay
	return c
}

func (s *jointBridgeStudy) strikeCost(model bridgeModel, i int) float64 {
	var total float64
	for l, v := range s.targets[i].key.Vel {
		for j := range 2 {
			r := model.bridge
			p := bridgeStrike(model.panel, i, s.receiver, v, j == 1, 0, &r)
			total += s.cost(i, l, j, s.board.apply(p.Total)).JointCost
		}
	}
	return total
}

func (s *jointBridgeStudy) score(model bridgeModel) float64 {
	var total float64
	for i := range model.panel {
		total += s.strikeCost(model, i)
	}
	return total
}

// Score each shared load on the complete panel. Resolve ties in input
// order, independently of the scheduling of the two workers per fold.
func (s *jointBridgeStudy) choose(model bridgeModel, options []ReactiveProbe) bridgeModel {
	costs := make([]float64, len(options))
	kit.Parallel(len(options), 2, func(i int) {
		trial := model
		trial.bridge = options[i]
		costs[i] = s.score(trial)
	})
	best := s.score(model)
	for i, c := range costs {
		if c < best {
			model.bridge, best = options[i], c
		}
	}
	return model
}

// Local changes remain inside the original search bounds. Trial 61
// denotes an off-grid load, identified by its physical parameters.
func bridgeSteps(r ReactiveProbe, step float64) []ReactiveProbe {
	var options []ReactiveProbe
	for _, sign := range []float64{-1, 1} {
		for dim := range 3 {
			t := r
			t.Trial = 61
			switch dim {
			case 0:
				t.Frequency += sign * 100 * step
			case 1:
				t.Mass *= math.Exp2(sign * step)
			case 2:
				t.Q *= math.Exp2(sign * step)
			}
			if t.Frequency >= 1800 && t.Frequency <= 3000 && t.Mass >= .04 && t.Mass <= 2.56 && t.Q >= 12 && t.Q <= 600 {
				options = append(options, t)
			}
		}
	}
	return options
}

func (s *jointBridgeStudy) fit(previous bridgeModel) bridgeModel {
	model := bridgeModel{slices.Clone(s.original), make([]stringAdjustment, len(s.original)), previous.bridge}
	for i := range model.settings {
		model.settings[i].scale = 1
	}
	model = s.choose(model, reactiveGrid()[1:])
	if s.score(previous) <= s.score(model) {
		model = bridgeModel{slices.Clone(previous.panel), slices.Clone(previous.settings), previous.bridge}
	}
	// Alternate full-panel bridge updates with ascending and descending
	// string sweeps. Retain the incumbent on every failed update.
	for sweep := range 2 {
		model.settings = adjustStrings(model.panel, s.original, model.settings, func(i int) float64 {
			return s.strikeCost(model, i)
		}, sweep, sweep+1)
		for _, step := range []float64{1, .5, .25} {
			model = s.choose(model, bridgeSteps(model.bridge, step))
		}
	}
	return model
}

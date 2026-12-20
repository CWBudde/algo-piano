package physical

import (
	"math"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// StringSeed contains the mechanical settings of the earlier joint fit.
type StringSeed struct {
	Axis                                  DualAxisProbe
	Tensions                              [3]float64
	Direction                             DirectionProbe
	Shift, Scale, Hz                      float64
	Bridge, Pair, PreviousPair, FixedPair ReactiveProbe
}

func restoreJoint(keys []fittedKey, panel []keyMechanics, seeds map[int]StringSeed) bridgeModel {
	if len(seeds) != len(panel) {
		panic("expected one joint setting per key")
	}
	model := bridgeModel{panel: slices.Clone(panel), settings: make([]stringAdjustment, len(panel))}
	for i, k := range keys {
		seed := seeds[k.Key]
		if !(seed.Bridge.Trial > 0 && math.Abs(seed.Shift) <= 16 && seed.Scale >= .125 && seed.Scale <= 1.5) || (i > 0 && seed.Bridge != model.bridge) {
			panic("invalid joint mechanics")
		}
		model.bridge = seed.Bridge
		a := stringAdjustment{seed.Shift, seed.Scale}
		model.settings[i] = a
		model.panel[i] = a.apply(panel[i])
		if !(math.Abs(model.panel[i].s.hz-seed.Hz) < 1e-8) {
			panic("stale joint tuning")
		}
	}
	return model
}

// Ratio sets the secondary local load and defaults both projections
// to the same secondary/primary ratio unless DirectionProbe is set.
// Side energies are final storage plus internal wire dissipation in J.
type DualAxisProbe struct {
	*DirectionProbe
	Ratio, AxisCents, SideEnergy, SideReceiverEnergy float64
}

// Both directions describe the same moving wire. The hammer contacts
// the primary only. Bridge and observation use unit projections. The original
// model ties both projections to the local impedance ratio.
func (b *sympatheticBridge) addPolarization(panel []keyMechanics, wave bool, axis *DualAxisProbe) {
	if !(axis.Ratio > 0 && axis.Ratio < 1 && math.Abs(axis.AxisCents) <= 12) {
		panic("invalid bridge axes")
	}
	coupling, radiation := axis.Ratio, axis.Ratio
	if d := axis.DirectionProbe; d != nil {
		if !(d.BridgeRatio > 0 && d.BridgeRatio <= 2 && math.Abs(d.RadiationRatio) <= 4) {
			panic("invalid polarization projection")
		}
		coupling, radiation = d.BridgeRatio, d.RadiationRatio
	}
	primary, secondary := projection(coupling)
	b.primary, b.secondary = projection(radiation)
	b.dual = true
	for i, m := range panel {
		side := &b.keys[len(panel)+i]
		m.stringMassKg = m.wireGroupMass()
		m.s.hz *= math.Exp2(axis.AxisCents / 1200)
		m.strength *= axis.Ratio * axis.Ratio
		side.init(m, wave)
		// Use the original unison's interaction time for both axes.
		side.weight = b.keys[i].weight * secondary
		b.keys[i].weight *= primary
	}
}

func axisGrid() []DualAxisProbe {
	var grid []DualAxisProbe
	for _, ratio := range []float64{.15, .35, .6, .85} {
		for _, cents := range []float64{-12, -6, -3, -1.5, 1.5, 3, 6, 12} {
			grid = append(grid, DualAxisProbe{Ratio: ratio, AxisCents: cents})
		}
	}
	return grid
}

// Find one common two-axis setting using the same joint objective.
// Keep the original one-axis model as an independent control.
func (s *jointBridgeStudy) fitAxes(model bridgeModel) *DualAxisProbe {
	grid := axisGrid()
	scores := make([]float64, len(grid))
	kit.Parallel(len(grid), 2, func(n int) {
		var total float64
		for i, t := range s.targets {
			for l, v := range t.key.Vel {
				for j := range 2 {
					axis, r := grid[n], model.bridge
					p := axisStrike(model.panel, i, s.receiver, v, j == 1, 0, &r, &axis)
					total += s.cost(i, l, j, s.board.apply(p.Total)).JointCost
				}
			}
		}
		scores[n] = total
	})
	return &grid[slices.Index(scores, slices.Min(scores))]
}

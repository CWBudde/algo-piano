package coupling

import (
	"math"

	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

// ScaleMass estimates the total speaking mass in kg of one Model B
// unison. Keep the study power law for wound strings at nominal pitch.
// Gauge, chart reconstruction and uncertainties are documented in
// docs/experiments/board-efficiency.md. This is a fixed prior, independent
// of pitch corrections, velocity or which dynamics were used for fitting.
func ScaleMass(key int) float64 {
	if key < 21 || key > 108 {
		panic("invalid Model B key")
	}
	if key < 41 {
		hz := 440 * math.Exp2(float64(key-69)/12)
		return .012 * math.Pow(260/hz, .65)
	}
	diameter, length := scaleWire(key)
	return 3 * 7850 * math.Pi * diameter * diameter * length / 4
}

// ScaleStretch is the relative rise in pitch of one plain wire per joule of
// its vibration. The vibration lengthens the wire and so raises the tension.
// With the energy E, wire mass m, length L and pitch f, and with Young's
// modulus Y and density r of steel, the mean rise is Y E / (64 r m L^4 f^4).
// It ignores that the wire goes on behind the bridge, so it is rather high.
func ScaleStretch(key int, hz float64) float64 {
	if key < 41 {
		panic("wound string")
	}
	_, length := scaleWire(key)
	return 2.05e11 / (64 * 7850 * ScaleMass(key) / 3 * math.Pow(length*hz, 4))
}

// scaleWire returns the diameter and speaking length of a plain wire in m.
func scaleWire(key int) (diameter, length float64) {
	// Last MIDI number and American music wire diameter in thousandths
	// of an inch. All plain keys are trichords in this scale.
	scale := [...][2]int{{42, 45}, {47, 43}, {55, 41}, {67, 39}, {72, 38}, {78, 37}, {84, 36}, {90, 35}, {94, 34}, {98, 33}, {102, 32}, {108, 31}}
	for _, g := range scale {
		if key <= g[0] {
			diameter = .0000254 * float64(g[1])
			break
		}
	}
	// Original B series in Parsons' chart. Interpolate the vertical
	// coordinate locally within the plain register only.
	points := [...][2]int{{41, 131}, {45, 156}, {47, 169}, {50, 200}, {54, 239}, {60, 287}, {66, 323}, {72, 349}, {81, 371}, {93, 390}, {101, 398}, {108, 403}}
	for i, q := range points[1:] {
		p := points[i]
		if key <= q[0] {
			row := float64(p[1]) + float64((key-p[0])*(q[1]-p[1]))/float64(q[0]-p[0])
			return diameter, (412 - row) * .00524
		}
	}
	panic("missing scale point")
}

// StrikeMass is StrikeSupport with explicit total speaking masses in kg,
// one positive value per key. Each unison shares its mass equally among
// its wires. Hammer masses and body effective masses remain independent.
func StrikeMass(keys []physical.CampaignKey, source, velocity int, modes []Mode, shape [][]float64, receiverLoss float64, groupMass []float64) (force, reaction []float64, audit Audit) {
	if len(groupMass) != len(keys) {
		panic("wrong group mass count")
	}
	_, force, reaction, audit = runStrike(keys, source, velocity, modes, shape, receiverLoss, renderOptions{loaded: true, omitBody: true, groupMass: groupMass})
	return
}

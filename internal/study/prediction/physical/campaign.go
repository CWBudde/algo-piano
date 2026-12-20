package physical

import "math"

// CampaignKey is a reproducible snapshot of the isolated joint calibration.
// The board is shared across a panel. Only mechanical parameters are stored.
type CampaignKey struct {
	Key, Held, Count, Hammer, HalfSteps, Lag                                   int
	Hz, B, Base, Slope, Stiffness, Position, Cents, RateLoss, Weight, Strength float64
	Low, High, Decay                                                           float64
	Weights                                                                    [8]float64
	Top, Exponent, Mass                                                        float64

	// Preserve the serialized form of earlier checkpoints at zero.
	Skew         float64 `json:",omitempty"` // three-wire offset, cents
	GapLeft      float64 `json:",omitempty"` // outer wire clearances, metres
	GapRight     float64 `json:",omitempty"`
	Corner       float64 `json:",omitempty"` // bridge corner, Hz
	LossTilt     float64 `json:",omitempty"` // log base-loss gradient across the unison
	CouplingTilt float64 `json:",omitempty"` // log bridge participation gradient
}

func campaignSnapshot(panel []fittedKey, b board3, target int) []CampaignKey {
	out := make([]CampaignKey, len(panel))
	for i, k := range panel {
		s := k.s
		out[i] = CampaignKey{
			Key: k.Key, Held: target, Count: k.count, Hammer: k.hammer,
			HalfSteps: k.law.halfSteps, Lag: k.damping.lag,
			Hz: s.hz, B: s.b, Base: s.loss, Slope: s.slope,
			Stiffness: s.stiffness, Position: s.position, Cents: k.cents,
			RateLoss: k.law.loss, Weight: k.damping.weight, Strength: k.strength,
			Low: b.low, High: b.high, Decay: b.decay, Weights: b.weights,
		}
		if out[i].mechanics() != k.mechanics() || out[i].board() != b {
			panic("incomplete campaign snapshot")
		}
	}
	return out
}

func (c CampaignKey) mechanics() keyMechanics {
	h := hammers3()[c.Hammer]
	h.massKg = c.Mass
	var wires wireFit
	// Reference all active gaps to the first wire touched. A three-wire
	// group has a middle wire at zero before shifting the reference.
	switch c.Count {
	case 2:
		first := min(c.GapLeft, c.GapRight)
		wires.gap = [3]float64{c.GapLeft - first, c.GapRight - first}
	case 3:
		first := min(c.GapLeft, 0, c.GapRight)
		wires.gap = [3]float64{c.GapLeft - first, -first, c.GapRight - first}
		wires.shift = [3]float64{c.Skew, -2 * c.Skew, c.Skew}
	}
	// Tilt around the geometric mean. The bridge normalizes the
	// participation vector once for both the drive and the return.
	if c.Count > 1 && (c.LossTilt != 0 || c.CouplingTilt != 0) {
		for j := range c.Count {
			pos := 2*float64(j)/float64(c.Count-1) - 1
			if c.LossTilt != 0 {
				wires.lossScale[j] = math.Exp(c.LossTilt * pos)
			}
			if c.CouplingTilt != 0 {
				wires.participation[j] = math.Exp(c.CouplingTilt * pos)
			}
		}
	}
	return keyMechanics{
		group: group{
			wires: wires, bridgeCorner: c.Corner,
			s:     stringFit{c.Hz, c.B, c.Base, c.Slope, c.Stiffness, c.Position},
			count: c.Count, cents: c.Cents, law: felt{c.HalfSteps, c.RateLoss},
			damping: lossShape{c.Lag, c.Weight}, curve: strikeCurve{c.Top, c.Exponent},
		},
		strength: c.Strength, hammer: h,
	}
}

func (c CampaignKey) board() board3 {
	return board3{low: c.Low, high: c.High, decay: c.Decay, weights: c.Weights}
}

// Render uses the same contact integrator and causal board as the joint fit.
func (c CampaignKey) Render(v int, wave bool) []float64 {
	return c.Radiate(c.Drive(v, wave, rate))
}

// Drive stops the causal strike at n samples, before the observation filter.
func (c CampaignKey) Drive(v int, wave bool, n int) []float64 {
	m := c.mechanics()
	return m.coupled(v, n, wave, m.strength, m.hammer)
}

// Driven records the dry bridge output and summed hammer force in newtons
// from the same one-second strike. Observing the force leaves contact intact.
func (c CampaignKey) Driven(v int, wave bool) (dry, force []float64) {
	m := c.mechanics()
	force = make([]float64, rate)
	dry = m.coupledTrace(v, rate, wave, m.strength, m.hammer, force)
	return dry, force
}

// ActionMode observes a unit-weight velocity mode driven by hammer force.
// The board's broadband filters apply after the mode, with no direct path
// or mechanical feedback. T60 is in seconds.
func (c CampaignKey) ActionMode(force []float64, hz, t60 float64) []float64 {
	if !(hz > 0 && hz < rate/2 && t60 > 0) {
		panic("invalid action mode")
	}
	y := make([]float64, len(force))
	addBoardVelocity(force, y, hz, t60, 1)
	b := c.board()
	if b == (board3{}) {
		return y
	}
	return b.bandpass(y)
}

// Radiate permits reusing a dry training strike across board hypotheses.
func (c CampaignKey) Radiate(x []float64) []float64 {
	return c.board().apply(x)
}

// EnergyExcess screens a loud restrike into each target dynamic. The
// underlying meter independently checks the contact and wire balances.
func (c CampaignKey) EnergyExcess(wave bool) float64 {
	m := c.mechanics()
	excess := 0.
	for _, factor := range []int{1, 2, 4} {
		var p EnergyProbe
		m.repeatAt(wave, 127, c.Held, rate/8, factor, nil, &p)
		excess = max(excess, p.Out-p.In+p.Work, p.End+p.Out-p.In-p.Start)
	}
	return excess
}

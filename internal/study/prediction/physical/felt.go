package physical

import "math"

// felt adjusts the elastic exponent by half-steps and adds rate-dependent
// loss. Its zero value preserves the original pilot.
type felt struct {
	halfSteps int
	loss      float64
}

// Match elastic force at 0.5 mm indentation while changing curvature.
// This depth and the 1 m/s loss scale are modelling assumptions.
const referenceDepth = .0005

func felts() []felt {
	return []felt{
		{}, {loss: .25}, {loss: .5},
		{halfSteps: -1, loss: .25}, {halfSteps: 1, loss: .25},
	}
}

// force uses indentation now and one sample earlier (metres). A saturating
// Hunt-Crossley style term resists compression and reduces restitution.
// Its magnitude stays below loss times the elastic force, so unloading
// cannot pull on the wire. Contact ends at zero indentation.
func (f felt) force(stiffness, compression, previous float64) float64 {
	return f.forceAt(stiffness, compression, previous, rate)
}
func (f felt) forceAt(stiffness, compression, previous, fs float64) float64 {
	return f.forceAtSpeed(stiffness, compression, (compression-previous)*fs)
}

func (f felt) forceAtSpeed(stiffness, compression, speed float64) float64 {
	if compression <= 0 {
		return 0
	}
	elastic := stiffness * compression * compression
	switch f.halfSteps {
	case -1:
		elastic *= math.Sqrt(referenceDepth)
	case 1:
		elastic *= compression / math.Sqrt(referenceDepth)
	default:
		elastic *= math.Sqrt(compression)
	}
	if f.loss == 0 {
		return elastic
	}
	return elastic * (1 + f.loss*speed/(1+math.Abs(speed)))
}

package piano

import "math"

// The fitted DWG loops were identified with a resistive common-mode
// termination of .004. Subtract the shared resistance and modal loading.
// Evaluate the real part of the midpoint admittance at three harmonics,
// weighted toward the low orders that dominate after the attack.
// The discount is a weak-loading estimate, bounded so it cannot turn
// the local resistance negative even at the centre of a board pole.
func dwgResidualLoss(poles []complex128, weight, hz, sampleRate, shared float64) float32 {
	const fitted = .004
	var self float64
	for j, share := range [...]float64{.7, .2, .1} {
		s, c := math.Sincos(-2 * math.Pi * float64(j+1) * hz / sampleRate)
		delay := complex(c, s)
		var y complex128
		for _, pole := range poles {
			a, b := pole*delay, complex(real(pole), -imag(pole))*delay
			y += .5 * ((1+a)/(1-a) + (1+b)/(1-b))
		}
		self += 2 * weight * weight * share * real(y)
	}
	return float32(max(0, fitted-self-shared))
}

// Dissipate unresolved local losses after the reciprocal exchange. Rebuild
// the projection from the returned waves, so the resistor cannot inject
// energy by using the previous (incident) velocity.
func (g *RingingStringGroup) reflectDWGBoard(change, loss float32) {
	var mix float32
	for i, x := range g.stringOut {
		g.stringOut[i] = x - change*g.stringGain(i)
		mix += g.stringOut[i] * g.stringGain(i)
	}
	g.reflectIncident(.0001, loss, mix, 0)
}

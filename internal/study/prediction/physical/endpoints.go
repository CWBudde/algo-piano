package physical

import "math"

// EndpointTrace records outgoing signals before bridge reflection and
// radiation. PeakCorrection observes the actual reflection increments
// applied to the wires, independent of the output signal.
type EndpointTrace struct {
	Mean           []float64
	Out            [3][]float64
	NominalHz      [3]float64
	Gap            [3]float64
	LastContact    [3]int
	PeakCorrection float64
}

func (m keyMechanics) endpoints(v int, wave bool, n int) *EndpointTrace {
	if m.count != 3 || m.axis.exchange != 0 {
		panic("expected single-axis three-wire group")
	}
	t := &EndpointTrace{Gap: m.wires.gap}
	tap := func(b *bridgeGroup) {
		for j := range b.count {
			t.Out[j] = make([]float64, n)
			t.NominalHz[j] = m.s.hz * math.Exp2(m.offset(j)/1200)
			t.LastContact[j] = -1
			port := b.wires[j]
			i := 0
			b.wires[j].advance = func(force float64) (float64, float64) {
				x, out := port.advance(force)
				if force != 0 {
					t.LastContact[j] = i
				}
				t.Out[j][i] = out
				i++
				return x, out
			}
			b.wires[j].reflect = func(delta float64) float64 {
				t.PeakCorrection = max(t.PeakCorrection, math.Abs(delta))
				return port.reflect(delta)
			}
		}
	}
	t.Mean = m.traceBridge(v, n, wave, m.strength, m.hammer, nil, nil, tap)
	return t
}

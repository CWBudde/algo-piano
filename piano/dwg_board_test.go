package piano

import (
	"math"
	"testing"
)

func TestDWGResidualLoss(t *testing.T) {
	const rate = 48000
	const frequency = 220
	if loss := dwgResidualLoss(nil, 0, frequency, rate, .001); loss != .003 {
		t.Fatalf("unresolved resistance %g", loss)
	}
	// A real pole at zero has unit midpoint admittance at all pitches.
	// Its reflected load is twice the squared transformer ratio.
	if loss := dwgResidualLoss([]complex128{0}, .025, frequency, rate, .001); loss != .00175 {
		t.Fatalf("constant admittance gave %g", loss)
	}
	s, c := math.Sincos(2 * math.Pi * frequency / rate)
	poles := []complex128{.999 * complex(c, s)}
	on := dwgResidualLoss(poles, .001, frequency, rate, .001)
	off := dwgResidualLoss(poles, .001, frequency*1.5, rate, .001)
	if !(0 < on && on < off && off <= .003) {
		t.Fatalf("residual loss on/off resonance %g/%g", on, off)
	}
	if loss := dwgResidualLoss(poles, .01, frequency, rate, .001); loss != 0 {
		t.Fatalf("strong loading must saturate at zero resistance, got %g", loss)
	}
}

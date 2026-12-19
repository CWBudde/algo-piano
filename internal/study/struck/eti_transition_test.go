package struck

import (
	"math"
	"slices"
	"testing"
)

func TestTransitionGain(t *testing.T) {
	x := make([]float64, 6*sr)
	y := make([]float64, len(x))
	for i := range x {
		for _, hz := range []float64{41, 280, 835, 1048, 1800} {
			x[i] += math.Sin(2 * math.Pi * hz * float64(i) / sr)
		}
		y[i] = .37 * x[i]
	}
	check := func(a, b float64) {
		t.Helper()
		if !(math.Abs(a-b) < 1e-6) {
			t.Fatal(a, b)
		}
	}
	modes := []float64{280, 835}
	fft := etiPowerWindow(4096, 8192)
	a, b := transitionMeasure(x, modes, fft), transitionMeasure(y, modes, fft)
	check(a.Bell, b.Bell)
	check(a.BellToFund, b.BellToFund)
	check(a.Delayed, b.Delayed)
	check(a.Upper, b.Upper)
	fft = etiPowerWindow(2*sr/5, 32768)
	p, q := transitionFrames(41, "x", x, fft), transitionFrames(41, "y", y, fft)
	for i, v := range p {
		check(v.MidToLow, q[i].MidToLow)
		check(v.High, q[i].High)
		check(v.Partial[23], q[i].Partial[23])
	}
}

func TestTransitionTrace(t *testing.T) {
	pulse := etiTransitionTrace{impulses: make([]float64, 4*sr/800+1)}
	pulse.impulses[0], pulse.impulses[len(pulse.impulses)-1] = 1, 1
	if pulse.forceDB(400) > -150 || math.Abs(pulse.forceDB(800)) > 1e-8 {
		t.Fatal("unexpected force spectrum")
	}
	m := jointPatch{Base: impactFixture()}
	m.Base.Models = map[string]impactLaw{"both": {1, 1.5, .1}}
	c := jointControl{1, 1, 1}
	want, _ := m.render(8, c, opening)
	trace := etiTransitionTrace{keepMotion: true}
	got, _ := m.traceRender(8, c, opening, &trace)
	if !slices.Equal(got, want) || len(trace.motion) != opening || len(trace.impulses) == 0 {
		t.Fatal("trace mismatch", len(trace.motion), len(trace.impulses))
	}
}

package struck

import (
	"math"
	"slices"
	"testing"
)

func TestPoleFlux(t *testing.T) {
	p := orbitField{Side: .6, Offset: .2}
	if math.Abs(poleFlux(p, -.2, -.6)-1/.64) > 1e-12 {
		t.Fatal("incorrect axial field")
	}
	if math.Abs(poleFlux(p, .3, .2)-poleFlux(p, -.7, -1.4)) > 1e-12 {
		t.Fatal("asymmetric field")
	}
	m := jointPatch{Base: impactFixture()}
	m.Base.Models = map[string]impactLaw{"both": {1, 1.5, .1}}
	var trace = etiTransitionTrace{keepMotion: true}
	want, _ := m.traceRender(8, jointControl{1, 1, 1}, opening, &trace)
	o := m.Base.Tine.Base.Orbit
	got := make([]float64, opening)
	o.Fields["both"].readFlux(got, trace.motion, trace.second, o.Fork.Gap, 4, orbitField.flux)
	if !slices.Equal(got, want) {
		t.Fatal("motion replay changed legacy output")
	}
}

func TestPoleForecast(t *testing.T) {
	g := poleLibrary(poleFlux)
	if g[0][230][0] > 1e-10 || g[0][230][1] < .9 {
		t.Fatal("centered motion should suppress odd harmonics")
	}
	var x [10]poleSpectrum
	for i := range x {
		x[i] = g[9][232-i*3]
	}
	v := g.forecast(x)
	if v.Test != 0 || v.Train != 0 || v.Persistence <= 0 {
		t.Fatal(v)
	}
	for i := 5; i < 10; i++ {
		x[i] = g[20][240]
	}
	w := g.forecast(x)
	if w.Train != v.Train || w.Offset != v.Offset || w.Decay != v.Decay || w.Amplitude != v.Amplitude || w.Test == 0 {
		t.Fatal("forecast leaked held-out frames", w)
	}
}

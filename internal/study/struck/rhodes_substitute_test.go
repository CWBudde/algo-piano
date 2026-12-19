package struck

import (
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"math"
	"slices"
	"testing"
)

func TestSubGradient(t *testing.T) {
	x, ref := make([]float64, opening), make([]float64, opening)
	for i := range x {
		x[i] = .5*math.Sin(float64(i)*.08) + .03*math.Sin(float64(i)*.245)
		ref[i] = math.Cos(float64(i) * .083)
	}
	field := orbitField{Gap: 1, Offset: .32}
	obj := subObjective(ref, true)
	y, g, left, right := make([]float64, opening), make([]float64, opening), make([]float64, opening), make([]float64, opening)
	subFlux(x, y, left, right, field.Offset)
	check := make([]float64, len(x))
	field.pickup(check, x, x, 1, 4)
	if kit.Peak(kit.Sub(check, y)) > 1e-12 {
		t.Fatal("mismatched field")
	}
	obj(y, g)
	subAdjoint(g, left, right)
	analytic := slices.Clone(g)
	for _, i := range []int{0, 59, 1011, 8000, opening - 1} {
		const eps = 1e-6
		val := func(a float64) float64 {
			b := slices.Clone(x)
			b[i] += a
			field.pickup(check, b, b, 1, 4)
			return obj(check, g)
		}
		fd := (val(eps) - val(-eps)) / (2 * eps)
		if math.Abs(analytic[i]-fd) > 1e-6 {
			t.Fatal(i, analytic[i], fd)
		}
	}
}

func TestSubHandoff(t *testing.T) {
	base := registerDecode(make([]float64, registerDim), pilotParameters(make([]float64, 11)))
	v, m, q := base.voice(24)(45)
	var tr mountTrace
	law := modeLoss{.114, .89, 1, 1, .39, 256}
	v.renderLoss(m, 41, pilotLength, q, &tr, &law)
	modes := make([]subCarrier, len(tr.Handoff.state))
	for i, c := range tr.Handoff.state {
		modes[i] = subCarrier{Real: 1, Hz: c.omega / (2 * math.Pi), Matched: true}
	}
	gap := m.Tine.Base.Orbit.Fork.Gap
	fixed, start := subBasis(tr, v, gap, modes)
	x, _ := (subMotion{fixed, start, modes, .3}).render()
	if d := kit.Peak(kit.Sub(x, kit.Scaled(tr.x, 1/gap))); d > 1e-8 {
		t.Fatal(d)
	}
}

// The later recording is for evaluation only. Replacing it must
// have no effect on any generated sample, even after the fit window.
func TestSubForecast(t *testing.T) {
	base := registerDecode(make([]float64, registerDim), pilotParameters(make([]float64, 11)))
	v, m, q := base.voice(24)(69)
	loss := modeLoss{.114, .89, 1, 1, .39, 256}
	ref, _ := v.renderLoss(m, 23, 2*sr, q, nil, &loss)
	before, _, _ := subStrike(69, 23, ref, v, m, q, loss)
	clear(ref[pilotLength:])
	after, _, _ := subStrike(69, 23, ref, v, m, q, loss)
	for i := 1; i < len(before); i++ {
		if !slices.Equal(before[i], after[i]) {
			t.Fatal("future audio affected stage", i)
		}
	}
}

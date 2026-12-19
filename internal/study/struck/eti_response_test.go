package struck

import (
	"math"
	"slices"
	"testing"
)

func TestResponseInterpolation(t *testing.T) {
	a := responsePartial{Phase: math.Pi - .1}
	b := responsePartial{Phase: -math.Pi + .1}
	b.Log[0] = 2
	b.Strike[1] = 4
	m := responseKey{Anchors: []responseAnchor{
		{Rank: 1, Partials: []responsePartial{a}},
		{Rank: 11, Partials: []responsePartial{b}},
	}}
	p := m.at(6).Partials[0]
	if math.Abs(math.Pi-p.Phase) > 1e-10 || p.Log[0] != 1 || p.Strike[1] != 2 {
		t.Fatal(p)
	}
	if m.at(-10).Partials[0] != a || m.at(100).Partials[0].Log[0] != 2 {
		t.Fatal("rank clamp or anchor mutation")
	}
}

func TestResponseExcitation(t *testing.T) {
	a := responsePartial{Log: [6]float64{0, -.2}, Strike: [5]float64{-2, -1, -.5, -.3, -.1}}
	m := responseKey{Hz: 55, Beat: .2, Anchors: []responseAnchor{
		{Rank: 1, Partials: []responsePartial{a}},
		{Rank: 42, Partials: []responsePartial{a}},
	}}
	e := neutralResponse(23)
	y := m.render(e)
	e.Strike = 0
	z := m.render(e)
	if slices.Equal(y[:sr/10], z[:sr/10]) || !slices.Equal(y[sr/5:], z[sr/5:]) {
		t.Fatal("excitation must affect only the onset")
	}
}

func TestResponseProjection(t *testing.T) {
	var c responseCurve
	for j := range c {
		c[j] = -.5*responseTime(j) + .1*math.Sin(2*math.Pi*responseTime(j))
	}
	a := responseProjector(1)(c)
	for j, v := range c {
		if math.Abs(responseDot(a, responseBasis(responseTime(j), 1))-v) > .001 {
			t.Fatal("failed to recover damping and modulation", a)
		}
	}
}

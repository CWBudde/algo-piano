package physical

import (
	"math"
	"slices"
	"testing"
)

func TestCampaignReactionUnchanged(t *testing.T) {
	for _, c := range []CampaignKey{
		{Hz: 110, B: .0002, Count: 2, Cents: 1.65, Hammer: 4, Position: .115, Strength: 1, Base: 1, Slope: .08, Stiffness: 4e9},
		{Hz: 2350, B: .003, Count: 3, Cents: .85, Hammer: 2, Position: .12, Strength: 2, Base: 4, Slope: .1, Stiffness: 8e9},
	} {
		for _, wave := range []bool{false, true} {
			dry, load := c.Driven(32, wave)
			legacy, reaction, force := c.Reaction(32, wave)
			if !slices.Equal(dry, legacy) || !slices.Equal(load, force) || len(reaction) != rate || !(slices.Max(reaction) > 0) {
				t.Fatal("observer changed the strike or gave invalid output", c.Hz, wave)
			}
		}
	}
}

// A string struck one eighth of its length from the nut sends a pulse
// to the bridge, then its negative 60 samples later via the nut. With
// zero dispersion and an integral delay, the fixed support doubles the
// incident force, reproducing the applied pulse at full amplitude.
func TestReactionTravelAndScale(t *testing.T) {
	g := group{s: stringFit{hz: 100, position: .125}, count: 1}
	const travel = 210
	const width = 40
	var expected [400]float64
	for i := range width {
		p := .5 - .5*math.Cos(2*math.Pi*float64(i)/width)
		expected[travel+i] = p
		expected[travel+60+i] = -p
	}
	for _, wave := range []bool{false, true} {
		b := g.ports(wave, 0, 0)
		got := make([]float64, len(expected))
		g.observeReaction(b, wave, got)
		var wire [3]float64
		for i := range got {
			var f [3]float64
			if i < width {
				f[0] = expected[travel+i]
			}
			b.step(f, &wire)
		}
		var maxError float64
		for i, v := range got {
			maxError = max(maxError, math.Abs(v-expected[i]))
		}
		// Modal observes displacement at the end of each constant-force
		// interval. The half-sample offset bounds this pulse's error by .04.
		if !(maxError < .041) || wave && maxError > 1e-10 {
			t.Fatal(wave, maxError)
		}
	}
}

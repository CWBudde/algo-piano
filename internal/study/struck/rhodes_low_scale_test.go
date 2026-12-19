package struck

import (
	"math"
	"os"
	"testing"
)

// Use one m/s per speed unit as a dimensional convention. This test
// requires only the baseline JSON parameters, no recordings or targets.
func TestLowScale(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" {
		t.Skip("set LOW_ROOT to the prepared panel")
	}
	p, law := circuitParams(root)
	const massRatio = .25
	var u stagedVoice
	var last, count int
	t.Log("key tip_g hammer_g width_mm speed42 tip_v42_m_s tip_300ms_mm amplitude_300ms")
	for _, s := range lowPanel() {
		if s.Key != last {
			last = s.Key
			u.v, u.m, u.q, _ = p.voice(last, 48)
		}
		s.Voice, s.Loss = u, law
		tr, o := lowMechanical(s, opening)
		h := tr.Handoff
		i := int(math.Round(h.TimeMS * sr / 1000))
		m := h.state[0]
		ref := u.v.modes[0].Tip
		mass := 1 / (ref * ref)
		speed := o.Fork.at(s.Rank).Speed
		width := 2 * massRatio * forkParticipation(0, .18) * o.Fork.Gap / m.omega
		// Reconstruct the unnormalized tip in metres and the energy fraction
		// in each eigenmode from mass-normalized modal displacements.
		var x float64
		for j, c := range h.state {
			x += c.q * u.v.modes[j].Tip / ref
			energy := .5 * mass * (c.v*c.v + (c.omega*c.omega+c.decay*c.decay)*c.q*c.q)
			if !(math.Abs(energy/(.5*massRatio*mass*speed*speed)-h.Modes[j]) < 1e-12) {
				t.Fatalf("%d/%d mode %d energy mismatch", last, s.Rank, j)
			}
		}
		if i >= len(tr.x) || !(math.Abs(x/width-tr.x[i]/o.Fork.Gap) < 1e-10) {
			t.Fatalf("%d/%d tip mismatch", last, s.Rank)
		}
		amp := math.Sqrt(phaseEnergy(h, 1, .3)) / m.omega
		if !(mass > 0 && width > 0 && amp > 0 && u.v.primary[0] == 1) {
			t.Fatalf("%d/%d invalid scale", last, s.Rank)
		}
		if s.Rank == 42 {
			t.Logf("%d %.5f %.5f %.5f %.4f %.5f %.5f %.5f", last, 1000*mass, 1000*massRatio*mass, 1000*width, speed, m.v, 1000*amp, amp/width)
		}
		count++
	}
	t.Logf("verified %d strikes", count)
}

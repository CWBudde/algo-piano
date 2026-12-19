package struck

import (
	"math"
	"os"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// The fork's speed anchors interpolate geometrically. Scaling both
// preserves the rank law. Keep the shared voice immutable across trials.
func transferStrike(s lowStrike, speedScale, massScale float64) lowStrike {
	kit.Assert(speedScale > 0 && massScale > 0, "nonpositive hammer scale")
	s.Voice.v.hammerMass = .25 * massScale
	if speedScale != 1 {
		f := &s.Voice.m.Tine.Base.Orbit.Fork
		f.Anchors = slices.Clone(f.Anchors)
		for i := range f.Anchors {
			f.Anchors[i].Speed *= speedScale
		}
	}
	return s
}

func transferTrace(s lowStrike, speedScale, massScale float64) (mountTrace, orbitPatch) {
	return lowMechanical(transferStrike(s, speedScale, massScale), 0)
}

func TestLowTransfer(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" {
		t.Skip()
	}
	p, loss := circuitParams(root)
	panel := lowPanel()
	voices := map[int]stagedVoice{}
	for i, s := range panel {
		if _, ok := voices[s.Key]; !ok {
			v, m, q, _ := p.voice(s.Key, 48)
			voices[s.Key] = stagedVoice{v: v, m: m, q: q}
		}
		panel[i].Voice, panel[i].Loss = voices[s.Key], loss
	}
	for _, s := range panel {
		ref, o := lowMechanical(s, sr/10)
		tr, _ := transferTrace(s, 1, 1)
		if !reflect.DeepEqual(ref.Handoff, tr.Handoff) || len(tr.x) > 0 || tr.Handoff.TimeMS >= 100 {
			t.Fatalf("%d/%d baseline handoff mismatch or truncated", s.Key, s.Rank)
		}
		speed := o.Fork.at(s.Rank).Speed
		for _, a := range [][2]float64{{.8, 1}, {1, .8}} {
			changed, _ := transferTrace(s, a[0], a[1])
			if changed.Handoff.state[0] == ref.Handoff.state[0] || !(changed.Handoff.Modes[0] > 0) || math.IsInf(changed.Handoff.Modes[0], 0) || o.Fork.at(s.Rank).Speed != speed {
				t.Fatalf("%d/%d invalid perturbation %v", s.Key, s.Rank, a)
			}
		}
	}
	start := time.Now()
	for range 5 {
		for _, s := range panel {
			transferTrace(s, .9, 1.1)
		}
	}
	t.Logf("%d handoffs verified, serial time per transfer %v", len(panel), time.Since(start)/time.Duration(5*len(panel)))
}

// A change in hammer inertia influences later contact. The first
// nonzero impulse and its displacement readout must stay identical.
func TestTransferReference(t *testing.T) {
	run := func(mass float64, n int) (mountHandoff, []float64, []float64) {
		var h mountHandoff
		var impulses etiTransitionTrace
		tip := impactContact{hammerMass: mass, handoff: &h, trace: &impulses, Law: impactLaw{Stiffness: 1, Exponent: 1.5}}
		mode := forkCoordinate{shape: .3, omega: 440, decay: .15, free: forkTransition(440, .15, 1./(4*sr))}
		y := advanceImpact([]forkCoordinate{mode}, []float64{1}, nil, nil, 1, 1, resonatorParams{}, nil, n, &tip)
		return h, y, impulses.impulses
	}
	ref, y, imp := run(0, sr/10)
	unit, z, _ := run(.25, sr/10)
	if !reflect.DeepEqual(ref, unit) || !slices.Equal(y, z) {
		t.Fatal("reference ratio changed the default response")
	}
	heavy, y, other := run(.5, sr/10)
	if imp[1] <= 0 || imp[1] != other[1] || heavy.state[0] == ref.state[0] {
		t.Fatal("inertia change affected initial force or failed to change transfer")
	}
	fast, _, _ := run(.5, 0)
	if !reflect.DeepEqual(fast, heavy) {
		t.Fatal("handoff-only path changed transfer")
	}
	n := int(math.Round(heavy.TimeMS * sr / 1000))
	want := 440 / (.5 * forkParticipation(0, .18)) * heavy.state[0].q
	if math.Abs(y[n]-want) > 1e-12 {
		t.Fatalf("displacement scale changed, got %g want %g", y[n], want)
	}
}

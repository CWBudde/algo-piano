package struck

import (
	"math"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestResonatorFreeLimit(t *testing.T) {
	w := 2 * math.Pi * 44
	m := forkCoordinate{q: .4, v: -2, omega: w, decay: .18}
	y := make([]float64, 6*sr)
	resonatorFree(y, m, 1, resonatorParams{})
	for i := range y {
		a := forkTransition(w, m.decay, float64(i)/sr)
		if math.Abs(y[i]-a.qq*m.q-a.qv*m.v) > 1e-8 {
			t.Fatalf("phase drift at sample %d", i)
		}
	}
}

func TestResonatorBar(t *testing.T) {
	run := func(p resonatorParams) []float64 {
		var contacts int
		x := resonatorMotion(44, []float64{292, 859}, .5, 1, .27, .18, p, &contacts)
		if contacts != 1 || !kit.Finite(x) {
			t.Fatalf("bad motion or contact count %d", contacts)
		}
		return x
	}
	base := run(resonatorParams{})
	p := resonatorParams{BarHz: 33, BarLoss: 2, Coupling: 10, Recontact: true}
	coupled := run(p)
	if resonatorLow(coupled, 33) < resonatorLow(base, 33)+15 {
		t.Fatal("coupled mode absent")
	}
	p.ExtraLoss = .15
	p.Glide = -.6
	p.TipLoss = .2
	damped := run(p)
	if kit.RMS(damped[5*sr:]) >= kit.RMS(coupled[5*sr:]) {
		t.Fatal("extra damping did not reduce tail")
	}
}

func TestResonatorTraining(t *testing.T) {
	var m resonatorPatch
	var frames []forkFrame
	for _, r := range []int{1, 6, 11} {
		m.Orbit.Fork.Anchors = append(m.Orbit.Fork.Anchors, forkAnchor{Rank: r, Hz: 44})
		frames = append(frames, forkFrame{Rank: r, F0: 44, StartMS: 200, LengthMS: 400, Lines: []forkLine{{Hz: 33, DB: -45}}})
	}
	for range 10 {
		frames = append(frames, forkFrame{Rank: 8, F0: 43, StartMS: 200, LengthMS: 400, Lines: []forkLine{{Hz: 26, DB: -20}}})
	}
	hz := m.identify(frames)
	if len(hz) != 1 || hz[0] != 33 || kit.Peak(m.Slopes) != 0 {
		t.Fatal("validation data affected identification", hz, m.Slopes)
	}
}

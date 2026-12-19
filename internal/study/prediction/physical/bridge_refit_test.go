package physical

import (
	"math"
	"testing"
)

func TestBridgeRefitMassAndLoss(t *testing.T) {
	m := sympatheticFixture()[1]
	a := stringAdjustment{-12, .5}
	fit := a.apply(m)
	if m.hammer.massAt(m.s.hz) != fit.hammer.massAt(fit.s.hz) || m.wireGroupMass() != fit.wireGroupMass() {
		t.Fatal("retuning changed a mass")
	}
	if math.Abs(1200*math.Log2(fit.s.hz/m.s.hz)-a.cents) > 1e-10 ||
		fit.s.loss != m.s.loss/2 || fit.s.slope != m.s.slope/2 || fit.damping.weight != m.damping.weight/2 {
		t.Fatal("incorrect tuning or damping")
	}
	if fit.s.stiffness != m.s.stiffness || fit.s.position != m.s.position || fit.cents != m.cents || fit.strength != m.strength {
		t.Fatal("unexpected change to fixed mechanics")
	}
}

func TestBridgeRefitHeldExclusion(t *testing.T) {
	k := fittedKey{}
	k.Vel = []int{32, 80}
	k.Train = make([][]float64, 2)
	defer func() {
		if recover() != "invalid D7 training split" {
			t.Fatal("expected held velocity rejection")
		}
	}()
	bridgeTargets([]fittedKey{k}, 80)
}

func TestBridgeRefitMainBand(t *testing.T) {
	const hz = 2375.35
	x := make([]float64, rate)
	for i := range x {
		phase := 2 * math.Pi * float64(i) / rate
		gain := 1.
		if i >= 2*rate/5 {
			gain = .1
		}
		x[i] = gain*math.Sin(hz*phase) + .3*math.Cos(2110*phase)
	}
	m := measureMain(x)
	if math.Abs(m.hz-hz) > .02 || math.Abs(m.decay+20) > .01 {
		t.Fatal(m)
	}
}

func TestBridgeRefitRecovery(t *testing.T) {
	// Generate a known pitch and loss change with the bridge engaged.
	// Use only the band terms to compare solver-independent observations.
	m := sympatheticFixture()[0]
	m.count = 1
	m.cents = 0
	want := stringAdjustment{8, .5}
	truth := []keyMechanics{want.apply(m)}
	bridge := fixedBridge(80)
	key := fittedKey{}
	key.Vel = []int{32, 127}
	key.Loss = func(int, []float64) (float64, float64) { return 0, 0 }
	for _, v := range key.Vel {
		r := bridge
		p := bridgeStrike(truth, 0, 0, v, false, 0, &r)
		key.Train = append(key.Train, p.Total)
	}
	panel := []keyMechanics{m}
	fit := fitBridgeStrings(panel, 0, board3{}, bridgeTargets([]fittedKey{key}, 80), bridge)
	if math.Abs(fit[0].cents-want.cents) > 1 || math.Abs(fit[0].scale-want.scale) > .125 {
		t.Fatalf("got %+v, want %+v", fit[0], want)
	}
}

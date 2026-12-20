package physical

import (
	"math"
	"testing"
)

func TestFixedOpeningLevel(t *testing.T) {
	var k fittedKey
	k.Vel = []int{32, 127}
	k.Loss = func(int, []float64) (float64, float64) { return .1, 0 }
	s := jointBridgeStudy{receiver: 1, targets: []bridgeTarget{{key: k}},
		opening: make([][2][2]float64, 1), refs: make([][2]BridgeBands, 1), remoteWeight: 2}
	for l := range 2 {
		s.opening[0][l] = [2]float64{1, 4}
		s.refs[0][l] = BridgeBands{main: mainBand{hz: 2100}, level: -30}
	}
	// A tenfold drop in main peak power can fully mask a 10 dB D7 deficit.
	loud := BridgeBands{main: mainBand{hz: 2100}, peak: 1, bandPeak: .0001, level: -40}
	quiet := loud
	quiet.peak, quiet.level = .1, -30
	old := s.costBands(0, 1, 0, nil, quiet)
	if old.RemoteLevel != 0 {
		t.Fatal(old)
	}
	s.fixedOpening = true
	a, b := s.costBands(0, 1, 0, nil, loud), s.costBands(0, 1, 0, nil, quiet)
	if math.Abs(a.RemoteLevel-.24) > 1e-12 || a.RemoteLevel != b.RemoteLevel || b.JointCost <= a.JointCost || b.PeakChange != old.PeakChange {
		t.Fatal(a, b)
	}
	if s.costBands(0, 1, 1, nil, loud).RemoteLevel <= a.RemoteLevel {
		t.Fatal("wrong solver reference")
	}
	if s.costBands(0, 0, 0, nil, loud).RemoteLevel != 0 {
		t.Fatal("pp neighbor included")
	}
	loud.bandPeak = .001
	if s.costBands(0, 1, 0, nil, loud).RemoteLevel != 0 {
		t.Fatal("correct D7 power penalized")
	}
	s.receiver = 0
	if s.costBands(0, 1, 0, nil, quiet).RemoteLevel != 0 {
		t.Fatal("direct strike included")
	}
}

func TestFixedOpeningBandMeasurement(t *testing.T) {
	var s jointBridgeStudy
	s.receiver = 1
	s.remoteWeight = 1
	s.targets = make([]bridgeTarget, 1)
	s.targets[0].key.Vel = []int{80}
	s.refs = make([][2]BridgeBands, 1)
	s.opening = make([][2][2]float64, 1)
	y := make([]float64, rate)
	for i := range y {
		phase := 2 * math.Pi * float64(i) / rate
		y[i] = math.Sin(2100*phase) + .01*math.Sin(2375*phase)
	}
	pred := bridgeBands(y, nil)
	s.opening[0][0][0] = pred.peak * 10
	s.refs[0][0].level = pred.level
	l := s.levelProbe(0, 0, 0, pred)
	if math.Abs(l.FixedLevelCost-.12) > 1e-12 || math.Abs(l.TrainingPeakDB+10) > 1e-12 {
		t.Fatal(l)
	}
}

package mx100a

import (
	"math"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestFillKeysInterpolatesGaps(t *testing.T) {
	x := kit.Matrix(keyCount, 2)
	for i := range x {
		x[i][0], x[i][1] = .1*float64(i), 3
	}
	x[40][0], x[41][0], x[60][1] = math.NaN(), math.NaN(), math.NaN()
	y := fillKeys(x)
	if math.Abs(y[40][0]-4) > .01 || math.Abs(y[41][0]-4.1) > .01 || math.Abs(y[60][1]-3) > .01 {
		t.Errorf("filled %v %v %v", y[40][0], y[41][0], y[60][1])
	}
}

func TestSolveDecayFindsTwoRates(t *testing.T) {
	const fast, slow, share = 8., .8, .3
	goal, weight := make([]float64, len(TrackTimes)), kit.Fill(len(TrackTimes), 1)
	for i, at := range TrackTimes {
		// Amplitudes of an equally tuned pair, relative to 350 ms.
		a := (1-share)*math.Exp(-fast*(at-.35)) + share*math.Exp(-slow*(at-.35))
		goal[i] = kit.DB20(a)
	}
	got := solveDecay(440, 0, goal, weight)
	level := func(p [3]float64, at float64) float64 {
		return kit.DB20((1-p[2])*math.Exp(-p[0]*(at-.35)) + p[2]*math.Exp(-p[1]*(at-.35)))
	}
	for i, at := range TrackTimes {
		if d := math.Abs(level(got, at) - level(got, .35) - goal[i]); d > 1.5 {
			t.Errorf("%v: %.2f dB off at %v s", got, d, at)
		}
	}
}

func TestPartialHz(t *testing.T) {
	hz := PartialHz(69, 1200, -30)
	if math.Abs(hz[0]-880) > .01 || math.Abs(hz[1]/hz[0]-2) > 1e-6 {
		t.Errorf("partials %v", hz[:2])
	}
}

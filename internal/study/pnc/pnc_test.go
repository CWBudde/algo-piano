package pnc

import (
	"math"
	"testing"

	"github.com/cwbudde/algo-dsp/measure/music/align"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func near(t *testing.T, name string, got, want, tolerance float64) {
	t.Helper()
	if !(math.Abs(got-want) <= tolerance) {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func strikes(velocity, rms []float64) []*kit.Object {
	var out []*kit.Object
	for i, v := range velocity {
		out = append(out, kit.NewObject("velocity", v, "attack_rms", rms[i]))
	}
	return out
}

func solos() [][]float64 {
	out := kit.Matrix(3, 2*kit.SampleRate)
	for i, f := range []float64{220, 261.63, 329.63} {
		noise := uint32(i + 1)
		for j := range out[i] {
			t := float64(j) / kit.SampleRate
			noise = noise*1664525 + 1013904223
			hiss := float64(noise)/math.MaxUint32 - .5
			out[i][j] = (math.Sin(2*math.Pi*f*t) + .4*math.Sin(2*math.Pi*2.003*f*t) + hiss*math.Exp(-15*t)) * math.Exp(-2*t)
		}
	}
	return out
}

func TestAnalyzeExplainsDelayedSolos(t *testing.T) {
	x := solos()
	lags, gains := []float64{-156.5, 0, 1751.25}, []float64{.63, 1.4, .94}
	chord := make([]float64, len(x[0]))
	for i := range x {
		chord = kit.Added(chord, kit.Scaled(align.Shift(x[i], lags[i]), gains[i]))
	}
	r := analyze(chord, x, trainEnd)
	for i, n := range []string{"1", "2", "3"} {
		near(t, "lag "+n, r.Float("lag_ms_"+n)*48, lags[i], 1e-4)
		near(t, "gain "+n, r.Float("gain_"+n), gains[i], 1e-5)
	}
	if r.Float("fit_test_db") > -110 || r.Float("timing_test_db") >= r.Float("raw_test_db") || r.Float("timing_test_db") < -20 {
		t.Errorf("unexpected scores %s", kit.Encode(r, true))
	}
}

func TestAnalyzeScoresHeldOutChange(t *testing.T) {
	x := solos()
	chord := kit.Added(x...)
	for i := kit.SampleRate / 3; i < len(chord); i++ {
		chord[i] *= .5
	}
	r := analyze(chord, x, trainEnd)
	if r.Float("fit_train_db") > -110 {
		t.Errorf("training error %v dB", r.Float("fit_train_db"))
	}
	near(t, "fit_test_db", r.Float("fit_test_db"), 0, 1e-6)
	// Errors outside a shorter window must not enter its training score.
	chord = kit.Added(x...)
	chord[5000] += 10
	if short := analyze(chord, x, 3840); short.Float("fit_train_db") > -110 {
		t.Errorf("short window error %v dB", short.Float("fit_train_db"))
	}
}

func TestStrikeLevelsKeepExactBalance(t *testing.T) {
	v := []float64{30, 60, 90}
	c := strikeLevels("Disk2", []keyTargets{{"57", strikes(v, []float64{2, 4, 8})}, {"60", strikes(v, []float64{1, 3, 7})}})
	for i, want := range []float64{2, 4. / 3, 8. / 7} {
		at := int(anchors[i]) - 1
		near(t, "balance", c[0][at]/c[1][at], want, 1e-12)
	}
	near(t, "fade", c[0][0]*32, c[0][31], 1e-12)
}

func TestStrikeLevelsSurviveUncertainMiddle(t *testing.T) {
	// A quieter middle strike must not turn a velocity curve backwards.
	v := []float64{55, 61, 83}
	for _, c := range strikeLevels("Schimmel", []keyTargets{
		{"69", strikes(v, []float64{.5, .4, 1})}, {"72", strikes(v, []float64{.3, .5, 1.1})},
	}) {
		if !increasing(c) {
			t.Error("level falls with velocity")
		}
	}
}

func TestHarmonicSharesIgnoreGain(t *testing.T) {
	x := make([]float64, 9600)
	for i := range x {
		w := 2 * math.Pi * 440 * float64(i) / kit.SampleRate
		x[i] = math.Sin(w) + .5*math.Sin(2*w)
	}
	a, b := harmonicShares(x, 69), harmonicShares(kit.Scaled(x, .07), 69)
	for i := range a {
		near(t, "share", a[i], b[i], 1e-12)
	}
	near(t, "first", a[0], .8, .001)
	near(t, "second", a[1], .2, .001)
}

var testKeys = []float64{57, 60, 64, 69, 72, 76}

func TestPoolReproducesPitchTrends(t *testing.T) {
	data := kit.Map(testKeys, func(k float64) []float64 { return kit.Scaled([]float64{-.02, .01, .04}, k-60) })
	for _, local := range []bool{true, false} {
		for i, row := range pool(testKeys, data, local) {
			for j, v := range row {
				near(t, "trend", v, data[i][j], 1e-12)
			}
		}
	}
}

func TestPoolShrinksOutliers(t *testing.T) {
	data := kit.Matrix(6, 36)
	data[1][15] = 4
	shared, local := pool(testKeys, data, false), pool(testKeys, data, true)
	for i := range data {
		for j := range data[i] {
			near(t, "local", local[i][j]-shared[i][j], .8*(data[i][j]-shared[i][j]), 1e-12)
		}
	}
	if shared[1][15] >= .3 || local[1][3] != 0 {
		t.Errorf("shared %v, untouched %v", shared[1][15], local[1][3])
	}
}

func TestPooledLevelsIncrease(t *testing.T) {
	// A steep rise on the highest keys can make extrapolated anchors cross.
	var targets []keyTargets
	for _, k := range testKeys {
		middle := 2.
		if k < 69 {
			middle = 1.001
		}
		targets = append(targets, keyTargets{kit.Text(int(k)), strikes([]float64{30, 60, 90}, []float64{1, middle, 3})})
	}
	for _, local := range []bool{true, false} {
		for _, c := range pooledLevels("Disk2", targets, local) {
			if !increasing(c) {
				t.Error("level falls with velocity")
			}
			near(t, "fade", c[0]*32, c[31], 1e-12)
		}
	}
}

func TestBalanceIsRelative(t *testing.T) {
	a, b := balance([][]float64{{1}, {2}, {4}}), balance([][]float64{{3}, {6}, {12}})
	for i := range a {
		near(t, "balance", a[i], b[i], 1e-12)
	}
	near(t, "top note", a[2], kit.DB20(2), 1e-12)
}

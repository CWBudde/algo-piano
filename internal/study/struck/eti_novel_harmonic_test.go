package struck

import (
	"math"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestETINovelHarmonic(t *testing.T) {
	const key = 28
	f := kit.PitchHz(key)
	modes := []gapMode{{hz: 711.3, rate: 1.75, z: .14i}}
	x := gapRender(modes, 6*sr, false)
	phase := 0.
	for i := range x {
		sec := float64(i) / sr
		hz := f + .28 - .1*sec
		rise := 1 - math.Exp(-sec*100)
		x[i] += rise * math.Exp(-.2*sec) * (math.Sin(phase) + .7*math.Sin(3*phase+.3*sec) + .22*math.Sin(12*phase-.2))
		x[i] += .45 * rise * math.Exp(-75*sec) * math.Sin(2*math.Pi*3810*sec)
		phase += 2 * math.Pi * hz / sr
	}
	pitch := etiHarmonicPitch(x, f)
	for i, hz := range pitch[3 : len(pitch)-3] {
		want := f + .28 - .1*float64(i+3)/20
		if !(math.Abs(hz-want) < .03) {
			t.Fatalf("pitch %d got %g want %g", i, hz, want)
		}
	}
	before := slices.Clone(x)
	out, params, updates := etiNovelHarmonic(x, key, modes)
	if !slices.Equal(x, before) || !kit.Finite(out) {
		t.Fatal("changed input or invalid output")
	}
	errorDB := etiResidualDB(x, kit.Sub(x, out))
	t.Logf("synthetic residual %.2f dB, %d parameters, %d updates", errorDB, params, updates)
	if errorDB > -35 || params <= 4*len(modes)+len(pitch) || updates < 5*len(x) || updates > 62*len(x)+32*7200 {
		t.Fatal("poor harmonic reconstruction or invalid cost")
	}
}

func TestETIHarmonicAttack(t *testing.T) {
	x := make([]float64, sr/4)
	for i := range x {
		sec := float64(i) / sr
		x[i] = math.Exp(-60*sec) * math.Sin(2*math.Pi*3655*sec)
	}
	before := slices.Clone(x)
	params, updates := etiHarmonicAttack(x)
	if params == 0 || params%55 != 0 || updates != params/55*7200 {
		t.Fatalf("unexpected attack cost %d %d", params, updates)
	}
	if !slices.Equal(x[7200:], before[7200:]) || !(kit.Energy(x) < .01*kit.Energy(before)) {
		t.Fatal("poor transient fit or changed tail")
	}
}

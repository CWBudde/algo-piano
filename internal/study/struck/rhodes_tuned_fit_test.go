package struck

import (
	"math"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestTunedFitControl(t *testing.T) {
	base := registerDecode(make([]float64, registerDim), pilotParameters(make([]float64, 11)))
	p := tunedDecode(base, make([]float64, tunedDim))
	if p.registerParams != base || p.Exponent != 1.6 || p.DecaySlope != .75 || p.Focus != 0 || p.PoleWidth != 0 {
		t.Fatal(p)
	}
	for _, k := range []int{28, 33, 60, 90, 100} {
		v, m, q, pos := p.voice(k, 12)
		local, a := base.tuneFrame(k)
		s := solveSpring(func(x float64) float64 {
			a.SpringPosition = x
			test, _, _ := pilotVoiceFrom(k, local, 12, a)
			return 1200 * math.Log2(test.baseHz/kit.PitchHz(k))
		})
		if s.position != pos || math.Abs(rawCents(pilotScore{Key: k, RawHz: v.baseHz})-s.cents) > 1e-8 {
			t.Fatal(k, s, pos)
		}
		y, _ := v.renderMount(m, 21, decayLength, q, nil)
		z := panelAnalyzer(decayStarts...)(y)
		ref := pilotAnalyzer()(y[:pilotLength])
		if len(z.Tail) != 228 || pilotMetric(ref, z).Error != 0 || decayMetric(z, z).Late != 0 {
			t.Fatal(k)
		}
		for i := range y {
			y[i] *= 2
		}
		scaled := panelAnalyzer(decayStarts...)(y)
		c := decayMetric(z, scaled)
		if c.Error > 1e-9 || c.Late > 1e-9 {
			t.Fatal(k, c)
		}
		scaled.Tail[114] += 1
		c = decayMetric(z, scaled)
		if c.Error > 1e-9 || c.Late <= 0 {
			t.Fatal(k, c)
		}
	}
}

func TestTunedFitLimits(t *testing.T) {
	base := registerDecode(make([]float64, registerDim), pilotParameters(make([]float64, 11)))
	for _, bound := range []float64{-1, 1} {
		var x [tunedDim]float64
		for i := range x {
			x[i] = bound
		}
		p := tunedDecode(base, x[:])
		if p.SpringGrams != base.SpringGrams {
			t.Fatal(p)
		}
		for i := 1; i < len(p.Hardness); i++ {
			if p.Hardness[i] < p.Hardness[i-1] {
				t.Fatal(p)
			}
		}
		for _, k := range []int{29, 46, 81, 100} {
			v, m, q, pos := p.voice(k, 12)
			y, _ := v.renderMount(m, 42, opening, q, nil)
			if pos < springMin || pos > springMax || kit.Peak(y) == 0 || !kit.Finite(y) {
				t.Fatal(k, pos)
			}
		}
	}
}

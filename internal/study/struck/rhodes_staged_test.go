package struck

import (
	"math"
	"testing"
)

func TestStagedExcerpt(t *testing.T) {
	x := make([]float64, decayLength)
	for i := range x {
		x[i] = .6*math.Sin(float64(i)*.07) + .2*math.Cos(float64(i)*.187)
	}
	p := stagedField{.85, .7, .2}
	for _, flux := range []orbitFlux{orbitField.flux, surfaceField()} {
		full := make([]float64, len(x))
		p.read(48, full, x, flux)
		m := stageExcerpt(x)
		y := make([]float64, len(m))
		p.read(48, y, m, flux)
		starts := make([]int, len(decayStarts))
		for i := range starts {
			starts[i] = stageHead + 4098*i + 2
		}
		c := decayMetric(panelAnalyzer(decayStarts...)(full), panelAnalyzer(starts...)(y))
		if c.Error > 1e-10 || c.Late > 1e-10 {
			t.Fatal(c)
		}
	}
}

func TestStageMechanicsHoldout(t *testing.T) {
	trueLoss := stagedLoss{.2, .7, .3}
	keys := make([]stagedVoice, 73)
	for i := range keys {
		k := i + 28
		strain := .001 * float64(i%4)
		keys[i].q.strain = []float64{strain}
		a, b := trueLoss.rates(k, strain)
		keys[i].ref = map[int]float64{6: a + b, 11: a + b, 16: a + b}
	}
	initial := stagedLoss{.16, .5, .5}
	fit := stageMechanics(keys, initial)
	for i := range keys {
		if rhodesPanelHold(i + 28) {
			keys[i].ref = map[int]float64{6: 1e6, 11: 1e6, 16: 1e6}
		}
	}
	if fit != stageMechanics(keys, initial) || math.Abs(fit.MountLoss-.3) > .02 || math.Abs(fit.Slope-.7) > .02 {
		t.Fatal(fit)
	}
}

func TestStageLossScales(t *testing.T) {
	keys := make([]stageContrast, 73)
	for i := range keys {
		c := &keys[i]
		c.intrinsic, c.support = 2, 4
		y := 3.
		if rhodesPanelHold(i+28) || i+28 < 64 {
			y = 1e5
		}
		c.measured = [2][]float64{{2, 2}, {y, y}}
		c.inverse = [2][]float64{{1, 1}, {1, 1}}
	}
	if got := stageLossScales(keys); got != [3]float64{1, .5, .25} {
		t.Fatal(got)
	}
}

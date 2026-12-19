package struck

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestETISpectral(t *testing.T) {
	const hz = 110.
	const decay = -6.
	const stretch = 30.
	tone := func(f, s float64) float64 { return math.Sin(2 * math.Pi * f * s) }
	x := make([]float64, 6*sr)
	for i := range x {
		s := float64(i) / sr
		x[i] = math.Pow(10, decay*s/20) * (tone(hz, s) + .5*tone(2*hz*math.Exp2(stretch/1200), s))
	}
	ref := etiSpectral(45, x, nil)
	if math.Abs(ref.Hz-hz) > .01 || len(ref.Partials) != 12 || len(ref.Segments) != 4 || len(ref.BandHz) != 29 || ref.BandHz[0] < 20 || ref.BandHz[28] > 12000 {
		t.Fatalf("unexpected pitch %.3f, bands %v or dimensions", ref.Hz, ref.BandHz)
	}
	h1, h2, h3 := ref.Partials[0], ref.Partials[1], ref.Partials[2]
	if len(h1.LevelsDB) != 55 || math.Abs(h1.LevelsDB[0]-h2.LevelsDB[0]-20*math.Log10(2)) > .01 {
		t.Fatalf("wrong partial levels %v %v", h1.LevelsDB, h2.LevelsDB)
	}
	for i, cents := range h2.Cents {
		if cents == nil || math.Abs(*cents-stretch) > .2 {
			t.Fatalf("H2 detuning at %d: %v (%s)", i, cents, h2.Flags[i])
		}
	}
	if h2.EarlySlope == nil || h2.LateSlope == nil || math.Abs(*h2.EarlySlope-decay) > .01 || math.Abs(*h2.LateSlope-decay) > .01 || h2.Modulation == nil || *h2.Modulation > .01 {
		t.Fatal("wrong partial slope or modulation")
	}
	if h3.Cents[0] != nil || h3.Flags[0] != "weak" || h3.EarlySlope != nil || h3.LateSlope != nil || h3.Modulation != nil {
		t.Fatal("estimated a missing harmonic")
	}
	matched := etiSpectral(45, kit.Scaled(x, .125), &ref)
	for _, s := range matched.Segments {
		if s.BandMAE == nil || *s.BandMAE > 1e-8 || s.ValidBands == 0 || s.ValidBands >= len(s.BandsDB) || math.Abs(s.FundamentalRatioDB-20*math.Log10(2)) > .02 {
			t.Fatalf("level matching or band integration failed: %+v", s)
		}
	}
	if _, err := json.Marshal(matched); err != nil {
		t.Fatal(err)
	}
}

func TestETISpectralBeating(t *testing.T) {
	x := make([]float64, 6*sr)
	for i := range x {
		s := float64(i) / sr
		for _, hz := range []float64{110, 219.5, 220.5, 325, 335} {
			x[i] += math.Cos(2 * math.Pi * hz * s)
		}
	}
	tracks := etiTracks(x, 110)
	if mod := tracks[1].Modulation; mod == nil || *mod < 2 {
		t.Fatal("missed beating in H2")
	}
	if tracks[2].Cents[0] != nil || tracks[2].Flags[0] != "split" {
		t.Fatal("ambiguous H3 peak not flagged")
	}
}

func TestETISpectralBands(t *testing.T) {
	x := make([]float64, 6*sr)
	for i := 0; i < sr; i++ {
		x[i] = math.Sin(2 * math.Pi * 110 * float64(i) / sr)
	}
	var ref, pred etiSpectrum
	etiSegments(x, 110, nil, &ref)
	for i := 0; i < sr/10; i++ {
		x[i] += .01 * math.Sin(2*math.Pi*2000*float64(i)/sr)
	}
	etiSegments(x, 110, &ref, &pred)
	if a := pred.Segments[0].BandMAE; a == nil || *a < 1 {
		t.Fatal("missing excess attack energy")
	}
	if s := pred.Segments[1]; s.BandMAE == nil || *s.BandMAE != 0 {
		t.Fatal("leaked attack across segment boundary")
	}
	if s := pred.Segments[3]; s.BandMAE != nil || s.ValidBands != 0 {
		t.Fatal("scored silent bands")
	}
}

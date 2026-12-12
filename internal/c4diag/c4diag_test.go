package c4diag

import (
	"math"
	"reflect"
	"testing"

	"github.com/cwbudde/algo-piano/analysis"
)

func TestTraceReconstructsGate(t *testing.T) {
	// Deliberate unequal gain, leading silence and a tone on either side
	// of the recording cutoff exercise the gate's actual alignment.
	ref := make([]float64, 4*Rate)
	cand := make([]float64, len(ref)+31)
	for i := range ref {
		x := 2 * math.Pi * float64(i) / Rate
		env := math.Exp(-float64(i) / Rate)
		ref[i] = env * (math.Cos(262*x) + 0.01*math.Sin(21100*x))
		cand[i+31] = env * (5*math.Cos(262*x) + 0.08*math.Sin(23000*x))
	}
	opt := analysis.Options{MIDINote: 60}
	want := analysis.CompareWithOptions(ref, cand, Rate, opt).Sanitized()
	got, trace := analysis.CompareWithSpectralTrace(ref, cand, Rate, opt)
	if !reflect.DeepEqual(got.Sanitized(), want) || trace.CandidateStart != 31 {
		t.Fatalf("trace changed gate or candidate start: %d", trace.CandidateStart)
	}
	r := Summarize(trace)
	if len(r.Windows) != 8 || r.Windows[0].Phase != "attack" || r.Windows[1].Phase != "sustain" || r.Windows[7].Phase != "post-release" {
		t.Fatal("expected attack, sustain and post-release windows")
	}
	var sq, weights float64
	for _, w := range r.Windows {
		if len(w.Partials) == 0 || math.Abs(w.Partials[0].CandidateHz-262) > 2 {
			t.Fatal("missing C4 partial")
		}
		bins := 0
		weights += w.Weight
		for _, c := range w.Cells {
			sq += c.Contribution * c.Contribution
			bins += c.Bins
		}
		if bins != 2047 || w.Cells[6].Bins != 166 {
			t.Fatalf("incorrect bin counts %d %d", bins, w.Cells[6].Bins)
		}
	}
	if math.Abs(weights-1) > 1e-12 || math.Abs(math.Sqrt(sq)-want.SpectralRMSEDB) > 1e-9 || math.Abs(math.Hypot(r.Above, r.Below)-want.SpectralRMSEDB) > 1e-9 {
		t.Fatalf("sum of squares=%g, expected RMSE=%g", sq, want.SpectralRMSEDB)
	}
}

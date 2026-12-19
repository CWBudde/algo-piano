package prior

import (
	"encoding/json"
	"errors"
	"io"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/analysis"
	"github.com/cwbudde/algo-piano/internal/fitcommon"
	"github.com/cwbudde/algo-piano/piano"
	"github.com/cwbudde/algo-piano/preset"
)

func TestReducedFitAndRoundTrip(t *testing.T) {
	rows := []recording{{Note: 48}, {Note: 60}, {Note: 72}}
	sq := func(v float32) float64 { return float64(v * v) }
	prior, dims, err := fit(rows, func(p *piano.ModalPrior) float64 {
		return sq(p.Middle.GainExponent-.5) + sq(p.Middle.Loss+.25) + sq(p.Residual[48]+.125) + sq(p.Residual[60]-.125)
	})
	if err != nil {
		t.Fatal(err)
	}
	if dims != 7 || prior.Middle.GainExponent != .5 || prior.Middle.Loss != -.25 || prior.Residual[48] != -.125 || prior.Residual[60] != .125 {
		t.Fatalf("dims %d, prior %+v", dims, prior)
	}
	p := piano.NewDefaultParams()
	p.StringModel = piano.StringModelModal
	p.ModalPrior = prior
	path := filepath.Join(t.TempDir(), "prior.json")
	if err := preset.WriteJSON(path, p); err != nil {
		t.Fatal(err)
	}
	got, err := preset.LoadJSON(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(prior, got.ModalPrior) {
		t.Fatal("lost prior on preset round trip")
	}
	prior.Residual[60] = .26
	if err := preset.ApplyFile(got, &preset.File{ModalPrior: prior}); err == nil {
		t.Fatal("invalid offset accepted")
	}
}

func TestRecordingScoreAndIsolation(t *testing.T) {
	const name = "../../reference/c4.wav"
	if _, err := os.Stat(name); os.IsNotExist(err) {
		t.Skip("local C4 recording unavailable")
	}
	x, sr, err := fitcommon.ReadWAVMono(name)
	if err != nil {
		t.Fatal(err)
	}
	x, err = fitcommon.ResampleIfNeeded(x, sr, rate)
	if err != nil {
		t.Fatal(err)
	}
	p := piano.NewDefaultParams()
	p.StringModel = piano.StringModelModal
	p.MinNote, p.MaxNote = 60, 60
	w, err := analysis.WeightsForProfile(analysis.ProfileBalancedV2)
	if err != nil {
		t.Fatal(err)
	}
	r := recording{Note: 60, Velocity: 118, Release: .25}
	x = x[:rate/2]
	a := score(p, r, x, w)
	p.ModalPrior = &piano.ModalPrior{Middle: piano.ModalRegister{Loss: .5, GainExponent: -.5}}
	b := score(p, r, x, w)
	if a == b || math.IsNaN(a+b) || math.IsInf(a+b, 0) {
		t.Fatalf("recording objective failed to respond: %g %g", a, b)
	}
	path, err := filepath.Abs(name)
	if err != nil {
		t.Fatal(err)
	}
	r.Train, r.Validation = path, path
	manifest := filepath.Join(t.TempDir(), "recordings.json")
	data, err := json.Marshal([]recording{r})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifest, data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := load(manifest, p); err == nil || !strings.Contains(err.Error(), "reused recording") {
		t.Fatalf("recording reuse: %v", err)
	}
}

func TestValidationRegressionBlocksWrite(t *testing.T) {
	rows := []recording{
		{Note: 60, train: []float64{.5}, validation: []float64{.5}},
		{Note: 62, train: []float64{.5}, validation: []float64{0}},
	}
	base := piano.NewDefaultParams()
	base.StringModel = piano.StringModelModal
	path := filepath.Join(t.TempDir(), "out.json")
	objective := func(p *piano.Params, r recording, x []float64) float64 {
		var offset float32
		if p.ModalPrior != nil {
			offset = p.ModalPrior.Middle.Loss
		}
		return math.Abs(float64(offset) - x[0])
	}
	if err := fitAndValidate(rows, base, path, io.Discard, objective); err == nil {
		t.Fatal("accepted a regression on one note")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("wrote rejected preset")
	}
	rows[1].validation[0] = .5
	if err := fitAndValidate(rows, base, path, io.Discard, objective); err != nil {
		t.Fatal(err)
	}
	loaded, err := preset.LoadJSON(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.ModalPrior == nil || loaded.ModalPrior.Middle.Loss != .5 || base.ModalPrior != nil {
		t.Fatal("wrong validated preset or mutated baseline")
	}
}

type failingReport struct {
	writesBeforeFailure int
	err                 error
}

func (w *failingReport) Write(p []byte) (int, error) {
	if w.writesBeforeFailure == 0 {
		return 0, w.err
	}
	w.writesBeforeFailure--
	return len(p), nil
}

func TestReportFailureBlocksWrite(t *testing.T) {
	rows := []recording{{Note: 60}, {Note: 62}}
	base := piano.NewDefaultParams()
	base.StringModel = piano.StringModelModal
	failure := errors.New("report output closed")
	evaluate := func(*piano.Params, recording, []float64) float64 { return 1 }

	for _, successfulWrites := range []int{0, 1} {
		path := filepath.Join(t.TempDir(), "out.json")
		w := &failingReport{writesBeforeFailure: successfulWrites, err: failure}
		if err := fitAndValidate(rows, base, path, w, evaluate); !errors.Is(err, failure) {
			t.Fatalf("after %d writes: got %v, want %v", successfulWrites, err, failure)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("preset should not exist after report failure; stat returned %v", err)
		}
	}
}

func TestHeldRecordingKeepsKeyDown(t *testing.T) {
	p := piano.NewDefaultParams()
	p.StringModel = piano.StringModelModal
	p.MinNote, p.MaxNote = 60, 60
	r := recording{Note: 60, Velocity: 108, HoldOnly: true}
	// Compare with the exact same render that schedules release beyond
	// the window. An accidental release at frame zero changes the score.
	ref := make([]float64, rate/3)
	for i := range ref {
		ref[i] = math.Sin(2 * math.Pi * 261.63 * float64(i) / rate)
	}
	w := analysis.DefaultWeights()
	held := score(p, r, ref, w)
	r.HoldOnly = false
	r.Release = .5
	if got := score(p, r, ref, w); got != held {
		t.Fatalf("held score %g, release after recording %g", held, got)
	}
	r.Release = .05
	if got := score(p, r, ref, w); got == held {
		t.Fatal("release within the recording had no effect")
	}
}

func TestValidationVelocityDoesNotEnterSearch(t *testing.T) {
	rows := []recording{
		{Note: 60, Velocity: 108, ValidationVelocity: 118, train: []float64{108}, validation: []float64{118}},
		{Note: 64, Velocity: 108, train: []float64{108}, validation: []float64{108}},
	}
	base := piano.NewDefaultParams()
	base.StringModel = piano.StringModelModal
	objective := func(_ *piano.Params, r recording, x []float64) float64 {
		if r.Velocity != int(x[0]) {
			t.Errorf("wrong velocity for MIDI %d: %d want %g", r.Note, r.Velocity, x[0])
		}
		return 0
	}
	if err := fitAndValidate(rows, base, filepath.Join(t.TempDir(), "out.json"), io.Discard, objective); err != nil {
		t.Fatal(err)
	}
}

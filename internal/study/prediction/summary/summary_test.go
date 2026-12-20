package summary

import (
	"bytes"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/summary/audio"
)

func TestArchivedSummaries(t *testing.T) {
	for _, tc := range []struct {
		name, want string
		inputs     []string
	}{
		{"beat-profile-summary", "beat-profile-summary.csv", words("beat-profile.csv beat-profile.log.txt")},
		{"beat-profile-summary", "beat-envelope-summary.csv", words("beat-envelope.csv beat-envelope.log.txt")},
		{"shared-poles-summary", "shared-poles.csv", words("shared-poles-frames.csv")},
	} {
		t.Run(tc.want, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "out.csv")
			file, err := os.Create(path)
			if err != nil {
				t.Fatal(err)
			}
			prev := os.Stdout
			os.Stdout = file
			defer func() { os.Stdout = prev }()
			if err := kit.Run(func() { Steps[tc.name](kit.Map(tc.inputs, archive)) }); err != nil {
				t.Fatal(err)
			}
			if err := file.Close(); err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			want, err := os.ReadFile(archive(tc.want))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, want) {
				t.Errorf("%s differs from %s", tc.name, tc.want)
			}
		})
	}
}

func TestContactTrials(t *testing.T) {
	rows := archived("contact-mechanisms")
	d := checkTrials(rows, true)
	if len(d) != 1746 {
		t.Fatalf("got %d trials", len(d))
	}
	if err := kit.Run(func() { checkTrials(rows[1:], true) }); err == nil {
		t.Fatal("missing trial accepted")
	}
	rows[0].Set("Impulse", 0)
	if err := kit.Run(func() { checkTrials(rows, true) }); err == nil {
		t.Fatal("nonpositive impulse accepted")
	}
}

func TestContactSpectra(t *testing.T) {
	// A uniform gain error changes the spectral score but leaves normalized
	// beat and band trajectories invariant.
	src, pred := kit.Matrix(22, 1024), kit.Matrix(22, 1024)
	for i := range src {
		src[i][10], src[i][200] = 3, 4
		pred[i][10], pred[i][200] = 1.5, 2
	}
	p := kit.NewObject("Key", 98, "Hz", 2343.75)
	reducePrediction(p, [2]spectra{src, src}, pred, true)
	for k, want := range map[string]float64{"attack": .5, "sustain": .5, "score": .5, "pooled": .5, "srcLow": .36, "predH1": .64, "h1Residual": .64, "lowResidual": .36, "beatError": 0, "bandError": 0, "lowError": .5, "srcPeakLow": 117.1875} {
		if got := p.Float(k); math.Abs(got-want) > 1e-12 || math.IsNaN(got) {
			t.Errorf("%s = %v, want %v", k, got, want)
		}
	}
}

func TestDecayTrend(t *testing.T) {
	levels := make([]float64, 22)
	for i := range levels {
		levels[i] = kit.FromDB(-12 * float64(i) * 2048 / rate)
	}
	slope, err := detrend(levels)
	if math.Abs(slope+12) > 1e-12 || kit.Peak(err) > 1e-12 {
		t.Fatalf("slope %g residual %v", slope, err)
	}
	if got := dipMatches([]int{1, 3}, []int{2}); got != 1 {
		t.Errorf("one minimum matched %d times", got)
	}
}

func TestTrebleStart(t *testing.T) {
	x := make([]float64, 96000)
	x[96] = 1
	for i := 96 * 10; i < 96*13; i++ {
		x[i] = 1
	}
	if got := audio.TrebleStart([2][]float64{x, x}); got != 96*6 {
		t.Errorf("start %d", got)
	}
}

func TestEnergyClosure(t *testing.T) {
	tables := readEnergy(archive("restrike-energy.csv"), false, nil)
	for _, fs := range rates {
		b := tables[fs]
		if len(b.ids) != 5184 || b.residual >= eps {
			t.Fatalf("%d: %d rows, residual %g", fs, len(b.ids), b.residual)
		}
	}
}

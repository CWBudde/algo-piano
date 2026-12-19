package struck

import (
	"archive/zip"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// ETI_D_INTERPOLATION identifies the private ETI root containing the original
// archive, diagnosis/direct and morph/<key>/scores.csv. Requires ffmpeg and
// ncw-convert on PATH. The test only logs numbers and retains no audio.
func TestETIDInterpolation(t *testing.T) {
	root := os.Getenv("ETI_D_INTERPOLATION")
	if root == "" {
		t.Skip("set ETI_D_INTERPOLATION to the private study directory")
	}
	z, err := zip.OpenReader(filepath.Join(root, "ETI Roads MKII 1.0.zip"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := z.Close(); err != nil {
			t.Error(err)
		}
	}()
	ix := etiCatalog(&z.Reader)
	scratch := t.TempDir()
	const n = 6 * sr
	var baseline, transfer []etiDTransferScores
	for _, k := range etiDiagnosisKeys {
		j := etiFullJob(k)
		read := func(r int) []float64 {
			x := ix[k][r-1].decode(scratch, sr)
			if len(x) < n {
				t.Fatalf("short recording %d/%d", k, r)
			}
			return x[:n]
		}
		anchor := func(r int) ([]gapMode, []float64) {
			if !slices.Contains(j.ranks, r) {
				t.Fatalf("not an anchor %d/%d", k, r)
			}
			raw := read(r)
			modes := etiMorphAnchor(filepath.Join(root, "diagnosis", "direct"), k, r, raw)
			x := kit.Scaled(raw, 1/kit.RMS(raw[:opening]))
			a := gapRender(modes, n, false)
			c, _, _ := etiDynamicTrack(x, a, modes)
			d, _, _ := etiDynamicAttack(x, c, modes)
			if !slices.Equal(c[:opening], a[:opening]) || !slices.Equal(d[768:], c[768:]) {
				t.Fatal("overlapping correction windows")
			}
			return modes, kit.Sub(d, a)
		}
		saved := kit.ReadCSV(filepath.Join(root, "morph", fmt.Sprint(k), "scores.csv"))
		for _, rank := range etiCapacityRanks {
			i, trained := slices.BinarySearch(j.ranks, rank)
			if trained || i == 0 || i == len(j.ranks) {
				t.Fatalf("not a bracketed holdout %d/%d", k, rank)
			}
			l, h := j.ranks[i-1], j.ranks[i]
			lo, dl := anchor(l)
			hi, dh := anchor(h)
			v := float64(rank-l) / float64(h-l)
			base := etiMorphRender(etiMorphPair(lo, hi, n), v, n)
			// Each correction is the extra signal over that anchor's projected
			// basis. Interpolate these signed signals on the existing onset clock.
			d := slices.Clone(base)
			for s := range d {
				d[s] += (1-v)*dl[s] + v*dh[s]
			}

			// Only now use the withheld take. Confirm that the baseline matches
			// the original morph experiment on exactly this recording.
			raw := read(rank)
			x := kit.Scaled(raw, 1/kit.RMS(raw[:opening]))
			ref := gapMeasure(raw)
			aErr, dErr := ref.compare(gapMeasure(base)), ref.compare(gapMeasure(d))
			idx := slices.IndexFunc(saved, func(row *kit.Object) bool { return row.Int("key") == k && row.Int("rank") == rank })
			if idx < 0 || saved[idx].Text("filename") != filepath.Base(ix[k][rank-1].file.Name) ||
				math.Abs(aErr.spectral-saved[idx].Float("spectral_pct")) > 1e-6 ||
				math.Abs(aErr.attack-saved[idx].Float("attack_pct")) > 1e-6 ||
				math.Abs(aErr.envelope-saved[idx].Float("envelope_db")) > 1e-6 {
				t.Fatalf("morph baseline mismatch for %d/%d", k, rank)
			}
			aScore, dScore := etiDTransferMeasure(x, base, aErr), etiDTransferMeasure(x, d, dErr)
			baseline, transfer = append(baseline, aScore), append(transfer, dScore)
			t.Logf("MIDI %d rank %d (%d..%d) morph %.5f transfer %.5f", k, rank, l, h, aScore, dScore)
		}
	}
	if len(baseline) != 9 {
		t.Fatalf("expected nine held strikes, got %d", len(baseline))
	}
	for i, name := range etiDTransferMetrics {
		var a, d, delta []float64
		wins := 0
		for j, b := range baseline {
			y := transfer[j][i]
			a = append(a, b[i])
			d = append(d, y)
			delta = append(delta, y-b[i])
			if y < b[i] {
				wins++
			}
		}
		t.Logf("%s median morph %.6f transfer %.6f paired delta %+.6f wins %d/%d", name, kit.Median(a), kit.Median(d), kit.Median(delta), wins, len(a))
	}
}

var etiDTransferMetrics = [...]string{"spectrum_pct", "attack_pct", "envelope_db", "first5_db", "first10_db", "first16_db", "first20_db", "first50_db", "sustain_db", "mid_db", "residual_db", "sustain_spectrum_pct"}

type etiDTransferScores [len(etiDTransferMetrics)]float64

func etiDTransferMeasure(x, y []float64, e gapErrors) etiDTransferScores {
	residual := kit.Sub(x, y)
	v := etiDTransferScores{e.spectral, e.attack, e.envelope}
	for i, ms := range []int{5, 10, 16, 20, 50} {
		end := sr * ms / 1000
		v[i+3] = etiResidualDB(x[:end], residual[:end])
	}
	v[8] = etiResidualDB(x[opening:], residual[opening:])
	v[9] = kit.DB10(max(1e-24, etiDynamicBands(residual)[0]) / max(1e-24, etiDynamicBands(x)[0]))
	v[10] = etiResidualDB(x, residual)
	// No second opening normalization. Keep the two disjoint corrections
	// separate when measuring magnitude changes in the sustain.
	v[11] = gapRelative(gapSpectrum(x[opening:], 4096), gapSpectrum(y[opening:], 4096))
	kit.Assert(kit.Finite(v[:]), "invalid velocity transfer score")
	return v
}

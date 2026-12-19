package struck

import (
	"archive/zip"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// ETI_ROADS_DIR points to the private ZIP and full-fits directory.
// Test fitting on additional keys. Both rows reconstruct the same training
// anchor. D adds target-derived tracks and attack gains to its shared poles.
// This does not measure held-out prediction or independent 1152-pole fits.
func TestETIDRegisters(t *testing.T) {
	dir := os.Getenv("ETI_ROADS_DIR")
	if dir == "" {
		t.Skip("set ETI_ROADS_DIR to run the private register study")
	}
	z, err := zip.OpenReader(filepath.Join(dir, "ETI Roads MKII 1.0.zip"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := z.Close(); err != nil {
			t.Error(err)
		}
	}()
	ix := etiCatalog(&z.Reader)
	fits := filepath.Join(dir, "full-fits")
	train := gapRows(filepath.Join(fits, "training.csv"), "key,file,ranks,sources")
	if len(train) != 73 {
		t.Fatalf("expected 73 training rows, got %d", len(train))
	}
	tmp := t.TempDir()
	const n = 6 * sr
	type measures [6]float64
	type pair [2]measures
	labels := [...]string{"first5_dB", "first50_dB", "sustain_dB", "whole_dB", "spectrum_pct", "attack_pct"}
	summarize := func(name string, rows []pair) {
		for i, label := range labels {
			var base, d, diff []float64
			wins := 0
			for _, p := range rows {
				base = append(base, p[0][i])
				d = append(d, p[1][i])
				diff = append(diff, p[0][i]-p[1][i])
				if p[1][i] < p[0][i] {
					wins++
				}
			}
			t.Logf("%s %s base %.4f D %.4f median paired gain %.4f wins %d/%d", name, label, kit.Median(base), kit.Median(d), kit.Median(diff), wins, len(rows))
		}
	}
	var all []pair
	for _, reg := range []struct {
		name string
		keys []int
	}{
		{"lower", []int{33, 36, 40, 43}},
		{"middle", []int{48, 55, 60, 67}},
		{"upper", []int{72, 79, 84, 96}},
	} {
		var rows []pair
		for _, k := range reg.keys {
			j := etiFullJob(k)
			row := train[k-28]
			names, ranks := strings.Fields(row[3]), strings.Fields(row[2])
			if row[0] != strconv.Itoa(k) || row[1] != filepath.Base(j.path(fits)) || len(names) != len(j.ranks) || len(ranks) != len(j.ranks) {
				t.Fatalf("invalid training manifest for %d", k)
			}
			for _, r := range []int{6, 21, 42} {
				idx := slices.Index(j.ranks, r)
				take := ix[k][r-1]
				if idx < 0 || ranks[idx] != strconv.Itoa(r) || names[idx] != filepath.Base(take.file.Name) {
					t.Fatalf("wrong anchor %d/%d", k, r)
				}
				raw := take.decode(tmp, sr)
				if len(raw) < n {
					t.Fatalf("short strike %d/%d", k, r)
				}
				x := kit.Scaled(raw[:n], 1/kit.RMS(raw[:opening]))
				modes := loadGapRoot(k, kit.PitchHz(k), idx, j.path(fits)).modes
				if len(modes) != 144 {
					t.Fatalf("expected 144 poles for %d/%d", k, r)
				}
				base := gapRender(modes, n, false)
				track, _, _ := etiDynamicTrack(x, base, modes)
				d, _, _ := etiDynamicAttack(x, track, modes)
				ref := gapMeasure(x)
				measure := func(y []float64) measures {
					if len(y) != n || !kit.Finite(y) {
						t.Fatalf("invalid render %d/%d", k, r)
					}
					residual := kit.Sub(x, y)
					db := func(start, end int) float64 { return etiResidualDB(x[start:end], residual[start:end]) }
					e := ref.compare(gapMeasure(y))
					v := measures{db(0, sr/200), db(0, sr/20), db(opening, n), db(0, n), e.spectral, e.attack}
					if !kit.Finite(v[:]) {
						t.Fatalf("nonfinite metrics %d/%d", k, r)
					}
					return v
				}
				p := pair{measure(base), measure(d)}
				t.Logf("%s %d/%d base %.4f D %.4f", reg.name, k, r, p[0], p[1])
				rows = append(rows, p)
			}
		}
		summarize(reg.name, rows)
		all = append(all, rows...)
	}
	summarize("all", all)
}

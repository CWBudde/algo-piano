package struck

import (
	"archive/zip"
	"fmt"
	"math"
	"math/cmplx"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Interpolate excitation magnitude and shortest-arc phase by dynamic rank.
// One-layer jobs are direct reconstructions of the target, never predictors.
func etiVelocity(j etiJob, dir string, rank, n int) []float64 {
	i := 0
	for i+1 < len(j.ranks) && j.ranks[i+1] < rank {
		i++
	}
	lo := loadGapRoot(j.key, kit.PitchHz(j.key), i, j.path(dir))
	if len(j.ranks) > 1 {
		hi := loadGapRoot(j.key, lo.hz, i+1, j.path(dir))
		t := float64(rank-j.ranks[i]) / float64(j.ranks[i+1]-j.ranks[i])
		lo.modes = etiBlend(lo.modes, hi.modes, t, true)
	}
	return gapRender(lo.modes, n, false)
}

func etiScore(args []string) {
	kit.Args(args, 3, 3, "eti-score ZIP FITDIR NEWDIR")
	z := kit.Must(zip.OpenReader(args[0]))
	defer func() { kit.Check(z.Close()) }()
	ix := etiCatalog(&z.Reader)
	fits := args[1]
	root := workspace(args[2])
	kit.Check(os.Mkdir(root, 0700))
	rows := [][]string{strings.Fields("study key rank method seconds spectral_pct attack_pct envelope_db ref40_s pred40_s abs40_s")}
	record := func(group string, k, r int, method string, x, y []float64) {
		ref, pred := gapMeasure(x), gapMeasure(y)
		e := ref.compare(pred)
		rows = append(rows, strings.Fields(fmt.Sprintf("%s %d %d %s %.6f %.6f %.6f %.6f %.1f %.1f %.1f", group, k, r, method, float64(len(x))/sr, e.spectral, e.attack, e.envelope, ref.duration, pred.duration, math.Abs(ref.duration-pred.duration))))
	}
	for _, r := range etiRanks {
		endpoint := func(k int) gapRoot {
			x := ix[k][r-1].decode(root, sr)
			return loadGapRoot(k, gapPitch(x, k), 0, etiJob{k, []int{r}, true}.path(fits))
		}
		lo, hi := endpoint(64), endpoint(86)
		for k := 65; k <= 85; k++ {
			x := ix[k][r-1].decode(root, sr)
			x = x[:min(len(x), 5*sr)]
			pred := gapPredictions(lo, hi, k, len(x))
			for _, method := range []string{"original", "damped", "adaptive"} {
				record("gap", k, r, method, x, pred[method])
			}
		}
		fmt.Println("scored gap rank", r)
	}
	for _, k := range etiKeys {
		for _, r := range etiHold {
			x := ix[k][r-1].decode(root, sr)
			x = x[:min(len(x), 2*sr)]
			for _, ranks := range etiTrain {
				record("velocity", k, r, fmt.Sprintf("layers%d", len(ranks)), x, etiVelocity(etiJob{k, ranks, false}, fits, r, len(x)))
			}
			record("velocity", k, r, "direct", x, etiVelocity(etiJob{k, []int{r}, false}, fits, r, len(x)))
		}
	}
	writeGapCSV(filepath.Join(root, "scores.csv"), rows)
}

func etiBlend(lo, hi []gapMode, t float64, polar bool) []gapMode {
	out := slices.Clone(lo)
	for i := range out {
		a, b := lo[i].z, hi[i].z
		if polar {
			out[i].z = cmplx.Rect((1-t)*cmplx.Abs(a)+t*cmplx.Abs(b), cmplx.Phase(a)+t*cmplx.Phase(b*cmplx.Conj(a)))
		} else {
			out[i].z = complex(1-t, 0)*a + complex(t, 0)*b
		}
	}
	return out
}

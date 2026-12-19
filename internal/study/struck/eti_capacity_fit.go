package struck

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/cwbudde/algo-piano/internal/lab/fit/modal"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

var etiCapacityRanks = []int{8, 23, 41}
var etiCounts = []int{144, 288, 576, 1152}

func etiCapacityFit(args []string) {
	kit.Args(args, 3, 3, "eti-capacity-fit ZIP DIRECTDIR NEWDIR")
	z := kit.Must(zip.OpenReader(args[0]))
	defer func() { kit.Check(z.Close()) }()
	ix := etiCatalog(&z.Reader)
	root := workspace(args[2])
	kit.Check(os.Mkdir(root, 0700))
	kit.Parallel(len(etiCapacityRanks)*len(etiDiagnosisKeys), min(5, runtime.GOMAXPROCS(0)), func(i int) {
		k, r := etiDiagnosisKeys[i%len(etiDiagnosisKeys)], etiCapacityRanks[i/len(etiDiagnosisKeys)]
		x := ix[k][r-1].decode(root, sr)
		kit.Assert(len(x) >= 6*sr, "short strike")
		x = x[:6*sr]
		modes := etiMorphAnchor(args[1], k, r, x)
		for _, n := range etiCounts {
			if n != 144 {
				poles := make([]modal.Pole, len(modes))
				for j, m := range modes {
					poles[j] = modal.Pole{Hz: m.hz, Rate: m.rate, X: []float64{real(m.z)}, Y: []float64{imag(m.z)}}
				}
				poles = kit.Must(modal.Extend(x, poles, n, 30))
				for _, p := range poles[len(modes):] {
					modes = append(modes, gapMode{hz: p.Hz, rate: p.Rate, sustain: p.Rate})
				}
				modes = etiProject(etiGram(modes, len(x)), modes, x)
			}
			result := make([]modal.Pole, len(modes))
			for j, m := range modes {
				result[j] = modal.Pole{Hz: m.hz, Rate: m.rate, X: []float64{real(m.z)}, Y: []float64{imag(m.z)}}
			}
			path := filepath.Join(root, fmt.Sprintf("%d-%d-%d.json", k, r, n))
			kit.Check(os.WriteFile(path, kit.Must(json.Marshal(result)), 0600))
			fmt.Println("fitted", k, r, n)
		}
	})
}

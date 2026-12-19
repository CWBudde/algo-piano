package struck

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"math"
	"math/cmplx"
	"os"
	"path/filepath"

	algofft "github.com/cwbudde/algo-fft"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

type forkLine struct{ Hz, DB, Phase float64 }
type forkFrame struct {
	Key, Rank, StartMS, LengthMS int
	F0                           float64
	Lines                        []forkLine
}

// Use a low-sidelobe window so large low partials do not seed fictitious
// sidebands. Center the FFT time origin before interpolating complex phase.
func forkScan(x []float64, nominal float64) (float64, []forkLine) {
	const n = 65536
	const bin = float64(sr) / n
	plan := kit.Must(algofft.NewPlanReal64(n))
	in := make([]float64, n)
	sum := 0.
	for i, v := range x {
		t := 2 * math.Pi * float64(i) / float64(len(x))
		w := .35875 - .48829*math.Cos(t) + .14128*math.Cos(2*t) - .01168*math.Cos(3*t)
		in[(i+n-len(x)/2)%n] = w * v
		sum += w
	}
	bins := make([]complex128, n/2+1)
	kit.Check(plan.Forward(bins, in))
	power := make([]float64, len(bins))
	for i, z := range bins {
		power[i] = 2 * math.Pow(cmplx.Abs(z)/sum, 2)
	}
	var peaks []forkLine
	var weight, total float64
	for i := 2; i*sr <= 12000*n; i++ {
		if power[i] < 1e-7 || power[i] <= power[i-1] || power[i] < power[i+1] {
			continue
		}
		off, flag := etiPeakHz(power[i-1:i+2], bin)
		if flag != "" {
			continue
		}
		hz := float64(i-1)*bin + off
		if hz < 15 {
			continue
		}
		t := off/bin - 1
		z := bins[i] + complex(t*.5, 0)*(bins[i+1]-bins[i-1])
		peaks = append(peaks, forkLine{hz, kit.DB10(power[i]), cmplx.Phase(z)})
		h := math.Round(hz / nominal)
		if h >= 1 && h <= 6 && math.Abs(hz/h-nominal) < .04*nominal {
			weight += power[i]
			total += power[i] * hz / h
		}
	}
	if weight == 0 {
		return 0, peaks
	}
	return total / weight, peaks
}

func etiMechanics(args []string) {
	kit.Args(args, 2, 2, "eti-mechanics ZIP NEWDIR")
	z := kit.Must(zip.OpenReader(args[0]))
	defer z.Close()
	ix := etiCatalog(&z.Reader)
	root := workspace(args[1])
	kit.Check(os.Mkdir(root, 0700))
	kit.Parallel(3, 3, func(i int) {
		k := etiDiagnosisKeys[i]
		var frames []forkFrame
		for r, t := range ix[k] {
			raw := t.decode(root, sr)
			x := kit.Scaled(raw, 1/kit.RMS(raw[:opening]))
			for _, win := range [][2]int{{0, 100}, {0, 200}, {200, 400}, {600, 400}, {1200, 400}, {2000, 400}, {3000, 400}, {4000, 400}} {
				start, length := win[0]*sr/1000, win[1]*sr/1000
				hz, lines := forkScan(x[start:start+length], kit.PitchHz(k))
				frames = append(frames, forkFrame{k, r + 1, win[0], win[1], hz, lines})
			}
		}
		kit.Check(os.WriteFile(filepath.Join(root, fmt.Sprintf("%d.json", k)), kit.Must(json.Marshal(frames)), 0600))
		fmt.Println("measured", k, len(frames))
	})
	forkReport(root)
}

func etiMechanicsReport(args []string) {
	kit.Args(args, 1, 1, "eti-mechanics-report MECHANICS")
	forkReport(args[0])
}

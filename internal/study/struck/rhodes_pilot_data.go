package struck

import (
	"archive/zip"
	"encoding/json"
	"math"
	"os"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const pilotLength = sr * 6 / 5

type pilotFeatures struct {
	Attack, Body, Tail []float64
}

func pilotAnalyzer() func([]float64) pilotFeatures {
	return panelAnalyzer(decayStarts[:3]...)
}

func panelAnalyzer(tail ...int) func([]float64) pilotFeatures {
	short, long := etiPowerWindow(1024, 1024), etiPowerWindow(4096, 4096)
	// Smooth triangular bands, roughly six per octave above 200 Hz.
	// Use a single opening RMS to preserve the decay across frames.
	const count = 38
	type bin struct {
		index    int
		fraction float64
	}
	weights := func(n int) []bin {
		w := make([]bin, n/4)
		for j := range w {
			a := (count - 1) * math.Log1p(float64(j)*sr/float64(n)/200) / math.Log1p(12000./200)
			w[j] = bin{int(a), a - math.Floor(a)}
		}
		return w
	}
	a, b := weights(1024), weights(4096)
	return func(x []float64) pilotFeatures {
		ref := kit.Power(x[:opening])
		kit.Assert(ref > 0 && kit.Finite(x), "invalid pilot signal")
		bands := func(fft func([]float64) []float64, w []bin, starts ...int) []float64 {
			out := make([]float64, 0, len(starts)*count)
			for _, start := range starts {
				p := fft(x[start:])
				var energy [count]float64
				for j, q := range w {
					energy[q.index] += p[j] * (1 - q.fraction)
					energy[q.index+1] += p[j] * q.fraction
				}
				for _, v := range energy {
					out = append(out, math.Sqrt(v/ref))
				}
			}
			return out
		}
		return pilotFeatures{bands(short, a, 0, 512, 1024, 2048, 3584), bands(long, b, 4800, 9600, 14400), bands(long, b, tail...)}
	}
}

type pilotTarget struct {
	Key, Rank int
	Target    pilotFeatures
}

func rhodesPilotData(args []string) {
	kit.Args(args, 2, 2, "rhodes-pilot-data ZIP NEW.json")
	writePanelData(args, pilotLength, decayStarts[:3])
}

// Both panels use the same opening normalization and initial three tail frames.
var decayStarts = []int{24000, 36000, 52800, sr * 3 / 2, sr * 5 / 2, 4 * sr}

const decayLength = 4*sr + 4096

func rhodesDecayData(args []string) {
	kit.Args(args, 2, 2, "rhodes-decay-data ZIP NEW.json")
	writePanelData(args, decayLength, decayStarts)
}

func writePanelData(args []string, length int, starts []int) {
	z := kit.Must(zip.OpenReader(args[0]))
	defer z.Close()
	ix := etiCatalog(&z.Reader)
	ranks := etiTrain[2]
	rows := make([]pilotTarget, 73*len(ranks))
	kit.Parallel(73, 6, func(i int) {
		analyze := panelAnalyzer(starts...)
		for j, r := range ranks {
			x := ix[28+i][r-1].decode(os.TempDir(), sr)
			kit.Assert(len(x) >= length, "missing decay for key %d rank %d", 28+i, r)
			q := analyze(x[:length])
			rows[i*len(ranks)+j] = pilotTarget{28 + i, r, q}
		}
	})
	f := kit.Must(os.OpenFile(args[1], os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600))
	err := json.NewEncoder(f).Encode(rows)
	kit.Check(f.Close())
	kit.Check(err)
}

package struck

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

type poleSpectrum [12]float64

func (s *poleSpectrum) normalize() {
	n := kit.Norm(s[:])
	if n > 0 {
		for h := range s {
			s[h] /= n
		}
	}
}

func (s poleSpectrum) distance(t poleSpectrum) float64 {
	var d float64
	for h, v := range s {
		d += (v - t[h]) * (v - t[h])
	}
	return d
}

// Columns are log amplitude/gap in steps of 0.04. Each successive
// 400 ms frame moves down by an integer number of columns.
type poleGrid [41][301]poleSpectrum

func poleLibrary(field orbitFlux) *poleGrid {
	const n = 256
	var cos [n]poleSpectrum
	for i := range cos {
		for h := range cos[i] {
			cos[i][h] = math.Cos(2 * math.Pi * float64(i*(h+1)) / n)
		}
	}
	g := new(poleGrid)
	for j := range g {
		p := orbitField{Offset: float64(j) * .05}
		for a := range g[j] {
			amp := math.Exp(float64(a-240) * .04)
			var s poleSpectrum
			for _, c := range cos {
				flux := field(p, amp*c[0], 0)
				for h := range s {
					s[h] += flux * c[h]
				}
			}
			// Voltage is the time derivative of flux. Common scale cancels.
			for h := range s {
				s[h] = math.Abs(s[h]) * float64(h+1)
			}
			s.normalize()
			g[j][a] = s
		}
	}
	return g
}

type poleForecast struct {
	Source, Model                                      string
	Key, ID                                            int
	Offset, Amplitude, Decay, Train, Test, Persistence float64
}

func (g *poleGrid) forecast(x [10]poleSpectrum) poleForecast {
	best := math.Inf(1)
	var off, amp, loss int
	for j := range g {
		for a := 120; a < len(g[j]); a++ {
			for d := 0; d <= 12; d++ {
				err := 0.
				for i := 0; i < 5; i++ {
					err += x[i].distance(g[j][a-i*d])
				}
				if err < best {
					best, off, amp, loss = err, j, a, d
				}
			}
		}
	}
	var test, persist float64
	for i := 5; i < 10; i++ {
		test += x[i].distance(g[off][amp-i*loss])
		persist += x[i].distance(x[4])
	}
	pct := func(e float64) float64 { return 100 * math.Sqrt(e/5) }
	return poleForecast{Offset: float64(off) * .05, Amplitude: math.Exp(float64(amp-240) * .04), Decay: float64(loss) * .1, Train: pct(best), Test: pct(test), Persistence: pct(persist)}
}

func rhodesForecast(args []string) {
	kit.Args(args, 4, 4, "rhodes-forecast ZIP MK2 RHODES_SRC NEWDIR")
	runForecast(args, false)
}
func rhodesSurface(args []string) {
	kit.Args(args, 4, 4, "rhodes-surface ZIP MK2 RHODES_SRC NEWDIR")
	runForecast(args, true)
}
func runForecast(args []string, surface bool) {
	root := workspace(args[3])
	kit.Check(os.Mkdir(root, 0700))
	z := kit.Must(zip.OpenReader(args[0]))
	defer z.Close()
	ix := etiCatalog(&z.Reader)
	type forecastModel struct {
		name   string
		grid   *poleGrid
		inward *poleGrid
	}
	models := []forecastModel{{name: "inverse", grid: poleLibrary(orbitField.flux)}, {name: "pole", grid: poleLibrary(poleFlux)}}
	if surface {
		field := surfaceField()
		// Unlike a central point pole, the groove edge has distinct sides.
		// Cover the edge to the head center with 40 inward steps.
		inward := poleLibrary(func(p orbitField, x, y float64) float64 {
			p.Offset = inwardOffset(p.Offset)
			return field(p, x, y)
		})
		models = append(models, forecastModel{"surface", poleLibrary(field), inward})
	}
	var scores []poleForecast
	var phase []rhodesDrift
	analyze := rhodesPhaseAnalyzer()
	const n = 2 * sr / 5
	const step = float64(sr) / 32768
	fft := etiPowerWindow(n, 32768)
	w := kit.Hann(n)
	measure := func(source string, k, id int, x []float64) {
		phase = append(phase, analyze(x, k, source, id)...)
		var bands [10]poleSpectrum
		for i := range bands {
			start := sr + i*n
			if start+n > len(x) {
				fmt.Println("short", source, k, id)
				return
			}
			frame := x[start : start+n]
			power := fft(frame)
			hz, _ := rhodesPhaseFrame(frame, power, w, kit.PitchHz(k), step)
			if hz == 0 || kit.Sum(power) < 1e-8*kit.Power(x[:opening]) {
				fmt.Println("weak", source, k, id)
				return
			}
			for h := range bands[i] {
				j := int(math.Round(hz * float64(h+1) / step))
				bands[i][h] = math.Sqrt(kit.Sum(power[j-2 : j+3]))
			}
			bands[i].normalize()
		}
		for _, model := range models {
			v := model.grid.forecast(bands)
			if model.inward != nil {
				inside := model.inward.forecast(bands)
				if inside.Train < v.Train {
					v = inside
					v.Offset = inwardOffset(v.Offset)
				}
			}
			v.Source, v.Model, v.Key, v.ID = source, model.name, k, id
			scores = append(scores, v)
		}
	}
	var eti [37][]float64
	kit.Parallel(len(eti), 4, func(i int) {
		x := ix[28+i][40].decode(root, sr)
		eti[i] = append([]float64(nil), x[:min(5*sr, len(x))]...)
	})
	for i, x := range eti {
		measure("eti", 28+i, 41, x)
	}
	notes := kit.Must(os.ReadFile(filepath.Join(args[1], "notes.tsv")))
	for _, line := range strings.Split(strings.TrimSpace(string(notes)), "\n") {
		var k, id int
		kit.Must(fmt.Sscan(line, &k, &id))
		if k < 28 || k > 64 {
			continue
		}
		x := kit.Float32s(kit.Must(os.ReadFile(filepath.Join(args[1], "fit", fmt.Sprintf("%d.raw", id)))))
		measure("kahn", k, id, x)
	}
	for _, k := range []int{45, 55, 65} {
		for id := 0; id < 5; id++ {
			path := filepath.Join(args[2], fmt.Sprintf("I%d-%d.wav", k, id))
			x := kit.Float32s(kit.FFmpeg(nil, "-i", path, "-ac", "1", "-ar", "48000", "-f", "f32le", "-"))
			measure("learman", k, id, x)
		}
	}
	save := func(name string, v any) {
		kit.Check(os.WriteFile(filepath.Join(root, name), kit.Must(json.Marshal(v)), 0600))
	}
	save("forecast.json", scores)
	save("drift.json", phase)
}

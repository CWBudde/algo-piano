package struck

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"html/template"
	"math"
	"os"
	"path/filepath"
	"strconv"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

//go:embed eti_adaptive.html
var etiAdaptiveReport string

type etiCoverage struct{ Total, Weak, Extra int }
type etiDecision struct {
	Key, Rank, Modes, Params    int
	Spectrum, Residual, Opening float64
	Coverage, Middle            etiCoverage
	Selected                    bool
}

// Compare actual power around resolved peaks. A phase-inverted but
// otherwise identical tone has a large null and no coverage deficit.
func etiDeficit(a, b []float64) (total, weak int) {
	for _, p := range etiTones(a) {
		i := int(math.Round(p.hz / etiResBin))
		total++
		if kit.Sum(b[i-6:i+7])*math.Pow(10, .6) < kit.Sum(a[i-6:i+7]) {
			weak++
		}
	}
	return
}

func etiCompareTones(x, y []float64) (all, mid etiCoverage) {
	fft := etiPowerWindow(4*etiHopSamples, etiResFFT)
	a := make([]float64, etiResFFT/2+1)
	for start := opening; start+4*etiHopSamples <= len(x); start += etiHopSamples {
		copy(a, fft(x[start:]))
		b := fft(y[start:])
		n, m := etiDeficit(a, b)
		_, extra := etiDeficit(b, a)
		add := func(v *etiCoverage) { v.Total += n; v.Weak += m; v.Extra += extra }
		add(&all)
		if start >= 2*sr && start+4*etiHopSamples <= 9*sr/2 {
			add(&mid)
		}
	}
	return
}

func (c etiCoverage) penalty() float64 { return float64(c.Weak+c.Extra) / float64(max(1, c.Total)) }

// Screening tolerances for the nine listened-to strikes. Rank 41 is
// explicitly protected by listening feedback, regardless of the scores.
func etiChooseD(rows []etiDecision) int {
	ref := rows[len(rows)-1]
	if ref.Rank == 41 {
		return ref.Modes
	}
	for _, r := range rows {
		if r.Spectrum <= ref.Spectrum+.15 && r.Residual <= ref.Residual+8 &&
			r.Opening <= ref.Opening+8 && r.Coverage.penalty() <= ref.Coverage.penalty()+.02 &&
			r.Middle.penalty() <= ref.Middle.penalty()+.02 {
			return r.Modes
		}
	}
	return ref.Modes
}

func etiAdaptiveAudio(b []byte) []float64 {
	kit.Assert(len(b) == 56+6*sr*4 && string(b[:4]) == "RIFF" && binary.LittleEndian.Uint16(b[20:]) == 3 && binary.LittleEndian.Uint32(b[24:]) == sr && string(b[48:52]) == "data", "expected study float WAV")
	x := make([]float64, 6*sr)
	for i := range x {
		x[i] = float64(math.Float32frombits(binary.LittleEndian.Uint32(b[56+4*i:])))
	}
	kit.Assert(kit.Finite(x), "invalid audio")
	return x
}

func etiAdaptive(args []string) {
	kit.Args(args, 2, 2, "eti-adaptive REDUCTION NEWDIR")
	var saved []etiDynamicRow
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(args[0], "results.json"))), &saved))
	root := workspace(args[1])
	kit.Check(os.Mkdir(root, 0700))
	web := filepath.Join(root, "listening")
	kit.Check(os.Mkdir(web, 0700))
	choices := map[string]int{}
	var rows []etiDecision
	for _, key := range etiDiagnosisKeys {
		for _, rank := range etiCapacityRanks {
			id := fmt.Sprintf("%d-%d", key, rank)
			load := func(model string) []float64 {
				name := id + "-" + model
				for _, ext := range []string{".bin", ".wav"} {
					// Use independent files so edits in either study cannot affect the other.
					data := kit.Must(os.ReadFile(filepath.Join(args[0], "listening", name+ext)))
					kit.Check(os.WriteFile(filepath.Join(web, name+ext), data, 0600))
				}
				return etiAdaptiveAudio(kit.Must(os.ReadFile(filepath.Join(web, name+".wav"))))
			}
			raw := load("0")
			gain := 1 / kit.RMS(raw[:opening])
			x := kit.Scaled(raw, gain)
			var strike []etiDecision
			for _, count := range etiCounts {
				name := strconv.Itoa(count)
				y := kit.Scaled(load(name), gain)
				var score etiDynamicRow
				for _, r := range saved {
					if r.Key == key && r.Rank == rank && r.Model == name {
						score = r
						break
					}
				}
				kit.Assert(score.Model == name && math.Abs(etiResidualDB(x, kit.Sub(x, y))-score.Residual) < .001, "mismatched study data")
				all, mid := etiCompareTones(x, y)
				strike = append(strike, etiDecision{Key: key, Rank: rank, Modes: count, Params: score.Params, Spectrum: score.Spectrum, Residual: score.Residual, Opening: score.Onset[3], Coverage: all, Middle: mid})
				kit.Check(os.WriteFile(filepath.Join(web, id+"-"+name+"-fit.bin"), etiSpectrogram(y), 0600))
			}
			choices[id] = etiChooseD(strike)
			for i := range strike {
				strike[i].Selected = strike[i].Modes == choices[id]
			}
			rows = append(rows, strike...)
			fmt.Println(id, choices[id])
		}
	}
	kit.Check(os.WriteFile(filepath.Join(root, "results.json"), kit.Must(json.Marshal(rows)), 0600))
	kit.Check(os.WriteFile(filepath.Join(root, "choices.json"), kit.Must(json.Marshal(choices)), 0600))
	var buf bytes.Buffer
	kit.Check(kit.Must(template.New("adaptive").Parse(etiAdaptiveReport)).Execute(&buf, rows))
	kit.Check(os.WriteFile(filepath.Join(web, "results.html"), buf.Bytes(), 0600))
	kit.Check(os.WriteFile(filepath.Join(web, "index.html"), etiListeningPage(true, choices), 0600))
}

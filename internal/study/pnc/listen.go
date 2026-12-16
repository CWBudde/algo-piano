package pnc

import (
	"encoding/base64"
	"fmt"
	"path/filepath"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// tracks matches the attack RMS of all signals and preserves their decays.
func tracks(signals [][]float64) []any {
	peak := 0.0
	level := make([][]float64, len(signals))
	for i, x := range signals {
		level[i] = kit.Scaled(x, 1/kit.RMS(x[:9600]))
		peak = max(peak, kit.Peak(level[i]))
	}
	gain := min(.12, .9/peak)
	return kit.Map(level, func(x []float64) any {
		y := kit.Scaled(x[:testEnd], gain)
		for i, g := range kit.Linspace(1, 0, 960) {
			y[testEnd-960+i] *= g
		}
		envelope := make([]float64, testEnd/480)
		for i := range envelope {
			envelope[i] = kit.Decimals(db(kit.Power(y[480*i:480*(i+1)])), 2)
		}
		wav := kit.EncodeWAV(kit.PCM16(kit.Scaled(y, 32767)), kit.SampleRate, 1)
		return kit.NewObject("sound", base64.StdEncoding.EncodeToString(wav), "env", envelope)
	})
}

// listen writes one self-contained diagnostic listening page.
func listen(args []string) {
	kit.Args(args, 1, 1, "pnc listen DIR")
	fits := map[string]*kit.Object{}
	for _, r := range kit.ReadCSV(filepath.Join(args[0], "triads.csv")) {
		fits[r.Text("piano")+" "+r.Text("id")] = r
	}
	var clips []*kit.Object
	for _, piano := range Acoustic {
		folder := filepath.Join(args[0], piano)
		for _, register := range []string{"A2", "A3"} {
			data := triads(folder, register)
			out := make([]*kit.Object, len(data))
			kit.Parallel(len(data), 8, func(i int) {
				id := data[i].row.Text("id")
				fit, ok := fits[piano+" "+id]
				kit.Assert(ok, "no triad fit for %s %s", piano, id)
				signals := [][]float64{data[i].chord, kit.Added(aligned(fit, data[i].solos)...)}
				for _, model := range models {
					path := filepath.Join(folder, "renders", fmt.Sprintf("%s-%s-default-chord.f32", model, id))
					signals = append(signals, Clean(kit.ReadF32(path)))
				}
				out[i] = data[i].row.Clone()
				out[i].Set("tracks", tracks(signals))
			})
			clips = append(clips, out...)
		}
	}
	writePage(args[0], clips)
}

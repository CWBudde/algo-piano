package struck

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Record both sides of the existing pickup for the same hammer event.
// The normal render scales all mechanical poles by the same pitch ratio.
func rhodesDampingControl(args []string) {
	kit.Args(args, 2, 2, "rhodes-damping-control REGISTER.json NEW.csv")
	var base registerParams
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(args[0])), &base))
	kit.Assert(base.Mount > 0 && base.SpringGrams[3] > 0, "invalid register parameters")
	p := tunedDecode(base, make([]float64, tunedDim))
	ranks := etiTrain[2]
	rows := make([][]string, 1+73*len(ranks))
	rows[0] = strings.Fields("key rank motion_early motion_late pickup_early pickup_late")
	kit.Parallel(73, 6, func(i int) {
		k := i + 28
		v, m, q, _ := p.voice(k, 48)
		orbit := m.Tine.Base.Orbit
		field := orbit.Fields["both"]
		field.Angle = v.angle
		fft := etiPowerWindow(4*etiHopSamples, etiResFFT)
		for j, rank := range ranks {
			var tr mountTrace
			v.renderMount(m, rank, 4*sr, q, &tr)
			row := []string{fmt.Sprint(k), fmt.Sprint(rank)}
			for stage := range 2 {
				if stage == 1 {
					field.pickup(tr.x, tr.x, tr.z, orbit.Fork.Gap, 4)
				}
				x := kit.Scaled(tr.x, 1/kit.RMS(tr.x[:opening]))
				var levels [dampingFrames]float64
				for b := range levels {
					levels[b] = dampingBand(fft(x[opening+b*etiHopSamples:]), kit.PitchHz(k))
				}
				for _, y := range [][]float64{levels[:9], levels[12:]} {
					row = append(row, fmt.Sprintf("%.6f", dampingRate(y, -45)))
				}
			}
			rows[1+i*len(ranks)+j] = row
		}
	})
	writeGapCSV(args[1], rows)
}

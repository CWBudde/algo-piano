package struck

import (
	"encoding/json"
	"fmt"
	"math"
	"math/bits"
	"os"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Average marginal changes over all 24 orders of switching four
// mechanical properties from the pilot to the register fit.
func bassAttribution(values [16]float64) (delta [4]float64) {
	for i := range delta {
		bit := 1 << i
		for mask, v := range values {
			if mask&bit == 0 {
				weight := [4]float64{.25, 1. / 12, 1. / 12, .25}[bits.OnesCount(uint(mask))]
				delta[i] += weight * (values[mask|bit] - v)
			}
		}
	}
	return
}

func bassAuditRow(k, n int, p pilotParams, r registerParams) []string {
	_, s, b := registerZones(k)
	d := pilotDimensions(k)
	frame := func(mask int) forkAssembly {
		dim, q := d, p
		if mask&8 != 0 {
			dim.Bar *= r.BarScale[b]
		}
		if mask&4 != 0 {
			q.Mount = r.Mount
		}
		a := pilotFrame(k, q, dim)
		if mask&1 != 0 {
			a.SpringMass = .001 * r.SpringGrams[s]
		}
		if mask&2 != 0 {
			a.SpringPosition = r.SpringLocation[s]
		}
		return a
	}
	cents := func(a forkAssembly) float64 {
		v, _, _ := pilotVoiceFrom(k, p, n, a)
		return 1200 * math.Log2(v.baseHz/kit.PitchHz(k))
	}
	var pitch, loss [16]float64
	for mask := range pitch {
		pitch[mask] = cents(frame(mask))
		loss[mask] = math.Abs(pitch[mask])
	}
	signed, absolute := bassAttribution(pitch), bassAttribution(loss)
	a := frame(15)
	// Extend the straight tip, holding the spring's distance to the tip fixed.
	extended := a
	extended.Tine.Length += .001
	extended.TineSection = forkDimensions{extended.Tine.Length, d.Bar}.assembly(false).TineSection
	extended.SpringPosition = 1 - (1-a.SpringPosition)*d.Tine/extended.Tine.Length
	// Move the ideal clamp 1 mm into the existing taper. Keep the
	// original section profile and spring fixed relative to the tip.
	trimmed := a
	trimmed.Tine.Length -= .001
	trimmed.TineSection = func(u float64) (float64, float64) {
		return a.TineSection((.001 + u*trimmed.Tine.Length) / d.Tine)
	}
	trimmed.SpringPosition = 1 - (1-a.SpringPosition)*d.Tine/trimmed.Tine.Length
	row := []string{fmt.Sprint(k), fmt.Sprint(rhodesPanelHold(k)), fmt.Sprint(n)}
	add := func(xs ...float64) {
		for _, x := range xs {
			row = append(row, fmt.Sprintf("%.8f", x))
		}
	}
	add(pitch[0], pitch[15])
	add(signed[:]...)
	add(absolute[:]...)
	add(cents(extended)-pitch[15], cents(trimmed)-pitch[15])
	return row
}

func rhodesBassAudit(args []string) {
	kit.Args(args, 3, 3, "rhodes-bass-audit PILOT_SUMMARY.json FIT.json NEW.csv")
	var p pilotSummary
	var r registerParams
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(args[0])), &p))
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(args[1])), &r))
	kit.Assert(p.Best.Mount > 0 && r.Mount > 0 && r.SpringGrams[0] > 0 && r.BarScale[0] > 0, "invalid fits")
	rows := make([][]string, 49)
	rows[0] = []string{"midi", "held", "elements", "pilot_cents", "fit_cents", "mass", "position", "mount", "bar", "abs_mass", "abs_position", "abs_mount", "abs_bar", "extend_mm", "trim_root_mm"}
	kit.Parallel(48, 6, func(i int) {
		rows[i+1] = bassAuditRow(28+i%24, []int{12, 48}[i/24], p.Best, r)
	})
	writeGapCSV(workspace(args[2]), rows)
}

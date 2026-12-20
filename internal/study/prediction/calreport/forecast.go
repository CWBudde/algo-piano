package calreport

import (
	"math"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

var bases = fields("recording control")
var outputs = fields("mid left right")
var views = fields("mid stereo")

const forecastLevels = "Held Basis View Frame RecordedDB ForecastDB WholeDB"
const responseLevels = "Held View Frame RecordedDB HammerDB PushDB SignedDB"

type projection struct {
	h         int
	basis, ch string
}

type segment struct {
	h                 int
	basis, ch, region string
}

type level struct {
	h           int
	basis, view string
	j           int
}

func energies(src string) ([]byte, map[projection]float64) {
	const cols = "Target Forecast Whole Difference Floor Excess"
	data := map[segment]row{}
	for _, r := range read(src, "energy", "Held Basis Channel Segment "+cols) {
		k := segment{r.i("Held"), r["Basis"], r["Channel"], r["Segment"]}
		kit.Assert(data[k] == nil && r.values(cols).min() >= 0 && r.f("Target") > 0, "invalid energy")
		data[k] = r
	}
	kit.Assert(len(data) == 54, "missing energy segment")
	prior := map[projection]float64{}
	t := newTable("Held Basis Channel Prefix WholeAll ForecastTail WholeTail FloorTail OutsidePct ExcessPct")
	for _, h := range dynamics {
		for _, basis := range bases {
			for _, ch := range outputs {
				parts := map[string]samples{}
				for _, s := range fields("prefix crossing tail") {
					r := data[segment{h, basis, ch, s}]
					kit.Assert(r.f("Target") == data[segment{h, "recording", ch, s}].f("Target"), "target changed")
					if s != "tail" {
						kit.Assert(r.f("Floor") == 0 && r.f("Excess") == 0, "tail boundary")
					}
					for _, k := range fields(cols) {
						parts[k] = append(parts[k], r.f(k))
					}
				}
				total := map[string]float64{}
				for k, vs := range parts {
					total[k] = vs.sum()
				}
				// Each projection residual is orthogonal to its fitted components.
				a, b := data[segment{h, basis, ch, "prefix"}], data[segment{h, basis, ch, "tail"}]
				kit.Assert(equal(total["Target"], 1) &&
					equal(a.f("Whole"), a.f("Forecast")+a.f("Difference")) &&
					a.f("Forecast") <= a.f("Target"), "prefix projection")
				kit.Assert(equal(total["Forecast"], total["Whole"]+total["Difference"]) && total["Whole"] <= 1, "full projection")
				kit.Assert(equal(b.f("Forecast"), b.f("Floor")+b.f("Excess")) &&
					b.f("Floor") <= min(b.f("Target"), b.f("Whole")) &&
					b.f("Forecast") > 0, "tail projection")
				pct := 100 * b.f("Floor") / b.f("Target")
				prior[projection{h, basis, ch}] = pct
				t.add(h, basis, ch,
					math.Sqrt(a.f("Forecast")/a.f("Target")),
					math.Sqrt(total["Whole"]), math.Sqrt(b.f("Forecast")/b.f("Target")),
					math.Sqrt(b.f("Whole")/b.f("Target")),
					math.Sqrt(b.f("Floor")/b.f("Target")),
					pct, 100*b.f("Excess")/b.f("Forecast"))
			}
		}
	}
	return t.bytes(), prior
}

func softTrace() map[int]row {
	out := map[int]row{}
	for _, r := range read(root("spacing-study"), "time", "Case "+traceHeader) {
		if r["Case"] == "0" {
			out[r.i("Frame")] = r
		}
	}
	return out
}

func viewField(view string) string {
	if view == "mid" {
		return "VsMono"
	}
	return "VsPower"
}

func levelKey(r row) level { return level{r.i("Held"), r["Basis"], r["View"], r.i("Frame")} }

func forecast(src string) files {
	f := raw(src, "energy levels")
	f["projection"], _ = energies(src)
	soft := softTrace()
	data := map[level]row{}
	for _, r := range read(src, "levels", forecastLevels) {
		x := levelKey(r)
		kit.Assert(data[x] == nil && x.j >= 5 && x.j < 22, "invalid level")
		if x.h == 32 {
			kit.Assert(equal(r.f("RecordedDB"), soft[x.j].f("LevelDB")-soft[x.j].f(viewField(x.view))), "soft source changed")
		}
		data[x] = r
	}
	kit.Assert(len(data) == 204, "missing levels")
	t := newTable("Held Basis View Fit RMSDB At299DB At427DB At811DB WorstDB WorstFrame")
	for _, h := range dynamics {
		for _, b := range bases {
			for _, view := range views {
				for i, k := range fields("ForecastDB WholeDB") {
					var v samples
					worst := 0
					for j := 5; j < 22; j++ {
						r := data[level{h, b, view, j}]
						kit.Assert(r.f("RecordedDB") == data[level{h, "recording", view, j}].f("RecordedDB"), "different recorded levels")
						v = append(v, r.f(k))
						if abs(v[j-5]) > abs(v[worst]) {
							worst = j - 5
						}
					}
					t.add(h, b, view, []string{"forecast", "whole"}[i], v.rms(), v[1], v[4], v[13], v[worst], worst+5)
				}
			}
		}
	}
	f["envelope"] = t.bytes()
	return f
}

func minimumFrame(v samples) int { return slices.Index(v, v.min()) + 5 }

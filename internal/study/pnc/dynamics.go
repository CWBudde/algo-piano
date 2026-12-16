package pnc

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Strike corrections are anchored at the engine velocities of the three
// calibration strikes.
var (
	anchors     = []float64{32, 80, 127}
	anchorLabel = []float64{30, 60, 90}
	rates       = []int{48000, 44100}
)

const (
	// The power floor suppresses unreliable ratios of weak bands.
	bandFloor = 0.00031622776601683794 // -35 dB
	// headroom is the RMS of the loudest strike, in full scale.
	headroom = 3000. / 32768
)

// keyTargets holds the calibration strikes of one key.
type keyTargets struct {
	key  string
	rows []*kit.Object
}

func groupTargets(path string) []keyTargets {
	var out []keyTargets
	for _, r := range kit.ReadCSV(path) {
		k := r.Text("midi")
		i := slices.IndexFunc(out, func(t keyTargets) bool { return t.key == k })
		if i < 0 {
			i = len(out)
			out = append(out, keyTargets{key: k})
		}
		out[i].rows = append(out[i].rows, r)
	}
	return out
}

// anchored evaluates a curve through the anchors at velocities 1 to 127. It is
// constant below the softest anchor.
func anchored(y []float64) []float64 {
	at := make([]float64, 127)
	for i := range at {
		at[i] = max(32, float64(i+1))
	}
	return kit.PCHIP(anchors, y, at)
}

// loudness turns log levels into RMS targets with common headroom and a linear
// fade below velocity 32.
func loudness(curves [][]float64) [][]float64 {
	top := math.Inf(-1)
	for _, c := range curves {
		top = max(top, slices.Max(c))
	}
	return kit.Map(curves, func(c []float64) []float64 {
		y := make([]float64, len(c))
		for i, v := range c {
			y[i] = math.Exp(v-top) * headroom * min(1, float64(i+1)/32)
		}
		return y
	})
}

func increasing(x []float64) bool {
	for i := 1; i < len(x); i++ {
		if !(x[i] > x[i-1]) {
			return false
		}
	}
	return true
}

// strikeLevels returns one level per key and velocity. MIDI-controlled takes
// share exact anchors. Human velocities have limited overlap, so those keys
// share a slope and their offsets shrink with the confidence in them.
func strikeLevels(piano string, targets []keyTargets) [][]float64 {
	y := kit.Map(targets, func(t keyTargets) []float64 {
		return kit.Map(t.rows, func(r *kit.Object) float64 { return math.Log(r.Float("attack_rms")) })
	})
	v := kit.Map(targets, func(t keyTargets) []float64 {
		return kit.Map(t.rows, func(r *kit.Object) float64 { return r.Float("velocity") })
	})
	curves := make([][]float64, len(y))
	if piano == "Disk2" {
		for i := range y {
			kit.Assert(slices.Equal(v[i], anchorLabel), "key %s: velocities %v", targets[i].key, v[i])
			curves[i] = anchored(y[i])
		}
	} else {
		slopes := make([]float64, len(y))
		for i := range y {
			slopes[i] = (y[i][2] - y[i][0]) / (v[i][2] - v[i][0])
		}
		slope := kit.Median(slopes)
		center, confidence := make([]float64, len(y)), make([]float64, len(y))
		for i := range y {
			offset := make([]float64, len(y[i]))
			for j := range offset {
				offset[j] = y[i][j] - slope*(v[i][j]-60)
			}
			center[i] = kit.Median(offset)
			// A factor of two in amplitude deviation halves confidence.
			scatter := kit.Peak(kit.Map(offset, func(o float64) float64 { return o - center[i] })) / math.Ln2
			confidence[i] = min(1, (v[i][2]-v[i][0])/60) / (1 + scatter*scatter)
		}
		middle := kit.Median(center)
		for i := range y {
			curves[i] = make([]float64, 127)
			for j := range curves[i] {
				label := kit.Interp(float64(j+1), anchors, anchorLabel)
				curves[i][j] = confidence[i]*(center[i]-middle) + slope*(label-60)
			}
		}
	}
	out := loudness(curves)
	for i, c := range out {
		kit.Assert(increasing(c), "key %s: level falls with velocity", targets[i].key)
	}
	return out
}

// harmonicShares returns the share of each of twelve harmonic bands in the
// energy below 12 kHz. Combining energy over time avoids phase cancellation
// between overlapping partials. Orders above 12 share the last band.
func harmonicShares(x []float64, midi int) []float64 {
	f0 := kit.PitchHz(midi)
	out := make([]float64, 12)
	for i := 0; i+2048 <= len(x); i += 512 {
		for k, p := range kit.Spectrum(x[i:i+2048], kit.Hann(2048)) {
			hz := float64(k) * kit.SampleRate / 2048
			if order := min(12, kit.Round(hz/f0)); order > 0 && hz < 12000 {
				out[order-1] += p
			}
		}
	}
	return kit.Scaled(out, 1/kit.Sum(out))
}

// recordedShares analyzes the calibration strikes of one key.
func recordedShares(folder string, t keyTargets) [][]float64 {
	data := loadTakes(filepath.Join(folder, t.rows[0].Text("label")+".npz"))
	return kit.Map(t.rows, func(r *kit.Object) []float64 {
		start := r.Int("trim_samples")
		return harmonicShares(Clean(data.take[r.Int("index")])[start:start+9600], t.rows[0].Int("midi"))
	})
}

func readStage(folder, stage, model, key string, rate int) [][]float64 {
	x := kit.ReadF32(filepath.Join(folder, stage, fmt.Sprintf("%s-%d-%s.f32", model, rate, key)))
	n := rate / 5
	kit.Assert(len(x) == 127*n && kit.Finite(x), "%s %s key %s: %d samples", stage, model, key, len(x))
	out := make([][]float64, 127)
	for i := range out {
		out[i] = x[i*n : (i+1)*n]
		kit.Assert(kit.Peak(out[i]) > 0, "%s %s key %s: silent strike %d", stage, model, key, i+1)
	}
	return out
}

func logFloor(x []float64) []float64 {
	return kit.Map(x, func(v float64) float64 { return math.Log(v + bandFloor) })
}

// bandGains moves the rendered band shares towards a goal, both as logs of
// amplitude per velocity. Gains stay within a factor of two.
func bandGains(goal, actual [][]float64) [][]float64 {
	out := kit.Matrix(127, 12)
	for i := range out {
		for j := range out[i] {
			out[i][j] = kit.Clip(math.Exp(.8*(goal[i][j]-actual[i][j])), .5, 2)
		}
	}
	return out
}

// anchoredBands interpolates each band through its three anchors.
func anchoredBands(y [][]float64) [][]float64 {
	return kit.Transpose(kit.Map(kit.Transpose(y), anchored))
}

func halfLog(shares [][]float64) [][]float64 {
	return kit.Map(shares, func(s []float64) []float64 { return kit.Scaled(logFloor(s), .5) })
}

func shares(strikes [][]float64, key string) [][]float64 {
	out := make([][]float64, len(strikes))
	midi := int(kit.Number(key))
	kit.Parallel(len(out), 8, func(i int) { out[i] = harmonicShares(strikes[i], midi) })
	return out
}

func newDynamics(gains [][]float64) *kit.Object {
	return kit.NewObject("Band", append([][]float64{kit.Fill(12, 1)}, gains...),
		"Gain", kit.Fill(128, 1), "Gain44", kit.Fill(128, 1))
}

// setGains levels the rendered strikes to the goal.
func setGains(dynamics *kit.Object, rate int, goal []float64, strikes [][]float64) {
	gain := []float64{1}
	for i, x := range strikes {
		gain = append(gain, goal[i]/kit.RMS(x))
	}
	dynamics.Set(map[int]string{48000: "Gain", 44100: "Gain44"}[rate], gain)
}

// checkSweep verifies level and monotony of the corrected strikes.
func checkSweep(piano, model, key string, rate int, goal []float64, strikes [][]float64) *kit.Object {
	step, worst, peak := math.Inf(1), 0.0, 0.0
	last := 0.0
	for i, x := range strikes {
		level := kit.RMS(x)
		if i > 0 {
			step = min(step, kit.DB20(level/last))
		}
		last = level
		worst = max(worst, math.Abs(kit.DB20(level/goal[i])))
		peak = max(peak, kit.Peak(x))
	}
	kit.Assert(step > 0 && worst < .01 && peak < 1, "%s %s key %s at %d Hz: step %v dB, error %v dB, peak %v",
		piano, model, key, rate, step, worst, peak)
	return kit.NewObject("piano", piano, "model", model, "key", key, "rate", rate,
		"min_step_db", step, "max_error_db", worst, "peak", peak)
}

// calibrate runs one pass of the per-key strike corrections. They depend only
// on the three calibration strikes per key, never on chords or intermediate
// velocities.
func calibrate(args []string) {
	kit.Args(args, 3, 3, "pnc dynamics DIR PIANO base|tone|final")
	root, piano, stage := args[0], args[1], args[2]
	source, out := filepath.Join(root, piano), filepath.Join(root, "dynamics", piano)
	targets := groupTargets(filepath.Join(source, "targets.csv"))
	correct := func(model string) map[string][][]float64 {
		gains := map[string][][]float64{}
		for _, t := range targets {
			goal := anchoredBands(kit.Map(recordedShares(source, t), logFloor))
			measured := kit.Map(shares(readStage(out, "base", model, t.key, 48000), t.key), logFloor)
			gains[t.key] = bandGains(scaleRows(goal, .5), scaleRows(measured, .5))
		}
		return gains
	}
	runStage(piano, stage, targets, strikeLevels(piano, targets), correct, out, filepath.Join(out, "banks"))
}

func scaleRows(x [][]float64, gain float64) [][]float64 {
	return kit.Map(x, func(row []float64) []float64 { return kit.Scaled(row, gain) })
}

// runStage applies one pass to both models. Renders and results live in dir,
// uncorrected banks in source.
func runStage(piano, stage string, targets []keyTargets, goal [][]float64,
	correct func(model string) map[string][][]float64, dir, source string) {
	kit.Assert(slices.Contains([]string{"base", "tone", "final"}, stage), "unknown stage %s", stage)
	var checks []*kit.Object
	for _, model := range models {
		file := model + ".json.gz"
		path := filepath.Join(dir, "banks", file)
		var bank *kit.Object
		var gains map[string][][]float64
		if stage == "base" {
			bank, gains = kit.ReadObject(filepath.Join(source, file)), correct(model)
		} else {
			bank = kit.ReadObject(path)
		}
		kit.Assert(bank.Len() == 6 && len(targets) == 6, "expected six keys")
		for i, t := range targets {
			note := bank.Object(t.key)
			if stage == "base" {
				note.Set("Dynamics", newDynamics(gains[t.key]))
				continue
			}
			for _, rate := range rates {
				x := readStage(dir, stage, model, t.key, rate)
				if stage == "tone" {
					setGains(note.Object("Dynamics"), rate, goal[i], x)
				} else {
					checks = append(checks, checkSweep(piano, model, t.key, rate, goal[i], x))
				}
			}
		}
		if stage != "final" {
			kit.WriteJSON(path, bank)
		}
	}
	if len(checks) > 0 {
		kit.WriteCSV(filepath.Join(dir, "sweeps.csv"), checks)
	}
}

// overlayDynamics adds note-on correction tables to the pinned renderer.
func overlayDynamics(args []string) {
	kit.Args(args, 1, 1, "pnc dynamics-overlay DIR")
	root := kit.Must(filepath.Abs(args[0]))
	engine := filepath.Join(root, "engine")
	o := kit.NewOverlay(engine, kit.MakeDir(root, "dynamics"))
	here := kit.Root("scripts/pnc-study")
	o.Patch("internal/physicalfit/bank.go", [2]string{"type Note struct {", `// Indexed by MIDI velocity. Multipliers are linear, not dB.
type Dynamics struct {
    Band [128][12]float32
    Gain, Gain44 [128]float32
}

func (d *Dynamics) Scale(vel, band int, sr float64) float64 {
    if d == nil { return 1 }
    gain := d.Gain[vel]
    if sr == 44100 { gain = d.Gain44[vel] }
    return float64(gain*d.Band[vel][band])
}

type Note struct {
    Dynamics *Dynamics`})
	o.Patch("piano/fitted.go",
		[2]string{"ev.modalWeights[i] = complex64(c * inv / resp)",
			`band := min(11,max(0,int(math.Round(p.Hz / float64(midiNoteToFreq(ev.note))))-1))
            ev.modalWeights[i] = complex64(c * inv / resp * complex(v.Dynamics.Scale(vel,band,sr),0))`},
		[2]string{"weights[k] = float32(math.Hypot(a, b))", "weights[k] = float32(math.Hypot(a, b)*v.Dynamics.Scale(vel,k,sr))"})
	o.PatchFrom("piano/pnc_render_test.go", filepath.Join(here, "render_test.go.txt"),
		[2]string{"// Read a private copy", `func pncEngine(t *testing.T, dir string, model StringModel, condition string, chords []pncChord) *Piano {
    return pncEngineRate(t,dir,model,condition,chords,pncRate)
}
// Read a private copy`},
		[2]string{"func pncEngine(t *testing.T, dir string, model StringModel, condition string, chords []pncChord) *Piano {\n\tf, err",
			"func pncEngineRate(t *testing.T, dir string, model StringModel, condition string, chords []pncChord, rate int) *Piano {\n\tf, err"},
		[2]string{"NewPiano(pncRate, 16, p)", "NewPiano(rate, 16, p)"})
	o.Add("piano/dynamics_test.go", filepath.Join(here, "dynamics_test.go.txt"))
	o.Write()
}

// reportDynamics compares the calibrated runtime, the unchanged engine and the
// contribution of levels alone.
func reportDynamics(args []string) {
	kit.Args(args, 1, 1, "pnc dynamics-report DIR")
	root := args[0]
	out := filepath.Join(root, "dynamics")
	var clips, results, singles []*kit.Object
	for _, name := range Acoustic {
		folder := filepath.Join(root, name)
		assertSweeps(filepath.Join(out, name, "sweeps.csv"))
		for _, register := range []string{"A2", "A3"} {
			data := triads(folder, register)
			clip := make([]*kit.Object, len(data))
			res, single := make([][]*kit.Object, len(data)), make([][]*kit.Object, len(data))
			kit.Parallel(len(data), 8, func(n int) {
				t := data[n]
				id := t.row.Text("id")
				signals := [][]float64{t.chord}
				for _, model := range models {
					old := filepath.Join(folder, "renders", model+"-"+id+"-default")
					revised := filepath.Join(out, name, "final", model+"-"+id)
					baseline, calibrated := loadRender(old+"-chord.f32"), loadRender(revised+"-chord.f32")
					signals = append(signals, Clean(baseline), Clean(calibrated))
					level := make([]float64, len(baseline))
					meta := kit.NewObject("piano", name, "model", model, "id", id, "velocity", t.row.Get("velocity"))
					for i, label := range chordNotes(name, register) {
						before := loadRender(fmt.Sprintf("%s-solo%d.f32", old, i+1))
						after := loadRender(fmt.Sprintf("%s-solo%d.f32", revised, i+1))
						level = kit.Added(level, kit.Scaled(before, kit.RMS(after[:9600])/kit.RMS(before[:9600])))
						if name != "Disk2" {
							continue
						}
						s := meta.Clone()
						s.Set("label", label)
						s.Set("training", int(kit.Number(slices.Contains(anchorLabel, t.row.Float("velocity")))))
						prefixed(s, "before_", shape(t.solos[i], Clean(before)))
						prefixed(s, "after_", shape(t.solos[i], Clean(after)))
						single[n] = append(single[n], s)
					}
					prefixed(meta, "before_", shape(t.chord, Clean(baseline)))
					prefixed(meta, "levels_only_sum_", shape(t.chord, Clean(level)))
					prefixed(meta, "after_", shape(t.chord, Clean(calibrated)))
					res[n] = append(res[n], meta)
				}
				clip[n] = t.row.Clone()
				clip[n].Set("tracks", tracks(signals))
			})
			clips = append(clips, clip...)
			results = append(results, slices.Concat(res...)...)
			singles = append(singles, slices.Concat(single...)...)
		}
	}
	kit.Assert(len(clips) == 40 && len(results) == 80 && len(singles) == 84,
		"unexpected counts %d %d %d", len(clips), len(results), len(singles))
	kit.WriteCSV(filepath.Join(out, "chords.csv"), results)
	kit.WriteCSV(filepath.Join(out, "singles.csv"), singles)
	for _, name := range Acoustic {
		for _, model := range models {
			group := filter(results, func(r *kit.Object) bool { return r.Text("piano") == name && r.Text("model") == model })
			fmt.Print(name, " ", model)
			for _, k := range []string{"before", "levels_only_sum", "after"} {
				fmt.Print(" ", kit.Decimals(medianOf(group, k+"_spectral"), 4))
			}
			better := filter(group, func(r *kit.Object) bool { return r.Float("after_spectral") < r.Float("before_spectral") })
			fmt.Println("", len(better), len(group))
		}
	}
	writePage(out, clips)
}

func assertSweeps(path string) []*kit.Object {
	rows := kit.ReadCSV(path)
	kit.Assert(len(rows) == 24, "%s: %d sweeps", path, len(rows))
	for _, r := range rows {
		kit.Assert(r.Float("min_step_db") > 0 && r.Float("max_error_db") < .01, "%s: failed sweep", path)
	}
	return rows
}

func prefixed(row *kit.Object, prefix string, values *kit.Object) {
	for _, k := range values.Keys() {
		row.Set(prefix+k, values.Get(k))
	}
}

func filter(rows []*kit.Object, keep func(r *kit.Object) bool) []*kit.Object {
	var out []*kit.Object
	for _, r := range rows {
		if keep(r) {
			out = append(out, r)
		}
	}
	return out
}

func medianOf(rows []*kit.Object, key string) float64 {
	return kit.Median(kit.Map(rows, func(r *kit.Object) float64 { return r.Float(key) }))
}

func writePage(dir string, clips []*kit.Object) {
	page := string(kit.Must(os.ReadFile(kit.Root("scripts/pnc-study/listen.html"))))
	page = strings.ReplaceAll(page, "/*DATA*/", string(kit.Encode(clips, true)))
	kit.WriteFile(filepath.Join(dir, "listen.html"), []byte(page))
}

package pnc

import (
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strings"

	"github.com/cwbudde/algo-dsp/measure/music/align"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const (
	trainEnd  = 14400 // fits use the first 300 ms
	testStart = 19200 // scores use 400-1500 ms, clear of shifted edges
	testEnd   = 72000
	lagLimit  = 2880 // ±60 ms
	separate  = 48   // competing lags differ by at least 1 ms
)

var bandEdges = []float64{70, 150, 750, 2200, 5000, 12000}

// errorRatio is the energy of y-x relative to x.
func errorRatio(x, y []float64) float64 { return kit.Energy(kit.Sub(x, y)) / kit.Energy(x) }

func db(v float64) float64 { return kit.DB10(max(1e-24, v)) }

func windowScores(row *kit.Object, name string, train int, target, estimate []float64) {
	row.Set(name+"_train_db", db(errorRatio(target[:train], estimate[:train])))
	row.Set(name+"_test_db", db(errorRatio(target[testStart:testEnd], estimate[testStart:testEnd])))
}

// analyze fits delays and levels of three isolated notes to a recorded triad.
//
// raw, timing and fit compare against the unaltered sum, the delayed sum at
// unity gain, and the same delays with fitted nonnegative gains. Scores are
// error levels relative to the chord. The delays can absorb phase, pitch and
// microphone differences, so treat them as effective delays.
func analyze(chord []float64, solos [][]float64, train int) *kit.Object {
	kit.Assert(len(chord) == 2*kit.SampleRate && len(solos) == 3 && kit.Finite(chord),
		"expected a two-second mono chord and three matching solos")
	kit.Assert(kit.Peak(chord[:train]) > 0 && kit.Peak(chord[testStart:testEnd]) > 0, "silent analysis window")
	for _, x := range solos {
		kit.Assert(len(x) == len(chord) && kit.Finite(x) && kit.Peak(x[:train]) > 0, "invalid solo")
	}
	fit := kit.Must(align.FitParts(chord, solos,
		align.PartsConfig{Samples: train, Limit: lagLimit, Separation: separate}))
	row := kit.NewObject()
	delayed := make([][]float64, 3)
	scaled := make([][]float64, 3)
	for i, f := range fit {
		delayed[i] = align.Shift(solos[i], f.Lag)
		scaled[i] = kit.Scaled(delayed[i], f.Gain)
		n := fmt.Sprint(i + 1)
		row.Set("lag_ms_"+n, f.Lag*1000/kit.SampleRate)
		row.Set("gain_"+n, f.Gain)
		row.Set("margin_"+n, f.Margin)
		row.Set("bound_"+n, int(kit.Number(f.AtLimit)))
	}
	windowScores(row, "raw", train, chord, kit.Added(solos...))
	windowScores(row, "timing", train, chord, kit.Added(delayed...))
	windowScores(row, "fit", train, chord, kit.Added(scaled...))
	return row
}

// aligned applies the fitted delays and gains of a table row.
func aligned(row *kit.Object, solos [][]float64) [][]float64 {
	out := make([][]float64, len(solos))
	for i, x := range solos {
		n := fmt.Sprint(i + 1)
		out[i] = kit.Scaled(align.Shift(x, 48*row.Float("lag_ms_"+n)), row.Float("gain_"+n))
	}
	return out
}

func crop(x []float64) ([]float64, int) {
	start := max(0, Onset(x)-384)
	kit.Assert(start+testEnd+lagLimit <= len(x), "not enough audio after %d", start)
	return append(slices.Clone(x[start:]), make([]float64, start)...), start
}

// spectra returns magnitudes of 4096-sample frames, bins 6 to 1023.
func spectra(x []float64) [][]float64 {
	var out [][]float64
	for i := 0; i+4096 <= len(x); i += 1024 {
		out = append(out, kit.Map(kit.Spectrum(x[i:i+4096], kit.Hann(4096))[6:1024], math.Sqrt))
	}
	return out
}

func norm2(x [][]float64) float64 {
	s := 0.0
	for _, row := range x {
		s += kit.Energy(row)
	}
	return math.Sqrt(s)
}

func distance(ref, est [][]float64) float64 {
	s := 0.0
	for i, row := range ref {
		s += kit.Energy(kit.Sub(row, est[i]))
	}
	return math.Sqrt(s) / norm2(ref)
}

func levels(s [][]float64) []float64 {
	out := make([]float64, len(bandEdges)-1)
	for _, row := range s {
		for i, v := range row {
			f := float64(i+6) * kit.SampleRate / 4096
			for b := range out {
				if f >= bandEdges[b] && f < bandEdges[b+1] {
					out[b] += v * v
				}
			}
		}
	}
	return out
}

func tailDB(x []float64) float64 { return db(kit.Power(x[48000:72000]) / kit.Power(x[:9600])) }

func chordNotes(piano, register string) []string {
	switch {
	case register == "A3":
		return []string{"A3", "C4", "E4"}
	case piano == "YamahaMidi":
		return []string{"F2", "A2", "C3"}
	}
	return []string{"A2", "C3", "E3"}
}

type triad struct {
	row   *kit.Object
	chord []float64
	solos [][]float64
}

// triads pairs each chord of a register with the solos nearest in velocity.
func triads(folder, register string) []triad {
	piano := filepath.Base(folder)
	chord := loadTakes(filepath.Join(folder, register+"Chord.npz"))
	labels := chordNotes(piano, register)
	records := kit.Map(labels, func(n string) recording { return loadTakes(filepath.Join(folder, n+".npz")) })
	out := make([]triad, len(chord.take))
	kit.Parallel(len(out), 4, func(i int) {
		v := chord.v.Data[i]
		mismatch := 0
		var solos [][]float64
		var used, trims []string
		for _, r := range records {
			j := kit.ArgMin(kit.Map(r.v.Data, func(a float64) float64 { return math.Abs(a - v) }))
			x, t := crop(Clean(r.take[j]))
			solos = append(solos, x)
			used = append(used, fmt.Sprint(int(r.v.Data[j])))
			trims = append(trims, fmt.Sprint(t))
			mismatch = max(mismatch, kit.Round(math.Abs(float64(int(v)-int(r.v.Data[j])))))
		}
		y, t := crop(Clean(chord.take[i]))
		out[i] = triad{kit.NewObject(
			"piano", piano,
			"id", fmt.Sprintf("%s_%d", register, i),
			"keys", strings.Join(kit.Map(labels, func(n string) string { return fmt.Sprint(midi(n)) }), " "),
			"velocity", int(v),
			"model_velocity", kit.Round(kit.Interp(v, []float64{30, 60, 90}, []float64{32, 80, 127})),
			"solo_velocities", strings.Join(used, " "),
			"mismatch", mismatch,
			"chord_trim", t,
			"solo_trim", strings.Join(trims, " "),
		), y, solos}
	})
	return out
}

func compareTriad(t triad) *kit.Object {
	row := t.row.Clone().Update(analyze(t.chord, t.solos, trainEnd))
	fit := aligned(row, t.solos)
	combined := kit.Added(fit...)
	test := func(x []float64) [][]float64 { return spectra(x[testStart:testEnd]) }
	ref := test(t.chord)
	power := test(fit[0])
	for i := range power {
		for j := range power[i] {
			power[i][j] *= power[i][j]
		}
	}
	for _, x := range fit[1:] {
		for i, frame := range test(x) {
			for j, v := range frame {
				power[i][j] += v * v
			}
		}
	}
	for i := range power {
		power[i] = kit.Map(power[i], math.Sqrt)
	}
	row.Set("raw_spec", distance(ref, test(kit.Added(t.solos...))))
	row.Set("fit_spec", distance(ref, test(combined)))
	row.Set("power_spec", distance(ref, power))
	row.Set("tail_delta_db", tailDB(t.chord)-tailDB(combined))
	a, b := levels(ref), levels(power)
	for i := range a {
		row.Set(fmt.Sprintf("band_%.0f_delta_db", bandEdges[i]), db(a[i]/b[i]))
	}
	return row
}

func chordFolders(root string) []string {
	files := kit.Must(filepath.Glob(filepath.Join(root, "*/A2Chord.npz")))
	slices.Sort(files)
	return kit.Map(files, filepath.Dir)
}

// measureTriads writes triads.csv and the chord lists for the renderer.
func measureTriads(args []string) {
	kit.Args(args, 1, 1, "pnc triads DIR")
	var rows []*kit.Object
	for _, folder := range chordFolders(args[0]) {
		lines := ""
		n := len(rows)
		for _, register := range []string{"A2", "A3"} {
			data := triads(folder, register)
			out := make([]*kit.Object, len(data))
			kit.Parallel(len(data), 8, func(i int) { out[i] = compareTriad(data[i]) })
			for _, r := range out {
				lines += fmt.Sprintln(r.Text("id"), r.Text("keys"), r.Text("model_velocity"))
			}
			rows = append(rows, out...)
		}
		if slices.Contains(Acoustic, filepath.Base(folder)) {
			kit.WriteFile(filepath.Join(folder, "chords.txt"), []byte(lines))
		}
		fmt.Println(filepath.Base(folder), len(rows)-n)
	}
	kit.WriteCSV(filepath.Join(args[0], "triads.csv"), rows)
}

// decayTime is the time in ms until the level stays 20 dB below its peak.
func decayTime(x []float64) float64 {
	level := make([]float64, 150)
	for i := range level {
		level[i] = db(kit.Power(x[480*i : 480*(i+1)]))
	}
	peak := kit.ArgMax(level)
	for i := peak; i < len(level)-2; i++ {
		if max(level[i], level[i+1], level[i+2]) < level[peak]-20 {
			return float64(10 * i)
		}
	}
	return float64(10 * len(level))
}

// measureWindows repeats the triad fit with a short window and follows levels
// and residuals over time.
func measureWindows(args []string) {
	kit.Args(args, 1, 1, "pnc windows DIR")
	var rows []*kit.Object
	for _, folder := range chordFolders(args[0]) {
		for _, register := range []string{"A2", "A3"} {
			data := triads(folder, register)
			out := make([]*kit.Object, len(data))
			kit.Parallel(len(data), 8, func(i int) { out[i] = auditWindows(data[i]) })
			rows = append(rows, out...)
		}
	}
	kit.WriteCSV(filepath.Join(args[0], "windows.csv"), rows)
}

func auditWindows(t triad) *kit.Object {
	y := t.chord
	fit := analyze(y, t.solos, 3840)
	z := kit.Added(aligned(fit, t.solos)...)
	energy := func(x []float64, a, b int) float64 { return kit.Power(x[48*a : 48*b]) }
	out := t.row.Clone()
	out.Set("train80", fit.Get("fit_train_db"))
	out.Set("late80", fit.Get("fit_test_db"))
	out.Set("chord_drop_ms", int(decayTime(y)))
	out.Set("sum_drop_ms", int(decayTime(z)))
	for _, w := range [][2]int{{0, 80}, {150, 300}, {400, 800}, {800, 1200}, {1200, 1500}} {
		a, b := w[0], w[1]
		out.Set(fmt.Sprintf("residual_%d", a), db(errorRatio(y[48*a:48*b], z[48*a:48*b])))
		out.Set(fmt.Sprintf("level_%d", a), db(energy(y, a, b)/energy(y, 0, 80)))
		out.Set(fmt.Sprintf("delta_%d", a), db(energy(y, a, b)/energy(z, a, b)))
	}
	return out
}

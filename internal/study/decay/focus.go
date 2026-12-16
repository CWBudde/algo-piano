package decay

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// focusKeys are F4 and E5, which beat strongly in the recordings.
var focusKeys = []int{65, 76}

// correlation is the linear correlation coefficient of two signals.
func correlation(x, y []float64) float64 {
	mx, my := kit.Mean(x), kit.Mean(y)
	xy, xx, yy := 0., 0., 0.
	for i := range x {
		a, b := x[i]-mx, y[i]-my
		xy, xx, yy = xy+a*b, xx+a*a, yy+b*b
	}
	return xy / math.Sqrt(xx*yy)
}

// headroomFile is an original recording next to the prepared ones.
func headroomFile(dir string, root, layer int) string {
	prepared := kit.Must(filepath.EvalSymlinks(filepath.Join(dir, c3)))
	return filepath.Join(filepath.Dir(prepared), "raw", fmt.Sprintf("HEADROOM%%20PIANO%%20LEVEL%d%%20CLOSE%%20%d.flac", 2*layer+1, root))
}

// uncropped reproduces the transposition of the original recordings for a
// focus key, without the limit of the prepared files to a few seconds.
func uncropped(dir string, n int) [][]float64 {
	root := map[int]int{65: 66, 76: 75}[n]
	shifted := kit.Round(rate * kit.Exp2(float64(n-root)/12))
	return kit.Map(kit.Range(0, 3), func(i int) []float64 {
		// Both roots have zero onset trim in the preparation log.
		x := kit.Float32s(kit.FFmpeg(nil, "-i", headroomFile(dir, root, i), "-af",
			fmt.Sprintf("highpass=f=155,highpass=f=155,aresample=48000,asetrate=%d,aresample=48000", shifted),
			"-ac", "1", "-f", "f32le", "-"))
		ref := readStrike(recording(dir, c3, n, i))
		kit.Assert(correlation(x[:len(ref)], ref) >= .9999, "wrong source timing for %d, layer %d", n, i)
		return x[:min(len(x), 11*rate)]
	})
}

// decayLevels are 200 ms levels at some times in dB relative to the first
// 100 ms, per strike.
func decayLevels(x [][]float64, sampleRate int, t []float64) [][]float64 {
	half := sampleRate / 10
	return kit.Map(x, func(s []float64) []float64 {
		start := kit.Power(s[:half])
		return kit.Map(t, func(v float64) float64 {
			i := kit.Round(v * float64(sampleRate))
			return kit.DB10(max(kit.Power(s[i-half:i+half])/start, 1e-14))
		})
	})
}

func window(x []float64, seconds float64) []float64 {
	i := kit.Round(seconds * rate)
	return x[i-4800 : i+4800]
}

// bandPower adds the bins within reach of a frequency.
func bandPower(power []float64, hz float64, reach int) float64 {
	i := kit.Round(hz / 5)
	return kit.Sum(power[i-reach : i+reach+1])
}

// tonal reports per strike and time whether the first six partials stand out
// from the bands between them.
func tonal(x [][]float64, h, t []float64) [][]bool {
	return kit.Map(x, func(s []float64) []bool {
		return kit.Map(t, func(v float64) bool {
			frame := window(s, v)
			power := bandSpectrum(frame)
			clean := 0.
			for _, f := range h[:6] {
				signal := bandPower(power, f, 2)
				noise := (bandPower(power, f+.5*h[0], 2) + bandPower(power, f-.5*h[0], 2)) / 2
				if signal > 5*noise {
					clean += signal - noise
				}
			}
			return clean > initialPower(s)*1e-6 && clean > .15*kit.Power(frame)
		})
	})
}

// meanWhere averages the cells for which use holds.
func meanWhere(x [][]float64, use func(i, t int) bool) (mean float64, count int) {
	var v []float64
	for i, row := range x {
		for t, y := range row {
			if use(i, t) {
				v = append(v, y)
			}
		}
	}
	return kit.Mean(v), len(v)
}

func difference(a, b [][]float64) [][]float64 {
	return kit.Map(kit.Range(0, len(a)), func(i int) []float64 { return kit.Sub(a[i], b[i]) })
}

func magnitude(a [][]float64) [][]float64 { return kit.Map(a, kit.Abs) }

// focusTrials lists the approved fit and the trials at each exchange rate.
func focusTrials(dir string, n int) (names []any, dirs []string, keys []*kit.Object) {
	names, dirs, keys = []any{"approved"}, []string{dir}, []*kit.Object{approved(n)}
	for _, e := range exchanges {
		root := exchangeDir(dir, e)
		names, dirs = append(names, any(e)), append(dirs, root)
		keys = append(keys, readNote(filepath.Join(root, fmt.Sprintf("%s-%d.json", c3, n))))
	}
	return names, dirs, keys
}

// focusScore replays F4 and E5 at two rates with denser timing and tails that
// were not used before.
func focusScore(args []string) {
	kit.Args(args, 1, 1, "decay focus-score DIR > focus.csv")
	dir := args[0]
	out := newTable(os.Stdout, "midi", "rate", "exchange", "cost", "test_level", "test_partial", "dense_db", "extra_db",
		"extra_frames", "peak", "min_velocity_step_db", "max_calibration_error_db")
	for _, n := range focusKeys {
		goal := newTarget(dir, c3, n)
		x := kit.Map(kit.Range(0, 3), func(i int) []float64 { return kit.ReadPCM(recording(dir, c3, n, i)) })
		t := kit.Map(kit.Range(21, len(x[0])/4800), func(i int) float64 { return float64(i) * .1 })
		good := tonal(x, goal.h, t)
		ref := decayLevels(x, rate, t)
		names, dirs, keys := focusTrials(dir, n)
		for i, name := range names {
			play := playNote(dirs[i], n, keys[i])
			for _, sr := range []int{48000, 44100} {
				y := play(strikes, sr, 7, false)
				e := magnitude(difference(decayLevels(y, sr, t), ref))
				cells := []any{n, sr, name}
				if sr == rate {
					m, _ := goal.score(kit.Map(y, func(s []float64) []float64 { return s[:5*rate] }))
					_, cost := quality(m, m)
					cells = append(cells, rounded(5, cost, kit.Mean(kit.Column(m, testLevel)), kit.Mean(kit.Column(m, testPartials)))...)
				} else {
					cells = append(cells, "", "", "")
				}
				dense, _ := meanWhere(e, func(s, k int) bool { return good[s][k] && t[k] < 5 })
				extra, frames := meanWhere(e, func(s, k int) bool { return good[s][k] && t[k] > 5.1 })
				deviation, step, peak := checkLevels(play, sr)
				out.write(append(cells, rounded(5, dense, extra, float64(frames), peak, step, deviation)...)...)
			}
		}
	}
}

// focusLong checks the extrapolation against the uncropped recordings.
func focusLong(args []string) {
	kit.Args(args, 1, 1, "decay focus-long DIR > long.csv")
	dir := args[0]
	out := newTable(os.Stdout, append([]string{"midi", "velocity", "time", "reference", "approved"}, exchanges...)...)
	for _, n := range focusKeys {
		h := newTarget(dir, c3, n).h
		x := uncropped(dir, n)
		t := kit.Map(kit.Range(52, 101), func(i int) float64 { return float64(i) / 10 })
		ok := tonal(x, h, t)
		ref := decayLevels(x, rate, t)
		_, dirs, keys := focusTrials(dir, n)
		var curves [][][]float64
		for i, root := range dirs {
			curves = append(curves, decayLevels(noteSound(root, n, keys[i], 11), rate, t))
		}
		for s := range ref {
			for k := range t {
				if ok[s][k] {
					out.write(append([]any{n, strikes[s], t[k], kit.Decimals(ref[s][k], 4)},
						rounded(4, kit.Map(curves, func(c [][]float64) float64 { return c[s][k] })...)...)...)
				}
			}
		}
		for _, from := range []float64{0, 6.5} {
			var means []float64
			frames := 0
			for _, c := range curves {
				m, count := meanWhere(magnitude(difference(c, ref)), func(s, k int) bool { return ok[s][k] && t[k] >= from })
				means, frames = append(means, kit.Decimals(m, 2)), count
			}
			fmt.Fprintln(os.Stderr, n, frames, means)
		}
	}
}

// focusBands tracks which partial carries the late energy.
func focusBands(args []string) {
	kit.Args(args, 1, 1, "decay focus-bands DIR > bands.csv")
	dir := args[0]
	out := newTable(os.Stdout, "midi", "velocity", "source", "time", "relative_db", "fundamental_pct", "second_pct", "third_pct")
	for _, n := range focusKeys {
		h := newTarget(dir, c3, n).h
		root := exchangeDir(dir, "0.45")
		for _, s := range []struct {
			name string
			x    [][]float64
		}{
			{"source", uncropped(dir, n)},
			{"approved", noteSound(dir, n, approved(n), 10)},
			{"0.45", noteSound(root, n, readNote(filepath.Join(root, fmt.Sprintf("%s-%d.json", c3, n))), 10)},
		} {
			for _, t := range []float64{3, 4, 5.3, 7.2, 9} {
				for i, x := range s.x {
					frame := window(x, t)
					power := bandSpectrum(frame)
					total := kit.Sum(power)
					share := kit.Map(h[:3], func(f float64) float64 { return 100 * bandPower(power, f, 2) / total })
					level := kit.DB10(max(kit.Power(frame), 1e-18) / initialPower(x))
					out.write(append([]any{n, strikes[i], s.name, t}, rounded(2, append([]float64{level}, share...)...)...)...)
				}
			}
		}
	}
}

// surveyKeyboard compares the approved bank with the uncropped recordings of
// all keys.
func surveyKeyboard(args []string) {
	kit.Args(args, 1, 1, "decay keyboard-survey DIR")
	roots := kit.Map(kit.Range(0, 30), func(i int) int { return 21 + 3*i })
	roots = slices.DeleteFunc(roots, func(a int) bool { return a > 108 })
	kit.Parallel(len(roots), 4, func(i int) { surveyRoot(args[0], roots[i]) })
}

func surveyRoot(dir string, root int) {
	quiet := []string{"-threads", "1", "-filter_threads", "1"}
	raw := kit.Map(kit.Range(0, 3), func(i int) []float64 {
		x := kit.Float32s(kit.FFmpeg(nil, append(quiet, "-i", headroomFile(dir, root, i), "-af", globalfit.Rumble(root),
			"-ar", "48000", "-ac", "1", "-f", "f32le", "-")...))
		return x[max(0, globalfit.Onset(x[:min(len(x), 96000)])-4)*96:]
	})
	t := keyboardTimes
	for n := max(root-1, 21); n < min(root+2, 109); n++ {
		var x [][]float64
		var lengths, correlations []float64
		for i, s := range raw {
			if n != root {
				shifted := kit.Round(rate * kit.Exp2(float64(n-root)/12))
				s = kit.Float32s(kit.FFmpeg(kit.EncodeF32(s[:min(len(s), 13*rate)]), append(quiet, "-f", "f32le",
					"-ar", strconv.Itoa(shifted), "-ac", "1", "-i", "-", "-ar", "48000", "-f", "f32le", "-")...))
			}
			lengths = append(lengths, float64(len(s))/rate)
			padded := make([]float64, 12*rate)
			copy(padded, s)
			correlations = append(correlations, correlation(padded[:5*rate], readStrike(recording(dir, c3, n, i))))
			x = append(x, padded)
		}
		h := newTarget(dir, c3, n).h
		h = h[:min(12, max(6, int(200/h[0])))]
		h = slices.DeleteFunc(slices.Clone(h), func(f float64) bool { return f+.5*h[0] >= 23980 })
		reach := min(2, max(1, int(h[0]/25)-1))
		ok := kit.Map(x, func(s []float64) []float64 {
			return kit.Map(kit.Range(0, len(t)), func(k int) float64 {
				frame := s[9600*k : 9600*(k+1)]
				power, clean := bandSpectrum(frame), 0.
				for _, f := range h {
					signal := bandPower(power, f, reach)
					noise := (bandPower(power, f+.5*h[0], reach) + bandPower(power, f-.5*h[0], reach)) / 2
					if signal > 5*noise {
						clean += signal - noise
					}
				}
				return kit.Number(clean > initialPower(s)*1e-6 && clean > .15*kit.Power(frame))
			})
		})
		frames := make([]int, 3)
		for i, row := range ok {
			for k := range row {
				if t[k]+.1 > lengths[i] {
					row[k] = 0
				}
				frames[i] += int(row[k])
			}
		}
		ref, old := decayLevels(x, rate, t), decayLevels(noteSound(dir, n, approved(n), 12), rate, t)
		mask := kit.NewArray(ok)
		mask.Type = "|b1"
		vector := func(x []float64) kit.Array { return kit.Array{Shape: []int{len(x)}, Data: x} }
		kit.SaveNPZ(filepath.Join(dir, strconv.Itoa(n)+".npz"), []string{"ok", "ref", "old", "corr", "lengths"},
			mask, kit.NewArray(ref), kit.NewArray(old), vector(correlations), vector(lengths))
		bias, used := meanWhere(difference(old, ref), func(i, k int) bool { return ok[i][k] != 0 && t[k] >= 2 && t[k] < 8 })
		text := "-"
		if used > 0 {
			text = fmt.Sprintf("%.1f", bias)
		}
		fmt.Printf("%d %.6f %v %s\n", n, slices.Min(correlations), frames, text)
	}
}

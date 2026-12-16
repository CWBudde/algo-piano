package mx100a

import (
	"fmt"
	"math"
	"math/cmplx"
	"path/filepath"
	"slices"
	"sort"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const (
	tailSeconds = 5
	anchorTime  = 2 // index of 350 ms in TrackTimes, the reference level
	minVotes    = 3 // libraries needed for a reliable median
)

var (
	// TrackTimes are the centers of the 200 ms windows that follow partials.
	TrackTimes   = []float64{.15, .25, .35, .5, .75, 1, 1.25, 1.5, 1.75, 2, 2.4, 2.8, 3, 3.5, 4, 4.5, 4.9}
	trackWeights = []float64{.5, 1, 1, 1, 2, 1.3, 1, 1.5, 1, 1.6, 1, 1, 1.6, .8, .8, .6, .6}
	// checkTimes are the centers of the 100 ms windows that compare levels.
	checkTimes = []float64{.1, .35, .75, 1.5, 2, 3}
)

// Around returns the samples within half of a time.
func Around(x []float64, seconds float64, half int) []float64 {
	i := kit.Round(seconds * kit.SampleRate)
	return x[i-half : i+half]
}

// PowerDB converts a power ratio to dB with a floor at -140.
func PowerDB(v float64) float64 { return kit.DB10(max(v, 1e-14)) }

// AnalyzeTail follows the partials h of one recording. It returns the level
// per time and partial, the sum of reliable partials per time, and the RMS
// level at the check times, NaN where the sound is not clearly tonal.
func AnalyzeTail(path string, h []float64) (values [][]float64, tones, levels []float64) {
	const size = tailSeconds * kit.SampleRate
	x := make([]float64, size)
	copy(x, kit.ReadPCM(path))
	last := len(x)
	for last > 0 && x[last-1] == 0 {
		last--
	}
	end := second(last)
	initial := kit.RMS(x[:4800])
	kit.Assert(initial > 0, "%s is silent", path)
	x = kit.Scaled(x, 1/initial)
	// Integrate each stretched partial including its unisons. Subtract the
	// local background estimated between adjacent harmonics.
	window := kit.Hann(9600)
	norm := 2 / (9600 * kit.Energy(window))
	n := len(h)
	clean, valid := kit.Matrix(len(TrackTimes), n), make([][]bool, len(TrackTimes))
	for t, at := range TrackTimes {
		power := kit.Cumulative(kit.Scaled(kit.Spectrum(Around(x, at, 4800), window), norm))
		valid[t] = make([]bool, n)
		for o, f := range h {
			width := min(.29*h[0], max(9, f*.009))
			band := func(mid float64) float64 {
				bin := func(f float64) int { return min(4801, max(0, kit.Round(f/5))) }
				return power[bin(mid+width)] - power[bin(mid-width)]
			}
			signal, noise := band(f), (band(f-.5*h[0])+band(f+.5*h[0]))*.5
			clean[t][o] = max(signal-noise, 0)
			valid[t][o] = signal > noise*5 && clean[t][o] > 1e-7 && f < 11500 && at+.1 <= end+.0001
		}
	}
	for o := range n {
		// Stop tracking a partial after two consecutive unreliable frames.
		missing, stopped := !valid[0][o], false
		for t := 1; t < len(TrackTimes); t++ {
			now := !valid[t][o]
			stopped = stopped || missing && now
			missing = now
			valid[t][o] = valid[t][o] && !stopped
		}
	}
	ok := make([]bool, len(TrackTimes))
	for t, at := range TrackTimes {
		tone := 0.0
		for o := range n {
			if valid[t][o] {
				tone += clean[t][o]
			}
		}
		ok[t] = tone > 1e-6 && tone > .15*kit.Power(Around(x, at, 4800))
		row := kit.Fill(n, math.NaN())
		for o := range n {
			if valid[t][o] && ok[t] {
				row[o] = PowerDB(clean[t][o])
			}
		}
		values = append(values, row)
		tones = append(tones, math.NaN())
		if ok[t] {
			tones[t] = PowerDB(tone)
		}
	}
	for i, at := range checkTimes {
		level := math.NaN()
		if i == 0 && ok[0] || i > 0 && ok[sort.SearchFloat64s(TrackTimes, at)] {
			level = PowerDB(kit.Power(Around(x, at, 2400)))
		}
		levels = append(levels, level)
	}
	return values, tones, levels
}

// tails holds the decay observations of all libraries.
type tails struct {
	bands, totals, levels kit.Array
	cents, logB           []float64
}

func readTails(folder string) tails {
	z := kit.LoadNPZ(filepath.Join(folder, "observations.npz"))
	return tails{z["bands"], z["totals"], z["levels"], z["cents"].Data, z["logb"].Data}
}

func collectTails(folder string) tails {
	profiles := tunings(folder)
	cents, logB := targetScale(profiles)
	sources := readSources(here("sources.json"))
	nt, nc := len(TrackTimes), len(checkTimes)
	zeros := func(shape ...int) kit.Array {
		n := 1
		for _, s := range shape {
			n *= s
		}
		return kit.Array{Shape: shape, Data: make([]float64, n)}
	}
	out := tails{
		zeros(len(libraries), keyCount, 3, nt, orderCount), zeros(len(libraries), keyCount, 3, nt),
		zeros(len(libraries), keyCount, 3, nc), cents, logB,
	}
	for l, name := range libraries {
		kit.Parallel(keyCount, 8, func(i int) {
			k := low + i
			b := profiles[name][i][1]
			if k > topMeasured {
				b = logB[i]
			}
			h := PartialHz(k, profiles[name][i][0], b)
			for v := range 3 {
				path := filepath.Join(sources[name].folder(folder, k), fmt.Sprintf("I%d-%d.wav", k, v))
				values, tones, levels := AnalyzeTail(path, h)
				copy(out.bands.At(l).At(i).At(v).Data, slices.Concat(values...))
				copy(out.totals.At(l).At(i).At(v).Data, tones)
				copy(out.levels.At(l).At(i).At(v).Data, levels)
			}
		})
		usable := make([]int, nt)
		for i, v := range out.totals.At(l).Data {
			if !math.IsNaN(v) {
				usable[i%nt]++
			}
		}
		fmt.Println(name, "usable tones", usable)
	}
	kit.SaveNPZ(filepath.Join(folder, "observations.npz"), []string{"bands", "totals", "levels", "cents", "logb"},
		out.bands, out.totals, out.levels, kit.Array{Shape: []int{keyCount}, Data: cents}, kit.Array{Shape: []int{keyCount}, Data: logB})
	return out
}

// poolTails medians the layers within each library, then gives each library
// one vote. Values are relative to 350 ms, which retains the key balance. Data
// has the axes library, key, layer, time and features. NaN marks cells with
// fewer than three votes.
func poolTails(data []float64, features int) [][]float64 {
	nt := len(TrackTimes)
	nl := len(data) / (keyCount * 3 * nt * features)
	out := kit.Matrix(keyCount, nt*features)
	for i := range keyCount {
		for t := range nt {
			for f := range features {
				var votes []float64
				for l := range nl {
					var own []float64
					for v := range 3 {
						row := data[((l*keyCount+i)*3+v)*nt*features:]
						own = append(own, row[t*features+f]-row[anchorTime*features+f])
					}
					if m := kit.NaNMedian(own); !math.IsNaN(m) {
						votes = append(votes, m)
					}
				}
				out[i][t*features+f] = math.NaN()
				if len(votes) >= minVotes {
					out[i][t*features+f] = kit.Median(votes)
				}
			}
		}
	}
	return out
}

// fillKeys smooths over the keys and fills missing observations.
func fillKeys(x [][]float64) [][]float64 {
	return kit.Transpose(kit.Map(kit.Transpose(x), func(c []float64) []float64 {
		y, w := make([]float64, len(c)), make([]float64, len(c))
		for i, v := range c {
			w[i] = .0001
			if !math.IsNaN(v) {
				// The small ridge pulls towards zero, so scale the data.
				w[i], y[i] = 1.0001, v/1.0001
			}
		}
		return kit.Column(smoothKeys(kit.Transpose([][]float64{y}), 2, w), 0)
	}))
}

// solveDecay finds a fast and a slow rate and the share of the slow mode at
// 350 ms. The model includes the cross-term of the beating pair in each 200 ms
// measurement, rather than treating powers as additive.
func solveDecay(hz, split float64, goal, weight []float64) [3]float64 {
	shares := []float64{.015, .035, .065, .10, .155, .235, .35, .5, .68, .85}
	slows := kit.Geomspace(.16, 4.2, 21)
	beat := make([]float64, len(TrackTimes))
	for t, at := range TrackTimes {
		sinc := 1.0
		if a := math.Pi * .2 * split; a != 0 {
			sinc = math.Sin(a) / a
		}
		beat[t] = math.Cos(2*math.Pi*split*(at-.35)) * sinc
	}
	least := math.Inf(1)
	var best [3]float64
	for _, fast := range kit.Geomspace(.55, 16, 24) {
		for _, slow := range slows {
			if fast <= 1.3*slow {
				continue
			}
			decayFast, decaySlow := make([]float64, len(TrackTimes)), make([]float64, len(TrackTimes))
			for t, at := range TrackTimes {
				decayFast[t], decaySlow[t] = math.Exp(-fast*(at-.35)), math.Exp(-slow*(at-.35))
			}
			for _, share := range shares {
				power := func(t int) float64 {
					a, b := (1-share)*decayFast[t], share*decaySlow[t]
					return a*a + b*b + 2*a*b*beat[t]
				}
				ref := power(anchorTime)
				// A robust loss tolerates beat minima. Discourage implausibly
				// slow decay of very high partials with weak evidence.
				late := max(0, hz/4500-slow)
				err := .4 * late * late
				for t, w := range weight {
					if w != 0 {
						z := (PowerDB(power(t)/ref) - goal[t]) / 2
						err += w * math.Sqrt(1+z*z)
					}
				}
				if err < least {
					least, best = err, [3]float64{fast, slow, share}
				}
			}
		}
	}
	return best
}

// decayParams holds fast rate, slow rate and slow share per key and partial,
// NaN above 11.5 kHz.
type decayParams [][3][]float64

func optimizeDecay(folder string, z tails) decayParams {
	nt := len(TrackTimes)
	combined, individual := poolTails(z.totals.Data, 1), poolTails(z.bands.Data, orderCount)
	overall, series := fillKeys(combined), fillKeys(individual)
	base := load(here("continuous.json.gz"))
	out := make(decayParams, keyCount)
	kit.Parallel(keyCount, 10, func(i int) {
		k := low + i
		for p := range out[i] {
			out[i][p] = kit.Fill(orderCount, math.NaN())
		}
		h := PartialHz(k, z.cents[i], z.logB[i])
		n := 0
		for n < orderCount && h[n] < 11500 {
			n++
		}
		f := modesOf(base[k]).hz[poleCount-2*n:]
		for o := range n {
			kit.Assert(math.Abs(.77*f[o]+.23*f[n+o]-h[o]) <= 1e-8+1e-5*h[o], "key %d: partial %d has moved", k, o+1)
			goal, weight := make([]float64, nt), make([]float64, nt)
			for t := range nt {
				// When a partial disappears, do not infer a shelf from
				// background noise.
				confidence := 0.0
				if !math.IsNaN(individual[i][t*orderCount+o]) {
					confidence = .8
				}
				goal[t] = series[i][t*orderCount+o]*confidence + overall[i][t]*(1-confidence)
				if !math.IsNaN(combined[i][t]) {
					weight[t] = trackWeights[t] * .32
					if confidence > 0 {
						weight[t] = trackWeights[t]
					}
				}
			}
			for p, v := range solveDecay(h[o], f[n+o]-f[o], goal, weight) {
				out[i][p][o] = v
			}
		}
	})
	// Penalize differences across neighboring keys in log loss and log odds.
	for o := range orderCount {
		var keys []int
		var rows [][]float64
		for i := range out {
			if s := out[i][2][o]; !math.IsNaN(s) {
				keys = append(keys, i)
				rows = append(rows, []float64{math.Log(out[i][0][o]), math.Log(out[i][1][o]), math.Log(s / (1 - s))})
			}
		}
		for j, row := range smoothKeys(rows, 2, nil) {
			odds := math.Exp(row[2])
			out[keys[j]][0][o], out[keys[j]][1][o], out[keys[j]][2][o] = math.Exp(row[0]), math.Exp(row[1]), odds/(1+odds)
		}
	}
	a := kit.Array{Shape: []int{keyCount, 3, orderCount}}
	for i := range out {
		a.Data = append(a.Data, slices.Concat(out[i][:]...)...)
	}
	kit.SaveNPY(filepath.Join(folder, "params.npy"), a)
	return out
}

// refitDecay installs the two decay components of each partial. Gain and onset
// in dB correct the sustained level and its handover from the attack.
func refitDecay(note *kit.Object, params [3][]float64, adjust bool, gain, onset float64) *kit.Object {
	m := modesOf(note)
	n := len(kit.Present(params[0]))
	start := poleCount - 2*n
	old := m.part(start, poleCount)
	tail := modes{hz: old.hz, rate: slices.Concat(params[0][:n], params[1][:n]), c: make([][]complex128, 2*n)}
	for o := range n {
		// Treat a resolved beat as a change of phase, not instantaneous damping.
		turn := cmplx.Rect(1, 2*math.Pi*(old.hz[n+o]-old.hz[o])*.35)
		share := complex(params[2][o], 0)
		tail.c[o], tail.c[n+o] = make([]complex128, 3), make([]complex128, 3)
		for v := range 3 {
			phasor := old.c[o][v]*complex(math.Exp(-.35*old.rate[o]), 0) +
				old.c[n+o][v]*complex(math.Exp(-.35*old.rate[n+o]), 0)*turn
			tail.c[o][v] = (1 - share) * phasor * complex(math.Exp(.35*tail.rate[o]), 0)
			tail.c[n+o][v] = share * phasor / turn * complex(math.Exp(.35*tail.rate[n+o]), 0)
		}
	}
	for v := range 3 {
		// Bound back-extrapolation of the highest, very fast modes.
		g := min(1, 2*layerNorm(old.c, v)/layerNorm(tail.c, v))
		if adjust {
			g *= kit.FromDB(gain)
		}
		for p := range tail.c {
			tail.c[p][v] *= complex(g, 0)
		}
	}
	// Reproject only the change in sustain onto the existing short-lived
	// modes. Frequencies, attack onset, delays and mode count stay fixed.
	before, after := old.synthesize(), tail.synthesize()
	y := kit.Matrix(3, attackFrames)
	for v := range y {
		for i := range y[v] {
			y[v][i] = (before[v][i] - after[v][i]) * (1 - handover(i))
		}
	}
	if adjust {
		for v, x := range m.synthesize() {
			for i, a := range x {
				d := (second(i) - .103) / .031
				y[v][i] += a * (kit.FromDB(onset) - 1) * math.Exp(-.5*d*d)
			}
		}
	}
	for p, c := range projectAttack(m.hz[:start], m.rate[:start], y) {
		for v := range c {
			m.c[p][v] += c[v]
		}
	}
	m.c = append(m.c[:start:start], tail.c...)
	m.rate = append(m.rate[:start:start], tail.rate...)
	return m.note(note)
}

func makeDecay(params decayParams, gain, onset []float64) bank {
	base := load(here("continuous.json.gz"))
	notes := make([]*kit.Object, keyCount)
	kit.Parallel(keyCount, 8, func(i int) {
		if gain == nil {
			notes[i] = refitDecay(base[low+i], params[i], false, 0, 0)
		} else {
			notes[i] = refitDecay(base[low+i], params[i], true, gain[i], onset[i])
		}
	})
	out := bank{}
	for i, n := range notes {
		out[low+i] = n
	}
	return out
}

// heldLevels returns the level of isolated, held strikes at the check times
// relative to the first 100 ms, per key and layer.
func heldLevels(folder string, b bank) keyed {
	var out keyed
	samples := int(kit.SampleRate * (checkTimes[len(checkTimes)-1] + .05))
	// Batch by octave to bound memory when replaying the long tails.
	for keys := range slices.Chunk(b.keys(), 12) {
		jobs := kit.Map(keys, func(k int) kit.Job {
			return kit.Job{Model: "modal", Note: k, Key: b[k], Vel: velocities, Rate: kit.SampleRate, Samples: samples}
		})
		for _, strikes := range kit.Render(filepath.Join(folder, "render"), jobs) {
			out = append(out, kit.Map(strikes, func(x []float64) []float64 {
				initial := kit.Power(x[:4800])
				return kit.Map(checkTimes, func(t float64) float64 { return PowerDB(kit.Power(Around(x, t, 2400)) / initial) })
			}))
		}
	}
	return out
}

// referenceLevels medians the libraries where at least three are reliable.
func referenceLevels(levels kit.Array) keyed {
	out := newKeyed(keyCount, 3, len(checkTimes))
	for i := range out {
		for v := range out[i] {
			for t := range out[i][v] {
				var votes []float64
				for l := range levels.Len() {
					votes = append(votes, levels.At(l).At(i).At(v).Data[t])
				}
				votes = kit.Present(votes)
				out[i][v][t] = math.NaN()
				if len(votes) >= minVotes {
					out[i][v][t] = kit.Median(votes)
				}
			}
		}
	}
	return out
}

func orZero(v float64) float64 {
	if math.IsNaN(v) {
		return 0
	}
	return v
}

// fitDecay fits two independently damped, beating components to all sustained
// partials.
func fitDecay(args []string) {
	kit.Args(args, 1, 1, "mx100a long-decay SCRATCH")
	folder := args[0]
	z := collectTails(folder)
	params := optimizeDecay(folder, z)
	measured := heldLevels(folder, makeDecay(params, nil, nil))
	// Correct register-wide drift from the finite pole budget and phase
	// interference.
	ref := referenceLevels(z.levels)
	gain, onset := make([][]float64, keyCount), make([]float64, keyCount)
	for i := range ref {
		residual := kit.Map(kit.Range(0, len(checkTimes)), func(t int) float64 {
			return kit.NaNMedian(kit.Map([]int{0, 1, 2}, func(v int) float64 { return ref[i][v][t] - measured[i][v][t] }))
		})
		gain[i] = []float64{orZero(kit.NaNMedian(residual[1:]))}
		onset[i] = kit.Clip(orZero(residual[0])*1.1, -1.5, 3.5)
	}
	level := kit.Map(kit.Column(smoothKeys(gain, 2, nil), 0), func(g float64) float64 { return kit.Clip(g, -2, 9) })
	b := makeDecay(params, level, onset)
	// Preserve the exact previous 200 ms strike level at each velocity.
	exe := filepath.Join(folder, "render")
	goal := kit.Map(render(exe, load(here("continuous.json.gz")), kit.SampleRate, true), func(key [][]float64) []float64 {
		return kit.Map(key, func(s []float64) float64 { return math.Sqrt(s[0]) })
	})
	calibrate(exe, b, goal)
	b.save(filepath.Join(folder, "long-decay.json.gz"))
}

// checkDecay compares packed banks at six offsets with the references.
func checkDecay(args []string) {
	kit.Args(args, 2, 2, "mx100a decay-check SCRATCH REVISED.json.gz")
	folder := args[0]
	previous, current := load(here("continuous.json.gz")), load(args[1])
	kit.Assert(len(current) == keyCount, "expected 88 keys")
	for k := range current {
		a, b := modesOf(previous[k]), modesOf(current[k])
		kit.Assert(slices.Equal(a.hz, b.hz) && slices.Min(b.rate) > 0, "key %d: frequencies or rates", k)
	}
	ref := referenceLevels(readTails(folder).levels)
	old, revised := heldLevels(folder, previous), heldLevels(folder, current)
	for _, r := range [][2]int{{21, 48}, {48, 60}, {60, 72}, {72, 84}, {84, 109}, {21, 109}} {
		at := func(x keyed, f func(value, ref float64) float64) [][]float64 {
			out := make([][]float64, len(checkTimes))
			for i := r[0] - low; i < r[1]-low; i++ {
				for v := range 3 {
					for t := range out {
						if !math.IsNaN(ref[i][v][t]) {
							out[t] = append(out[t], f(x[i][v][t], ref[i][v][t]))
						}
					}
				}
			}
			return out
		}
		rounded := func(f func([]float64) float64) func([]float64) float64 {
			return func(x []float64) float64 {
				if len(x) == 0 {
					return math.NaN()
				}
				return kit.Decimals(f(x), 2)
			}
		}
		value := func(v, _ float64) float64 { return v }
		fmt.Println(r[0], r[1]-1, "valid", kit.Map(at(ref, value), func(x []float64) int { return len(x) }))
		for i, x := range []keyed{ref, old, revised} {
			fmt.Println([]string{"reference", "previous", "new"}[i], kit.Map(at(x, value), rounded(kit.Median)), "MAE",
				kit.Map(at(x, func(v, ref float64) float64 { return math.Abs(v - ref) }), rounded(kit.Mean)))
		}
	}
	var rows [][]any
	for i := range keyCount {
		for j, v := range velocities {
			for t, at := range checkTimes {
				row := []any{low + i, v, at}
				for _, x := range []keyed{ref, old, revised} {
					if math.IsNaN(x[i][j][t]) {
						row = append(row, "")
					} else {
						row = append(row, kit.Decimals(x[i][j][t], 4))
					}
				}
				rows = append(rows, row)
			}
		}
	}
	kit.WriteTable(filepath.Join(folder, "decay.csv"),
		[]string{"key", "velocity", "seconds", "reference_db", "previous_db", "new_db"}, rows)
}

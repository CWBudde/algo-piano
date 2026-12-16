package decay

import (
	"fmt"
	"math"
	"math/cmplx"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-dsp/measure/partials"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// beatTimes are the centers of the demodulation windows, every 50 ms.
var beatTimes = kit.Map(kit.Range(4, 215), func(i int) float64 { return float64(i) / 20 })

// envelopes demodulates partials relative to the first 100 ms of a strike, in
// 250 ms windows. The result has the axes partial and time.
func envelopes(x, hz []float64) [][]complex128 {
	x = kit.Scaled(x, 1/math.Sqrt(initialPower(x)))
	centers := kit.Map(beatTimes, func(t float64) int { return kit.Round(t * rate) })
	return kit.Map(hz, func(f float64) []complex128 {
		return kit.Must(partials.Demodulate(x, f, rate, centers, kit.Hann(rate/4)))
	})
}

func envelopeDB(z complex128) float64 { return kit.DB20(cmplx.Abs(z) / math.Sqrt2) }

// beatSpectrum lists the three strongest components after two seconds, as
// frequency and level relative to the strongest.
func beatSpectrum(z []complex128, hz float64) (peaks, levels []float64) {
	const points = 4000 // 5 mHz
	var late []complex128
	for i, t := range beatTimes {
		if t > 2 {
			late = append(late, z[i])
		}
	}
	w := kit.Hann(len(late))
	magnitude := make([]float64, points)
	for i := range magnitude {
		sum := complex(0, 0)
		for j, v := range late {
			sin, cos := math.Sincos(-2 * math.Pi * float64((i-points/2)*j%points) / points)
			sum += v * complex(w[j]*cos, w[j]*sin)
		}
		magnitude[i] = cmplx.Abs(sum)
	}
	var found []int
	for i := 1; i < points-1; i++ {
		if magnitude[i] > magnitude[i-1] && magnitude[i] > magnitude[i+1] {
			found = append(found, i)
		}
	}
	sort.SliceStable(found, func(a, b int) bool { return magnitude[found[a]] > magnitude[found[b]] })
	top := slices.Max(magnitude)
	for _, i := range found[:min(3, len(found))] {
		peaks, levels = append(peaks, hz+float64(i-points/2)*.005), append(levels, kit.DB20(magnitude[i]/top))
	}
	return peaks, levels
}

type event struct {
	name     string
	from, to float64
}

// beatSource measures dips and crests of low partials in the uncropped
// recordings.
func beatSource(args []string) {
	kit.Args(args, 1, 1, "decay beat-source DIR > beat_source.csv")
	out := newTable(os.Stdout, "midi", "velocity", "partial", "event", "time_s", "db", "residual_deg", "hz1", "hz2", "hz3", "rel2_db", "rel3_db")
	for _, plan := range []struct {
		n, partial int
		events     []event
	}{
		{65, 2, []event{{"dip1", 2.6, 3.3}, {"crest1", 3.6, 4.2}, {"dip2", 4.4, 5}, {"crest2", 5.2, 6}}},
		{65, 3, []event{{"crest1", 2.6, 3.4}, {"dip2", 4.1, 5.05}}},
		{76, 1, []event{{"dip1", 2.6, 3.3}, {"crest1", 3.3, 3.9}, {"dip2", 5, 5.6}, {"crest2", 7, 7.8}}},
	} {
		hz := newTarget(args[0], c3, plan.n).h[plan.partial-1]
		for i, x := range uncropped(args[0], plan.n) {
			z := envelopes(x, []float64{hz})[0]
			peaks, levels := beatSpectrum(z, hz)
			kit.Assert(len(peaks) == 3, "fewer than three components at %.1f Hz", hz)
			// Phase relative to a stationary sinusoid at the strongest late
			// component.
			residual := make([]complex128, len(z))
			for j, t := range beatTimes {
				residual[j] = z[j] * cmplx.Rect(1, -2*math.Pi*(peaks[0]-hz)*t)
			}
			for _, e := range plan.events {
				sign := -1.
				if strings.HasPrefix(e.name, "dip") {
					sign = 1
				}
				best, low := 0, math.Inf(1)
				for j, t := range beatTimes {
					if v := sign * envelopeDB(z[j]); t >= e.from && t <= e.to && v < low {
						best, low = j, v
					}
				}
				angle := cmplx.Phase(residual[best+3]*cmplx.Conj(residual[best-3])) * 180 / math.Pi
				row := []any{plan.n, strikes[i], plan.partial, e.name, beatTimes[best], kit.Decimals(envelopeDB(z[best]), 2), kit.Decimals(angle, 1)}
				row = append(append(row, rounded(3, peaks...)...), rounded(1, levels[1:]...)...)
				out.write(row...)
			}
		}
	}
}

// beatEvents measures all renders at the times of dips and crests in the
// recordings.
func beatEvents(args []string) {
	kit.Args(args, 1, 1, "decay beat-events DIR > events.csv")
	dir := args[0]
	rows := kit.ReadCSV(here("beat_source.csv"))
	out := newTable(os.Stdout, "midi", "velocity", "partial", "event", "time_s", "source", "approved", "seed", "experiment")
	root := exchangeDir(dir, "0.45")
	for _, n := range focusKeys {
		h := newTarget(dir, c3, n).h[:3]
		name := fmt.Sprintf("%s-%d.json", c3, n)
		var data [][][][]complex128 // render, strike, partial, time
		for _, r := range []struct {
			dir string
			key *kit.Object
		}{{dir, approved(n)}, {root, readNote(filepath.Join(dir, "seed", name))}, {root, readNote(filepath.Join(root, name))}} {
			data = append(data, kit.Map(noteSound(r.dir, n, r.key, 11), func(x []float64) [][]complex128 { return envelopes(x, h) }))
		}
		for _, r := range rows {
			if r.Int("midi") != n {
				continue
			}
			strike := slices.Index(strikes, r.Int("velocity"))
			time := kit.ArgMin(kit.Map(beatTimes, func(t float64) float64 { return math.Abs(t - r.Float("time_s")) }))
			cells := []any{n, r.Get("velocity"), r.Get("partial"), r.Get("event"), r.Get("time_s"), r.Get("db")}
			for _, d := range data {
				cells = append(cells, kit.Decimals(envelopeDB(d[strike][r.Int("partial")-1][time]), 2))
			}
			out.write(cells...)
		}
	}
}

const beatSeconds = 8.5

// beatGrid skips historical test centers and further late checkpoints.
var beatGrid = func() []float64 {
	var t []float64
	for i := 16; i < 85; i++ {
		if !slices.Contains([]int{24, 30, 40, 49, 57, 66, 75, 82}, i) {
			t = append(t, float64(i)/10)
		}
	}
	return t
}()

// trajectory follows the level and the lowest three partials of a strike.
type trajectory struct {
	level  []float64
	bands  [][]float64 // per time and partial, including unisons and local noise
	clear  [][]bool    // whether a partial stands out from its surroundings
	phases [][]complex128
}

func trajectoryOf(x, t, h []float64) trajectory {
	var out trajectory
	start := initialPower(x)
	w := kit.Hann(9600)
	var unit [][]complex128
	for _, v := range t {
		frame := window(x, v)
		out.level = append(out.level, kit.DB10(max(kit.Power(frame)/start, 1e-14)))
		// Retain only the bins around each partial.
		bins := kit.RFFT(kit.Windowed(frame, w), 9600)
		power := func(hz float64) float64 {
			i, sum := kit.Round(hz/5), 0.
			for _, b := range bins[i-2 : i+3] {
				sum += real(b)*real(b) + imag(b)*imag(b)
			}
			return sum * 2 / (9600 * kit.Energy(w)) / start
		}
		band, ok, z := make([]float64, 3), make([]bool, 3), make([]complex128, 3)
		for o, f := range h[:3] {
			p := power(f)
			band[o], ok[o] = kit.DB10(max(p, 1e-14)), p > 5*(power(f-.5*h[0])+power(f+.5*h[0]))/2
			c := bins[kit.Round(f/5)] * cmplx.Rect(1, -2*math.Pi*v*f)
			z[o] = c / complex(max(cmplx.Abs(c), 1e-14), 0)
		}
		out.bands, out.clear, unit = append(out.bands, band), append(out.clear, ok), append(unit, z)
	}
	// A centered second phase difference cancels static phase and carrier
	// detuning. Only compare symmetric windows spanning the same time.
	for i := 1; i < len(t)-1; i++ {
		out.phases = append(out.phases, kit.Map(kit.Range(0, 3), func(o int) complex128 {
			c := cmplx.Conj(unit[i][o])
			return unit[i+1][o] * unit[i-1][o] * c * c
		}))
	}
	return out
}

// beatTarget compares held notes with a recording including their beating.
type beatTarget struct {
	*target
	n           int
	phaseWeight float64
	lead        int // partial with the strongest beat
	source      []trajectory
	base        [][]float64
}

func newBeatTarget(dir string, n int, phaseWeight float64) *beatTarget {
	b := &beatTarget{target: newTarget(dir, c3, n), n: n, phaseWeight: phaseWeight}
	if n == 65 {
		b.lead = 1
	}
	b.source = kit.Map(uncropped(dir, n), func(x []float64) trajectory { return trajectoryOf(x, beatGrid, b.h) })
	b.base = matrix(kit.ReadObject(filepath.Join(dir, "seed", fmt.Sprintf("%s-%d.json", c3, n))), "base")
	return b
}

// floored adds a soft measurement floor that keeps a quiet null from
// dominating.
func floored(db float64) float64 { return kit.DB10(math.Pow(10, db/10) + math.Pow(10, -5.8)) }

// trial scores 8.5 seconds of one candidate.
func (b *beatTarget) trial(key *kit.Object, wave [][]float64) trial {
	m, r := b.score(kit.Map(wave, func(x []float64) []float64 { return x[:5*rate] }))
	addPenalty(r, m, b.base, [3]float64{.003, .009, .20}, [3]float64{350, 300, 9}, 4)
	cost := 0.
	for i, x := range wave {
		y, ref := trajectoryOf(x, beatGrid, b.h), b.source[i]
		valid := func(k, o int) bool { return ref.clear[k][o] && ref.bands[k][o] > -58 }
		err := func(k, o int) float64 { return floored(y.bands[k][o]) - floored(ref.bands[k][o]) }
		add := func(ok bool, weight float64, v func() float64) {
			if ok {
				r[i] = append(r[i], weight*v())
			} else {
				r[i] = append(r[i], 0)
			}
		}
		for k := range beatGrid {
			any := valid(k, 0) || valid(k, 1) || valid(k, 2)
			add(any && ref.level[k] > -58, .105, func() float64 { return y.level[k] - ref.level[k] })
			add(valid(k, b.lead), .115, func() float64 { return err(k, b.lead) })
			// Fit changes across the null as well as levels. The spacing of
			// 0.3 to 0.5 s distinguishes rising and falling flanks.
			add(k >= 3 && valid(k, b.lead) && valid(k-min(k, 3), b.lead), .12, func() float64 { return err(k, b.lead) - err(k-3, b.lead) })
			add(b.n == 65 && valid(k, 1) && valid(k, 2), .09, func() float64 { return err(k, 1) - err(k, 2) })
			for o := range 3 {
				add(valid(k, o), .045, func() float64 { return err(k, o) })
			}
		}
		if b.phaseWeight > 0 {
			for k, p := range y.phases {
				even := math.Abs(beatGrid[k+2]-2*beatGrid[k+1]+beatGrid[k]) < 1e-6
				ok := even && valid(k, b.lead) && valid(k+1, b.lead) && valid(k+2, b.lead)
				d := p[b.lead] - ref.phases[k][b.lead]
				add(ok, b.phaseWeight, func() float64 { return real(d) })
				add(ok, b.phaseWeight, func() float64 { return imag(d) })
			}
		}
		// Select by the early spectral and level fit plus the terms of the
		// Jacobian. No late test data enter here.
		cost += kit.Energy(r[i]) / float64(len(wave))
	}
	return trial{key: key, measures: m, cost: cost, residual: r}
}

// beatFit optimizes the beating of a held note with the second polarization.
func beatFit(args []string) {
	kit.Args(args, 3, 4, "decay beat-fit DIR KEY STEPS [phase]")
	dir, n, steps := args[0], kit.Must(strconv.Atoi(args[1])), kit.Must(strconv.Atoi(args[2]))
	const orders = 3
	phase, weight, name := len(args) > 3, 0., "fit"
	if phase {
		weight, name = 1.4, "phase"
	}
	root := exchangeDir(dir, "0.45")
	seed := readNote(filepath.Join(dir, "seed", fmt.Sprintf("%s-%d.json", c3, n)))
	b := newBeatTarget(dir, n, weight)
	evaluate := func(points [][]float64) []trial {
		return batches(root, n, 4, beatSeconds, points, func(x []float64) *kit.Object { return moved(seed, x, orders) }, b.trial)
	}
	x := make([]float64, loopParams+3*6*orders)
	best := evaluate([][]float64{x})[0]
	if phase {
		// Start with a unison spacing close to the observed dominant pair by
		// changing only the relative tuning. The seed remains eligible.
		pair := .13
		if n == 76 {
			pair = .29
		}
		loops := seed.Rows("Loops")
		gap := loops[0][0] - loops[2][0]
		sign := 0.
		if gap != 0 {
			sign = math.Copysign(1, gap)
		}
		x[0] = (sign*pair - gap) / .16
		x[2] = -x[0]
	}
	valid, _ := quality(best.measures, b.base)
	kit.Assert(valid, "the seed violates a guard")
	fmt.Println(n, "seed", best.cost)
	search(x, 6*orders, evaluate, steps, func(step int, t trial) {
		if valid, _ := quality(t.measures, b.base); valid && t.cost < best.cost {
			best = t
			fmt.Printf("%d %d %.3f %.3f\n", n, step, t.cost, kit.Map(kit.Transpose(t.measures), kit.Mean))
		}
	})
	kit.WriteJSON(filepath.Join(dir, fmt.Sprintf("%s-%d.json", name, n)), kit.NewObject("key", best.key, "score", best.measures, "cost", best.cost))
}

// beatVerify calibrates the best trial and compares beat trajectories at two
// sample rates.
func beatVerify(args []string) {
	kit.Args(args, 1, 1, "decay beat-verify DIR")
	dir := args[0]
	var rows [][]any
	for _, n := range focusKeys {
		rows = append(rows, verifyBeats(dir, n)...)
	}
	kit.WriteTable(filepath.Join(dir, "metrics.csv"), []string{
		"midi", "velocity", "version", "attack", "spectrum", "mid", "train_level", "train_partial",
		"test_level", "test_partial", "beyond_8_5", "beat_change", "ratio_2_3",
	}, rows)
}

func verifyBeats(dir string, n int) [][]any {
	root := exchangeDir(dir, "0.45")
	b := newBeatTarget(dir, n, 1.4)
	name := fmt.Sprintf("%s-%d.json", c3, n)
	methods := []string{strings.TrimSuffix(name, ".json"), fmt.Sprintf("fit-%d", n), fmt.Sprintf("phase-%d", n)}
	keys := []*kit.Object{readNote(filepath.Join(dir, "seed", name)), readNote(filepath.Join(dir, methods[1]+".json")), readNote(filepath.Join(dir, methods[2]+".json"))}
	costs := make([]float64, len(keys))
	for i, y := range renderNotes(root, n, keys, strikes, rate, beatSeconds, false) {
		t := b.trial(keys[i], y)
		costs[i] = t.cost
		if valid, _ := quality(t.measures, b.base); !valid {
			costs[i] = math.Inf(1)
		}
	}
	fmt.Println(n, "seed, shape, phase costs", costs)
	best := kit.ArgMin(costs)
	kit.Assert(!math.IsInf(costs[best], 0), "no valid trial for %d", n)
	key := keys[best]
	play := playNote(root, n, key)
	for _, c := range []int{1, 0} {
		c := corrections[c]
		key.Set(c.field, calibrated(key, c.field, play, c.rate))
		deviation, step, peak := checkLevels(play, c.rate)
		kit.Assert(deviation < .01 && step > 0 && peak < 1, "%d at %d Hz: deviation %g, step %g, peak %g", n, c.rate, deviation, step, peak)
		y := play(tailVelocities, c.rate, 11, false)
		kit.Assert(peakOf(y) < 1 && ringing(y, c.rate) <= .1, "peak or ringing of %d at %d Hz", n, c.rate)
		fmt.Println(n, c.rate, "gain error, min step, peak, end", deviation, step, peakOf(y), kit.DB10(ringing(y, c.rate)))
	}
	kit.WriteJSON(filepath.Join(root, name), kit.NewObject("key", key, "method", methods[best]))

	t := kit.Map(kit.Range(16, 101), func(i int) float64 { return float64(i) / 10 })
	x := uncropped(dir, n)
	ok := tonal(x, b.h, t)
	source := kit.Map(x, func(s []float64) trajectory { return trajectoryOf(s, t, b.h) })
	var rows [][]any
	for _, v := range []struct {
		name, dir string
		key       *kit.Object
	}{{"approved", dir, approved(n)}, {"seed", root, keys[0]}, {"experiment", root, key}} {
		wave := noteSound(v.dir, n, v.key, 11)
		m := b.trial(v.key, wave).measures
		valid, _ := quality(m, b.base)
		kit.Assert(valid, "%s of %d violates a guard", v.name, n)
		var changes []float64
		later := 0
		for i, s := range wave {
			y, ref := trajectoryOf(s, t, b.h), source[i]
			// Compare changes across 300 ms, rather than counting a constant
			// gain offset as a timing error. Ignore unreliable bands.
			var beyond, change, ratio []float64
			for k := range t {
				e := kit.Sub(y.bands[k], ref.bands[k])
				if ok[i][k] && t[k] > 8.5 {
					beyond = append(beyond, math.Abs(y.level[k]-ref.level[k]))
				}
				valid := func(k int) bool { return ref.clear[k][b.lead] && ref.bands[k][b.lead] > -58 }
				if k >= 3 && valid(k) && valid(k-3) {
					change = append(change, math.Abs(e[b.lead]-(y.bands[k-3][b.lead]-ref.bands[k-3][b.lead])))
				}
				if n == 65 && ref.clear[k][1] && ref.clear[k][2] && min(ref.bands[k][1], ref.bands[k][2]) > -52 && t[k] < 5 {
					ratio = append(ratio, math.Abs(e[1]-e[2]))
				}
			}
			later += len(beyond)
			changes = append(changes, change...)
			rows = append(rows, append([]any{n, strikes[i], v.name}, rounded(5, append(slices.Clone(m[i][attack:threeSeconds]), kit.Mean(beyond), kit.Mean(change), kit.Mean(ratio))...)...))
		}
		means := kit.Map(kit.Transpose(m)[attack:threeSeconds], kit.Mean)
		fmt.Printf("%d %s first five sec %.3f later %d shape %v\n", n, v.name, means, later, kit.Mean(changes))
	}
	return rows
}

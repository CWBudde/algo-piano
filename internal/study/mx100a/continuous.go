package mx100a

import (
	"fmt"
	"math"
	"math/cmplx"
	"path/filepath"
	"slices"
	"sort"

	"github.com/cwbudde/algo-dsp/measure/partials"
	"github.com/cwbudde/algo-dsp/stats/smooth"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"gonum.org/v1/gonum/mat"
)

const (
	poleCount    = 144
	orderCount   = 24
	attackFrames = 7680 // 160 ms
	handoverFrom = .055 // seconds, start of the fade from attack to free modes
)

// attackTaper follows the first 16 ms of the player's fade-in.
var attackTaper = func() []float64 {
	x := make([]float64, attackFrames)
	for i := range x {
		t := min(1, float64(i)/(.016*kit.SampleRate))
		x[i] = t * t * t * (4 - 3*t + 14*t*t*(1-t)*(1-t))
	}
	return x
}()

// smoothKeys minimizes squared error plus squared jumps between semitones for
// each column.
func smoothKeys(y [][]float64, penalty float64, weights []float64) [][]float64 {
	return kit.Transpose(kit.Map(kit.Transpose(y), func(c []float64) []float64 {
		return kit.Must(smooth.Whittaker(c, weights, smooth.Penalty{Order: 1, Strength: penalty}))
	}))
}

// targetScale predicts cents and log2 stretch for the whole instrument.
func targetScale(profiles map[string]tuning) (cents, logB []float64) {
	fit := func(column, n int) []float64 {
		prior := pitchCurve(kit.Map(libraries, func(m string) []float64 { return kit.Column(profiles[m][:n], column) }))
		return shifted(prior, anchorShift(kit.Column(profiles[target], column), prior))
	}
	cents, logB = fit(0, keyCount), fit(1, topMeasured-low+1)
	// Above E5 the comb estimator is unreliable. Continue the end slope,
	// gradually leveling off. Only a few partials remain in band here.
	n := len(logB)
	last, slope := logB[n-1], (logB[n-1]-logB[n-7])/6
	for e := 1; n+e <= keyCount; e++ {
		logB = append(logB, last+slope*20*(1-math.Exp(-float64(e)/20)))
	}
	return cents, logB
}

// PartialHz lists stretched partials of a key from cents and log2 of the
// inharmonicity.
func PartialHz(k int, cents, logB float64) []float64 {
	return partials.Series(kit.PitchHz(k)*kit.Exp2(cents/1200), kit.Exp2(logB), orderCount)
}

// partialEnvelopes returns partial levels in windows centered at 50, 350 and
// 750 ms relative to the first window, and the total loss, per layer.
func partialEnvelopes(x [][]float64, hz []float64) (levels [][][]float64, total [][]float64) {
	edges := []int{}
	edge := func(f float64) { edges = append(edges, min(1200, max(0, kit.Round(f/10)))) }
	edge(hz[0] / 2)
	for i := 1; i < len(hz); i++ {
		edge((hz[i] + hz[i-1]) / 2)
	}
	edge(hz[len(hz)-1] + hz[0]/2)
	for _, s := range x {
		var level [][]float64
		var sum []float64
		first := 0.0
		for w, at := range []int{0, 3, 7} {
			segment := s[4800*at : 4800*(at+1)]
			power := kit.Cumulative(kit.Spectrum(segment, kit.Hann(4800)))
			if w == 0 {
				first = power[1200]
			}
			row := make([]float64, len(hz))
			for i := range row {
				row[i] = kit.DB10(1e-8 + (power[edges[i+1]]-power[edges[i]])/first)
			}
			level = append(level, row)
			sum = append(sum, kit.DB10(kit.Power(segment)/kit.Power(s[:4800])+1e-9))
		}
		levels, total = append(levels, level), append(total, sum)
	}
	return levels, total
}

// attackTargets predicts the attack features per key, and smooths the typical
// partial levels and total losses of the libraries.
func attackTargets(folder string, profiles map[string]tuning, logB []float64) (goal keyed, partial [][][][]float64, totals keyed) {
	sources := readSources(here("sources.json"))
	attack := map[string]keyed{}
	var allPartials [][][][][]float64
	var allTotals []keyed
	for _, name := range append(slices.Clone(libraries), target) {
		keys := keysOf(name)
		attack[name] = make(keyed, len(keys))
		ps, ts := make([][][][]float64, len(keys)), make(keyed, len(keys))
		kit.Parallel(len(keys), 8, func(i int) {
			k := keys[i]
			x := layers(sources[name].folder(folder, k), k)
			attack[name][i] = describe(x, k)
			if name != target {
				b := profiles[name][i][1]
				if k > topMeasured {
					b = logB[i]
				}
				ps[i], ts[i] = partialEnvelopes(x, PartialHz(k, profiles[name][i][0], b))
			}
		})
		if name != target {
			allPartials, allTotals = append(allPartials, ps), append(allTotals, ts)
		}
	}
	training := kit.Map(libraries, func(d string) keyed { return attack[d] })
	pooled, _, personal := predictAttacks(training, observedIndices(), attack[target])
	goal = personal
	for i := range goal {
		for v := range goal[i] {
			for f := range goal[i][v] {
				// Keep the more reliable pooled shape, with the instrument's
				// velocity tilt.
				if f != brightness {
					goal[i][v][f] = .75*pooled[i][v][f] + .25*personal[i][v][f]
				}
			}
		}
	}
	// Dataset medians alone are noisy at individual keys.
	flat, flatTotal := kit.Matrix(keyCount, 9*orderCount), kit.Matrix(keyCount, 9)
	for i := range keyCount {
		for v := range 3 {
			for w := range 3 {
				flatTotal[i][3*v+w] = kit.Median(kit.Map(allTotals, func(t keyed) float64 { return t[i][v][w] }))
				for o := range orderCount {
					flat[i][(3*v+w)*orderCount+o] = kit.Median(kit.Map(allPartials,
						func(p [][][][]float64) float64 { return p[i][v][w][o] }))
				}
			}
		}
	}
	flat, flatTotal = smoothKeys(flat, 2, nil), smoothKeys(flatTotal, 4, nil)
	for i := range keyCount {
		key, sums := make([][][]float64, 3), make([][]float64, 3)
		for v := range 3 {
			sums[v] = flatTotal[i][3*v : 3*v+3]
			for w := range 3 {
				key[v] = append(key[v], flat[i][(3*v+w)*orderCount:(3*v+w+1)*orderCount])
			}
		}
		partial, totals = append(partial, key), append(totals, sums)
	}
	return goal, partial, totals
}

// modes is a Modal note as damped sinusoids with one complex amplitude per
// velocity layer.
type modes struct {
	hz, rate []float64
	c        [][]complex128
}

func modesOf(note *kit.Object) modes {
	var m modes
	for _, p := range note.List("Poles") {
		o := p.(*kit.Object)
		x, y := o.Floats("X"), o.Floats("Y")
		m.hz, m.rate = append(m.hz, o.Float("Hz")), append(m.rate, o.Float("Rate"))
		m.c = append(m.c, []complex128{complex(x[0], y[0]), complex(x[1], y[1]), complex(x[2], y[2])})
	}
	return m
}

func (m modes) part(a, b int) modes { return modes{m.hz[a:b], m.rate[a:b], m.c[a:b]} }

// note encodes the modes, keeping the layer delays of the original.
func (m modes) note(from *kit.Object) *kit.Object {
	poles := make([]any, len(m.hz))
	for i := range poles {
		x, y := make([]float64, 3), make([]float64, 3)
		for v, c := range m.c[i] {
			x[v], y[v] = real(c), imag(c)
		}
		poles[i] = kit.NewObject("Hz", m.hz[i], "Rate", m.rate[i], "X", x, "Y", y)
	}
	return kit.NewObject("Poles", poles, "Shift", from.Get("Shift"), "Corr", from.Get("Corr"))
}

func second(i int) float64 { return float64(i) / kit.SampleRate }

// phasors returns exp(t(2πi·f - r)) for the attack.
func phasors(hz, rate float64) []complex128 {
	out := make([]complex128, attackFrames)
	for i := range out {
		t := second(i)
		out[i] = cmplx.Rect(math.Exp(-rate*t), 2*math.Pi*hz*t)
	}
	return out
}

// synthesize renders the attack of each layer.
func (m modes) synthesize() [][]float64 {
	out := kit.Matrix(3, attackFrames)
	for p := range m.hz {
		for i, z := range phasors(m.hz[p], m.rate[p]) {
			for v, c := range m.c[p] {
				out[v][i] += real(z * c)
			}
		}
	}
	return out
}

func taperedLevel(x []float64) float64 { return kit.RMS(kit.Windowed(x[:4800], attackTaper[:4800])) }

// handover fades from the fitted attack to the freely ringing modes.
func handover(i int) float64 {
	m := kit.Clip((second(i)-handoverFrom)/.10, 0, 1)
	return m * m * (3 - 2*m)
}

// projectAttack returns the amplitudes of the given modes that best add up to
// each layer of y, weighted towards the audible attack with mild ridge.
func projectAttack(hz, rate []float64, y [][]float64) [][]complex128 {
	n := len(hz)
	a := mat.NewDense(attackFrames, 2*n, nil)
	b := mat.NewDense(attackFrames, len(y), nil)
	weight := kit.Map(attackTaper, func(v float64) float64 { return max(.04, v) })
	for p := range hz {
		for i, z := range phasors(hz[p], rate[p]) {
			a.Set(i, p, real(z)*weight[i])
			a.Set(i, n+p, -imag(z)*weight[i])
		}
	}
	for v := range y {
		for i := range attackFrames {
			b.Set(i, v, y[v][i]*weight[i])
		}
	}
	var gram, right mat.Dense
	gram.Mul(a.T(), a)
	right.Mul(a.T(), b)
	for i := range 2 * n {
		gram.Set(i, i, gram.At(i, i)+.15)
	}
	x := kit.Solve(&gram, &right)
	out := make([][]complex128, n)
	for p := range out {
		for v := range y {
			out[p] = append(out[p], complex(x.At(p, v), x.At(n+p, v)))
		}
	}
	return out
}

func layerNorm(c [][]complex128, v int) float64 {
	s := 0.0
	for _, row := range c {
		s += real(row[v])*real(row[v]) + imag(row[v])*imag(row[v])
	}
	return math.Sqrt(s)
}

// attackKey separates the first 100 ms of one key from its freely ringing
// string modes.
func attackKey(k int, note *kit.Object, profile []float64, cents, logB float64,
	goal [][]float64, levels [][][]float64, total [][]float64) *kit.Object {
	old := modesOf(note)
	oldB := logB
	if k <= topMeasured {
		oldB = profile[1]
	}
	original, tuned := PartialHz(k, profile[0], oldB), PartialHz(k, cents, logB)
	ratio := make([]float64, orderCount)
	for i := range ratio {
		ratio[i] = tuned[i] / original[i]
	}
	// Move each family together, retaining the relative offsets inside it.
	for i, f := range old.hz {
		old.hz[i] = f * kit.Interp(f, original, ratio)
	}
	audio := old.synthesize()
	for v := range 3 {
		a := complex(taperedLevel(audio[v]), 0)
		for p := range old.c {
			old.c[p][v] /= a
		}
	}
	// Regularize only inferred attack shapes. Preserve measured layer phases.
	if !measuredKey(k) {
		observed := describe(kit.Map(audio, func(x []float64) []float64 { return kit.Windowed(x, attackTaper) }), k)
		for p, f := range old.hz {
			band := sort.SearchFloat64s(attackCuts, f/tuned[0])
			hf := kit.Clip((f-1700)/1000, 0, 1)
			for v := range 3 {
				gain := .7 * kit.Clip(kit.DB20((goal[v][band]+.002)/(observed[v][band]+.002)), -10, 10)
				tilt := kit.Clip(goal[v][brightness]-observed[v][brightness], -13, 13)
				gain += hf * (tilt - gain) * .8
				old.c[p][v] *= complex(kit.FromDB(gain), 0)
			}
		}
	}
	early := kit.Map(old.synthesize(), func(x []float64) []float64 { return kit.Scaled(x, 1/taperedLevel(x)) })
	count := 0
	for count < orderCount && tuned[count] < 11500 {
		count++
	}
	h := tuned[:count]
	// Fit the ringing part to population partial losses with a mild double
	// decay. Phase-align layers using the fitted recording delays, including
	// the pulse phase rotation used by the engine for other velocities.
	overall := kit.Median(kit.Map(total, func(t []float64) float64 { return t[1] - t[2] }))
	shift := note.Floats("Shift")
	fast, slow := modes{}, modes{}
	strength := make([][]float64, count)
	phase := make([]float64, count)
	rotation := make([][]complex128, count)
	for o := range count {
		sum := complex(0, 0)
		strength[o], rotation[o] = make([]float64, 3), make([]complex128, 3)
		for v := range 3 {
			proj := complex(0, 0)
			for i, w := range kit.Hann(4800) {
				proj += cmplx.Rect(early[v][i]*w/1200, -2*math.Pi*h[o]*second(i))
			}
			rotation[o][v] = cmplx.Rect(1, 2*math.Pi*h[o]*shift[v])
			sum += proj * rotation[o][v]
			excess := cmplx.Abs(proj) / max(kit.FromDB(levels[v][0][o])*math.Sqrt2, .001)
			strength[o][v] = kit.FromDB(levels[v][1][o]) * math.Pow(kit.Clip(excess, .45, 2), .48)
		}
		phase[o] = cmplx.Phase(sum)
	}
	for v := range 3 {
		// Avoid an exaggerated tail when the register has little sustain.
		gain := math.Sqrt2 * kit.FromDB(min(-1, total[v][1])) / kit.Norm(kit.Column(strength, v))
		for o := range strength {
			strength[o][v] *= gain
		}
	}
	for o := range count {
		loss := kit.Median(kit.Map(levels, func(l [][]float64) float64 { return l[1][o] - l[2][o] }))
		rate := kit.Clip((.7*loss+.3*overall)/(.4*8.686), .55, 13)
		spread := .9 * min(1, float64(k-20)/18) * math.Sin(float64(o+1)*1.7+float64(k)*.43)
		split := h[o] * (kit.Exp2(spread/1200) - 1)
		add := func(m *modes, hz, rate, share float64) {
			c := make([]complex128, 3)
			for v := range c {
				c[v] = cmplx.Rect(1, phase[o]) / rotation[o][v] * complex(strength[o][v]*share*math.Exp(.35*rate), 0)
			}
			m.hz, m.rate, m.c = append(m.hz, hz), append(m.rate, rate), append(m.c, c)
		}
		add(&fast, h[o]-.23*split, rate*.88, .77)
		add(&slow, h[o]+.77*split, rate*1.45, .23)
	}
	pair := modes{slices.Concat(fast.hz, slow.hz), slices.Concat(fast.rate, slow.rate), slices.Concat(fast.c, slow.c)}
	for v := range 3 {
		// Limit the contribution at onset of fast, quiet treble modes.
		gain := complex(min(1, 2.8/layerNorm(pair.c, v)), 0)
		for p := range pair.c {
			pair.c[p][v] *= gain
		}
	}
	// Reserve two poles per ringing partial. Refit the remaining transient
	// basis against the complex attack with a smooth handover to the free tail.
	order := kit.Range(0, len(old.hz))
	rank := make([]float64, len(old.hz))
	for p, c := range old.c {
		e := 0.0
		for _, z := range c {
			e += real(z)*real(z) + imag(z)*imag(z)
		}
		rank[p] = math.Sqrt(e) / math.Sqrt(old.rate[p]+1)
	}
	sort.SliceStable(order, func(i, j int) bool { return rank[order[i]] < rank[order[j]] })
	keep := order[2*count:]
	slices.Sort(keep)
	var m modes
	for _, p := range keep {
		m.hz, m.rate = append(m.hz, old.hz[p]), append(m.rate, max(20, old.rate[p]))
	}
	rest := pair.synthesize()
	for v := range rest {
		for i := range rest[v] {
			rest[v][i] = (early[v][i] - rest[v][i]) * (1 - handover(i))
		}
	}
	m.c = projectAttack(m.hz, m.rate, rest)
	m = modes{append(m.hz, pair.hz...), append(m.rate, pair.rate...), append(m.c, pair.c...)}
	for p := range m.c {
		for v, level := range []float64{.26, .55, 1} {
			m.c[p][v] *= complex(level, 0)
		}
	}
	kit.Assert(len(m.hz) == poleCount && slices.Min(m.rate) > 0, "key %d: %d poles", k, len(m.hz))
	return m.note(note)
}

// fitContinuous rebuilds all keys with continuous tuning, attack and decay.
func fitContinuous(args []string) {
	kit.Args(args, 1, 1, "mx100a continuous SCRATCH")
	folder := args[0]
	profiles := tunings(folder)
	cents, logB := targetScale(profiles)
	goal, partial, totals := attackTargets(folder, profiles, logB)
	previous := load(here("modal.json.gz"))
	notes := make([]*kit.Object, keyCount)
	kit.Parallel(keyCount, 8, func(i int) {
		name := upright
		if measuredKey(low + i) {
			name = target
		}
		notes[i] = attackKey(low+i, previous[low+i], profiles[name][i], cents[i], logB[i], goal[i], partial[i], totals[i])
	})
	b := bank{}
	for i, n := range notes {
		b[low+i] = n
	}
	exe := filepath.Join(folder, "render")
	balanceAttack(folder, b, describeAll(strikes(exe, b), b.keys()), goal)
	logs := kit.Map(render(exe, previous, kit.SampleRate, true), func(key [][]float64) []float64 {
		return kit.Map(key, func(s []float64) float64 { return math.Log(s[0]) / 2 })
	})
	// Positive smoothing weights keep all velocity curves strictly increasing.
	levels := smoothKeys(logs, 1.5, anchorWeights())
	for _, i := range observedIndices() {
		for v := range levels[i] {
			levels[i][v] = .65*logs[i][v] + .35*levels[i][v]
		}
	}
	for i, row := range levels {
		for v := 1; v < len(row); v++ {
			kit.Assert(row[v] > row[v-1], "key %d: level falls at velocity %d", low+i, v+1)
		}
		levels[i] = kit.Map(row, math.Exp)
	}
	calibrate(exe, b, levels)
	b.save(filepath.Join(folder, "continuous.json.gz"))
}

// anchorWeights trusts the measured keys three times as much.
func anchorWeights() []float64 {
	w := kit.Fill(keyCount, 1)
	for _, i := range observedIndices() {
		w[i] = 3
	}
	return w
}

// balanceAttack corrects the upper bands by the brightness that a finite pole
// budget and the transient projection lose in the actual player.
func balanceAttack(folder string, b bank, actual, goal keyed) {
	bright := kit.Map(goal, func(key [][]float64) []float64 { return kit.Column(key, brightness) })
	for _, k := range observedKeys {
		bright[k-low] = kit.Column(describe(layers(filepath.Join(folder, "mx100a/middle"), k), k), brightness)
	}
	level := smoothKeys(bright, 1.8, anchorWeights())
	for _, i := range observedIndices() {
		level[i] = kit.Added(kit.Scaled(bright[i], .8), kit.Scaled(level[i], .2))
	}
	for i, k := range b.keys() {
		for _, p := range b[k].List("Poles") {
			pole := p.(*kit.Object)
			transition := kit.Clip((pole.Float("Hz")-1800)/450, 0, 1)
			for _, part := range []string{"X", "Y"} {
				x := pole.Floats(part)
				for v := range x {
					gain := kit.Clip(level[i][v]-actual[i][v][brightness], -6, 9)
					x[v] *= kit.FromDB(.9 * gain * transition)
				}
			}
		}
	}
}

// checkContinuous compares a revised fit with the archived extrapolation.
func checkContinuous(args []string) {
	kit.Args(args, 3, 3, "mx100a check-continuous SCRATCH DISK2 REVISED.json.gz")
	exe, disk2, revised := filepath.Join(args[0], "render"), args[1], args[2]
	score := heldNotes()
	near := func(s held) bool { return s.key >= 56 && s.key <= 77 && !measuredKey(s.key) }
	measured := func(s held) bool { return measuredKey(s.key) }
	ref := kit.Map(observedKeys, func(k int) [][]float64 { return describe(layers(filepath.Join(disk2, "I/src"), k), k) })
	for _, path := range []string{here("modal.json.gz"), revised} {
		b := load(path)
		kit.Assert(len(b) == keyCount, "%s: %d keys", path, len(b))
		for k, n := range b {
			m := modesOf(n)
			kit.Assert(len(m.hz) == poleCount && slices.Min(m.rate) > 0 && slices.Min(m.hz) > 0, "key %d: invalid poles", k)
		}
		fmt.Println(filepath.Base(path))
		loss := heldLosses(exe, b, score)
		own, others := chosen(loss, score, measured), chosen(loss, score, near)
		fmt.Println("Opening loss", loss[:3])
		fmt.Println("Medians", kit.Median(own), kit.Median(others))
		fmt.Println("Measured strikes losing >=20 dB", countAbove(own, 20))
		if path == revised {
			kit.Assert(math.Abs(kit.Median(own)-kit.Median(others)) < 3 && slices.Max(own) < 20, "uneven losses")
		}
		reportStrikes(exe, b, kit.Map(score, func(s held) event { return event{s.start, s.key, s.velocity} }))
		attack := describeAll(strikes(exe, b.only(observedKeys)), observedKeys)
		fmt.Println("18 anchor attacks", columnMeans(attackErrors(attack, ref)))
		reportHeldout(exe, b, disk2)
	}
}

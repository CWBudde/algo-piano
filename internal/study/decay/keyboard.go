package decay

import (
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// A setup is a note with a second polarization, as a JSON object of its key,
// exchange rate, loss scale and a label of the loss shift.
type setup = *kit.Object

func newSetup(key *kit.Object, rate, loss, shift any) setup {
	return kit.NewObject("key", key, "rate", rate, "loss", loss, "shift", shift)
}

func approvedSetup(n int) setup { return newSetup(approved(n), 0, 1, 0) }

// withLoss adds a scalar loss to one or all loops, keeping at least a quarter.
func withLoss(key *kit.Object, shift float64) *kit.Object {
	loops := key.Rows("Loops")
	for _, l := range loops {
		l[1] = max(l[1]*.25, l[1]+shift)
	}
	return key.With("Loops", loops)
}

// playSetups renders variants of one note.
func playSetups(dir string, n int, setups []setup, vel []int, sampleRate int, seconds float64, rms bool) [][][]float64 {
	return kit.Render(filepath.Join(dir, "axis/render"), kit.Map(setups, func(s setup) kit.Job {
		return kit.Job{
			Key: s.Get("key"), Note: n, Exchange: s.Float("rate"), Loss: s.Float("loss"), Rate: sampleRate,
			Samples: kit.Round(float64(sampleRate) * seconds), Vel: vel, Model: "dwg", RMS: rms,
		}
	}))
}

func playSetup(dir string, n int, s setup) player {
	return func(vel []int, sampleRate int, seconds float64, rms bool) [][]float64 {
		return playSetups(dir, n, []setup{s}, vel, sampleRate, seconds, rms)[0]
	}
}

// keyData holds the measurements of one key on keyboardTimes and the levels of
// its candidates.
type keyData struct {
	ok                  [][]bool
	ref, old            [][]float64
	correlation, length []float64

	setups   []setup
	levels   [][][]float64 // per setup, strike and time
	residual [][][]float64
	start    int // candidate of the previous study

	single, axis float64 // best error without and with a second polarization
}

func evenFrame(k int) bool { return k%2 == 0 }

func fitFrame(k int) bool   { return keyboardTimes[k] >= 2 && keyboardTimes[k] < 8 }
func trainFrame(k int) bool { return fitFrame(k) && evenFrame(k) }
func testFrame(k int) bool  { return fitFrame(k) && !evenFrame(k) }

func readKey(dir string, n int) *keyData {
	z := kit.LoadNPZ(filepath.Join(dir, strconv.Itoa(n)+".npz"))
	d := &keyData{ref: z["ref"].Rows(), old: z["old"].Rows(), correlation: z["corr"].Data, length: z["lengths"].Data}
	for _, row := range z["ok"].Rows() {
		d.ok = append(d.ok, kit.Map(row, func(v float64) bool { return v != 0 }))
	}
	return d
}

// usable counts the frames of a strike that pass a filter.
func (d *keyData) usable(strike int, use func(k int) bool) int {
	n := 0
	for k, ok := range d.ok[strike] {
		if ok && use(k) {
			n++
		}
	}
	return n
}

// meanOver averages f over the frames of a strike, or returns zero.
func meanOver(frames int, use func(k int) bool, f func(k int) float64) float64 {
	sum, n := 0., 0
	for k := range frames {
		if use(k) {
			sum, n = sum+f(k), n+1
		}
	}
	return sum / float64(max(1, n))
}

// short reports whether the approved note decays too fast in two layers.
func (d *keyData) short() bool {
	low, fewest := 0, math.MaxInt
	for i := range 3 {
		fewest = min(fewest, d.usable(i, trainFrame))
		if meanOver(len(d.ok[i]), func(k int) bool { return d.ok[i][k] && trainFrame(k) }, func(k int) float64 { return d.old[i][k] - d.ref[i][k] }) < -3 {
			low++
		}
	}
	return fewest >= 3 && low >= 2
}

// errorsOf returns the training error per strike of some levels.
func (d *keyData) errorsOf(levels [][]float64) []float64 {
	return kit.Map(kit.Range(0, 3), func(i int) float64 {
		return meanOver(min(len(levels[i]), len(d.ref[i])), func(k int) bool { return d.ok[i][k] && trainFrame(k) },
			func(k int) float64 { return math.Abs(levels[i][k] - d.ref[i][k]) })
	})
}

func (d *keyData) setLevels(levels [][][]float64) {
	d.levels, d.residual = levels, nil
	for _, l := range levels {
		d.residual = append(d.residual, kit.Map(kit.Range(0, 3), func(i int) []float64 { return kit.Sub(l[i], d.ref[i][:len(l[i])]) }))
	}
}

func cubeOf(a kit.Array) [][][]float64 {
	return kit.Map(kit.Range(0, a.Len()), func(i int) [][]float64 { return a.At(i).Rows() })
}

func setupsIn(path string) []setup {
	return kit.Map(kit.ReadJSON(path).([]any), func(v any) setup { return v.(*kit.Object) })
}

func keyPath(dir, prefix string, n int, ext string) string {
	return filepath.Join(dir, prefix+strconv.Itoa(n)+ext)
}

// sweepSetups lists decays to try on a short key, starting with the approved
// note.
func sweepSetups(n int) []setup {
	key := approved(n)
	out := []setup{approvedSetup(n)}
	if slices.Contains(focusKeys, n) {
		out = append(out, newSetup(readNote(here(fmt.Sprintf("results/beats/%s-%d.json", c3, n))), .45, .1, "beats"))
	}
	for _, shift := range []float64{-.04, -.09, -.16} {
		out = append(out, newSetup(withLoss(key, shift), 0, 1, shift))
	}
	for _, r := range []float64{.025, .06, .12, .22, .35, .45, .65} {
		for _, loss := range []float64{.1, .35} {
			out = append(out, newSetup(withLoss(key, -r), r, loss, -r))
			if s := r - .09; s > 0 {
				out = append(out, newSetup(withLoss(key, -s), r, loss, -s))
			} else {
				out = append(out, newSetup(withLoss(key, 0), r, loss, 0))
			}
		}
	}
	return out
}

// farOff reports whether levels differ from earlier ones by a measurable
// amount.
func farOff(a, b [][]float64, limit float64) bool {
	for i, row := range a {
		for k, v := range row {
			if math.Abs(v-b[i][k]) >= limit {
				return true
			}
		}
	}
	return false
}

func opening(y [][]float64) [][]float64 {
	return kit.Map(y, func(s []float64) []float64 { return s[:5*rate] })
}

// keyboardSweep renders all decays for the keys that are too short.
func keyboardSweep(args []string) {
	kit.Args(args, 1, 1, "decay keyboard-sweep DIR")
	dir := args[0]
	kit.Parallel(88, 2, func(i int) {
		n := 21 + i
		d := readKey(dir, n)
		if !d.short() {
			return
		}
		goal := newTarget(dir, c3, n)
		all := sweepSetups(n)
		var base, first []float64
		var limits [][]float64
		var errs, measures [][]float64
		var levels [][][]float64
		var kept []setup
		for i := 0; i < len(all); i += 4 {
			batch := all[i:min(len(all), i+4)]
			for j, y := range playSetups(dir, n, batch, strikes, rate, 8, false) {
				m, _ := goal.score(opening(y))
				level := decayLevels(y, rate, keyboardTimes[:40])
				err := d.errorsOf(level)
				if len(kept) == 0 {
					limits, first = m, err
					kit.Assert(!farOff(level, d.old, .01), "replay of %d differs", n)
				}
				if valid, _ := quality(m, limits); !valid || len(kept) > 0 && worseThan(err, first, .4) {
					continue
				}
				kept, errs, levels = append(kept, batch[j]), append(errs, err), append(levels, level)
				measures = append(measures, kit.Map(m, func(row []float64) []float64 { return row[:testLevel] })...)
			}
		}
		table := kit.NewArray(measures)
		table.Shape = []int{len(kept), 3, testLevel}
		kit.SaveNPZ(keyPath(dir, "fit", n, ".npz"), []string{"err", "m", "lev"}, kit.NewArray(errs), table, newCube(levels))
		kit.WriteJSON(keyPath(dir, "fit", n, ".json"), kept)
		base = kit.Map(errs, kit.Mean)
		best := kit.ArgMin(base)
		fmt.Printf("%d %d %.2f %.2f %s %s\n", n, len(kept), base[0], base[best], kept[best].Text("rate"), kept[best].Text("shift"))
	})
}

func worseThan(a, b []float64, margin float64) bool {
	for i, v := range a {
		if v > b[i]+margin {
			return true
		}
	}
	return false
}

func loadSweep(dir string, n int) *keyData {
	d := readKey(dir, n)
	if d.short() {
		d.setups = setupsIn(keyPath(dir, "fit", n, ".json"))
		d.setLevels(cubeOf(kit.LoadNPZ(keyPath(dir, "fit", n, ".npz"))["lev"]))
	} else {
		d.setups = []setup{approvedSetup(n)}
		d.setLevels([][][]float64{kit.Map(d.old, func(x []float64) []float64 { return x[:40] })})
	}
	return d
}

func loadAll(dir string, load func(dir string, n int) *keyData) []*keyData {
	out := make([]*keyData, 88)
	kit.Parallel(88, 4, func(i int) { out[i] = load(dir, 21+i) })
	return out
}

// contrast is the mean difference of errors of two candidates of neighboring
// keys, and slant that of adjacent velocities of one candidate.
func contrast(a, b *keyData, i, j int) float64 {
	total := 0.
	for s := range 3 {
		total += meanOver(len(a.residual[i][s]), func(k int) bool { return a.ok[s][k] && b.ok[s][k] && trainFrame(k) },
			func(k int) float64 { return math.Abs(a.residual[i][s][k] - b.residual[j][s][k]) })
	}
	return total / 3
}

func (d *keyData) slant(i int) float64 {
	total := 0.
	for s := range 2 {
		total += meanOver(len(d.residual[i][s]), func(k int) bool { return d.ok[s][k] && d.ok[s+1][k] && trainFrame(k) },
			func(k int) float64 { return math.Abs(d.residual[i][s+1][k] - d.residual[i][s][k]) })
	}
	return total / 2
}

// cheapestPath picks one candidate per key. It minimizes the candidate costs
// plus the link costs between neighbors.
func cheapestPath(data []*keyData, cost func(key int) []float64, link func(key, candidate, previous int) float64) []int {
	var total []float64
	links := make([][]int, len(data))
	for key := range data {
		next := cost(key)
		if key > 0 {
			links[key] = make([]int, len(next))
			for i := range next {
				via := make([]float64, len(total))
				for j, c := range total {
					via[j] = c + link(key, i, j)
				}
				links[key][i] = kit.ArgMin(via)
				next[i] += via[links[key][i]]
			}
		}
		total = next
	}
	path := make([]int, len(data))
	path[len(path)-1] = kit.ArgMin(total)
	for key := len(data) - 1; key > 0; key-- {
		path[key-1] = links[key][path[key]]
	}
	return path
}

// chooseSweep picks parameters for all notes together, with a price for errors
// in the contrast between neighbors. A second polarization has to earn half a
// dB over simpler changes.
func chooseSweep(data []*keyData, allowed bool) []int {
	return cheapestPath(data, func(key int) []float64 {
		d := data[key]
		errs := make([]float64, len(d.setups))
		d.single, d.axis = math.Inf(1), math.NaN()
		double := kit.Map(d.setups, func(s setup) bool { return s.Float("rate") > 0 })
		for i := range errs {
			errs[i] = kit.Mean(d.errorsOf(d.levels[i]))
			if !double[i] {
				d.single = min(d.single, errs[i])
			} else if !(d.axis <= errs[i]) {
				d.axis = errs[i]
			}
		}
		cost := make([]float64, len(errs))
		for i, e := range errs {
			cost[i] = e + .15*d.slant(i)
			if i > 0 && e > errs[0]-.5 || double[i] && (e > d.single-.5 || !allowed) {
				cost[i] = math.Inf(1)
			}
		}
		return cost
	}, func(key, i, j int) float64 { return .25 * contrast(data[key], data[key-1], i, j) })
}

func pathObject(path []int) *kit.Object {
	o := kit.NewObject()
	for i, v := range path {
		o.Set(strconv.Itoa(21+i), v)
	}
	return o
}

func readPath(path string) []int {
	o := kit.ReadObject(path)
	return kit.Map(kit.Range(21, 109), func(n int) int { return o.Int(strconv.Itoa(n)) })
}

func keyboardSelect(args []string) {
	kit.Args(args, 1, 1, "decay keyboard-select DIR")
	data := loadAll(args[0], loadSweep)
	path := chooseSweep(data, true)
	for key, d := range data {
		if d.short() {
			i := path[key]
			fmt.Printf("%d %d %s %s [%.2f %.2f %.2f %.2f]\n", 21+key, i, d.setups[i].Text("rate"), d.setups[i].Text("shift"),
				kit.Mean(d.errorsOf(d.levels[0])), d.single, d.axis, kit.Mean(d.errorsOf(d.levels[i])))
		}
	}
	kit.WriteJSON(filepath.Join(args[0], "path.json"), pathObject(path))
}

func recordedLayers(levels [][]float64) [][]float64 {
	return [][]float64{levels[1], levels[4], levels[7]} // of tailVelocities
}

// keyboardVerify calibrates the selected notes and checks layers between the
// fitted strikes.
func keyboardVerify(args []string) {
	kit.Args(args, 1, 1, "decay keyboard-verify DIR")
	dir := args[0]
	path := readPath(filepath.Join(dir, "path.json"))
	kit.Parallel(len(path), 4, func(key int) {
		i, n := path[key], 21+key
		if i == 0 {
			return
		}
		d := loadSweep(dir, n)
		s := d.setups[i]
		play := playSetup(dir, n, s)
		var checks [][]float64
		var y, other, before [][]float64
		for _, c := range corrections {
			s.Object("key").Set(c.field, calibrated(s.Object("key"), c.field, play, c.rate))
			deviation, step, peak := checkLevels(play, c.rate)
			w := play(tailVelocities, c.rate, 12, false)
			m := decayLevels(w, c.rate, keyboardTimes)
			// Compare both sides of the middle anchor, and the deviation from
			// linear interpolation in dB. Only assess audible portions.
			jump := 0.
			var bend []float64
			for k, t := range keyboardTimes {
				if t >= 8 {
					break
				}
				if m[4][k] > -55 {
					jump = max(jump, math.Abs(m[3][k]-m[4][k]), math.Abs(m[5][k]-m[4][k]))
				}
				if v := (m[1][k] + m[4][k]) / 2; v > -55 {
					bend = append(bend, math.Abs(m[2][k]-v))
				}
				if v := (24*m[4][k] + 23*m[7][k]) / 47; v > -55 {
					bend = append(bend, math.Abs(m[6][k]-v))
				}
			}
			checks = append(checks, []float64{float64(c.rate), deviation, step, max(peak, peakOf(w)), kit.DB10(ringing(w, c.rate)), jump, kit.Mean(bend)})
			if c.rate != rate {
				other = recordedLayers(m)
				continue
			}
			y = recordedLayers(m)
			kit.Assert(!farOff(d.levels[i], y, .1), "replay of %d differs", n)
			before = decayLevels(playSetup(dir, n, d.setups[0])(tailVelocities, c.rate, 12, false), c.rate, keyboardTimes)
			kit.Assert(!farOff(recordedLayers(before), d.old, .01), "the approved %d differs", n)
		}
		kit.SaveNPZ(keyPath(dir, "check", n, ".npz"), []string{"checks", "y", "other", "before"},
			kit.NewArray(checks), kit.NewArray(y), kit.NewArray(other), kit.NewArray(before))
		kit.WriteJSON(keyPath(dir, "choice", n, ".json"), s)
		fmt.Printf("%d %.3f\n", n, kit.Map(checks, func(c []float64) []float64 { return c[3:] }))
	})
}

func noteName(n int) string {
	return []string{"C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"}[n%12] + strconv.Itoa(n/12-1)
}

// blankTable writes rows with floats rounded to five decimals and gaps for
// missing values.
func blankTable(path, header string, rows [][]any) {
	for _, row := range rows {
		for i, v := range row {
			if x, ok := v.(float64); ok {
				row[i] = any("")
				if !math.IsNaN(x) && !math.IsInf(x, 0) {
					row[i] = kit.Decimals(x, 5)
				}
			}
		}
	}
	kit.WriteTable(path, strings.Fields(header), rows)
}

// meanGap is the mean magnitude of x over some strikes and times, or NaN.
func meanGap(x [][]float64, use func(i, k int) bool) float64 {
	m, _ := meanWhere(magnitude(x), func(i, k int) bool { return use(i, k) })
	return m
}

func countFrames(use func(i, k int) bool) int {
	n := 0
	for i := range 3 {
		for k := range keyboardTimes {
			if use(i, k) {
				n++
			}
		}
	}
	return n
}

// keyboardReport summarizes paired validation frames. Missing tail
// measurements stay blank.
func keyboardReport(args []string) {
	kit.Args(args, 1, 1, "decay keyboard-report DIR")
	dir := args[0]
	out := kit.MakeDir(dir, "report")
	data := loadAll(dir, loadSweep)
	simple := chooseSweep(data, false)
	path := chooseSweep(data, true)
	var keys, neighbors, velocities, checks [][]any
	selected := kit.NewObject()
	type errorsAt struct {
		valid    func(i, k int) bool
		old, new [][]float64
	}
	var prev errorsAt
	for key, d := range data {
		n, i := 21+key, path[key]
		s := d.setups[i]
		old := difference(d.old, d.ref)
		kit.Assert(slices.Min(d.correlation) > .9999, "%d does not match its recording", n)
		y, other := d.old, d.old
		if i > 0 {
			c := kit.ReadObject(keyPath(dir, "choice", n, ".json"))
			selected.Set(strconv.Itoa(n), c)
			for _, f := range []string{"rate", "shift", "loss"} {
				kit.Assert(kit.Equal(s.Get(f), c.Get(f)), "%d: verified another setup", n)
			}
			z := kit.LoadNPZ(keyPath(dir, "check", n, ".npz"))
			y, other = z["y"].Rows(), z["other"].Rows()
			for _, c := range z["checks"].Rows() {
				kit.Assert(c[1] < .01 && c[2] > 0 && c[3] < 1 && c[4] < -10, "%d fails its check: %v", n, c)
				checks = append(checks, []any{n, noteName(n), int(c[0]), c[1], c[2], c[3], c[4], c[5], c[6]})
			}
		}
		fresh := difference(y, d.ref)
		valid := func(use func(k int) bool) func(i, k int) bool {
			return func(i, k int) bool { return d.ok[i][k] && use(k) }
		}
		test, train, late := valid(testFrame), valid(trainFrame), valid(func(k int) bool { return keyboardTimes[k] >= 8 })
		first := func(i, k int) bool {
			t := keyboardTimes[k]
			return t >= .2 && t < 1 && t+.1 <= d.length[i]
		}
		fewest, long := math.MaxInt, 0
		for v := range 3 {
			fewest = min(fewest, d.usable(v, trainFrame))
			if meanOver(len(keyboardTimes), func(k int) bool { return train(v, k) }, func(k int) float64 { return old[v][k] }) > 3 {
				long++
			}
		}
		screen := "mixed or close"
		switch {
		case d.short():
			screen = "short"
		case fewest < 3:
			screen = "insufficient"
		case long >= 2:
			screen = "long"
		}
		change, scale, double := "keep", any(""), s.Float("rate") > 0
		if i > 0 {
			change = "loss"
		}
		if double {
			change, scale = "axis", s.Get("loss")
		}
		bias, _ := meanWhere(old, train)
		single, rate44 := math.NaN(), math.NaN()
		if d.short() {
			single = d.single
		}
		if i > 0 {
			rate44 = meanGap(difference(other, d.ref), test)
		}
		steps := func(x [][]float64) float64 {
			return meanGap([][]float64{kit.Sub(x[1], x[0]), kit.Sub(x[2], x[1])}, func(v, k int) bool { return test(v, k) && test(v+1, k) })
		}
		keys = append(keys, []any{
			n, noteName(n), noteName(kit.Round(float64(n)/3) * 3), screen, change, s.Get("rate"), scale, s.Get("shift"),
			countFrames(train), meanGap(old, first), meanGap(fresh, first), bias, single, d.axis,
			countFrames(test), meanGap(old, test), meanGap(d.residual[simple[key]], test), meanGap(fresh, test), rate44,
			countFrames(late), meanGap(old, late), meanGap(fresh, late), steps(old), steps(fresh),
		})
		for v, velocity := range strikes {
			loudness := func(x [][]float64) float64 {
				if slices.Contains(d.ok[v][20:25], false) {
					return math.NaN()
				}
				return kit.DB10(kit.Mean(kit.Map(x[v][20:25], func(db float64) float64 { return math.Pow(10, db/10) })))
			}
			only := func(use func(i, k int) bool) func(i, k int) bool {
				return func(i, k int) bool { return i == v && use(i, k) }
			}
			velocities = append(velocities, []any{
				n, noteName(n), velocity, loudness(d.ref), loudness(d.old), loudness(y), d.length[v], d.correlation[v],
				countFrames(only(test)), meanGap(old, only(test)), meanGap(fresh, only(test)),
				countFrames(only(late)), meanGap(old, only(late)), meanGap(fresh, only(late)),
			})
		}
		if key > 0 {
			both := func(v, k int) bool { return prev.valid(v, k) && test(v, k) }
			neighbors = append(neighbors, []any{
				noteName(n - 1), noteName(n), int(kit.Number(i > 0 || path[key-1] > 0)), countFrames(both),
				meanGap(difference(old, prev.old), both), meanGap(difference(fresh, prev.new), both),
			})
		}
		prev = errorsAt{test, old, fresh}
	}
	blankTable(filepath.Join(out, "keys.csv"), `midi note root screen selected exchange loss_scale shift
		train_frames first_second_approved first_second_study bias_db best_single_train best_axis_train
		test_frames approved single study study44 late_frames late_approved late_study velocity_approved velocity_study`, keys)
	blankTable(filepath.Join(out, "neighbors.csv"), "lower upper changed frames approved study", neighbors)
	blankTable(filepath.Join(out, "velocities.csv"), `midi note velocity reference_4_5_db approved_4_5_db study_4_5_db
		source_seconds correlation test_frames approved study late_frames late_approved late_study`, velocities)
	blankTable(filepath.Join(out, "checks.csv"), `midi note rate calibration_db min_step_db peak last_second_db
		max_step_near_80_db interpolation_mae_db`, checks)
	kit.WriteJSON(filepath.Join(out, "parameters.json.gz"), selected)
}

// revision lists the keys that the published keyboard study left too long or
// uneven.
type revision struct {
	prior   *kit.Object // setups of that study
	rows    []*kit.Object
	long    map[int]bool
	edges   map[int]bool // lower keys of rough boundaries
	targets map[int]bool
}

func readRevision() revision {
	r := revision{kit.ReadObject(here("results/keyboard/parameters.json.gz")), kit.ReadCSV(here("results/keyboard/keys.csv")),
		map[int]bool{}, map[int]bool{}, map[int]bool{54: true, 85: true}}
	index := map[string]int{}
	for _, row := range r.rows {
		index[row.Text("note")] = row.Int("midi")
		if row.Text("screen") == "long" {
			r.long[row.Int("midi")] = true
		}
	}
	for _, row := range kit.ReadCSV(here("results/keyboard/neighbors.csv")) {
		if row.Text("changed") == "1" && row.Float("study") > row.Float("approved") {
			n := index[row.Text("lower")]
			r.edges[n], r.targets[n], r.targets[n+1] = true, true, true
		}
	}
	maps.Copy(r.targets, r.long)
	return r
}

func (r revision) setups(n int) []setup {
	out := []setup{approvedSetup(n)}
	key := out[0].Object("key")
	if id := strconv.Itoa(n); r.prior.Has(id) {
		out = append(out, r.prior.Object(id))
	}
	if !r.targets[n] {
		return out
	}
	// add takes the total change of the loss, including the exchange.
	add := func(rate, loss any, shift float64) {
		out = append(out, newSetup(withLoss(key, shift), rate, loss, shift))
	}
	if !r.long[n] {
		for _, e := range []float64{.09, .17, .27, .39, .52, .76} {
			for _, loss := range []float64{.045, .22} {
				for _, s := range []float64{.035, .115} {
					add(e, loss, s-e)
				}
			}
		}
		for _, s := range []float64{-.025, -.065, .035, .075} {
			add(0, 1, s)
		}
		return out
	}
	// Prefer damping the longest-lived loops when a uniform change harms the
	// attack.
	losses := kit.Column(key.Rows("Loops"), 1)
	order := []int{0, 1, 2}
	slices.SortStableFunc(order, func(a, b int) int {
		return int(kit.Number(losses[a] > losses[b])) - int(kit.Number(losses[a] < losses[b]))
	})
	for _, j := range order[:2] {
		for _, delta := range []float64{.045, .09, .16, .25, .36} {
			loops := key.Rows("Loops")
			loops[j][1] += delta
			out = append(out, newSetup(key.With("Loops", loops), 0, 1, fmt.Sprintf("loop%d+%v", j, delta)))
		}
	}
	for _, s := range []float64{.025, .05, .075, .1, .15, .2, .26, .33} {
		add(0, 1, s)
	}
	for _, e := range []float64{.12, .24, .42} {
		for _, loss := range []float64{.1, .35} {
			for _, s := range []float64{.15, .28} {
				add(e, loss, s-e)
			}
		}
	}
	return out
}

// followSweep explores constrained loss corrections and rough boundaries of
// the published study.
func followSweep(args []string) {
	kit.Args(args, 1, 1, "decay follow-sweep DIR")
	dir := args[0]
	r := readRevision()
	order := slices.Sorted(maps.Keys(r.targets))
	for _, n := range kit.Range(21, 109) {
		if r.prior.Has(strconv.Itoa(n)) && !r.targets[n] {
			order = append(order, n)
		}
	}
	kit.Parallel(len(order), 2, func(i int) {
		n := order[i]
		d := readKey(dir, n)
		goal := newTarget(dir, c3, n)
		// The approved and the published setup stay available in any case.
		fixed := 1
		if r.prior.Has(strconv.Itoa(n)) {
			fixed = 2
		}
		all := r.setups(n)
		var limits [][]float64
		var first []float64
		var kept []setup
		var levels [][][]float64
		for i := 0; i < len(all); i += 4 {
			batch := all[i:min(len(all), i+4)]
			for j, y := range playSetups(dir, n, batch, strikes, rate, 10, false) {
				level := decayLevels(y, rate, keyboardTimes[:50])
				m, _ := goal.score(opening(y))
				// The 40 frames before 8 s contain all training frames.
				err := d.errorsOf(level)
				if len(kept) == 0 {
					limits, first = m, err
					kit.Assert(!farOff(level, d.old, .01), "replay of %d differs", n)
				}
				if valid, _ := quality(m, limits); len(kept) >= fixed && (!valid || worseThan(err, first, .4)) {
					continue
				}
				kept, levels = append(kept, batch[j]), append(levels, level)
			}
		}
		kit.SaveNPZ(keyPath(dir, "grid", n, ".npz"), []string{"lev"}, newCube(levels))
		kit.WriteJSON(keyPath(dir, "grid", n, ".json"), kept)
		fmt.Println(n, len(kept))
	})
}

func (r revision) load(dir string, n int) *keyData {
	d := readKey(dir, n)
	if published := r.prior.Has(strconv.Itoa(n)); r.targets[n] || published {
		d.setups = setupsIn(keyPath(dir, "grid", n, ".json"))
		d.setLevels(cubeOf(kit.LoadNPZ(keyPath(dir, "grid", n, ".npz"))["lev"]))
		d.start = int(kit.Number(published))
	} else {
		d.setups = []setup{approvedSetup(n)}
		d.setLevels([][][]float64{kit.Map(d.old, func(x []float64) []float64 { return x[:50] })})
	}
	return d
}

func (r revision) choose(data []*keyData) []int {
	return cheapestPath(data, func(key int) []float64 {
		d := data[key]
		count := len(d.setups)
		early, late, errs := make([]float64, count), make([]float64, count), make([][]float64, count)
		for i := range count {
			for s := range 3 {
				early[i] += meanAbs(d.residual[i][s][1:5]) / 3
				late[i] += meanOver(50, func(k int) bool { return d.ok[s][k] && keyboardTimes[k] >= 8 },
					func(k int) float64 { return math.Abs(d.residual[i][s][k]) }) / 3
			}
			errs[i] = d.errorsOf(d.levels[i])
		}
		cost := make([]float64, count)
		for i := range cost {
			cost[i] = kit.Mean(errs[i]) + .25*late[i] + .25*d.slant(i) + early[i] + 2*max(0, early[i]-early[0]-.25)
			if i == d.start {
				continue
			}
			cost[i] += .12
			if !r.targets[21+key] || worseThan(errs[i], errs[d.start], .85) || late[i] > late[d.start]+.75 || early[i] > early[0]+.5 {
				cost[i] = math.Inf(1)
			}
		}
		return cost
	}, func(key, i, j int) float64 {
		d, p := data[key], data[key-1]
		edge := contrast(d, p, i, j)
		cost := .4*edge + 2*max(0, edge-contrast(d, p, d.start, p.start)-.25)
		if r.edges[20+key] {
			cost += 1.2 * max(0, edge-contrast(d, p, 0, 0))
		}
		return cost
	})
}

// followSelect weighs the published study against local changes on rough edges
// and long keys, then calibrates and checks the changes.
func followSelect(args []string) {
	kit.Args(args, 1, 1, "decay follow-select DIR")
	dir := args[0]
	r := readRevision()
	data := loadAll(dir, r.load)
	path := r.choose(data)
	kit.WriteJSON(filepath.Join(dir, "choice.json"), pathObject(path))
	final := r.prior.Clone()
	var changed []int
	for key, d := range data {
		if i := path[key]; i != d.start {
			fmt.Println(21+key, i, d.setups[i].Text("rate"), d.setups[i].Text("shift"))
			if i == 0 {
				final.Delete(strconv.Itoa(21 + key))
			} else {
				changed = append(changed, key)
			}
		}
	}
	kit.Parallel(len(changed), 4, func(c int) {
		n := 21 + changed[c]
		s := data[changed[c]].setups[path[changed[c]]]
		play := playSetup(dir, n, s)
		var stats, y [][]float64
		for _, c := range corrections {
			s.Object("key").Set(c.field, calibrated(s.Object("key"), c.field, play, c.rate))
			deviation, step, peak := checkLevels(play, c.rate)
			w := play(tailVelocities, c.rate, 12, false)
			peak = max(peak, peakOf(w))
			m := decayLevels(w, c.rate, keyboardTimes)
			end := math.Inf(-1)
			for _, row := range m {
				end = max(end, kit.DB10(kit.Mean(kit.Map(row[55:], func(db float64) float64 { return math.Pow(10, db/10) }))))
			}
			kit.Assert(deviation < .01 && step > 0 && peak < 1 && end < -10, "%d at %d Hz: deviation %g, step %g, peak %g, end %g", n, c.rate, deviation, step, peak, end)
			stats = append(stats, []float64{float64(c.rate), deviation, step, peak, end})
			if c.rate == rate {
				y = recordedLayers(m)
			}
		}
		kit.SaveNPZ(keyPath(dir, "checked", n, ".npz"), []string{"y", "stats"}, kit.NewArray(y), kit.NewArray(stats))
	})
	for _, key := range changed {
		final.Set(strconv.Itoa(21+key), data[key].setups[path[key]])
	}
	kit.WriteJSON(filepath.Join(dir, "refined.json"), final)
}

// followReport compares errors on the same valid frames and collects the pedal
// and CPU logs.
func followReport(args []string) {
	kit.Args(args, 1, 1, "decay follow-report DIR")
	dir := args[0]
	out := kit.MakeDir(dir, "follow")
	r := readRevision()
	data := loadAll(dir, r.load)
	path := readPath(filepath.Join(dir, "choice.json"))
	var keys, pairs, strikeRows, checks [][]any
	var last [][][]float64
	var lastTest func(i, k int) bool
	three := func(x [][][]float64, use func(i, k int) bool) []any {
		return kit.Map(x, func(m [][]float64) any { return meanGap(m, use) })
	}
	for key, row := range r.rows {
		n, name := row.Int("midi"), row.Text("note")
		kit.Assert(n == 21+key, "keys.csv is not complete")
		d, i := data[key], path[key]
		s := d.setups[i]
		changed := int(kit.Number(i != d.start))
		test := func(v, k int) bool { return k < 50 && d.ok[v][k] && testFrame(k) }
		errs := [][][]float64{d.residual[0], d.residual[d.start], d.residual[i]}
		late := []any{math.NaN(), math.NaN()}
		if changed == 1 {
			z := kit.LoadNPZ(keyPath(dir, "checked", n, ".npz"))
			y := z["y"].Rows()
			kit.Assert(!farOff(d.levels[i], y, .1), "replay of %d differs", n)
			errs[2] = difference(y, d.ref)
			for _, c := range z["stats"].Rows() {
				checks = append(checks, []any{n, name, int(c[0]), c[1], c[2], c[3], c[4]})
			}
			tail := func(v, k int) bool { return d.ok[v][k] && keyboardTimes[k] >= 10 }
			late = []any{meanGap(difference(d.old, d.ref), tail), meanGap(errs[2], tail)}
		}
		cells := append([]any{n, name, int(kit.Number(r.long[n])), changed, s.Get("rate"), s.Get("loss"), s.Get("shift"), countFrames(test)}, three(errs, test)...)
		cells = append(cells, three(errs, func(_, k int) bool { return k >= 1 && k < 5 })...)
		keys = append(keys, append(cells, late...))
		for v, velocity := range strikes {
			only := func(i, k int) bool { return i == v && test(i, k) }
			strikeRows = append(strikeRows, append([]any{n, name, velocity, changed, countFrames(only)}, three(errs, only)...))
		}
		if key > 0 {
			p := lastTest
			both := func(v, k int) bool { return p(v, k) && test(v, k) }
			gaps := make([][][]float64, 3)
			for e := range gaps {
				gaps[e] = kit.Map(kit.Range(0, 3), func(v int) []float64 { return kit.Sub(errs[e][v][:50], last[e][v][:50]) })
			}
			touched := changed == 1 || path[key-1] != data[key-1].start
			pairs = append(pairs, append([]any{r.rows[key-1].Text("note"), name, int(kit.Number(r.edges[n-1])), int(kit.Number(touched)), countFrames(both)}, three(gaps, both)...))
		}
		last, lastTest = errs, test
	}
	blankTable(filepath.Join(out, "keys.csv"), `midi note long changed rate loss shift frames approved prior revised
		early_approved early_prior early_revised after10_approved after10_revised`, keys)
	blankTable(filepath.Join(out, "pairs.csv"), "lower upper flagged touched frames approved prior revised", pairs)
	blankTable(filepath.Join(out, "strikes.csv"), "midi note velocity changed frames approved prior revised", strikeRows)
	blankTable(filepath.Join(out, "checks.csv"), "midi note rate gain_error min_step peak last_second", checks)
	kit.WriteFile(filepath.Join(out, "parameters.json.gz"), kit.Gzip(kit.Must(os.ReadFile(filepath.Join(dir, "refined.json")))))

	var pedal, cpu [][]any
	for _, mode := range []string{"approved", "prior", "refined"} {
		log := readText(filepath.Join(dir, mode+".log"))
		kit.Assert(strings.Contains(log, "PASS") && !strings.Contains(log, "FAIL"), "%s.log did not pass", mode)
		pedal = append(pedal, tagged(log, "measure,")...)
	}
	kit.Assert(len(pedal) == 54, "expected 54 pedal measurements, got %d", len(pedal))
	kit.WriteTable(filepath.Join(out, "pedal.csv"), strings.Fields("mode rate lowest_midi pedal held_db released_db repeated_db peak"), pedal)
	for _, state := range []string{"up", "down"} {
		for _, b := range benchmarks(filepath.Join(dir, state+".log"), "BenchmarkKeyboard/") {
			cpu = append(cpu, []any{state, b.number(1), b.part(2), b.iterations, b.ns, b.count, b.bytes, b.allocations})
		}
	}
	kit.Assert(len(cpu) == 72, "expected 72 CPU measurements, got %d", len(cpu))
	kit.WriteTable(filepath.Join(out, "cpu.csv"), strings.Fields("pedal notes mode iterations ns_per_block active_groups bytes_per_block allocs_per_block"), cpu)
}

// tagged returns the comma-separated cells after a tag in log lines.
func tagged(log, tag string) [][]any {
	var out [][]any
	for line := range strings.Lines(log) {
		if _, cells, ok := strings.Cut(strings.TrimSpace(line), tag); ok {
			out = append(out, kit.Map(strings.Split(cells, ","), func(s string) any { return s }))
		}
	}
	return out
}

// benchmark is a line of Go benchmark output with one additional counter.
type benchmark struct {
	parts                                     []string
	iterations, ns, count, bytes, allocations int
	unit                                      string
}

func (b benchmark) part(i int) string { return strings.SplitN(b.parts[i], "-", 2)[0] }

func (b benchmark) number(i int) int { return kit.Must(strconv.Atoi(b.part(i))) }

func benchmarks(path, prefix string) []benchmark {
	var out []benchmark
	for line := range strings.Lines(readText(path)) {
		if !strings.HasPrefix(line, prefix) {
			continue
		}
		f := strings.Fields(line)
		kit.Assert(len(f) == 10, "unexpected benchmark line %q", line)
		number := func(i int) int { return int(kit.Number(f[i])) }
		out = append(out, benchmark{strings.Split(f[0], "/"), number(1), number(2), number(4), number(6), number(8), f[5]})
	}
	return out
}

package physical

import (
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// table reads whitespace separated lines.
func table(path string) [][]string {
	var rows [][]string
	for line := range strings.Lines(read(path)) {
		rows = append(rows, strings.Fields(line))
	}
	return rows
}

func numbers(fields []string) []float64 {
	return kit.Map(fields, func(s string) float64 { return kit.Number(s) })
}

// evaluation holds the 14 measures of all three layers of every key.
type evaluation map[int][3][]float64

// readEvaluation reads metrics.csv and sweep.log of a run. It drops keys whose
// level does not rise with velocity at both sample rates.
func readEvaluation(run string, keys []int) evaluation {
	rows := map[strike][]float64{}
	for _, f := range table(filepath.Join(run, "metrics.csv")) {
		v := numbers(f)
		kit.Assert(len(v) == 16 && kit.Finite(v), "%s: invalid metric %v", run, f)
		s := strike{int(v[0]), int(v[1])}
		kit.Assert(rows[s] == nil, "%s: duplicate %v", run, s)
		rows[s] = v[2:]
	}
	rise := map[[2]int]float64{}
	for _, f := range table(filepath.Join(run, "sweep.log")) {
		kit.Assert(len(f) >= 4, "%s: invalid sweep %v", run, f)
		rise[[2]int{kit.Must(strconv.Atoi(f[1])), kit.Must(strconv.Atoi(f[2]))}] = kit.Number(f[3])
	}
	kit.Assert(len(rows) == 3*len(keys) && len(rise) == 2*len(keys), "%s: incomplete evaluation", run)
	out := evaluation{}
	for _, n := range keys {
		var e [3][]float64
		for l := range e {
			e[l] = rows[strike{n, l}]
			kit.Assert(e[l] != nil, "%s: no metrics for key %d layer %d", run, n, l)
		}
		rises := true
		for _, rate := range []int{44100, 48000} {
			d, ok := rise[[2]int{n, rate}]
			kit.Assert(ok, "%s: no sweep for key %d at %d Hz", run, n, rate)
			rises = rises && d > 0 && !math.IsInf(d, 0)
		}
		if rises {
			out[n] = e
		}
	}
	return out
}

// overLayers averages a measure over the strikes of a key.
func overLayers(strikes [3][]float64, f func(m []float64) float64) float64 {
	return kit.Mean(kit.Map(strikes[:], f))
}

func measure(i int) func(m []float64) float64 { return func(m []float64) float64 { return m[i] } }

// parameters copies the fields of a fitted note that a bank stores.
func parameters(model string, note *kit.Object) *kit.Object {
	fields := []string{"Poles", "Corr", "Shift"}
	if model == "dwg" {
		spatial, _ := note.Get("Spatial").(bool)
		kit.Assert(note.Float("Split") == 1./3 && note.Float("Contact") == .72 && spatial, "unexpected DWG parameters")
		fields = []string{"Hz", "Loops", "Rotate", "Adjust44", "Adjust", "Force"}
	} else {
		kit.Assert(len(note.List("Poles")) == 144, "unexpected mode count")
	}
	out := kit.NewObject()
	for _, f := range fields {
		out.Set(f, note.Get(f))
	}
	return out
}

func fittedFile(model string) string {
	if model == "modal" {
		return "aligned.json"
	}
	return "final.json"
}

// selection chooses between the runs of a fitting campaign.
type selection struct {
	keys   []int
	modal  []string
	dwg    []string
	groups [][2]int // key ranges summarized in the report
	local  bool     // fitted every recorded key, rather than the outer 52
}

func fullSelection() selection {
	return selection{outer, []string{"m36", "m240", "t144", "b144"}, []string{"d1", "d2", "d3", "d4", "j1", "force", "attack", "resonance"},
		[][2]int{{21, 47}, {84, 108}}, false}
}

// localSelection covers the keys recorded for the PNC study in I/src, without
// the stages for the treble.
func localSelection() selection {
	s := fullSelection()
	s.keys = nil
	for _, p := range kit.Must(filepath.Glob("I/src/I*-0.wav")) {
		s.keys = append(s.keys, kit.Must(strconv.Atoi(strings.TrimSuffix(filepath.Base(p)[1:], "-0.wav"))))
	}
	slices.Sort(s.keys)
	kit.Assert(len(s.keys) > 0, "no recordings in I/src")
	s.modal, s.dwg = s.modal[:2], s.dwg[:6]
	s.groups, s.local = [][2]int{{48, 83}}, true
	return s
}

// score balances transient shape, sustained spectrum and decay. It caps the
// late error once a treble note is down to background noise.
func score(m []float64) float64 {
	return m[6] + .7*m[7] + .02*m[8] + .18*m[9] + .12*m[10] + .15*m[4] + .025*min(15., m[12])
}

// summary holds score, spectral error, attack error and late level error.
type summary [4]float64

func (s selection) load(folder string) map[int]summary {
	keys := s.keys
	// These stages fit the treble only.
	for _, prefix := range []string{"t", "b", "attack", "resonance"} {
		if !s.local && strings.HasPrefix(filepath.Base(folder), prefix) {
			keys = kit.Range(84, 109)
		}
	}
	out := map[int]summary{}
	for n, e := range readEvaluation(folder, keys) {
		if max(math.Abs(e[0][13]), math.Abs(e[1][13]), math.Abs(e[2][13])) <= .25 {
			out[n] = summary{overLayers(e, score), overLayers(e, measure(7)), overLayers(e, measure(10)), overLayers(e, measure(12))}
		}
	}
	return out
}

// best names the run with the lowest score of a key, the first if equal.
func best[T any](runs []string, results map[string]map[int]T, key int, score func(T) float64) string {
	name, lowest := "", math.Inf(1)
	for _, r := range runs {
		if v, ok := results[r][key]; ok && score(v) < lowest {
			name, lowest = r, score(v)
		}
	}
	kit.Assert(name != "", "no valid run for key %d", key)
	return name
}

func total(s summary) float64 { return s[0] }

func (s selection) loadRuns(bank, file string, runs []string) (map[string]map[int]summary, map[string]*kit.Object) {
	metrics, notes := map[string]map[int]summary{}, map[string]*kit.Object{}
	for _, r := range runs {
		metrics[r] = s.load(filepath.Join(bank, r))
		notes[r] = kit.ReadObject(filepath.Join(bank, r, file))
	}
	return metrics, notes
}

// pack merges the best fits of one model with the existing middle range.
func (s selection) pack(bank, model string, runs []string) (report [][]any) {
	name := model + ".json.gz"
	if bank == "S" {
		name = model + "-salamander.json.gz"
	}
	result := kit.NewObject()
	if !s.local {
		result = kit.ReadObject(filepath.Join("internal/physicalfit", name))
		kit.Assert(result.Len() == 36, "%s: unexpected keys", name)
		for n := 48; n < 84; n++ {
			result.Get(strconv.Itoa(n))
		}
	}
	metrics, notes := s.loadRuns(bank, fittedFile(model), runs)
	selected := map[int]summary{}
	for _, n := range s.keys {
		winner := best(runs, metrics, n, total)
		selected[n] = metrics[winner][n]
		for _, r := range runs {
			if m, ok := metrics[r][n]; ok {
				report = append(report, []any{bank, model, n, r, int(kit.Number(r == winner)), m[0], m[1], m[2], m[3]})
			}
		}
		key := strconv.Itoa(n)
		result.Set(key, parameters(model, notes[winner].Object(key)))
	}
	metrics["selected"] = selected
	for _, r := range append(slices.Clone(runs), "selected") {
		for _, g := range s.groups {
			var group []summary
			for _, n := range slices.Sorted(maps.Keys(metrics[r])) {
				if n >= g[0] && n <= g[1] {
					group = append(group, metrics[r][n])
				}
			}
			if len(group) > 0 {
				line := []any{bank, model, r, g[0], len(group)}
				for i := range 4 {
					line = append(line, kit.Repr(kit.Decimals(kit.Mean(kit.Map(group, func(m summary) float64 { return m[i] })), 5)))
				}
				fmt.Println(line...)
			}
		}
	}
	ordered := kit.NewObject()
	for n := range 128 {
		if key := strconv.Itoa(n); result.Has(key) {
			ordered.Set(key, result.Get(key))
		}
	}
	kit.WriteJSON(filepath.Join(kit.MakeDir("banks"), name), ordered)
	return report
}

// start selects the previous results that a fitting stage begins with.
func (s selection) start(bank, stage string) {
	runs, model, name := s.dwg[:5], "dwg", "start.json"
	switch stage {
	case "polish":
		runs, model, name = s.modal, "modal", "modal.json"
	case "attack":
		runs, name = s.dwg[:6], "dwg.json"
	case "resonance":
		runs, name = s.dwg[:7], "dwg.json"
	}
	metrics, notes := s.loadRuns(bank, fittedFile(model), runs)
	result := kit.NewObject()
	for _, n := range s.keys {
		// Treble stages have no result for the bass.
		key := strconv.Itoa(n)
		result.Set(key, notes[best(runs, metrics, n, total)].Get(key))
	}
	kit.WriteFile(filepath.Join(bank, stage, name), kit.Encode(result, false))
}

// packStep selects one shared calibration per key. Without a bank it writes
// banks and selection.csv, otherwise the start of a fitting stage.
func packStep(args []string) {
	s := fullSelection()
	if len(args) > 0 && args[0] == "-local" {
		s, args = localSelection(), args[1:]
	}
	kit.Args(args, 0, 2, "physical pack [-local] [I|S [force|polish|attack|resonance]]")
	if len(args) > 0 {
		stage := "force"
		if len(args) == 2 {
			stage = args[1]
		}
		kit.Assert(slices.Contains([]string{"force", "polish", "attack", "resonance"}, stage), "unknown stage %q", stage)
		s.start(args[0], stage)
		return
	}
	banks := []string{"I", "S"}
	if s.local {
		banks = banks[:1]
	}
	var rows [][]any
	for _, bank := range banks {
		rows = append(rows, s.pack(bank, "modal", append(slices.Clone(s.modal), "polish"))...)
		rows = append(rows, s.pack(bank, "dwg", s.dwg)...)
	}
	kit.WriteTable("selection.csv", []string{"bank", "model", "key", "run", "selected", "score", "spectrum", "attack", "late_db"}, rows)
}

// packYamaha selects complete Yamaha keys from the measured runs in DIR.
func packYamaha(args []string) {
	kit.Args(args, 1, 1, "physical pack-yamaha DIR")
	// Same terms as the DWG loss fit, evaluated on all overlapping long frames.
	cost := func(m []float64) float64 { return m[6] + .7*m[7] + .02*m[8] + .045*m[12] }
	average := func(e [3][]float64) float64 { return overLayers(e, cost) }
	keys := kit.Range(48, 84)
	for _, v := range []struct {
		model string
		runs  []string
	}{{"modal", []string{"m36", "m240"}}, {"dwg", []string{"d1", "d2", "d3", "d4"}}} {
		metrics, notes := map[string]map[int][3][]float64{}, map[string]*kit.Object{}
		for _, r := range v.runs {
			metrics[r] = readEvaluation(filepath.Join(args[0], r), keys)
			notes[r] = kit.ReadObject(filepath.Join(args[0], r, fittedFile(v.model)))
		}
		bank := kit.NewObject()
		selected := map[int][3][]float64{}
		count := map[string]int{}
		for _, n := range keys {
			winner := best(v.runs, metrics, n, average)
			selected[n] = metrics[winner][n]
			count[winner]++
			key := strconv.Itoa(n)
			bank.Set(key, parameters(v.model, notes[winner].Object(key)))
		}
		fmt.Println(v.model, count)
		metrics["selected"] = selected
		for _, r := range append(slices.Clone(v.runs), "selected") {
			var strikes [][]float64
			for _, n := range slices.Sorted(maps.Keys(metrics[r])) {
				e := metrics[r][n]
				strikes = append(strikes, e[:]...)
			}
			fmt.Println(r, len(strikes), kit.Mean(kit.Map(strikes, cost)), kit.Mean(kit.Column(strikes, 7)), kit.Mean(kit.Column(strikes, 12)))
		}
		kit.WriteJSON(kit.Root("internal/physicalfit", v.model+"-salamander.json.gz"), bank)
	}
}

// resonanceSeed initializes two fast DWG loops from the measured treble
// resonances of BANK/polish, for BANK/resonance.
func resonanceSeed(args []string) {
	kit.Args(args, 1, 1, "physical resonance-seed BANK")
	folder := filepath.Join(args[0], "resonance")
	modes := kit.ReadObject(filepath.Join(args[0], "polish/aligned.json"))
	waveguides := kit.ReadObject(filepath.Join(folder, "dwg.json"))
	for n := 84; n < 109; n++ {
		key := strconv.Itoa(n)
		note := waveguides.Object(key)
		waveguides.Set(key, note.With("Loops", seedLoops(note.Rows("Loops"), note.Floats("Hz")[0], modes.Object(key).List("Poles"))))
	}
	kit.WriteFile(filepath.Join(folder, "seed.json"), kit.Encode(waveguides, false))
}

func seedLoops(loops [][]float64, pitch float64, poles []any) [][]float64 {
	type resonance struct{ hz, rate, strength float64 }
	var nearby []resonance
	for _, v := range poles {
		p := v.(*kit.Object)
		r := resonance{hz: p.Float("Hz"), rate: p.Float("Rate")}
		if math.Abs(r.hz/pitch-1) < .024 && r.rate > 2 {
			// Integrated energy after the fastest part of the hammer contact.
			r.strength = (kit.Energy(p.Floats("X")) + kit.Energy(p.Floats("Y"))) * math.Exp(-.024*r.rate) / (1 + r.rate)
			nearby = append(nearby, r)
		}
	}
	slices.SortStableFunc(nearby, func(a, b resonance) int { return cmpFloat(b.strength, a.strength) })
	// Keep one slow component at the original tuning. The other two can cover a
	// wider transient than the initial six-cent unison search.
	order := slices.Clone(loops)
	slices.SortStableFunc(order, func(a, b []float64) int { return cmpFloat(a[1], b[1]) })
	for _, loop := range order[1:] {
		if len(nearby) == 0 {
			break
		}
		f, rate := nearby[0].hz, nearby[0].rate
		nearby = slices.DeleteFunc(nearby[1:], func(p resonance) bool { return math.Abs(p.hz-f) <= 1.5 })
		loop[0], loop[2] = f, min(loop[2], .002)
		damping := f * .5 * math.Log1p(4*loop[2]*math.Pow(math.Sin(math.Pi*f/kit.SampleRate), 2))
		loop[1] = max(.08, min(65., rate-damping-f*.00047))
	}
	return loops
}

func cmpFloat(a, b float64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// verifyModal summarizes the fits of C3 to B5 in a modal study directory and
// compares their renders with the recordings.
func verifyModal(args []string) {
	kit.Args(args, 1, 1, "physical verify-modal DIR")
	dir := func(name string) string { return filepath.Join(args[0], name) }
	show := func(label string, x []float64) {
		v := []any{label, "mean median min max"}
		for _, f := range []func([]float64) float64{kit.Mean, kit.Median, slices.Min[[]float64], slices.Max[[]float64]} {
			v = append(v, kit.Repr(kit.Decimals(f(x), 6)))
		}
		fmt.Println(v...)
	}
	db := func(v float64) float64 { return kit.DB20(max(v, 1e-14)) }
	bank := kit.ReadObject(dir("aligned.json"))
	kit.Assert(bank.Len() == 36, "expected 36 keys")
	show("First fitted pole deviation, cents", kit.Map(bank.Keys(), func(n string) float64 {
		first := bank.Object(n).List("Poles")[0].(*kit.Object)
		return 1200 * math.Log2(first.Float("Hz")/kit.PitchHz(kit.Must(strconv.Atoi(n))))
	}))
	column := func(rows [][]string, i int, keep func(f []string) bool) (x []float64) {
		for _, f := range rows {
			if keep(f) {
				x = append(x, kit.Number(f[i]))
			}
		}
		return x
	}
	poles, aligned := table(dir("poles.log")), table(dir("align.log"))
	for _, k := range []string{"omp", "optimized"} {
		show(k+" 3.5s weighted residual dB", column(poles, 2, func(f []string) bool { return f[0] == k }))
	}
	all := func([]string) bool { return true }
	show("original correlation", column(aligned, 3, all))
	show("aligned correlation", column(aligned, 4, all))
	if kit.Exists(dir("sweep.log")) {
		if sweep := table(dir("sweep.log")); len(sweep) == 72 {
			for _, rate := range []string{"44100", "48000"} {
				x := column(sweep, 3, func(f []string) bool { return f[2] == rate })
				show(rate+" minimum adjacent velocity rise, dB", x)
				kit.Assert(slices.Min(x) > 0, "level falls with velocity at %s Hz", rate)
			}
		}
	}
	source := dir("src")
	if !kit.Exists(source) {
		source = dir("../src")
	}
	var metrics [4][]float64
	for n := 48; n < 84; n++ {
		for l := range 3 {
			name := fmt.Sprintf("I%d-%d", n, l)
			y := kit.ReadF32(dir("eval/" + name + ".raw"))
			x := pcm16(kit.Must(os.ReadFile(filepath.Join(source, name+".wav")))[44 : 44+192000])
			kit.Assert(len(y) == 96000, "%s: unexpected length", name)
			ref := kit.Float64s(x)
			gain := kit.RMS(y[:9600]) / kit.RMS(ref[:9600])
			residual := kit.RMS(kit.Sub(kit.Scaled(ref, gain), y))
			for i, v := range [4]float64{
				db(residual / kit.RMS(y)),
				math.Abs(db(kit.RMS(y[48000:]) / kit.RMS(ref[48000:]) / gain)),
				kit.Peak(y),
				math.Abs(db(kit.RMS(y[:9600]) / []float64{.26, .55, 1}[l] / (3000. / 32768))),
			} {
				metrics[i] = append(metrics[i], v)
			}
		}
	}
	for i, label := range []string{"2s waveform residual dB", "late level MAE dB", "abs peak", "200ms anchor level absolute error dB"} {
		kit.Assert(kit.Finite(metrics[i]), "non-finite %s", label)
		show(label, metrics[i])
	}
}

// packKawai packs the measured winner per key of the waveguide study in
// scripts/kawai-dwg, keeping the shipping bank unchanged.
func packKawai(args []string) {
	kit.Args(args, 2, 2, "physical pack-kawai WORK DEST")
	work, dest := args[0], args[1]
	kit.Assert(!kit.Exists(dest), "%s exists", dest)
	kit.MakeDir(dest)
	original := kit.ReadObject(globalfit.BankPath("dwg", "kawai-grand"))
	fields := []string{"Score", "Spectrum", "Attack", "Short", "Late", "Tail"}
	added := []string{"Attack", "Spread", "Dispersive", "ExtraHz", "ExtraForce"}
	layers := func(v any) []*kit.Object {
		return kit.Map(v.([]any), func(m any) *kit.Object { return m.(*kit.Object) })
	}
	average := func(measures []*kit.Object, late float64) float64 {
		return kit.Mean(kit.Map(measures, func(m *kit.Object) float64 { return m.Float("Score") + late*m.Float("Late") }))
	}
	bank := kit.NewObject()
	type row struct {
		key      int
		velocity int
		stage    string
		selected bool
		end      float64
		values   []float64
	}
	var rows []row
	for n := 21; n < 109; n++ {
		key := strconv.Itoa(n)
		load := func(stage string) *kit.Object { return kit.ReadObject(filepath.Join(work, stage, key+".json")) }
		screen, full, shipped := load("screen"), load("full"), original.Object(key)
		trials := kit.NewObject("original", kit.NewObject("Measures", full.Get("original"), "Note", shipped),
			"full", full.Get("winner"), "polish", load("polish"))
		if n >= 78 && n <= 83 {
			trials.Set("unison", load("unison"))
			trials.Set("balance", load("balance"))
		}
		result := func(stage string, late float64) float64 {
			return average(layers(trials.Object(stage).Get("Measures")), late)
		}
		chosen := "original"
		for _, stage := range trials.Keys() {
			if result(stage, 0) < result(chosen, 0) {
				chosen = stage
			}
		}
		if trials.Has("balance") && result("balance", .035) < result(chosen, .035) {
			chosen = "balance"
		}
		note, packed := trials.Object(chosen).Object("Note"), kit.NewObject()
		for _, k := range note.Keys() {
			if v := note.Get(k); shipped.Has(k) || slices.Contains(added, k) && present(v) {
				packed.Set(k, v)
			}
		}
		bank.Set(key, packed)
		history := kit.NewObject()
		for _, stage := range trials.Keys() {
			history.Set(stage, trials.Object(stage).Get("Measures"))
		}
		for _, stage := range []string{"attack", "damping", "dispersion"} {
			if screen.Has(stage) {
				history.Set("test-"+stage, screen.Get(stage))
			}
		}
		if n <= 47 {
			bass := load("bass")
			for _, count := range []string{"24", "48"} {
				history.Set("test-"+count, bass.Get(count))
			}
		}
		for _, stage := range history.Keys() {
			for layer, m := range layers(history.Get(stage)) {
				rows = append(rows, row{n, []int{32, 80, 127}[layer], stage, chosen == stage, screen.Floats("end")[layer] / kit.SampleRate,
					kit.Map(fields, func(f string) float64 { return kit.Decimals(m.Float(f), 8) })})
			}
		}
	}
	kit.WriteJSON(filepath.Join(dest, "dwg-kawai-grand.json.gz"), bank)
	kit.WriteTable(filepath.Join(dest, "selection.csv"), append([]string{"key", "velocity", "stage", "selected", "end_s"}, fields...),
		kit.Map(rows, func(r row) []any {
			cells := []any{r.key, r.velocity, r.stage, int(kit.Number(r.selected)), r.end}
			for _, v := range r.values {
				cells = append(cells, v)
			}
			return cells
		}))
	for _, g := range [][2]int{{21, 47}, {48, 77}, {78, 83}, {84, 108}, {21, 108}} {
		for _, name := range []string{"original", "selected"} {
			line := []any{g[0], g[1], name}
			for i, field := range fields {
				var x []float64
				for _, r := range rows {
					wanted := r.selected
					if name == "original" {
						wanted = r.stage == name
					}
					// Only strikes longer than two seconds have a tail.
					if wanted && r.key >= g[0] && r.key <= g[1] && (field != "Tail" || r.end > 2) {
						x = append(x, r.values[i])
					}
				}
				line = append(line, kit.Decimals(kit.Mean(x), 5))
			}
			fmt.Println(line...)
		}
	}
}

// present reports whether an optional parameter holds anything but zeros. A
// nested list counts if it has any entry.
func present(v any) bool {
	list, ok := v.([]any)
	if !ok {
		return nonzero(v)
	}
	return slices.ContainsFunc(list, nonzero)
}

func nonzero(v any) bool {
	switch v := v.(type) {
	case nil:
		return false
	case []any:
		return len(v) > 0
	}
	return kit.Number(v) != 0
}

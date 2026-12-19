package decay

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// cpuOverlay prepares CPU experiments on the keyboard overlay. Both builds also
// hash the full 12-second signal of isolated notes.
func cpuOverlay(args []string) {
	kit.Args(args, 1, 1, "decay cpu-overlay DIR")
	dir := args[0]
	kit.WriteJSON(filepath.Join(dir, "prior.json"), readRevision().prior)
	kit.WriteJSON(filepath.Join(dir, "refined.json"), kit.ReadObject(here("results/followup/parameters.json.gz")))
	held := readText(here("cpu_held_test.go.in"))
	for _, kind := range []string{"keyboard", "cpu"} {
		edits, test, keyboard := keyboardEdits(), held, readText(here("keyboard_test.go.in"))
		if kind == "cpu" {
			edits = cpuEdits()
			test = kit.Replace(test, "// CPU_MODE", "g.cpuFast, g.cpuVector, g.cpuGate = true, true, true")
			keyboard = kit.Replace(keyboard, "return inst", "if mode := os.Getenv(\"CPU_MODE\"); mode != \"\" { setCPU(inst, mode) }\n return inst")
		}
		o := writeKeyboard(dir, kind, edits)
		if kind == "cpu" {
			o.Add("piano/cpu_axis.go", here("cpu_axis.go.in"))
			o.Add("piano/cpu_compare_test.go", here("cpu_compare_test.go.in"))
		}
		o.Put("piano/keyboard_test.go", keyboard)
		o.Put("piano/cpu_held_test.go", test)
		o.Add("piano/global_study.go", filepath.Join(dir, "axis/global_study.go"))
		kit.Check(os.Rename(o.Write(), filepath.Join(dir, kind+".json")))
	}
}

func compareRecords(a, b []any) int {
	return slices.Compare(kit.Map(a, kit.Text), kit.Map(b, kit.Text))
}

func cpuRecords(dir, file, tag string) [][]any {
	log := readText(filepath.Join(dir, file))
	lines := strings.Split(strings.TrimRight(log, "\n"), "\n")
	kit.Assert(lines[len(lines)-1] == "PASS", "%s did not pass", file)
	rows := tagged(log, tag)
	slices.SortFunc(rows, compareRecords)
	return rows
}

// cpuReport compares matched native CPU runs and validates the waveform
// hashes.
func cpuReport(args []string) {
	kit.Args(args, 1, 1, "decay cpu-report DIR")
	dir := args[0]
	out := kit.MakeDir(dir, "metrics")
	write := func(name, header string, rows [][]any) {
		kit.WriteTable(filepath.Join(out, name), strings.Fields(header), rows)
	}
	var runs [][]any
	times := map[string][]float64{}
	for _, file := range []string{"up", "down", "bench"} {
		for _, b := range benchmarks(filepath.Join(dir, file+".log"), "Benchmark") {
			kit.Assert(b.iterations == 240 && b.bytes == 0 && b.allocations == 0, "%s.log: unexpected run %v", file, b)
			pedal, mode, notes := file, "original", 0
			if file == "bench" {
				pedal, mode, notes = map[bool]string{true: "down", false: "up"}[b.parts[1] == "true"], b.part(3), b.number(2)
			} else {
				notes = b.number(1)
			}
			runs = append(runs, []any{pedal, notes, mode, b.ns, b.unit, b.count})
			id := fmt.Sprint(pedal, notes, mode)
			times[id] = append(times[id], float64(b.ns)/1e6)
		}
	}
	kit.Assert(len(runs) == 108, "expected 108 runs, got %d", len(runs))
	write("timings.csv", "pedal notes mode ns_per_block counter value", runs)
	for _, pedal := range []string{"up", "down"} {
		for _, notes := range []int{2, 16, 24} {
			var medians []float64
			for _, mode := range []string{"original", "indexed", "fused", "simd", "gate", "both"} {
				t := times[fmt.Sprint(pedal, notes, mode)]
				kit.Assert(len(t) == 3, "expected three runs of %s", mode)
				medians = append(medians, kit.Decimals(kit.Median(t), 3))
			}
			fmt.Println(pedal, notes, medians)
		}
	}

	equal := func(a, b []any) bool { return slices.Equal(a, b) }
	hashes := cpuRecords(dir, "keyboard-held.log", "held,")
	kit.Assert(len(hashes) == 270 && slices.EqualFunc(hashes, cpuRecords(dir, "cpu-held.log", "held,"), equal), "the waveforms differ")
	kit.Assert(len(slices.CompactFunc(slices.Clone(hashes), func(a, b []any) bool { return equal(a[:3], b[:3]) })) == 270, "repeated notes")
	write("holds.csv", "midi rate velocity sha256", hashes)
	differences := cpuRecords(dir, "compare.log", "compare,")
	kit.Assert(len(differences) == 24, "expected 24 comparisons, got %d", len(differences))
	write("differences.csv", "rate pedal mode relative_rms_db peak_difference", differences)
	var rows, base [][]any
	for _, mode := range []string{"original", "simd", "both"} {
		cases := cpuRecords(dir, mode+".pedal", "measure,")
		kit.Assert(len(cases) == 18, "expected 18 pedal cases, got %d", len(cases))
		if mode == "original" {
			base = cases
		}
		change := make([]float64, 4)
		for i, c := range cases {
			kit.Assert(equal(c[:4], base[i][:4]), "%s.pedal has other cases", mode)
			rows = append(rows, append([]any{mode}, c[1:]...))
			for j := range change {
				change[j] = max(change[j], math.Abs(kit.Number(c[4+j])-kit.Number(base[i][4+j])))
			}
		}
		fmt.Println(mode, "max absolute changes", change)
	}
	write("release.csv", "mode rate lowest_midi pedal held_db release_db repeat_db peak", rows)
}

// couplingReport aggregates the paired sweeps of coupling.sh.
func couplingReport(args []string) {
	kit.Args(args, 1, 1, "decay coupling RESULT.csv")
	rows := kit.ReadCSV(args[0])
	type strike struct{ key, vel int }
	var sounds []string
	for _, r := range rows {
		if !slices.Contains(sounds, r.Text("sound")) {
			sounds = append(sounds, r.Text("sound"))
		}
	}
	slices.Sort(sounds)
	for _, sound := range sounds {
		data := map[string]map[strike]*kit.Object{}
		var modes []string
		for _, r := range rows {
			if r.Text("sound") != sound {
				continue
			}
			mode := r.Text("mode")
			if data[mode] == nil {
				data[mode] = map[strike]*kit.Object{}
				modes = append(modes, mode)
			}
			data[mode][strike{r.Int("key"), r.Int("v")}] = r
		}
		base := data["stock"]
		var ids []strike
		for id := range base {
			ids = append(ids, id)
		}
		slices.SortFunc(ids, func(a, b strike) int { return (a.key-b.key)*1000 + a.vel - b.vel })
		fmt.Println(sound, "strikes", len(base))
		fmt.Println("mode eligible late_MAE mid_MAE attack_shift attack_spectrum spectrum2 late11_max wins")
		finite := func(r *kit.Object) bool { return kit.Finite([]float64{r.Float("half_mae")}) }
		for _, mode := range modes {
			g := data[mode]
			var late, mid, shift, attack, two, eleven []float64
			wins := 0
			for _, id := range ids {
				r := g[id]
				mid, attack = append(mid, math.Abs(r.Float("mid"))), append(attack, r.Float("attack_spec"))
				shift = append(shift, math.Abs(r.Float("attack_db")-base[id].Float("attack_db")))
				two, eleven = append(two, r.Float("spec2")), append(eleven, r.Float("late11"))
				if finite(r) {
					late = append(late, r.Float("half_mae"))
					if r.Float("half_mae") < base[id].Float("half_mae") {
						wins++
					}
				}
			}
			fmt.Printf("%s %d %.4f %.4f %.4f %.4f %.4f %.4f %d\n", mode, len(late), kit.Mean(late), kit.Mean(mid), kit.Mean(shift), kit.Mean(attack), kit.Mean(two), slices.Max(eleven), wins)
		}
		columns := []string{"stock", "passive", "none", "axis05", "axis1", "axis2"}
		fmt.Println("key", strings.Join(columns, " "))
		for _, key := range slices.Compact(kit.Map(ids, func(id strike) int { return id.key })) {
			line := strconv.Itoa(key)
			for _, mode := range columns {
				var late []float64
				for id, r := range data[mode] {
					if id.key == key && finite(r) {
						late = append(late, r.Float("half_mae"))
					}
				}
				if len(late) == 0 {
					line += " -"
				} else {
					line += fmt.Sprintf(" %.2f", kit.Mean(late))
				}
			}
			fmt.Println(line)
		}
	}
}

// Steps are the commands of this study.
var Steps = map[string]func(args []string){
	"adaptive":         adaptive,
	"axis":             studyAxis,
	"batch-checks":     batchChecks,
	"batch-overlay":    batchOverlay,
	"beat-events":      beatEvents,
	"beat-fit":         beatFit,
	"beat-listen":      beatListen,
	"beat-play":        beatPlay,
	"beat-source":      beatSource,
	"beat-verify":      beatVerify,
	"capacity":         capacity,
	"compare":          comparison,
	"coupling":         couplingReport,
	"cpu-overlay":      cpuOverlay,
	"cpu-report":       cpuReport,
	"excitation":       excitation,
	"fit":              fitStep,
	"focus":            focusFit,
	"focus-bands":      focusBands,
	"focus-long":       focusLong,
	"focus-pedal":      focusPedal,
	"focus-score":      focusScore,
	"follow-report":    followReport,
	"follow-select":    followSelect,
	"follow-sweep":     followSweep,
	"joint":            probeJoint,
	"keyboard-overlay": keyboardOverlay,
	"keyboard-report":  keyboardReport,
	"keyboard-select":  keyboardSelect,
	"keyboard-survey":  surveyKeyboard,
	"keyboard-sweep":   keyboardSweep,
	"keyboard-verify":  keyboardVerify,
	"live-native":      liveNative,
	"live-report":      liveReport,
	"live-web":         liveWeb,
	"loss":             lossStep,
	"loss-grid":        lossGrid,
	"survey":           surveyStep,
	"verify":           verifyFit,
}

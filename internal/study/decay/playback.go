package decay

import (
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const passageLength = 1833600 // samples of the test passage

// performance plays the passage and the pedal, repeat and release checks with
// the original and the joint bank, waveguide only.
func performance(dir string) {
	kit.WriteJSON(filepath.Join(dir, "previous.json"), originalBank(c3))
	code := kit.Edited(globalfit.Template("globalfit/performance_test.go.in"),
		[2]string{"StringModelDWG, StringModelModal", "StringModelDWG"},
		[2]string{`original := fullRangePiano(t, model, "meta-upright", rate)`, `prior := *p
			prior.fit = nil
			raw, err := os.ReadFile(filepath.Join(os.Getenv("GLOBAL_DIR"), "previous.json"))
			if err != nil { t.Fatal(err) }
			if err := json.Unmarshal(raw, &prior.fit); err != nil { t.Fatal(err) }
			original := NewPiano(rate, 16, &prior)`})
	o := kit.NewOverlay(kit.Root(), kit.MakeDir(dir, "play"))
	o.Put("piano/global_performance_test.go", code)
	goTool(playEnv(dir, dir), "test", "-tags", "asm", "-overlay="+o.Write(), "./piano", "-count=1", "-run", "^TestGlobalPerformance$", "-v")
}

func playEnv(dir, out string) []string {
	return []string{
		"FOCUS_DIR=" + kit.Must(filepath.Abs(dir)), "GLOBAL_DIR=" + kit.Must(filepath.Abs(out)),
		"GLOBAL_MIDI=" + kit.Root("scripts/steinway-physical/midi.json"),
	}
}

var (
	loudnessLine = regexp.MustCompile(`I:\s*([-\d.]+) LUFS`)
	peakLine     = regexp.MustCompile(`Peak:\s*([-\d.]+) dBFS`)
)

// loudness returns integrated loudness and true peak of a mono signal.
func loudness(x []float64) (level, peak float64) {
	cmd := exec.Command("ffmpeg", "-hide_banner", "-f", "f32le", "-ar", "48000", "-ac", "1", "-i", "-",
		"-af", "ebur128=peak=true", "-f", "null", "-")
	cmd.Stdin = strings.NewReader(string(kit.EncodeF32(x)))
	log, err := cmd.CombinedOutput()
	kit.Assert(err == nil, "ffmpeg: %v\n%s", err, log)
	_, summary, _ := strings.Cut(string(log), "Summary:")
	value := func(r *regexp.Regexp) float64 {
		m := r.FindStringSubmatch(summary)
		kit.Assert(m != nil, "no loudness summary from ffmpeg")
		return kit.Number(m[1])
	}
	return value(loudnessLine), value(peakLine)
}

// exportPair writes two signals at equal loudness.
func exportPair(out, name string, audio [2][]float64, tags [2]string) {
	var levels [2]float64
	goal := -22.
	for i, x := range audio {
		kit.Assert(kit.Finite(x) && kit.Peak(x) > 0, "%s-%s: invalid audio", name, tags[i])
		level, peak := loudness(x)
		levels[i], goal = level, min(goal, level-peak-2)
	}
	var results [2][2]float64
	for i, x := range audio {
		y := kit.Scaled(x, kit.FromDB(goal-levels[i]))
		// Quiet sustained blocks can cross the absolute loudness gate. Measure
		// again after scaling and before writing the 16-bit pair.
		for range 5 {
			level, _ := loudness(kit.Map(y, func(v float64) float64 { return math.RoundToEven(v*32767) / 32768 }))
			if math.Abs(level-goal) < .05 {
				break
			}
			y = kit.Scaled(y, kit.FromDB(goal-level))
		}
		kit.Assert(kit.Peak(y) < .96, "%s-%s is too loud", name, tags[i])
		path := filepath.Join(out, name+"-"+tags[i]+".wav")
		kit.WriteFile(path, kit.EncodeWAV(kit.PCM16(kit.Scaled(y, 32767)), rate, 1))
		z := kit.ReadPCM(path)
		kit.Assert(len(z) == len(y), "%s is incomplete", path)
		results[i][0], results[i][1] = loudness(kit.Scaled(z, 1./32768))
	}
	fmt.Println(name, results)
	kit.Assert(math.Abs(results[0][0]-results[1][0]) < .2 && max(results[0][1], results[1][1]) < -1, "%s: levels do not match", name)
}

func readPassages(dir string, names [2]string) [2][]float64 {
	var out [2][]float64
	for i, n := range names {
		out[i] = kit.ReadF32(filepath.Join(dir, n+".f32"))
		kit.Assert(len(out[i]) == passageLength && kit.Finite(out[i]), "%s.f32 is no complete passage", n)
	}
	kit.Assert(kit.Peak(kit.Sub(out[0], out[1])) > 0, "%v are identical", names)
	return out
}

func newFolder(path string) {
	kit.MakeDir(filepath.Dir(path))
	kit.Check(os.Mkdir(path, 0o755))
}

// clip fades the end of a signal and appends silence.
func clip(x []float64, fade, silence int) []float64 {
	y := append([]float64(nil), x...)
	for i, g := range kit.Linspace(1, 0, fade) {
		y[len(y)-fade+i] *= g
	}
	return append(y, make([]float64, silence)...)
}

// comparison replays the same MIDI through the stock and the joint waveguide,
// with constant gains.
func comparison(args []string) {
	kit.Args(args, 2, 2, "decay compare DIR OUT")
	dir, out := args[0], args[1]
	performance(dir)
	newFolder(out)
	tags := [2]string{"stock", "joint"}
	exportPair(out, "prelude", readPassages(dir, [2]string{"dwg-original", "dwg-study"}), tags)
	stock, joint := originalBank(c3), kit.ReadObject(filepath.Join(dir, "dwg-study.json.gz"))
	var notes [2][]float64
	for _, n := range []int{63, 65, 69, 76} {
		id := fmt.Sprint(n)
		for i, y := range renderNotes(dir, n, []*kit.Object{stock.Object(id), joint.Object(id)}, []int{80}, rate, 5, false) {
			notes[i] = append(notes[i], clip(y[0], 2400, 12000)...)
		}
	}
	exportPair(out, "notes", notes, tags)
	kit.WriteFile(filepath.Join(out, "listen.html"), []byte(readText(here("listen.html.in"))))
}

var beatTags = [2]string{"approved", "experiment"}

// beatListen makes level-matched pairs for the comparison of two keys.
func beatListen(args []string) {
	kit.Args(args, 3, 3, "decay beat-listen notes|passage DIR OUT")
	dir, out := args[1], args[2]
	switch args[0] {
	case "notes":
		newFolder(out)
		root := exchangeDir(dir, "0.45")
		var pair [2][]float64
		for _, n := range focusKeys {
			for i, v := range []struct {
				dir string
				key *kit.Object
			}{{dir, approved(n)}, {root, readNote(filepath.Join(root, fmt.Sprintf("%s-%d.json", c3, n)))}} {
				for _, x := range renderNotes(v.dir, n, []*kit.Object{v.key}, []int{80, 32, 127}, rate, 10, false)[0] {
					pair[i] = append(pair[i], clip(x, 4800, rate/2)...)
				}
			}
		}
		exportPair(out, "notes", pair, beatTags)
	case "passage":
		exportPair(out, "prelude", readPassages(dir, beatTags), beatTags)
		kit.WriteFile(filepath.Join(out, "listen.html"), []byte(readText(here("beat_listen.html.in"))))
	default:
		kit.Assert(false, "expected notes or passage, got %q", args[0])
	}
}

// pedalOverlay links the dampers of the second polarization to the keys.
func pedalOverlay(dir string) *kit.Overlay {
	src := filepath.Join(exchangeDir(dir, "0.45"))
	o := kit.NewOverlay(kit.Root(), kit.MakeDir(dir, "pedal"))
	o.PatchFrom("piano/ringing.go", filepath.Join(src, "ringing.go"),
		[2]string{"type RingingStringGroup struct {", "type RingingStringGroup struct {\n followDamper bool"},
		[2]string{"damping := g.damperAmount()", `damping := g.damperAmount()
	if g.followDamper && g.secondAxis != nil {
		for _, aux := range g.secondAxis.strings { aux.SetDamperAmount(damping) }
	}`})
	o.PatchFrom("piano/fitted.go", filepath.Join(src, "fitted.go"),
		[2]string{"h.strings[i] = &v", "v.baseReflection = v.reflection\n h.strings[i] = &v"},
		// During retrigger, keep the old tail's phase and filter memory
		// private.
		[2]string{"*dst = *src\n\t\tdst.strings", `*dst = *src
	if aux := src.secondAxis; aux != nil {
		connectAxes(dst, .45, .1)
		for i, v := range aux.strings {
			clone := *v
			clone.delayLine = append([]float32(nil), v.delayLine...)
			dst.secondAxis.strings[i] = &clone
		}
	}
	dst.strings`})
	o.Patch("piano/reset.go", [2]string{"case *ModalStringGroup:", "if g.secondAxis != nil { connectAxes(g, .45, .1) }\n case *ModalStringGroup:"})
	o.Add("piano/focus_test.go", here("focus_test.go.in"))
	return o
}

func checkPedal(dir string) *kit.Overlay {
	o := pedalOverlay(dir)
	goTool(playEnv(dir, dir), "test", "-tags", "asm", "-overlay="+o.Write(), "./piano",
		"-run", "^TestFocusPedal$", "-bench", "^BenchmarkFocus$", "-benchtime", "600x", "-count=1", "-v")
	return o
}

// focusPedal compares the held-note overlay with a damper-linked second axis.
func focusPedal(args []string) {
	kit.Args(args, 1, 1, "decay focus-pedal DIR")
	checkPedal(args[0])
}

// beatPlay replays the approved Yamaha C3 and the two-note experiment.
func beatPlay(args []string) {
	kit.Args(args, 1, 1, "decay beat-play DIR")
	dir := args[0]
	// Reuse the damper-linked overlay, including independent old tails on
	// retrigger.
	o := checkPedal(dir)
	template := globalfit.Template("globalfit/performance_test.go.in")
	at := strings.Index(template, "func passage(")
	kit.Assert(at > 0, "performance_test.go.in lost its passage")
	o.Put("piano/beat_play_test.go", readText(here("beat_play_test.go.in"))+"\n"+template[at:])
	common := []string{"test", "-tags", "asm", "-overlay=" + o.Write(), "./piano"}
	goTool(playEnv(dir, dir), append(common, "-run", "^$", "-bench", "^BenchmarkBeatDense$", "-benchtime", "600x", "-count=5")...)

	// Keep incomplete passages out of the study folder.
	temp := kit.Must(os.MkdirTemp(dir, "passage"))
	defer func() { _ = os.RemoveAll(temp) }()
	goTool(playEnv(dir, temp), append(common, "-count=1", "-run", "^TestBeatPassage$", "-parallel=2", "-v")...)
	pair := readPassages(temp, beatTags)
	change := kit.Sub(pair[1], pair[0])
	kit.Assert(min(kit.RMS(pair[0]), kit.RMS(pair[1]), kit.RMS(change)) > 0, "silent or identical render")
	fmt.Println("RMS dBFS approved, experiment, difference", kit.DB20(kit.RMS(pair[0])), kit.DB20(kit.RMS(pair[1])), kit.DB20(kit.RMS(change)))
	fmt.Println("peak before matching", kit.Peak(pair[0]), kit.Peak(pair[1]))
	for _, n := range beatTags {
		kit.Check(os.Rename(filepath.Join(temp, n+".f32"), filepath.Join(dir, n+".f32")))
	}
}

// Every key keeps its own exchange and loss, and its dampers move both
// polarizations.
func keyboardEdits() map[string][][2]string {
	return map[string][][2]string{
		"ringing.go": {
			{"type RingingStringGroup struct {", "type RingingStringGroup struct {\n exchangeRate, lossScale float64"},
			{"damping := g.damperAmount()", `damping := g.damperAmount()
			if g.secondAxis != nil {
				for _, aux := range g.secondAxis.strings { aux.SetDamperAmount(damping) }
			}`},
		},
		"fitted.go": {
			{"g.secondAxis = nil", "g.secondAxis = nil\n g.exchangeRate, g.lossScale = rate, lossScale"},
			{"h.strings[i] = &v", "v.baseReflection = v.reflection\n v.SetDamperAmount(g.damperAmount())\n h.strings[i] = &v"},
			{"strings, out := dst.strings, dst.stringOut", "savedAux := dst.secondAxis\n strings, out := dst.strings, dst.stringOut"},
			{"*dst = *src\n\t\tdst.strings", `*dst = *src
			if aux := src.secondAxis; aux != nil {
				if savedAux == nil {
					savedAux = &RingingStringGroup{strings: make([]*StringWaveguide, len(aux.strings)), stringOut: make([]float32, len(aux.stringOut))}
					for i, s := range aux.strings { savedAux.strings[i] = &StringWaveguide{delayLine: make([]float32, len(s.delayLine))} }
				}
				dst.secondAxis = savedAux
				for i, s := range aux.strings {
					line := savedAux.strings[i].delayLine
					*savedAux.strings[i] = *s
					savedAux.strings[i].delayLine = line
					copy(line, s.delayLine)
				}
			}
			dst.strings`},
		},
		"reset.go": {{"case *ModalStringGroup:", "if g.secondAxis != nil { connectAxes(g, g.exchangeRate, g.lossScale) }\n case *ModalStringGroup:"}},
	}
}

// cpuEdits extend the keyboard edits with faster variants of the same
// computation.
func cpuEdits() map[string][][2]string {
	edits := keyboardEdits()
	edits["ringing.go"] = append(edits["ringing.go"], [][2]string{
		{"g.quietBlocks > 24 {", "g.quietBlocks > 24 {\n g.retireAxis()"},
		{"type RingingStringGroup struct {", "type RingingStringGroup struct {\n cpuFast, cpuGate, cpuVector, axisLive bool\n vec axisVector"},
		{"s.InjectForceAtPosition(energy*g.stringGain(i), 0.82)", `pos := s.writePos + s.injectionOffset(.82)
 if pos >= len(s.delayLine) { pos -= len(s.delayLine) }
 s.delayLine[pos] += energy * g.stringGain(i)`},
	}...)
	edits["fitted.go"] = append(edits["fitted.go"], [][2]string{
		{"exchangeAxes(g)\n", "if g.cpuFast { fastExchange(g) } else { exchangeAxes(g) }\n"},
		{"g.secondAxis = nil", "g.secondAxis = nil\n g.axisLive = false"},
		{"\n}\n\nfunc exchangeAxes", "\n g.vec.init(g.secondAxis)\n}\n\nfunc exchangeAxes"},
		{"x := s.delayLine[(s.writePos+delayHeadroom)%len(s.delayLine)]", `pos := s.writePos + delayHeadroom
 if pos >= len(s.delayLine) { pos -= len(s.delayLine) }
 x := s.delayLine[pos]`},
		{"s.writePos = (s.writePos + 1) % len(s.delayLine)", "s.writePos++\n if s.writePos == len(s.delayLine) { s.writePos = 0 }"},
	}...)
	return edits
}

// writeKeyboard stores an overlay in a folder of dir. The sources of the
// second polarization come from the axis step.
func writeKeyboard(dir, folder string, edits map[string][][2]string) *kit.Overlay {
	o := kit.NewOverlay(kit.Root(), kit.MakeDir(dir, folder))
	o.PatchFrom("piano/ringing.go", filepath.Join(dir, "axis/ringing.go"), edits["ringing.go"]...)
	o.PatchFrom("piano/fitted.go", filepath.Join(dir, "axis/fitted.go"), edits["fitted.go"]...)
	o.Patch("piano/reset.go", edits["reset.go"]...)
	return o
}

// keyboardOverlay prepares a test-only Yamaha keyboard with damper-linked
// polarizations per key.
func keyboardOverlay(args []string) {
	kit.Args(args, 1, 1, "decay keyboard-overlay DIR")
	dir := args[0]
	o := writeKeyboard(dir, "keyboard", keyboardEdits())
	o.Add("piano/keyboard_test.go", here("keyboard_test.go.in"))
	kit.Check(os.Rename(o.Write(), filepath.Join(dir, "keyboard.json")))
	kit.WriteJSON(filepath.Join(dir, "prior.json"), readRevision().prior)
}

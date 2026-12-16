// Package struck fits measured modes to a Rhodes, vibraphones, bells and a
// glockenspiel. See scripts/struck-study.
package struck

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const (
	sr      = kit.SampleRate
	opening = sr / 5 // span of the level match
)

var counts = []int{16, 32, 64, 144}

// source names the recordings of a key, softest first.
type source struct {
	key   int
	files []string
}

func program(env []string, name string, args ...string) {
	cmd := exec.Command(name, args...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = kit.Root(), os.Stdout, os.Stderr
	cmd.Env = append(os.Environ(), env...)
	kit.Check(cmd.Run())
}

// trim starts a recording 1 ms before it first exceeds 2% of its peak.
func trim(x []float64) (trimmed []float64, start int) {
	threshold := .02 * kit.Peak(x)
	start = max(0, slices.IndexFunc(x, func(v float64) bool { return max(v, -v) > threshold })-48)
	return x[start:], start
}

// prepare stages mono recordings for the solver, padded to six seconds.
func prepare(folder string, s source) {
	kit.MakeDir(folder, "src")
	for i, f := range s.files {
		x, start := trim(kit.Float32s(kit.FFmpeg(nil, "-i", f, "-ac", "1", "-ar", strconv.Itoa(sr), "-f", "f32le", "-")))
		fmt.Println(filepath.Base(folder), s.key, filepath.Base(f), kit.Decimals(float64(len(x))/sr, 3), start)
		base := filepath.Join(folder, "src", fmt.Sprintf("I%d-%d", s.key, i))
		kit.WriteFile(base+".length", []byte(strconv.Itoa(len(x))))
		peak := kit.Peak(x)
		y := make([]float64, max(len(x), 6*sr))
		for j, v := range x {
			y[j] = v / peak * 32000
		}
		kit.WriteFile(base+".wav", kit.EncodeWAV(kit.PCM16(y), sr, 1))
	}
}

// matrix fits all recordings with every mode count through PianoLab.
func matrix(root, name string, sources []source) {
	folder := filepath.Join(root, name)
	for _, s := range sources {
		prepare(folder, s)
	}
	lab := filepath.Join(root, "pianolab")
	program(nil, "go", "build", "-o", lab, "./cmd/pianolab")
	kit.Parallel(len(counts)*len(sources), 6, func(i int) {
		s, count := sources[i%len(sources)], counts[i/len(sources)]
		work := kit.Must(os.MkdirTemp(root, "fit."))
		defer func() { _ = os.RemoveAll(work) }()
		bank := filepath.Join(work, "fit.json.gz")
		// The study only reads raw poles. The velocity labels are unused.
		var labels, inputs []string
		for j := range s.files {
			labels = append(labels, strconv.Itoa(j+1))
			inputs = append(inputs, filepath.Join(folder, "src", fmt.Sprintf("I%d-%d.wav", s.key, j)))
		}
		program(nil, lab, append([]string{"fit", name, "--notes", strconv.Itoa(s.key), "--prepared",
			"--velocities", strings.Join(labels, ","), "--modes", strconv.Itoa(count), "--out", bank}, inputs...)...)
		zone := kit.ReadObject(bank).List("zones")[0].(*kit.Object)
		kit.WriteFile(filepath.Join(folder, fmt.Sprintf("%d-%d.json", s.key, count)), kit.Encode(kit.NewObject("Poles", zone.Get("poles")), false))
	})
}

func workspace(dir string) string { return kit.Must(filepath.Abs(dir)) }

// fitRhodes fits all five dynamics of three keys, and separately only three
// dynamics to predict the others.
func fitRhodes(args []string) {
	kit.Args(args, 1, 1, "struck fit DIR")
	root := workspace(args[0])
	var all, training []source
	for _, n := range []int{45, 55, 65} {
		files := kit.Must(filepath.Glob(filepath.Join(root, fmt.Sprintf("j*/j*/A_%03d_*.flac", n))))
		kit.Assert(len(files) == 5, "expected five recordings of key %d, found %d", n, len(files))
		slices.Sort(files)
		slices.Reverse(files)
		all = append(all, source{n, files})
		training = append(training, source{n, []string{files[0], files[2], files[4]}})
	}
	matrix(root, "train", training)
	matrix(root, "rhodes", all)
}

// metalStrikes lists the selected strikes by their path in the VCSL.
func metalStrikes() (names []string, groups map[string][]source) {
	names, groups = []string{"hard", "soft", "bells", "glock"}, map[string][]source{}
	add := func(group string, key int, files ...string) {
		groups[group] = append(groups[group], source{key, files})
	}
	for _, k := range []struct {
		key  int
		note string
	}{{45, "A2"}, {55, "G3"}, {69, "A4"}} {
		for _, m := range []struct {
			group, title string
			levels       [2]int
		}{{"hard", "Hard", [2]int{2, 3}}, {"soft", "Soft", [2]int{1, 2}}} {
			file := func(v int) string {
				return fmt.Sprintf("Vibraphone/%s Mallets/Vibes_%s_%s_v%d_rr1_Main.wav", m.title, m.group, k.note, v)
			}
			add(m.group, k.key, file(m.levels[0]), file(m.levels[1]))
		}
	}
	for i, note := range []string{"C4", "G4", "C5"} {
		file := func(v int) string { return fmt.Sprintf("Tubular Bells 2/TB_hit_%s_v%d_1.wav", note, v) }
		add("bells", []int{60, 67, 72}[i], file(2), file(4))
	}
	for i, note := range []string{"G4", "G5", "C6"} {
		file := func(v string) string { return fmt.Sprintf("Glockenspiel/glock_%s_%s_01.wav", v, note) }
		add("glock", []int{67, 79, 84}[i], file("soft"), file("medium"), file("loud"))
	}
	return names, groups
}

// fitMetals fits the metal instruments, after their CC0 strikes were fetched
// from the same VCSL revision as the Kawai.
func fitMetals(args []string) {
	kit.Args(args, 1, 2, "struck metals DIR [fetch]")
	root := workspace(args[0])
	names, groups := metalStrikes()
	if len(args) == 1 {
		for _, name := range names {
			matrix(root, name, kit.Map(groups[name], func(s source) source {
				return source{s.key, kit.Map(s.files, func(f string) string { return filepath.Join(root, f) })}
			}))
		}
		return
	}
	kit.Assert(args[1] == "fetch", "unknown option %q", args[1])
	const base = "https://raw.githubusercontent.com/sgossner/VCSL/c1ea7bcc3c7309650ab0da9d15c9cd1fbc4a4c7e/Idiophones/Struck%20Idiophones/"
	var files []string
	for _, name := range names {
		for _, s := range groups[name] {
			files = append(files, s.files...)
		}
	}
	kit.Parallel(len(files), 4, func(i int) {
		dest := filepath.Join(root, files[i])
		kit.MakeDir(filepath.Dir(dest))
		path := strings.Join(kit.Map(strings.Split(files[i], "/"), url.PathEscape), "/")
		kit.Output(nil, "curl", "-fsSL", "--retry", "3", base+path, "-o", dest)
	})
}

// fitWaveguide fits the web Rhodes of the waveguide model from the directory
// jRhodes3d-mono.
func fitWaveguide(args []string) {
	kit.Args(args, 2, 2, "struck dwg SAMPLES OUTPUT.json.gz")
	recordings, output := workspace(args[0]), args[1]
	kit.Assert(!kit.Exists(output), "%s exists", output)
	zones := kit.ReadObject(kit.Root("scripts/struck-study/rhodes.json.gz")).List("zones")
	work := kit.Must(os.MkdirTemp(filepath.Join(kit.Must(os.UserHomeDir()), ".cache"), "rhodes-dwg."))
	defer func() { _ = os.RemoveAll(work) }()
	program(nil, "bash", "scripts/kawai-dwg/build.sh", work)
	keys := kit.Map(kit.Range(48, 84), strconv.Itoa)
	for _, k := range keys {
		n := kit.Must(strconv.Atoi(k))
		i := slices.IndexFunc(zones, func(z any) bool { return z.(*kit.Object).Int("high") >= n })
		kit.Assert(i >= 0, "no zone for key %d", n)
		seedWaveguide(work, recordings, n, zones[i].(*kit.Object))
	}
	program([]string{"STAGE=rhodes"}, filepath.Join(work, "fit"), append([]string{work, filepath.Join(work, "fit-results")}, keys...)...)
	bank := kit.NewObject()
	for _, k := range keys {
		result := kit.ReadObject(filepath.Join(work, "fit-results", k+".json"))
		fmt.Println(k, string(kit.Encode(result.Get("Measures"), false)))
		bank.Set(k, result.Get("Note"))
	}
	f := kit.Must(os.OpenFile(output, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644))
	kit.Must(f.Write(kit.Gzip(kit.Encode(bank, true))))
	kit.Check(f.Close())
}

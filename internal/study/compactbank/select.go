package compactbank

import (
	"bytes"
	"cmp"
	"encoding/csv"
	"flag"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// player is a test binary of the Compact engine that measures and calibrates
// voices without exposing bank internals.
type player string

// withPlayer builds the player for the duration of f.
func withPlayer(f func(p player)) {
	work := kit.Must(os.MkdirTemp(filepath.Join(kit.Must(os.UserHomeDir()), ".cache"), "compact-player."))
	defer func() { _ = os.RemoveAll(work) }()
	o := kit.NewOverlay(kit.Root(), work)
	o.Add("internal/compact/calibrate_test.go", kit.Root("scripts/compact/calibrate.go.in"))
	o.Add("internal/compact/measure_test.go", kit.Root("scripts/compact/measure.go.in"))
	p := filepath.Join(work, "calibrate")
	cmd := exec.Command("go", "test", "-c", "-overlay="+o.Write(), "-o", p, "./internal/compact")
	cmd.Dir, cmd.Stdout, cmd.Stderr = kit.Root(), os.Stdout, os.Stderr
	kit.Check(cmd.Run())
	f(player(p))
}

func (p player) command(test, dir string, env ...string) *exec.Cmd {
	cmd := exec.Command(string(p), "-test.run=^"+test+"$")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	cmd.Env = append(append(os.Environ(), "COMPACT_INPUT="+kit.Must(filepath.Abs(dir))), env...)
	return cmd
}

// pack calibrates a variant of the strikes and writes banks for the web range
// and for the outer keys.
func (p player) pack(dir, variant string) {
	folder := filepath.Join(dir, variant)
	if variant == "source" {
		kit.MakeDir(folder)
	}
	kit.Check(p.command("TestCalibrateCompact", dir, "COMPACT_VARIANT="+variant).Run())
	if variant == "source" {
		return
	}
	anchors := kit.ReadObject(filepath.Join(dir, "anchors.json"))
	levels := kit.ReadObject(filepath.Join(folder, "levels.json"))
	notes := kit.Map(anchors.Keys(), func(k string) int { return kit.Must(strconv.Atoi(k)) })
	slices.Sort(notes)
	for _, name := range []string{"web", "outer"} {
		var voices [][]byte
		index := map[string]int{}
		rows := map[int][]reference{}
		for _, n := range notes {
			if (n >= 48 && n <= 83) != (name == "web") {
				continue
			}
			level := levels.Rows(strconv.Itoa(n))
			for layer, root := range anchors.Floats(strconv.Itoa(n)) {
				key := fmt.Sprintf("%d-%d", int(root), layer)
				if _, ok := index[key]; !ok {
					index[key] = len(voices)
					voices = append(voices, kit.Must(os.ReadFile(filepath.Join(folder, key+".bin"))))
				}
				rows[n] = append(rows[n], reference{index[key], level[layer][0], level[layer][1]})
			}
		}
		if len(rows) > 0 {
			create(filepath.Join(folder, name+".bin.gz"), encodeBank(voices, rows))
		}
	}
}

// banks calibrates candidate strikes with the player and writes web and
// outer-key banks.
func banks(args []string) {
	f := flag.NewFlagSet("compact banks", flag.ContinueOnError)
	variants := f.String("variants", "binary,32,64,128", "comma separated variants")
	dirs := directories(f, args)
	withPlayer(func(p player) {
		for _, dir := range dirs {
			for _, v := range strings.Split(*variants, ",") {
				p.pack(dir, v)
			}
		}
	})
}

// choose compares against quantizing the existing 128-band fit. It constrains
// regressions in individual metrics, even if another metric would compensate.
func choose(options map[string][]float64) string {
	limits := []float64{.5, .5, .3, .15}
	cost := func(name string) float64 {
		bands := 128.
		if name != "binary" {
			bands = kit.Number(name)
		}
		m := options[name]
		return m[0] + .5*m[1] + m[2] + 2*m[3] + .2*bands/128
	}
	allowed := slices.DeleteFunc([]string{"32", "64", "128", "binary"}, func(name string) bool {
		for i, d := range limits {
			if options[name][i] > options["binary"][i]+d {
				return true
			}
		}
		return false
	})
	return slices.MinFunc(allowed, func(a, b string) int { return cmp.Compare(cost(a), cost(b)) })
}

type strike struct{ root, layer int }

func (p player) choose(dir string) {
	path := filepath.Join(dir, "metrics.csv")
	if !kit.Exists(path) {
		cmd := p.command("TestMeasure", dir)
		cmd.Stdout = nil
		lines := slices.DeleteFunc(strings.Split(string(kit.Must(cmd.Output())), "\n"), func(s string) bool { return strings.Count(s, ",") != 7 })
		slices.Sort(lines)
		create(path, []byte(strings.Join(lines, "\n")+"\n"))
	}
	records := map[strike]map[string][]float64{}
	for _, r := range kit.Must(csv.NewReader(bytes.NewReader(kit.Must(os.ReadFile(path)))).ReadAll()) {
		s := strike{kit.Must(strconv.Atoi(r[0])), kit.Must(strconv.Atoi(r[1]))}
		if records[s] == nil {
			records[s] = map[string][]float64{}
		}
		records[s][r[2]] = kit.Map(r[3:7], func(v string) float64 { return kit.Number(v) })
	}
	dest := filepath.Join(dir, "selected")
	kit.Check(os.Mkdir(dest, 0o755))
	var rows [][]any
	order := slices.SortedFunc(maps.Keys(records), func(a, b strike) int {
		return cmp.Or(cmp.Compare(a.root, b.root), cmp.Compare(a.layer, b.layer))
	})
	for _, s := range order {
		name, file := choose(records[s]), fmt.Sprintf("%d-%d.bin", s.root, s.layer)
		rows = append(rows, []any{s.root, s.layer, name})
		kit.WriteFile(filepath.Join(dest, file), kit.Must(os.ReadFile(filepath.Join(dir, name, file))))
	}
	kit.WriteTable(filepath.Join(dest, "choices.csv"), []string{"root", "layer", "variant"}, rows)
	p.pack(dir, "selected")
}

// selectBands selects one noise fit per recorded strike, then recalibrates the
// combined layers.
func selectBands(args []string) {
	f := flag.NewFlagSet("compact select", flag.ContinueOnError)
	benchmark := f.Bool("benchmark", false, "also measure source and selection")
	dirs := directories(f, args)
	withPlayer(func(p player) {
		for _, dir := range dirs {
			p.choose(dir)
			if *benchmark {
				p.pack(dir, "source")
				kit.Check(p.command("TestMeasure", dir, "COMPACT_BENCH=1", "GOMAXPROCS=1").Run())
			}
		}
	})
}

// Steps are the commands of the study.
var Steps = map[string]func(args []string){
	"spectral": spectral,
	"banks":    banks,
	"refit":    refit,
	"select":   selectBands,
}

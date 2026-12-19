package struck

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/lab/fit/modal"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

type etiTake struct {
	key, attenuation, take int
	file                   *zip.File
}

var etiName = regexp.MustCompile("^ETI_MKII_SUS_([A-G]#?)([0-6])_([0-9]{3})_([0-9]+)[.]ncw$")

func etiParse(name string) etiTake {
	m := etiName.FindStringSubmatch(name)
	kit.Assert(m != nil, "unexpected sustain name %s", name)
	pc := slices.Index(strings.Fields("C C# D D# E F F# G G# A A# B"), m[1])
	key := 24 + 12*kit.Must(strconv.Atoi(m[2])) + pc
	kit.Assert(pc >= 0 && key >= 28 && key <= 100, "invalid key %s", name)
	return etiTake{key, kit.Must(strconv.Atoi(m[3])), kit.Must(strconv.Atoi(m[4])), nil}
}

type etiIndex map[int][]etiTake

func etiCatalog(z *zip.Reader) etiIndex {
	ix := etiIndex{}
	for _, f := range z.File {
		if !strings.HasPrefix(f.Name, "ETI Roads MKII/ETI Roads MKII Samples/ETI_MKII_SUS_") {
			continue
		}
		t := etiParse(filepath.Base(f.Name))
		t.file = f
		ix[t.key] = append(ix[t.key], t)
	}
	for k := 28; k <= 100; k++ {
		kit.Assert(len(ix[k]) == 42, "expected 42 sustains for %d, got %d", k, len(ix[k]))
		slices.SortFunc(ix[k], func(a, b etiTake) int {
			if a.attenuation == b.attenuation {
				return a.take - b.take
			}
			return b.attenuation - a.attenuation
		})
	}
	return ix
}
func (t etiTake) decode(root string, rate int) []float64 {
	dir := kit.Must(os.MkdirTemp(root, "decode-"))
	defer func() { _ = os.RemoveAll(dir) }()
	path := filepath.Join(dir, "sound.ncw")
	f := kit.Must(t.file.Open())
	defer f.Close()
	kit.Check(os.WriteFile(path, kit.Must(io.ReadAll(f)), 0600))
	kit.Output(nil, "ncw-convert", path)
	x := kit.Float32s(kit.FFmpeg(nil, "-threads", "1", "-i", filepath.Join(dir, "sound.wav"), "-ar", strconv.Itoa(rate), "-ac", "1", "-f", "f32le", "-"))
	if rate == sr {
		x, _ = trim(x)
	} else {
		start := slices.IndexFunc(x, abovePeak(kit.Peak(x)*.02))
		x = x[max(0, start-rate/1000):]
	}
	kit.Assert(len(x) >= rate/5 && kit.RMS(x[:rate/5]) > 0, "invalid %s", t.file.Name)
	return x
}

var etiRanks = []int{1, 11, 21, 31, 42}
var etiKeys = []int{40, 74, 92}
var etiHold = []int{8, 24, 34}
var etiTrain = [][]int{{1, 21, 42}, etiRanks, {1, 6, 11, 16, 21, 26, 31, 36, 42}}

type etiJob struct {
	key   int
	ranks []int
	gap   bool
}

func (j etiJob) path(root string) string {
	return filepath.Join(root, fmt.Sprintf("k%d-r%d-n%d.json", j.key, j.ranks[0], len(j.ranks)))
}
func etiJobs() []etiJob {
	var jobs []etiJob
	for _, r := range etiRanks {
		for _, k := range []int{64, 86} {
			jobs = append(jobs, etiJob{k, []int{r}, true})
		}
	}
	for _, k := range etiKeys {
		for _, r := range etiTrain {
			jobs = append(jobs, etiJob{k, r, false})
		}
		for _, r := range etiHold {
			jobs = append(jobs, etiJob{k, []int{r}, false})
		}
	}
	return jobs
}
func etiFit(args []string) {
	kit.Args(args, 2, 2, "eti-fit ZIP NEWDIR")
	z := kit.Must(zip.OpenReader(args[0]))
	defer z.Close()
	ix := etiCatalog(&z.Reader)
	root := workspace(args[1])
	kit.Check(os.Mkdir(root, 0700))
	jobs := etiJobs()
	kit.Parallel(len(jobs), 4, func(i int) {
		j := jobs[i]
		opt := modal.Options{Modes: 64, Passes: 6, Duration: 2, MinHz: 30}
		if j.gap {
			opt.Modes = 144
			opt.Passes = 12
			opt.Duration = 6
		}
		var layers [][]float64
		for _, r := range j.ranks {
			layers = append(layers, ix[j.key][r-1].decode(root, sr))
		}
		poles := kit.Must(modal.Fit(layers, opt))
		kit.Check(os.WriteFile(j.path(root), kit.Must(json.Marshal(poles)), 0600))
		fmt.Println("fitted", j)
	})
}

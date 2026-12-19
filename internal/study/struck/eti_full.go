package struck

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/lab/fit/modal"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func etiFullJob(k int) etiJob { return etiJob{k, etiTrain[2], false} }

func etiFullFit(args []string) {
	kit.Args(args, 2, 2, "eti-full-fit ZIP NEWDIR")
	z := kit.Must(zip.OpenReader(args[0]))
	defer z.Close()
	ix := etiCatalog(&z.Reader)
	root := workspace(args[1])
	kit.Check(os.Mkdir(root, 0700))
	opts := modal.Options{Modes: 144, Passes: 12, Duration: 6, MinHz: 30}
	rows := make([][]string, 74)
	rows[0] = strings.Fields("key file ranks sources")
	kit.Parallel(73, min(6, runtime.GOMAXPROCS(0)), func(i int) {
		j := etiFullJob(i + 28)
		var layers [][]float64
		var sources, labels []string
		for _, r := range j.ranks {
			t := ix[j.key][r-1]
			x := t.decode(root, sr)
			layers = append(layers, slices.Clone(x[:min(len(x), 6*sr)]))
			sources = append(sources, filepath.Base(t.file.Name))
			labels = append(labels, strconv.Itoa(r))
		}
		poles := kit.Must(modal.Fit(layers, opts))
		kit.Check(os.WriteFile(j.path(root), kit.Must(json.Marshal(poles)), 0600))
		rows[i+1] = []string{strconv.Itoa(j.key), filepath.Base(j.path(root)), strings.Join(labels, " "), strings.Join(sources, " ")}
		fmt.Println("fitted MIDI", j.key)
	})
	writeGapCSV(filepath.Join(root, "training.csv"), rows)
}

func etiHeldRanks(j etiJob) []int {
	var ranks []int
	for r := 1; r <= 42; r++ {
		if !slices.Contains(j.ranks, r) {
			ranks = append(ranks, r)
		}
	}
	return ranks
}

const etiFullHeader = "study key rank method seconds spectral_pct attack_pct envelope_db ref40_s pred40_s abs40_s filename"

func etiFullScore(args []string) {
	kit.Args(args, 4, 4, "eti-full-score ZIP FITDIR MIDI NEW.csv")
	z := kit.Must(zip.OpenReader(args[0]))
	defer z.Close()
	ix := etiCatalog(&z.Reader)
	k := kit.Must(strconv.Atoi(args[2]))
	kit.Assert(k >= 28 && k <= 100, "invalid MIDI key")
	j := etiFullJob(k)
	var poles []modal.Pole
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(j.path(args[1]))), &poles))
	kit.Assert(len(poles) == 144, "expected 144 poles for MIDI %d", k)
	for _, p := range poles {
		kit.Assert(len(p.X) == 9 && len(p.Y) == 9, "expected nine layers")
	}
	rows := [][]string{strings.Fields(etiFullHeader)}
	for _, r := range etiHeldRanks(j) {
		t := ix[k][r-1]
		x := t.decode(filepath.Dir(args[3]), sr)
		x = x[:min(len(x), 6*sr)]
		y := etiVelocity(j, args[1], r, len(x))
		ref, pred := gapMeasure(x), gapMeasure(y)
		e := ref.compare(pred)
		kit.Assert(!math.IsNaN(e.spectral+e.attack+e.envelope) && !math.IsInf(e.spectral+e.attack+e.envelope, 0), "nonfinite errors on MIDI %d rank %d", k, r)
		rows = append(rows, strings.Fields(fmt.Sprintf("full %d %d layers9 %.9f %.6f %.6f %.6f %.1f %.1f %.1f %s", k, r, float64(len(x))/sr, e.spectral, e.attack, e.envelope, ref.duration, pred.duration, math.Abs(ref.duration-pred.duration), filepath.Base(t.file.Name))))
	}
	writeGapCSV(args[3], rows)
	fmt.Println("scored MIDI", k)
}

// Cross-check both manifests against the source archive before combining results.
func etiFullReport(args []string) {
	kit.Args(args, 4, 4, "eti-full-report ZIP FITDIR SCOREDIR NEWDIR")
	z := kit.Must(zip.OpenReader(args[0]))
	defer z.Close()
	ix := etiCatalog(&z.Reader)
	training := gapRows(filepath.Join(args[1], "training.csv"), "key,file,ranks,sources")
	kit.Assert(len(training) == 73, "expected training data for 73 keys")
	rows := [][]string{strings.Fields(etiFullHeader)}
	seen := map[string]bool{}
	for i, train := range training {
		k := 28 + i
		j := etiFullJob(k)
		check := func(r int, name string) {
			kit.Assert(filepath.Base(ix[k][r-1].file.Name) == name && !seen[name], "unexpected or repeated source %s", name)
			seen[name] = true
		}
		ranks, names := strings.Fields(train[2]), strings.Fields(train[3])
		kit.Assert(train[0] == strconv.Itoa(k) && train[1] == filepath.Base(j.path(args[1])) && len(ranks) == 9 && len(names) == 9, "invalid training row for MIDI %d", k)
		for n, r := range j.ranks {
			kit.Assert(ranks[n] == strconv.Itoa(r), "unexpected anchor rank")
			check(r, names[n])
		}
		scores := gapRows(filepath.Join(args[2], train[0]+".csv"), strings.ReplaceAll(etiFullHeader, " ", ","))
		kit.Assert(len(scores) == 33, "incomplete scores for MIDI %d", k)
		for n, r := range etiHeldRanks(j) {
			s := scores[n]
			kit.Assert(s[0] == "full" && s[1] == train[0] && s[2] == strconv.Itoa(r) && s[3] == "layers9", "unexpected score for MIDI %d rank %d", k, r)
			check(r, s[11])
			rows = append(rows, s)
		}
	}
	kit.Assert(len(seen) == 3066, "missing sources")
	root := workspace(args[3])
	kit.Check(os.Mkdir(root, 0700))
	path := filepath.Join(root, "scores.csv")
	writeGapCSV(path, rows)
	summary := etiSummary(kit.ReadCSV(path), "layers9")
	writeGapCSV(filepath.Join(root, "summary.csv"), summary)
	fmt.Println(summary[0], summary[1])
}

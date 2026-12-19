package struck

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

//go:embed eti_diagnosis.html
var etiDiagnosisHTML string

type etiAnalysis struct {
	Key, Rank                  int
	File, Set, Method          string
	Spectral, Attack, Envelope float64
	Spectrum                   etiSpectrum
}

func etiDiagnose(args []string) {
	kit.Args(args, 5, 5, "eti-diagnose ZIP FITDIR DIRECTDIR MIDI OUTDIR")
	z := kit.Must(zip.OpenReader(args[0]))
	defer func() { kit.Check(z.Close()) }()
	k := kit.Must(strconv.Atoi(args[3]))
	kit.Assert(slices.Contains(etiDiagnosisKeys, k), "expected MIDI 28, 29 or 45")
	j := etiFullJob(k)
	takes := etiCatalog(&z.Reader)[k]
	training := gapRows(filepath.Join(args[1], "training.csv"), "key,file,ranks,sources")
	kit.Assert(len(training) == 73, "incomplete training manifest")
	row := training[k-28]
	names, ranks := strings.Fields(row[3]), strings.Fields(row[2])
	kit.Assert(row[0] == args[3] && row[1] == filepath.Base(j.path(args[1])) && len(names) == len(j.ranks) && len(ranks) == len(j.ranks), "unexpected training data")
	for i, r := range j.ranks {
		kit.Assert(ranks[i] == strconv.Itoa(r) && names[i] == filepath.Base(takes[r-1].file.Name), "wrong training layer %d/%d", k, r)
	}
	dir := filepath.Join(args[4], strconv.Itoa(k))
	web := filepath.Join(args[4], "listening")
	kit.Check(os.MkdirAll(web, 0700))
	kit.Check(os.Mkdir(dir, 0700))
	reconstruct := etiReconstruct(k, args[1], args[2])
	notes := make(map[int]map[string][]float64)
	var data []etiAnalysis
	for i, take := range takes {
		r := i + 1
		x := take.decode(dir, sr)
		kit.Assert(len(x) >= 6*sr, "short strike %d/%d", k, r)
		x = slices.Clone(x[:6*sr])
		signals := reconstruct(r, x)
		signals["reference"] = x
		set := "anchor"
		methods := []string{"reference", "native", "direct", "shared"}
		if !slices.Contains(j.ranks, r) {
			set = "held"
			methods = append(methods, "trajectory", "attack")
			notes[r] = signals
		}
		ref := gapMeasure(x)
		spectrum := etiSpectral(k, x, nil)
		for _, method := range methods {
			a := etiAnalysis{Key: k, Rank: r, File: filepath.Base(take.file.Name), Set: set, Method: method, Spectrum: spectrum}
			if method != "reference" {
				y := signals[method]
				e := ref.compare(gapMeasure(y))
				a.Spectral, a.Attack, a.Envelope = e.spectral, e.attack, e.envelope
				a.Spectrum = etiSpectral(k, y, &spectrum)
			}
			data = append(data, a)
		}
		delete(signals, "native")
		fmt.Println("analyzed", k, r)
	}
	kit.Check(os.WriteFile(filepath.Join(dir, "results.json"), kit.Must(json.Marshal(data)), 0600))
	etiCompareKey(web, k, notes)
}

func etiDiagnosisReport(args []string) {
	kit.Args(args, 1, 1, "eti-diagnosis-report OUTDIR")
	root := args[0]
	var all []etiAnalysis
	rows := [][]string{strings.Fields("key rank set method spectral_pct attack_pct envelope_db hz onset_db transition_db early_db late_db filename")}
	for _, k := range etiDiagnosisKeys {
		var data []etiAnalysis
		kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(root, strconv.Itoa(k), "results.json"))), &data))
		kit.Assert(len(data) == 9*4+33*6, "incomplete results for %d", k)
		for _, a := range data {
			kit.Assert(a.Key == k && len(a.Spectrum.Segments) == 4, "invalid result")
			row := []string{fmt.Sprint(k), fmt.Sprint(a.Rank), a.Set, a.Method}
			for _, v := range []float64{a.Spectral, a.Attack, a.Envelope, a.Spectrum.Hz} {
				row = append(row, fmt.Sprintf("%.6f", v))
			}
			for _, s := range a.Spectrum.Segments {
				value := ""
				if s.BandMAE != nil {
					value = fmt.Sprintf("%.6f", *s.BandMAE)
				}
				row = append(row, value)
			}
			rows = append(rows, append(row, a.File))
		}
		all = append(all, data...)
	}
	var page bytes.Buffer
	kit.Check(kit.Must(template.New("diagnosis").Parse(etiDiagnosisHTML)).Execute(&page, all))
	web := filepath.Join(root, "listening")
	writeGapCSV(filepath.Join(root, "scores.csv"), rows)
	f := kit.Must(os.OpenFile(filepath.Join(web, "report.html"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600))
	_, err := page.WriteTo(f)
	closeErr := f.Close()
	kit.Check(err)
	kit.Check(closeErr)
	etiComparePage(web)
}

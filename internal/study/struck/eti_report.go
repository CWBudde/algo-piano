package struck

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

//go:embed eti.html
var etiPage string

func etiSummary(scores []*kit.Object, methods string) [][]string {
	rows := [][]string{strings.Fields("study subset method n spectral_pct attack_pct envelope_db abs40_s capped_pairs")}
	for _, method := range strings.Fields(methods) {
		var all []*kit.Object
		for _, s := range scores {
			if s.Text("method") == method {
				all = append(all, s)
			}
		}
		kit.Assert(len(all) > 0, "missing scores for %s", method)
		study := all[0].Text("study")
		add := func(label string, set []*kit.Object) {
			row := []string{study, label, method, fmt.Sprint(len(set))}
			for _, metric := range rows[0][4:8] {
				v := kit.Median(kit.Map(set, func(o *kit.Object) float64 { return o.Float(metric) }))
				row = append(row, fmt.Sprintf("%.3f", v))
			}
			capped := 0
			for _, s := range set {
				if max(s.Float("ref40_s"), s.Float("pred40_s")) > s.Float("seconds")-.1+1e-8 {
					capped++
				}
			}
			row = append(row, fmt.Sprint(capped))
			rows = append(rows, row)
		}
		add("all", all)
		for _, column := range []string{"rank", "key"} {
			groups := map[int][]*kit.Object{}
			for _, o := range all {
				n := o.Int(column)
				groups[n] = append(groups[n], o)
			}
			for n := 1; n <= 100; n++ {
				if len(groups[n]) > 0 {
					add(fmt.Sprintf("%s %d", column, n), groups[n])
				}
			}
		}
	}
	return rows
}
func etiReport(args []string) {
	kit.Args(args, 3, 3, "eti-report MEASUREMENTS.csv SCORES.csv NEWDIR")
	data, scores := kit.ReadCSV(args[0]), kit.ReadCSV(args[1])
	kit.Assert(len(data) == 73*42 && len(scores) == 105*3+9*4, "incomplete ETI study")
	for i, d := range data {
		kit.Assert(d.Int("key") == 28+i/42 && d.Int("rank") == 1+i%42, "unexpected measurement row %d", i)
	}
	summary := etiSummary(scores, "original damped adaptive layers3 layers5 layers9 direct")
	var out bytes.Buffer
	kit.Check(kit.Must(template.New("eti").Parse(etiPage)).Execute(&out, map[string]any{"Data": data, "Summary": summary[1:]}))
	root := workspace(args[2])
	kit.Check(os.Mkdir(root, 0700))
	writeGapCSV(filepath.Join(root, "summary.csv"), summary)
	kit.Check(os.WriteFile(filepath.Join(root, "index.html"), out.Bytes(), 0600))
}

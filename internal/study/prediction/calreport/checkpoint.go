package calreport

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

type object = map[string]any

// Reject duplicate properties before extracting any checkpoint measurements.
func uniqueJSON(d *json.Decoder) {
	tok := kit.Must(d.Token())
	switch tok {
	case json.Delim('{'):
		seen := map[string]bool{}
		for d.More() {
			k := kit.Must(d.Token()).(string)
			kit.Assert(!seen[k], "duplicate JSON property")
			seen[k] = true
			uniqueJSON(d)
		}
		kit.Must(d.Token())
	case json.Delim('['):
		for d.More() {
			uniqueJSON(d)
		}
		kit.Must(d.Token())
	}
}

func checkpoint(dir, name, tag string) any {
	b := kit.Must(os.ReadFile(filepath.Join(dir, name+".json")))
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	uniqueJSON(d)
	kit.Assert(len(bytes.TrimSpace(b[d.InputOffset():])) == 0, "trailing JSON")
	d = json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	var x any
	kit.Check(d.Decode(&x))
	if tag == "" {
		return x
	}
	digest := x.(object)["Digest"].(string)
	prefix, suffix := []byte(`{"`+tag+`":`), []byte(`,"Digest":"`+digest+`"}`)
	kit.Assert(bytes.HasPrefix(b, prefix) &&
		bytes.HasSuffix(b, suffix) &&
		fmt.Sprintf("%x", sha256.Sum256(b[len(prefix):len(b)-len(suffix)])) == digest, "checkpoint digest mismatch %s", name)
	return x.(object)[tag]
}

func number(v any) string {
	n := v.(json.Number)
	x := kit.Must(n.Float64())
	kit.Assert(x >= 0, "negative measurement")
	if strings.ContainsAny(string(n), ".eE") {
		return str(x)
	}
	return string(n)
}

func jsonPair(x any) pair {
	o := x.(object)
	return pair{int(kit.Must(o["Key"].(json.Number).Int64())), int(kit.Must(o["Held"].(json.Number).Int64()))}
}

func measurements(x object, cols string) []string {
	var out []string
	for _, k := range fields(cols) {
		out = append(out, number(x[k]))
	}
	return out
}

func names(dir, prefix, ext string) []string {
	var out []string
	for _, e := range kit.Must(os.ReadDir(dir)) {
		n := e.Name()
		if strings.HasPrefix(n, prefix+"-") && strings.HasSuffix(n, ext) {
			out = append(out, strings.TrimSuffix(strings.TrimPrefix(n, prefix+"-"), ext))
		}
	}
	slices.Sort(out)
	return out
}

func addScores(t *table, name, phase string, keys, training, obs []any) {
	solvers := []string{"panel"}
	if phase == "field" {
		solvers = fields("modal dwg")
	} else if phase == "solo" {
		solvers = []string{"solo"}
	}
	kit.Assert(len(keys) == 72 && len(training) == 72 && len(obs) == 72*len(solvers), "incomplete %s", name)
	for i, k := range keys {
		p := jsonPair(k)
		for j, solver := range solvers {
			r := obs[i*len(solvers)+j].(object)
			kit.Assert(jsonPair(r) == p && r["Solver"] == solver, "mispaired %s", name)
			t.add(name, phase, p.k, p.h, solver, number(training[i]), measurements(r, measures))
		}
	}
}

func collectMobility(src string) files {
	runs, work, scores, inverse := newTable(rawColumns["runs"]), newTable(rawColumns["work"]), newTable(rawColumns["scores"]), newTable(rawColumns["inverse"])
	kit.Assert(slices.Equal(names(src, "mobility", ".json"), names(src, "solo", ".json")), "unpaired mobility and solo")
	if exists(filepath.Join(src, "radiating.csv")) {
		peak := 0.
		for _, r := range read(src, "radiating", "Path Key Held "+metrics+" Train") {
			kit.Assert(slices.Contains(passes["readout"], r["Path"]), "unexpected readout")
			peak = max(peak, r.f("Residual"))
			scores.add("plate-00", r["Path"], r.i("Key"), r.i("Held"), r["Path"], r.f("Train"), r.values(metrics))
		}
		runs.add("plate-00", "readout", 144, 72, peak)
	}
	for _, kind := range fields("solo panel") {
		for _, name := range names(src, kind, ".json") {
			kit.Assert(label.MatchString(name), "invalid experiment label")
			var x object
			count := "144"
			if kind == "solo" {
				x = checkpoint(src, "mobility-"+name, "Fit").(object)
				count = number(x["Runs"])
				addScores(&scores, name, kind, x["State"].(object)["Keys"].([]any), x["Train"].([]any), checkpoint(src, "solo-"+name, "").([]any))
			} else {
				x = checkpoint(src, "panel-"+name, "Panel").(object)
				ks := x["State"].(object)["Keys"].([]any)
				addScores(&scores, name, "before", ks, x["Old"].([]any), x["Before"].([]any))
				addScores(&scores, name, "after", ks, x["Train"].([]any), x["After"].([]any))
				audits := x["Work"].([]any)
				kit.Assert(len(audits) == len(ks), "missing work")
				for i, k := range ks {
					p := jsonPair(k)
					work.add(name, p.k, p.h, measurements(audits[i].(object), audit))
				}
			}
			runs.add(name, kind, count, 72, number(x["MaxWork"]))
		}
	}
	if exists(filepath.Join(src, "field-loop-07-strike.json")) {
		x := checkpoint(src, "field-loop-07-strike", "State").(object)
		kit.Assert(x["Family"] == fieldTrial.name, "wrong starting field")
		obs := x["Rows"].([]any)
		addScores(&scores, fieldTrial.name, "field", x["Keys"].([]any), x["Training"].([]any), obs)
		var peak any
		for _, r := range obs {
			v := r.(object)["Excess"].(json.Number)
			if peak == nil || kit.Must(v.Float64()) > kit.Must(peak.(json.Number).Float64()) {
				peak = v
			}
		}
		runs.add(fieldTrial.name, "field", number(x["TrainingRenders"]), 144, number(peak))
	}
	if list := names(src, "inverse", ".json"); len(list) > 0 {
		kit.Assert(len(list) == 3, "incomplete inverse folds")
		for _, h := range dynamics {
			x := checkpoint(src, "inverse-"+str(h), "").(object)
			v := x["Scores"].([]any)
			kit.Assert(number(x["Held"]) == str(h) && len(v) == 25 && len(x["Moves"].([]any)) == 25, "bad inverse checkpoint")
			for j, y := range v {
				inverse.add(h, j, number(y), number(x["Start"]), number(x["Final"]))
			}
		}
	}
	return files{"runs": runs.bytes(), "scores": scores.bytes(), "work": work.bytes(), "inverse": inverse.bytes()}
}

func emptyDir(dir string) {
	kit.Check(os.MkdirAll(dir, 0755))
	kit.Assert(len(kit.Must(os.ReadDir(dir))) == 0, "use an empty directory")
}

func verifyMobility(dir string) groups {
	f := raw(dir, "runs work scores inverse")
	g := deriveMobility(f)
	f.verify(dir)
	count := func(n string) int { return bytes.Count(f[n], []byte("\n")) - 1 }
	fmt.Printf("verified %d runs, %d score rows, %d held energy ledgers, %d inverse steps, %d diagnostic comparisons\n", count("runs"), count("scores"), count("work"), count("inverse"), count("comparisons"))
	return g
}

func mobilityReport(args []string) {
	kit.Assert(len(args) == 2 &&
		args[0] == "verify" || len(args) == 3 &&
		args[0] == "export", "expected verify ARCHIVE or export SOURCE ARCHIVE")
	if args[0] == "export" {
		f := collectMobility(args[1])
		deriveMobility(f)
		emptyDir(args[2])
		f.save(args[2])
	}
	verifyMobility(args[len(args)-1])
}

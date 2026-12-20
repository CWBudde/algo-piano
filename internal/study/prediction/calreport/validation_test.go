package calreport

import (
	"bytes"
	"encoding/csv"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func reject(t *testing.T, reason string, fn func()) {
	t.Helper()
	err := kit.Run(fn)
	if err == nil || !strings.Contains(err.Error(), reason) {
		t.Fatalf("expected %q, got %v", reason, err)
	}
}
func TestDamagedMeasurements(t *testing.T) {
	for _, tc := range []struct{ study, file, key, column, value, reason string }{
		{"c6-forecast", "energy", "#1", "Difference", "0", "prefix projection"},
		{"c6-forecast", "energy", "#2", "Difference", "0", "full projection"},
		{"c6-forecast", "energy", "#3", "Excess", "0", "tail projection"},
		{"c6-forecast", "levels", "#1", "Frame", "4", "invalid level"},
		{"c6-forecast", "levels", "#1", "RecordedDB", "50", "soft source changed"},
		{"c6-response", "errors", "#2", "Pull", "0.05", "push budget"},
		{"c6-response", "errors", "#2", "Lower", "0", "projection certificate"},
		{"c6-response", "levels", "#2", "HammerDB", "0", "hammer drift"},
		{"c6-response", "levels", "#2", "RecordedDB", "0", "source"},
		{"c6-response", "checks", "#2", "StopImpulse", "0", "hammer budget"},
		{"c6-inverse", "mechanics", "1,32,32", "Departure", "0.8", "momentum"},
		{"c6-inverse", "mechanics", "2,80,80", "Felt", "-1", "energy"},
		{"c6-inverse", "mechanics", "1,127,127", "Mass", "0.01", "fixed launch"},
		{"c6-inverse", "search", "1,32,0", "Objective", "0", "selection objective"},
		{"c6-inverse", "search", "2,32,0", "Objective", "0", "selection objective"},
		{"c6-inverse", "measure", "1,32,80", "Upper", "0.12", "spectral guard"},
		{"c6-inverse", "measure", "1,80,80", "Level", "20", "level guard"},
		{"c6-inverse", "time", "1,9", "Interference", "0", "wire decomposition"},
		{"c6-inverse", "curve", "0,32,32,9", "ErrorDB", "0", "control drift"},
		{"spacing", "source", "32,80,1", "Source", "32", "pole set"},
		{"spacing", "selection", "#2", "Cents", "3.7", "wrong measured spacing"},
		{"spacing", "selection", "#7", "Cents", "3.7", "grid mismatch"},
		{"unison", "selection", "#1", "Peak", "2.86", "trial"},
	} {
		t.Run(tc.study+"/"+tc.reason, func(t *testing.T) {
			src := root(tc.study + "-study")
			dir := t.TempDir()
			for _, e := range kit.Must(os.ReadDir(src)) {
				name := e.Name()
				b := kit.Must(os.ReadFile(filepath.Join(src, name)))
				if name == tc.file+".csv" {
					rs := table(kit.Must(csv.NewReader(bytes.NewReader(b)).ReadAll()))
					found := false
					for i, r := range rs {
						if "#"+str(i) == tc.key || strings.HasPrefix(strings.Join(r, ",")+",", tc.key+",") {
							r[slices.Index(rs[0], tc.column)] = tc.value
							found = true
							break
						}
					}
					if !found {
						t.Fatal("missing row")
					}
					b = rs.bytes()
				}
				if err := os.WriteFile(filepath.Join(dir, name), b, 0600); err != nil {
					t.Fatal(err)
				}
			}
			reject(t, tc.reason, func() { Steps[tc.study+"-report"]([]string{dir}) })
		})
	}
}

func TestC6ProjectionBounds(t *testing.T) {
	b, _ := energies(root("c6-forecast-study"))
	rs := decode(b, "Held Basis Channel Prefix WholeAll ForecastTail WholeTail FloorTail OutsidePct ExcessPct")
	if len(rs) != 18 {
		t.Fatal(len(rs))
	}
	for _, r := range rs {
		floor, pred := r.f("FloorTail"), r.f("ForecastTail")
		if floor > min(pred, r.f("WholeTail")) || !equal(r.f("OutsidePct"), 100*square(floor)) || !equal(r.f("ExcessPct"), 100*(1-square(floor/pred))) {
			t.Fatal(r)
		}
		if r["Basis"] == "recording" && r["Channel"] == "mid" && (r.f("OutsidePct") >= 5 || r.f("Prefix") >= .1 || pred <= 1) {
			t.Fatal(r)
		}
	}
	work := decode(response(root("c6-response-study"))["work"], "Held DurationMS HammerJ FitJ LimitJ Ratio AttackDB MatchScale StopScale MaxScale Score")
	if work[0].f("Ratio") >= 1 || work[0].f("MatchScale") >= work[0].f("StopScale") || work[1].f("Ratio") <= 1 || work[2].f("StopScale") <= work[2].f("MaxScale") {
		t.Fatal(work)
	}
}

func TestSelectionUsesTrainingOnly(t *testing.T) {
	u := unisonSelection(root("unison-study"))
	for j, h := range dynamics {
		if u.point(7, h).i("Mask") != []int{5, 7, 6}[j] {
			t.Fatal(h)
		}
		for c := range u.cases {
			r := u.point(c, h)
			if r.f("Train") > u.point(0, h).f("Train") || r.i("Mask")&^min(7, c) != 0 || c >= 8 && r.i("Id") != u.point(7, h).i("Id") {
				t.Fatal(c, h)
			}
		}
	}
	u.chosen[pair{7, 32}] = u.chosen[pair{4, 32}]
	reject(t, "selection mismatch", func() { u.scores(root("unison-study")) })
	s := spacingSelection(root("spacing-study"))
	for _, h := range dynamics {
		if s.point(1, h).i("Round") != -1 {
			t.Fatal(h)
		}
		for _, r := range s.points {
			if r.i("Held") == h && feasible(r, s.point(0, h)) && r.f("Train") < s.point(2, h).f("Train") {
				t.Fatal(r)
			}
		}
	}
	s.chosen[pair{2, 32}] = s.chosen[pair{1, 32}]
	reject(t, "selection mismatch", func() { s.scores(root("spacing-study")) })
}

func TestMobilitySelection(t *testing.T) {
	f := raw(root("mobility-study"), "runs work scores inverse")
	deriveMobility(f)
	want := decode(f["selection"], "Trial Held Source Train Score")
	scores := table(kit.Must(csv.NewReader(bytes.NewReader(f["scores"])).ReadAll()))
	for _, r := range scores[1:] {
		for i := 6; i <= 8; i++ {
			r[i] = "1"
		}
	}
	f["scores"] = scores.bytes()
	deriveMobility(f)
	for i, r := range decode(f["selection"], "Trial Held Source Train Score") {
		if r["Source"] != want[i]["Source"] || r["Train"] != want[i]["Train"] {
			t.Fatal(r)
		}
	}
	for _, r := range scores[1:] {
		if r[0] == "balance-03" && r[1] == "solo" {
			r[5] = "100"
			break
		}
	}
	f["scores"] = scores.bytes()
	reject(t, "repair budget", func() { mobilityGroups(f) })
	f["scores"] = load(root("mobility-study"), "scores")
	work := table(kit.Must(csv.NewReader(bytes.NewReader(f["work"])).ReadAll()))
	work[1][5] = "100"
	f["work"] = work.bytes()
	reject(t, "energy imbalance", func() { mobilityGroups(f) })
}

func TestCheckpointIntegrity(t *testing.T) {
	dir := t.TempDir()
	for _, tc := range []struct{ data, reason string }{{`{"Fit":{},"Digest":"wrong"}`, "digest mismatch"}, {`{"Fit":{"A":1,"A":2}}`, "duplicate JSON"}} {
		if err := os.WriteFile(filepath.Join(dir, "input.json"), []byte(tc.data), 0600); err != nil {
			t.Fatal(err)
		}
		reject(t, tc.reason, func() { checkpoint(dir, "input", "Fit") })
	}
}

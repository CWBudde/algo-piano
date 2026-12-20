package main

import (
	"encoding/csv"
	"os"
	"strconv"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Reconstruct the controller's decisions and its choice of starting
// branch without needing any of the private training files.
func TestBridgeArchive(t *testing.T) {
	const dir = "bridge-loop/"
	f := kit.Must(os.Open(dir + "training.csv"))
	defer func() { kit.Check(f.Close()) }()
	data := kit.Must(csv.NewReader(f).ReadAll())[1:]
	names := make([]string, len(data))
	for i, x := range data {
		names[i] = x[1]
	}
	report := replayLedger(t, dir, names, func(m metrics, _, _ int) string {
		if bridgeTarget(m) {
			return "development goal reached"
		}
		return ""
	})
	actionCompare(t, checkLedger(t, "multistart/fixed/", fixedStages).incumbent, report.rounds[0])
	var hist []bridgeRound
	counts := make([]int, len(data))
	ref := 0
	for n, rows := range report.rounds {
		x := data[n]
		p := bridgeNext(hist, ref)
		counts[n] = p.Modes
		if p.Action {
			counts[n] += 8
		}
		if p.Steps > 0 || p.Arm == "warm" {
			counts[n] = counts[p.Start]
		}
		if x[7] != strconv.Itoa(counts[n]) {
			t.Fatal("wrong board size", n)
		}
		if x[0] != strconv.Itoa(n) || p.Family != x[1] || strconv.Itoa(p.Start) != x[2] || strconv.Itoa(p.Paths) != x[4] || strconv.Itoa(p.Steps) != x[5] || strconv.Itoa(p.Iterations) != x[6] {
			t.Fatal("wrong search branch", x, p)
		}
		r := bridgeRound{campaignRound: campaignRound{Rows: rows, Summary: summarize(rows)}, Training: []float64{kit.Must(strconv.ParseFloat(x[3], 64))}}
		if !kit.Finite(r.Training) || r.Training[0] <= 0 {
			t.Fatal("invalid training mean", n)
		}
		if n > 0 {
			_, r.GuardFailures = decision(hist[ref].Rows, r.Rows)
		}
		if len(r.GuardFailures) == 0 {
			ref = n
		}
		hist = append(hist, r)
	}
	if len(data) != 71+1 || len(hist) != len(data) || ref != 43 {
		t.Fatal("incomplete archive or unexpected reference", len(hist), ref)
	}
	t.Log("verified through round", len(hist)-1, "reference", ref, hist[ref].Summary)
}

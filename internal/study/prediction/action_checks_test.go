package main

import (
	"encoding/csv"
	"math"
	"os"
	"slices"
	"strconv"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestActionLoss(t *testing.T) {
	a, y := make([][]float64, 22), make([][]float64, 22)
	for i := range a {
		a[i], y[i] = make([]float64, 1024), make([]float64, 1024)
		a[i][actionBins-1], y[i][actionBins-1] = 1, 2
	}
	if (actionLoss{}).distance(a, y, 1) != 1 || (actionLoss{hann: true}).distance(a, y, 0) != 0 {
		t.Fatal("wrong gain")
	}
	noise := actionLoss{background: true}
	if math.Abs(noise.distance(a, y, 1)-12./22) > 1e-12 || noise.distance(a, y, 0) != 1 {
		t.Fatal("late low-band weighting")
	}
	for i := range y {
		y[i][actionBins-1] = 1
		y[i][actionBins] = 1
	}
	if noise.distance(a, y, 1) != 1 {
		t.Fatal("background changed upper band")
	}
}
func TestActionSplit(t *testing.T) {
	d := actionInput{Data: multiInput{Targets: map[int][]multiTarget{60: make([]multiTarget, 3)}}}
	for _, v := range grandGrid {
		d.Base = append(d.Base, calibration{Key: 60, Held: v})
		d.Held = append(d.Held, actionReference{Background: [2]float64{float64(v), -float64(v)}})
	}
	d.Data.Seed = d.Base
	for i, pair := range d.training() {
		for _, x := range pair {
			if x.velocity == grandGrid[i] || x.noise != [2]float64{float64(x.velocity), -float64(x.velocity)} {
				t.Fatal("background split")
			}
		}
	}
}
func TestActionPaired(t *testing.T) {
	k := calibration{Key: 60, Held: 32, Count: 1, Hz: 260, B: .001, Stiffness: 4e9, Position: .11, Low: 55, High: 6000, Decay: 1, Base: 1}
	first := actionProposals(k, 0)
	if first[0] != k || !slices.Equal(first, actionProposals(k, 0)) || slices.Equal(first, actionProposals(k, 1)) {
		t.Fatal("unpaired proposals")
	}
	for _, p := range first {
		if !multiBounds(p, k) || p.Hz != k.Hz || p.B != k.B || p.Base != k.Base || p.Slope != k.Slope {
			t.Fatal("invalid mechanical step")
		}
	}
	for _, wave := range []bool{false, true} {
		if !slices.Equal((actionMode{}).render(k, 32, wave), k.Render(32, wave)) {
			t.Fatal("zero mode changed reference")
		}
	}
}

func TestActionArchive(t *testing.T) {
	ref := checkLedger(t, "multistart/fixed/", fixedStages).incumbent
	run := checkLedger(t, "action/", actionStages())
	actionCompare(t, ref, run.rounds[0])
	// Verify that the diagnostic cross-scores reproduce each ledger view.
	f := kit.Must(os.Open("action/objectives.csv"))
	defer func() { kit.Check(f.Close()) }()
	data := kit.Must(csv.NewReader(f).ReadAll())[1:]
	if len(data) != len(run.rounds)*288 {
		t.Fatal("missing objective diagnostics")
	}
	for n, rows := range run.rounds {
		for i, r := range rows {
			for j, want := range []float64{r.Mono, r.Power} {
				line := data[n*288+2*i+j]
				if line[0] != actionStages()[n] || line[1] != strconv.Itoa(r.Key) || line[2] != strconv.Itoa(r.Held) || line[3] != r.Solver || line[4] != softViews[j] {
					t.Fatal("wrong diagnostic strike", line)
				}
				value := kit.Must(strconv.ParseFloat(line[7], 64))
				if !(math.Abs(value-want) < 1e-10) {
					t.Fatal("wrong original score", line)
				}
			}
		}
	}
}

package main

import (
	"encoding/csv"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Recompute spatial transfer and the F3 influence diagnostic using only
// numerical measurements, without recordings or calibrated gains.
func TestSpatialArchive(t *testing.T) {
	type profile struct {
		full, omitted []float64
		keys          [128]float64
		folds         [3]float64
	}
	entries := make(map[string]*profile)
	var names []string
	for _, path := range []string{"field-study/transfer.csv", "spatial-transfer.csv"} {
		data := kit.Must(os.ReadFile(path))
		rows := kit.Must(csv.NewReader(strings.NewReader(string(data))).ReadAll())
		if strings.Join(rows[0], ",") != "Shape,Key,Held,Solver,Fold,Full,Omitted" {
			t.Fatal(path)
		}
		if path == "spatial-transfer.csv" && len(rows) != 1+144*(len(spatialTrials)+len(spatialBands())) {
			t.Fatal("incomplete spatial archive")
		}
		for _, r := range rows[1:] {
			if entries[r[0]] == nil {
				entries[r[0]] = &profile{}
				names = append(names, r[0])
			}
			p := entries[r[0]]
			i := len(p.full)
			if i >= 144 {
				t.Fatal("too many rows", r)
			}
			k, v := campaignPanels[i/36][(i/2)%6], grandGrid[(i/12)%3]
			fold := fieldOmit(k)
			if r[1] != strconv.Itoa(k) || r[2] != strconv.Itoa(v) || r[3] != []string{"modal", "dwg"}[i%2] || r[4] != strconv.Itoa(fold) {
				t.Fatal("wrong strike", r)
			}
			a, b := kit.Must(strconv.ParseFloat(r[5], 64)), kit.Must(strconv.ParseFloat(r[6], 64))
			if !(a > 0 && b > 0 && kit.Finite([]float64{a, b})) {
				t.Fatal("invalid score", r)
			}
			p.full = append(p.full, a)
			p.omitted = append(p.omitted, b)
			p.keys[k] += b / 6
			p.folds[fold] += b / 48
		}
	}
	ref := entries["smooth-2000"]
	if ref == nil {
		t.Fatal("missing smoothed control")
	}
	if entries["arc-12"] == nil || entries["arc-width0"] == nil || !slices.Equal(entries["arc-12"].full, entries["arc-width0"].full) || !slices.Equal(entries["arc-12"].omitted, entries["arc-width0"].omitted) {
		t.Fatal("failed to reproduce arc-12 controls")
	}
	for _, s := range slices.Concat(spatialTrials, spatialBands()) {
		if entries[s.name] == nil {
			t.Fatal("missing control", s.name)
		}
	}
	for width := range 3 {
		digit := strconv.Itoa(width)
		center := "uniform-center" + digit
		if width == 0 {
			center = "uniform"
		}
		grid := []*profile{entries["uniform-down"+digit], entries[center], entries["uniform-up"+digit]}
		var means, f3, others, spans, full []float64
		for _, p := range grid {
			all := kit.Mean(p.omitted)
			means = append(means, all)
			full = append(full, kit.Mean(p.full))
			f3 = append(f3, p.keys[53])
			others = append(others, (24*all-p.keys[53])/23)
		}
		span := func(x []float64) float64 { return slices.Max(x) - slices.Min(x) }
		for _, k := range slices.Concat(campaignPanels...) {
			spans = append(spans, span([]float64{grid[0].keys[k], grid[1].keys[k], grid[2].keys[k]}))
		}
		t.Logf("width %d full mean %.5f omitted mean %.5f range %.5f F3 mean %.5f range %.5f other mean %.5f range %.5f median key range %.5f", width, kit.Mean(full), kit.Mean(means), span(means), kit.Mean(f3), span(f3), kit.Mean(others), span(others), kit.Median(spans))
	}
	for _, pair := range [][2]string{{"arc300", "fixed300"}, {"uniform-up0", "uniform"}, {"uniform-center1", "uniform"}, {"uniform-center2", "uniform"}, {"arc-width1", "arc-12"}, {"arc-width2", "arc-12"}} {
		a, b := entries[pair[0]], entries[pair[1]]
		var wins int
		for _, k := range slices.Concat(campaignPanels...) {
			if a.keys[k] < b.keys[k] {
				wins++
			}
		}
		t.Logf("%s vs %s improves %d key means", pair[0], pair[1], wins)
	}
	for _, name := range names {
		p := entries[name]
		if len(p.full) != 144 {
			t.Fatal("incomplete", name)
		}
		wins := 0
		for _, k := range slices.Concat(campaignPanels...) {
			if p.keys[k] < ref.keys[k] {
				wins++
			}
		}
		all := kit.Mean(p.omitted)
		t.Logf("%s full %.5f omitted %.5f F3 %.5f other %.5f wins %d folds %.5f", name, kit.Mean(p.full), all, p.keys[53], (24*all-p.keys[53])/23, wins, p.folds)
	}
}

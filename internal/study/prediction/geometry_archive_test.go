package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Recompute all comparisons from numerical evidence only. If raw
// outputs are present, verify their identity with the combined file.
func TestGeometryArchive(t *testing.T) {
	base := readPositionScores(t, "spatial-transfer.csv")
	archive := readPositionScores(t, "geometry_transfer.csv")
	if len(archive) != len(geometryTrials()) {
		t.Fatal("wrong number of trials")
	}
	keys := slices.Concat(campaignPanels...)
	report := func(name string, x, y *positionScores) {
		t.Helper()
		var best, worst, wins int
		var delta [128]float64
		for _, k := range keys {
			delta[k] = x.keys[k] - y.keys[k]
			if delta[k] < 0 {
				wins++
			}
			if best == 0 || delta[k] < delta[best] {
				best = k
			}
			if worst == 0 || delta[k] > delta[worst] {
				worst = k
			}
		}
		var solver [2]float64
		var held [3]float64
		for i, s := range x.omitted {
			solver[i%2] += (s - y.omitted[i]) / 72
			held[i/12%3] += (s - y.omitted[i]) / 48
		}
		mean := kit.Mean(x.omitted[:])
		t.Logf("%s full %.5f omitted %.5f F3 %.5f others %.5f wins %d folds %.5f", name, kit.Mean(x.full[:]), mean, x.keys[53], (24*mean-x.keys[53])/23, wins, x.folds)
		t.Logf("delta by solver %.5f, dynamic %.5f, best %d %.5f, worst %d %.5f, delta excluding best %.5f", solver, held, best, delta[best], worst, delta[worst], (kit.Sum(delta[:])-delta[best])/23)
	}
	controls := []string{"uniform-down2", "uniform-center2", "uniform-up2"}
	for _, g := range geometryTrials() {
		s := archive[g.name]
		if s == nil || base[controls[g.shift+1]] == nil {
			t.Fatal(g.name, "missing trial")
		}
		if dir := os.Getenv("GEOMETRY_CHECK"); dir != "" {
			orig := readPositionScores(t, filepath.Join(dir, "geometry-"+g.name+".csv"))
			if len(orig) != 1 || orig[g.name] == nil || *orig[g.name] != *s {
				t.Fatal(g.name, "incorrect archive")
			}
		}
		report(g.name, s, base[controls[g.shift+1]])
	}
	average := func(data map[string]*positionScores, names []string) *positionScores {
		a := &positionScores{}
		var spans []float64
		for _, k := range keys {
			lo, hi := data[names[0]].keys[k], data[names[0]].keys[k]
			for _, name := range names {
				z := data[name].keys[k]
				lo, hi = min(lo, z), max(hi, z)
				a.keys[k] += z / 3
			}
			spans = append(spans, hi-lo)
		}
		slices.Sort(spans)
		t.Logf("median per-key range for %s %.5f", names[1], (spans[11]+spans[12])/2)
		for _, name := range names {
			p := data[name]
			for i := range p.omitted {
				a.full[i] += p.full[i] / 3
				a.omitted[i] += p.omitted[i] / 3
			}
			for i := range p.folds {
				a.folds[i] += p.folds[i] / 3
			}
		}
		return a
	}
	report("three-grid patch", average(archive, []string{"down", "patch", "up"}), average(base, controls))
	report("three-grid below 200 Hz", average(archive, []string{"lowdown", "low", "lowup"}), average(base, controls))
	report("coherent minus incoherent", archive["rayleigh"], archive["incoherent"])
}

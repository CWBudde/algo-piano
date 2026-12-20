package main

import (
	"fmt"
	"math"
	"runtime"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Split the actual change of Euclidean distance by frequency. Dividing
// the squared error change by the sum of the two error norms gives an
// additive attribution without normalizing either band separately.
func combinedBands(ref, a, b [][]float64) (low, high float64) {
	for i, r := range ref {
		x, y := kit.Sub(r, a[i]), kit.Sub(r, b[i])
		denom := (kit.Norm(x) + kit.Norm(y)) * max(1, kit.Norm(r)) * float64(len(ref))
		if denom == 0 {
			continue
		}
		for j, u := range x {
			d := (y[j]*y[j] - u*u) / denom
			if j*48000 < 200*4096 {
				low += d
			} else {
				high += d
			}
		}
	}
	return low, high
}

func TestCombinedBandIdentity(t *testing.T) {
	a, b, r := make([]float64, 19), make([]float64, 19), make([]float64, 19)
	a[17], b[18] = 3, 4
	wrap := func(x []float64) [][]float64 { return [][]float64{x, r} }
	low, high := combinedBands(wrap(r), wrap(a), wrap(b))
	if math.Abs(low+9./14) > 1e-12 || math.Abs(high-16./14) > 1e-12 {
		t.Fatal(low, high)
	}
}

func TestCombinedBands(t *testing.T) {
	dir, r := launchState(t)
	_, d, _ := fieldInput(t)
	rows := make([]string, len(r.Keys))
	guard := combinedSettings(dir, r, true)
	for _, omit := range []bool{false, true} {
		a, b := combinedBanks(dir, r, "hammer", omit), combinedBanks(dir, r, "combined", omit)
		kit.Parallel(len(rows), runtime.GOMAXPROCS(0), func(i int) {
			k := guard[i].K
			tr := combinedMotion(r, i, guard[i], k.Held)
			ref := d.Data.Targets[k.Key][slices.Index(grandGrid, k.Held)]
			x := decaySpectra(a.Bodies[i].mix(k, tr.force, tr.impact))
			y := decaySpectra(b.Bodies[i].mix(k, tr.force, tr.impact))
			m, n := combinedBands(ref.Mono, x, y)
			p, q := combinedBands(ref.Power, x, y)
			label := "full"
			if omit {
				label = "omitted"
			}
			rows[i] += fmt.Sprintf("%s,%d,%d,%.16g,%.16g\n", label, k.Key, k.Held, .5*(m+p), .5*(n+q))
		})
	}
	feltWrite(dir, "bands", "Region,Key,Held,Low,High", rows)
}

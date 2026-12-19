package main

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestGrandSourceMap(t *testing.T) {
	dir := t.TempDir()
	paths := map[string]bool{}
	for k := 21; k <= 108; k++ {
		if excludeGrand(k) {
			continue
		}
		for i := range grandGrid {
			p := iowaPath(dir, "", k, i)
			name := filepath.Base(p)
			if paths[name] {
				t.Fatal("reused source", name)
			}
			paths[name] = true
		}
	}
	if len(paths) != 243 || !paths["Piano.pp.Eb2.aiff"] || !paths["Piano.mf.E2.aiff"] || !paths["Piano.mf.C8.aiff"] || paths["Piano.mf.Gb7.aiff"] {
		t.Fatal("unexpected mapping")
	}
}

func TestGrandSplit(t *testing.T) {
	a := kit.Array{Shape: []int{88, 3, 1}, Data: make([]float64, 88*3)}
	for i := range a.Data {
		a.Data[i] = float64(grandGrid[i%3])
	}
	for held, v := range grandGrid {
		keys := scaleGrid(a, held, grandGrid, excludeGrand)
		if len(keys) != 81 {
			t.Fatal(len(keys))
		}
		for _, k := range keys {
			if slices.Contains([]int{21, 22, 36, 59, 69, 86, 108}, k.Key) || slices.Contains(k.Vel, v) || len(k.Train) != 2 {
				t.Fatal(k)
			}
			for l, x := range k.Train {
				if x[0] != float64(k.Vel[l]) {
					t.Fatal(k)
				}
			}
		}
	}
}

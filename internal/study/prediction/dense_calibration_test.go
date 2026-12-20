package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/pnc"
	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

var denseGrid = []int{30, 40, 50, 60, 70, 80, 90}
var denseKeys = []int{57, 60, 64, 69, 72, 76}

func denseLoad(dir string) [][][]float64 {
	var panel [][][]float64
	for _, name := range []string{"A2", "C3", "E3", "A3", "C4", "E4"} {
		data := kit.LoadNPZ(filepath.Join(dir, name+".npz"))
		rows := data["x"].Rows()
		vel := data["v"].Data
		kit.Assert(len(rows) == len(denseGrid) && len(vel) == len(rows), "unexpected coverage %s", name)
		for i, x := range rows {
			kit.Assert(vel[i] == float64(denseGrid[i]) && len(x) == 2*frames && kit.Finite(x), "invalid %s %d", name, i)
			y := pnc.Clean(x)
			start := max(0, pnc.Onset(y)-384)
			kit.Assert(start+frames <= len(y), "short take %s %d", name, i)
			rows[i] = make([]float64, 2*frames)
			copy(rows[i], y[start:])
		}
		panel = append(panel, rows)
	}
	return panel
}

func denseSplit(rows [][]float64, target int, anchors bool) ([]int, [][]float64) {
	var vel []int
	var train [][]float64
	for i, v := range denseGrid {
		if v == target || (anchors && v != 30 && v != 60 && v != 90) {
			continue
		}
		vel = append(vel, v)
		train = append(train, slices.Clone(rows[i]))
	}
	return vel, train
}

func TestDenseSplit(t *testing.T) {
	var rows [][]float64
	for _, v := range denseGrid {
		rows = append(rows, []float64{float64(v)})
	}
	for _, held := range []int{40, 80} {
		for _, anchors := range []bool{false, true} {
			vel, train := denseSplit(rows, held, anchors)
			if slices.Contains(vel, held) || len(vel) != len(train) || len(vel) != map[bool]int{true: 3, false: 6}[anchors] || anchors && !slices.Equal(vel, []int{30, 60, 90}) {
				t.Fatal(held, vel)
			}
			for i, x := range train {
				if x[0] != float64(vel[i]) || &x[0] == &rows[slices.Index(denseGrid, vel[i])][0] {
					t.Fatal("mismatched or aliased strike")
				}
			}
		}
	}
}

// TestDenseCalibration is opt-in. The Disk2 source contains only six keys.
// Keep velocity IDs unmodified and withhold each target across the panel.
func TestDenseCalibration(t *testing.T) {
	dir := os.Getenv("PNC_DISK2")
	if dir == "" {
		t.Skip("set PNC_DISK2 to the extracted PianoNotesCollection Disk2 directory")
	}
	panel := denseLoad(dir)
	for _, target := range []int{40, 80} {
		t.Run(fmt.Sprint(target), func(t *testing.T) {
			t.Parallel()
			for _, anchors := range []bool{true, false} {
				keys, cfg := denseTraining(panel, target, anchors)
				count := 0
				cfg.TraceEnergy = func(p physical.EnergyProbe) {
					if !(p.Out+p.Work-p.In <= 1e-10 && p.Out+p.End-p.Start-p.In <= 1e-10) {
						t.Fatalf("energy gain %+v", p)
					}
					count++
				}
				pred, reports, err := physical.Independent(keys, target, []physical.Refinement{cfg})
				if err != nil {
					t.Fatal(err)
				}
				fmt.Printf("board,%d,%d,%d,%s\n", target, len(keys[0].Vel), count, reports[0])
				for i, p := range pred[0] {
					ref := panel[i][slices.Index(denseGrid, target)]
					for j, name := range []string{"modal", "dwg"} {
						y := p.Audio[j]
						overall, attack, sustain := score(ref, y)
						drop := func(x []float64) float64 { return db(x) - db(x[28800:]) }
						brightness := func(x []float64) float64 { return highShare(globalfit.FrameSpectra(normalized(x))) }
						fmt.Printf("held,%d,%d,%s,%d,%.9f,%.9f,%.9f,%.6f,%.6f,%d,%g,%g,%g,%g,%g,%g,%d\n", denseKeys[i], target, name, len(keys[i].Vel), overall, attack, sustain, math.Abs(drop(ref)-drop(y)), math.Abs(brightness(ref)-brightness(y)), p.Count, p.Cents, p.Strength, p.Stiffness, p.Position, p.Base, p.Weight, p.Lag)
					}
				}
			}
		})
	}
}

func denseTraining(panel [][][]float64, target int, anchors bool) ([]physical.TrainingKey, physical.Refinement) {
	var keys []physical.TrainingKey
	cfg := jointReference()
	for i, key := range denseKeys {
		vel, train := denseSplit(panel[i], target, anchors)
		refs := kit.Map(train, func(y []float64) [][]float64 { return globalfit.FrameSpectra(normalized(y)) })
		keys = append(keys, physical.TrainingKey{Key: key, Vel: vel, Train: train, Loss: objective(refs, false)})
		cfg.Loss = append(cfg.Loss, objective(refs, true))
	}
	cfg.Scale = kit.Must(physical.StiffnessScale(keys, target))
	return keys, cfg
}

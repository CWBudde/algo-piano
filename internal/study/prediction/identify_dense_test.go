package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

// Rebuild only the two six-level controls. A different instrument needs
// its own held-dynamic folds, board, scale and excitation parameters.
func TestIdentificationDenseSeed(t *testing.T) {
	dir := os.Getenv("IDENTIFY_DENSE_SEED")
	if dir == "" {
		t.Skip("offline Disklavier controls")
	}
	panel := denseLoad(os.Getenv("PNC_DISK2"))
	for _, held := range []int{40, 80} {
		t.Run(fmt.Sprint(held), func(t *testing.T) {
			t.Parallel()
			dest := filepath.Join(dir, fmt.Sprintf("disk-%d.json", held))
			if _, err := os.Stat(dest); err == nil {
				return
			} else if !os.IsNotExist(err) {
				t.Fatal(err)
			}
			keys, cfg := denseTraining(panel, held, false)
			var seed []calibration
			cfg.CaptureCampaign = func(rows []physical.CampaignKey) { seed = rows }
			_, _, err := physical.Independent(keys, held, []physical.Refinement{cfg})
			if err != nil {
				t.Fatal(err)
			}
			kit.Check(os.WriteFile(dest+".tmp", kit.Must(json.Marshal(seed)), 0600))
			kit.Check(os.Rename(dest+".tmp", dest))
		})
	}
}

func TestIdentificationDense(t *testing.T) {
	dir := os.Getenv("IDENTIFY_DENSE")
	if dir == "" {
		t.Skip("offline early excitation transfer")
	}
	panel := denseLoad(os.Getenv("PNC_DISK2"))
	var keys []calibration
	var train [][]trainingPair
	for _, held := range []int{40, 80} {
		var seed []calibration
		kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(dir, fmt.Sprintf("disk-%d.json", held)))), &seed))
		if len(seed) != len(denseKeys) {
			t.Fatal("missing dense controls")
		}
		for i, c := range seed {
			if c.Key != denseKeys[i] || c.Held != held {
				t.Fatal("wrong dense fold")
			}
			var pair []trainingPair
			for j, v := range denseGrid {
				if v != held {
					early := globalfit.FrameSpectra(panel[i][j][:attackSamples])
					pair = append(pair, trainingPair{v, view{early, early}})
				}
			}
			keys = append(keys, c)
			train = append(train, pair)
		}
	}
	saved := kit.Must(os.Open("dense/scores.csv"))
	defer func() { kit.Check(saved.Close()) }()
	archive := kit.Must(csv.NewReader(saved).ReadAll())
	early, renders := identifyAttack(keys, train)
	t.Log("training renders", renders)
	var out strings.Builder
	fmt.Fprintln(&out, "family,midi,held,solver,brightness_db,shape,attack,spectrum,excess_j")
	for n, fit := range [][]calibration{keys, early} {
		for _, c := range fit {
			x := panel[slices.Index(denseKeys, c.Key)][slices.Index(denseGrid, c.Held)]
			ref := attackView(globalfit.FrameSpectra(x[:attackSamples]))
			for j, name := range []string{"modal", "dwg"} {
				y := c.Render(c.Held, j == 1)
				predicted := attackView(globalfit.FrameSpectra(y[:attackSamples]))
				all, onset, _ := score(x, y)
				err := math.Abs(predicted.bright - ref.bright)
				if n == 0 {
					matched := false
					for _, row := range archive[1:] {
						if row[0] == strconv.Itoa(c.Key) && row[1] == strconv.Itoa(c.Held) && row[2] == name && row[3] == "6" {
							matched = math.Abs(kit.Must(strconv.ParseFloat(row[4], 64))-all) < 1e-8 && math.Abs(kit.Must(strconv.ParseFloat(row[8], 64))-err) < 1e-6
						}
					}
					if !matched {
						t.Fatal("dense control mismatch", c.Key, c.Held, name, all, err)
					}
				}
				excess := c.EnergyExcess(j == 1)
				if excess > 1e-10 {
					t.Fatal("dense energy", excess)
				}
				fmt.Fprintf(&out, "%s,%d,%d,%s,%.8f,%.8f,%.8f,%.8f,%g\n", []string{"baseline", "early"}[n], c.Key, c.Held, name, err, kit.Norm(kit.Sub(predicted.shape, ref.shape)), onset, all, excess)
			}
		}
	}
	kit.Check(os.WriteFile(filepath.Join(dir, "dense.csv"), []byte(out.String()), 0600))
}

package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

const campaignGridHash = "eacd56bec56b0f25507e92bf10951fb1d6924cc6fc9b93bb59dafb77d1e9bf9e"

var campaignPanels = [][]int{
	{33, 39, 40, 60, 70, 88},
	{28, 43, 57, 67, 81, 98},
	{25, 46, 53, 64, 76, 93},
	{31, 50, 62, 73, 84, 101},
}

func campaignExclude(k int) bool { return excludeGrand(k) || slices.Contains([]int{30, 52, 78, 94}, k) }

func campaignInput(dir, central string, full bool) (kit.Array, map[int][][][]float64, string) {
	selected := slices.Concat(campaignPanels...)
	a := kit.Array{Shape: []int{88, 3, 2 * frames}, Data: make([]float64, 88*3*2*frames)}
	var refs [88][3][][]float64
	kit.Parallel(88, 4, func(i int) {
		k := 21 + i
		if campaignExclude(k) || (!full && !slices.Contains(selected, k)) {
			return
		}
		for l := range grandGrid {
			refs[i][l] = iowaTake(iowaPath(dir, central, k, l), k, l, a.At(i).Rows()[l], selected)
		}
	})
	spectra := map[int][][][]float64{}
	for _, k := range selected {
		spectra[k] = refs[k-21][:]
	}
	h := sha256.New()
	kit.Check(binary.Write(h, binary.LittleEndian, a.Data))
	return a, spectra, fmt.Sprintf("%x", h.Sum(nil))
}

func TestCampaignSeed(t *testing.T) {
	dir := os.Getenv("CAMPAIGN_SEED")
	if dir == "" {
		t.Skip("offline joint calibration")
	}
	a, _, hash := campaignInput(os.Getenv("IOWA_DIR"), os.Getenv("IOWA_CENTRAL"), true)
	if hash != campaignGridHash {
		t.Fatal("different training grid", hash)
	}
	t.Log("training grid hash", hash)
	var scales [3]map[int]float64
	kit.Parallel(3, 3, func(l int) {
		scales[l] = kit.Must(physical.StiffnessScale(scaleGrid(a, l, grandGrid, campaignExclude), grandGrid[l]))
	})
	kit.Parallel(12, 6, func(index int) {
		l, panel := index%3, index/3
		dest := filepath.Join(dir, fmt.Sprintf("seed-%02d.json", index))
		if _, err := os.Stat(dest); err == nil {
			return
		} else if !os.IsNotExist(err) {
			panic(err)
		}
		keys, loss := foldPanel(a, l, grandGrid, campaignPanels[panel])
		cfg := jointReference()
		cfg.Scale, cfg.Loss = scales[l], loss
		cfg.CaptureCampaign = func(rows []physical.CampaignKey) {
			data := kit.Must(json.Marshal(rows))
			kit.Check(os.WriteFile(dest+".tmp", data, 0600))
			kit.Check(os.Rename(dest+".tmp", dest))
		}
		_, _, err := physical.Independent(keys, grandGrid[l], []physical.Refinement{cfg})
		kit.Check(err)
		t.Log("finished", index)
	})
}

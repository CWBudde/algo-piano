package main

import (
	"encoding/gob"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// One copy of the development spectra. The search for a particular fold
// receives only its two training views, never the recordings or held scores.
type multiTarget struct{ Mono, Power [][]float64 }
type multiInput struct {
	Seed    []calibration
	Targets map[int][]multiTarget
}

func multiData(t *testing.T) (multiInput, kit.Array, map[int][][][]float64) {
	t.Helper()
	seed := campaignSeeds(os.Getenv("MULTI_BASE"))
	a, refs, hash := campaignInput(os.Getenv("IOWA_DIR"), os.Getenv("IOWA_CENTRAL"), false)
	if campaignHash([]string{hash, campaignHash(refs), campaignHash(seed)}) != firstCampaignInput {
		t.Fatal("different source or calibration")
	}
	data := multiInput{seed, make(map[int][]multiTarget)}
	for key, rows := range refs {
		for l, power := range rows {
			mono := decaySpectra(a.At(key - 21).Rows()[l][:frames])
			data.Targets[key] = append(data.Targets[key], multiTarget{mono, power})
		}
	}
	return data, a, refs
}

func (d multiInput) training() [][]trainingPair {
	rows := make([][]trainingPair, len(d.Seed))
	for i, c := range d.Seed {
		for l, v := range grandGrid {
			if v != c.Held {
				x := d.Targets[c.Key][l]
				rows[i] = append(rows[i], trainingPair{v, view{x.Mono, x.Power}})
			}
		}
	}
	checkIdentificationSplit(d.Seed, rows)
	return rows
}

func TestMultiPrepare(t *testing.T) {
	dir := os.Getenv("MULTI_PREPARE")
	if dir == "" {
		t.Skip("offline extraction")
	}
	d, _, _ := multiData(t)
	name := filepath.Join(dir, "input.gob")
	if _, err := os.Stat(name); !os.IsNotExist(err) {
		t.Fatal("use a new work directory")
	}
	f := kit.Must(os.OpenFile(name+".tmp", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600))
	kit.Check(gob.NewEncoder(f).Encode(d))
	kit.Check(f.Close())
	kit.Check(os.Rename(name+".tmp", name))
}

type multiFit struct {
	Protocol, Parent, Family string
	Best                     []multiChoice
	Winners                  []int
	Renders                  int
	Seconds                  float64
	Paths                    []localPaths `json:",omitempty"`
}

func multiMode() multiSearch {
	switch os.Getenv("MULTI_FIXED") {
	case "":
		return multiProtocol
	case "1":
		return fixedProtocol
	case "regularized":
		return regularizedProtocol
	default:
		panic("set MULTI_FIXED to 1, regularized or leave unset")
	}
}

func (m multiSearch) load(dir string, n int, parent string) multiFit {
	var fit multiFit
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(dir, fmt.Sprintf("fit-%02d.json", n)))), &fit))
	if fit.Protocol != string(m) || fit.Parent != parent || fit.Family != m.stages()[n] || len(fit.Best) != 72 || len(fit.Winners) != 72 {
		panic("inconsistent training checkpoint")
	}
	return fit
}

// A worker publishes completed blocks atomically. Read a prefix while
// it is running and require a complete ledger for archive verification.
func (m multiSearch) available(t *testing.T, dir string) []string {
	t.Helper()
	stages := m.stages()
	for i, name := range stages {
		if _, err := os.Stat(filepath.Join(dir, fmt.Sprintf("fit-%02d.json", i))); err != nil {
			if i == 0 || !os.IsNotExist(err) {
				t.Fatal(err)
			}
			t.Log("partial replay, no checkpoint for", name)
			return stages[:i]
		}
	}
	return stages
}

func TestMultiTrain(t *testing.T) {
	dir := os.Getenv("MULTI_TRAIN")
	if dir == "" {
		t.Skip("offline search")
	}
	f := kit.Must(os.Open(filepath.Join(dir, "input.gob")))
	var d multiInput
	kit.Check(gob.NewDecoder(f).Decode(&d))
	kit.Check(f.Close())
	train := d.training()
	parent := campaignHash(d)
	var best []multiChoice
	mode := multiMode()
	for n, family := range mode.stages() {
		name := filepath.Join(dir, fmt.Sprintf("fit-%02d.json", n))
		var fit multiFit
		if _, err := os.Stat(name); err == nil {
			fit = mode.load(dir, n, parent)
			multiCheck(t, d.Seed, fit)
			// A partial run has no child hash for the last completed fit.
			// Verify its cached costs before continuing the search.
			if n+1 < len(mode.stages()) {
				next := filepath.Join(dir, fmt.Sprintf("fit-%02d.json", n+1))
				if _, err := os.Stat(next); os.IsNotExist(err) {
					kit.Parallel(len(fit.Best), runtime.GOMAXPROCS(0), func(i int) {
						x := fit.Best[i]
						if math.Abs(campaignCost(x.Key, train[i])-x.Cost) > 1e-9 {
							t.Error("stale training cost", i)
						}
					})
					if t.Failed() {
						return
					}
				}
			}
		} else {
			if !os.IsNotExist(err) {
				t.Fatal(err)
			}
			start := time.Now()
			fit = multiFit{Protocol: string(mode), Parent: parent, Family: family}
			if n == 0 {
				fit.Best = make([]multiChoice, len(d.Seed))
				fit.Winners = make([]int, len(d.Seed))
				kit.Parallel(len(d.Seed), runtime.GOMAXPROCS(0), func(i int) {
					c := d.Seed[i]
					fit.Best[i] = multiChoice{c, campaignCost(c, train[i])}
				})
				fit.Renders = 4 * len(d.Seed)
			} else {
				fit.Best, fit.Winners, fit.Renders, fit.Paths = mode.block(d.Seed, train, best, n-1)
			}
			fit.Seconds = time.Since(start).Seconds()
			multiCheck(t, d.Seed, fit)
			kit.Check(os.WriteFile(name+".tmp", kit.Must(json.Marshal(fit)), 0600))
			kit.Check(os.Rename(name+".tmp", name))
		}
		best = fit.Best
		parent = campaignHash(fit)
		t.Logf("%s %.7f renders %d %.1fs", family, kit.Mean(kit.Map(best, func(x multiChoice) float64 { return x.Cost })), fit.Renders, fit.Seconds)
	}
}

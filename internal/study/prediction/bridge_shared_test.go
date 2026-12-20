package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/radiation"
)

// For each withheld velocity use the same starting filter on all
// panels. Arithmetic mean for gains, geometric mean for frequencies
// and decay times. Pooling never crosses between velocity folds.
func bridgeCommon(base bridgeRound, held int) (calibration, bridgeBody) {
	var common calibration
	var b bridgeBody
	count := 0
	for i, k := range base.Keys {
		if i%6 != 0 || k.Held != held {
			continue
		}
		bank := base.Bodies[i/6]
		if count == 0 {
			b = bank
			b.Gains = make([]float64, len(b.Poles))
		}
		if b.Reaction != bank.Reaction || !slices.Equal(b.Poles, bank.Poles) {
			panic("different poles")
		}
		for j, v := range k.Weights {
			common.Weights[j] += v
		}
		common.Low += math.Log(k.Low)
		common.High += math.Log(k.High)
		common.Decay += math.Log(k.Decay)
		count++
	}
	if count != len(campaignPanels) {
		panic("incomplete board fold")
	}
	for j := range common.Weights {
		common.Weights[j] /= float64(count)
	}
	common.Low = math.Exp(common.Low / float64(count))
	common.High = math.Exp(common.High / float64(count))
	common.Decay = math.Exp(common.Decay / float64(count))
	return common, b
}

func bridgeShape(key int) radiation.Shape {
	var s radiation.Shape
	u := 3 * float64(key-25) / (101 - 25)
	j := min(2, int(u))
	s[j], s[j+1] = 1-(u-float64(j)), u-float64(j)
	return s
}

func TestBridgeShape(t *testing.T) {
	if bridgeShape(25) != (radiation.Shape{1, 0, 0, 0}) || bridgeShape(101) != (radiation.Shape{0, 0, 0, 1}) || bridgeShape(63) != (radiation.Shape{0, .5, .5, 0}) {
		t.Fatal("incorrect bridge interpolation")
	}
}

func TestBridgeShared(t *testing.T) {
	dir := os.Getenv("BRIDGE_SHARED")
	if dir == "" {
		t.Skip("offline 24-key board diagnostic")
	}
	d := readAction(dir)
	train := d.Data.training()
	base := readBridge(dir, 31)
	checkIdentificationSplit(base.Keys, train)
	var out strings.Builder
	fmt.Fprintln(&out, "Layout,Key,Held,Solver,TrainingPair,Score,Attack,Sustain,Cents,Decay,Excess")
	for _, layout := range []string{"panel", "uniform", "spatial"} {
		size := 24
		if layout == "panel" {
			size = 6
		}
		bankFor := make([]bridgeBody, len(base.Keys))
		r := base.copyState()
		for _, held := range grandGrid {
			c, b := bridgeCommon(base, held)
			var indexes []int
			for j, k := range r.Keys {
				if k.Held != held {
					continue
				}
				k.Weights, k.Low, k.High, k.Decay = c.Weights, c.Low, c.High, c.Decay
				r.Keys[j] = k
				indexes = append(indexes, j)
			}
			for start := 0; start < len(indexes); start += size {
				group := indexes[start : start+size]
				bank := b
				strike := func(n int) radiation.Strike {
					i := group[n/4]
					x := train[i][n/2%2]
					if x.velocity == held {
						panic("held recording in board fit")
					}
					s := b.strike(r.Keys[i], x.velocity, n%2 == 1)
					s.Mono, s.Power = x.ref.mono, x.ref.power
					return s
				}
				if layout == "spatial" {
					shape := make([]radiation.Shape, size*4)
					for n := range shape {
						shape[n] = bridgeShape(r.Keys[group[n/4]].Key)
					}
					gains := radiation.FitSpatial(shape, strike, len(b.Gains), 3, .00002, 92)
					for j, i := range group {
						bank.Gains = gains[4*j]
						bankFor[i] = bank
					}
				} else {
					bank.Gains = radiation.FitGenerated(4*size, strike, b.Gains, 3, .00002, 92)
					for _, i := range group {
						bankFor[i] = bank
					}
				}
			}
			t.Log("finished", layout, held)
		}
		if !bridgeGroups(r.Keys) {
			t.Fatal("mismatched filter")
		}
		scoreBoard(t, &out, layout, r, bankFor, d, train)
		if layout == "spatial" {
			for _, control := range []string{"inherited", "fixed"} {
				m := r.copyState()
				if control == "fixed" {
					for i, k := range m.Keys {
						m.Keys[i] = bridgeLayout(k)
					}
				}
				start := slices.Clone(m.Keys)
				for step, budget := range []int{48, 96} {
					m.searchBanks(train, "locked", 102+step, budget, 2, bankFor, 1)
					for i, k := range m.Keys {
						if k.Count != start[i].Count || k.Hz != start[i].Hz || k.B != start[i].B || !multiBounds(k, start[i]) {
							t.Fatal("spatial layout drift")
						}
					}
					scoreBoard(t, &out, fmt.Sprintf("spatial-%s-%d", control, []int{48, 144}[step]), m, bankFor, d, train)
				}
			}
		}
		kit.Check(os.WriteFile(filepath.Join(dir, "shared.csv"), []byte(out.String()), 0600))
	}
}

func scoreBoard(t *testing.T, out *strings.Builder, layout string, r bridgeRound, bankFor []bridgeBody, d actionInput, train [][]trainingPair) {
	cost := make([]float64, len(r.Keys))
	for i, k := range r.Keys {
		cost[i] = bridgeCost(bankFor[i], k, train[i])
	}
	rows := r.measureWith(d, func(i int) bridgeBody { return bankFor[i] })
	s := summarize(rows)
	t.Log(layout, kit.Mean(cost), s)
	if !kit.Finite(cost) || s.MaxExcess > 1e-10 {
		t.Fatal("invalid calibration")
	}
	for i, x := range rows {
		fmt.Fprintf(out, "%s,%d,%d,%s,%.12g,%.12g,%.12g,%.12g,%.12g,%.12g,%.12g\n", layout, x.Key, x.Held, x.Solver, cost[i/2], x.Score, x.Attack, x.Sustain, x.Cents, x.Decay, x.Excess)
	}
}

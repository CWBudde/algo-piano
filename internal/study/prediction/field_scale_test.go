package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestSteinwayScale(t *testing.T) {
	var count [4]int
	for key := 21; key <= 108; key++ {
		for old := 1; old <= 3; old++ {
			k := calibration{Key: key, Count: old, GapRight: 1e-4, Skew: .04}
			if old > 1 {
				k.Cents = 1
			}
			a := fieldScale(k, "factory")
			if a != fieldScale(a, "factory") || a.Count != old && (a.Skew != 0 || a.GapRight != 0) {
				t.Fatal(a)
			}
			if old == 1 {
				count[a.Count]++
			}
		}
	}
	if count != [4]int{0, 8, 12, 68} {
		t.Fatal(count)
	}
}

// The service manual describes the factory scale. The exact recording
// instrument and any subsequent rebuilding are unknown.
func fieldScale(k calibration, layout string) calibration {
	switch layout {
	case "inherited":
		return k
	case "generic":
		return bridgeLayout(k)
	case "factory":
		switch {
		case k.Key <= 28:
			return withWireCount(k, 1)
		case k.Key <= 40:
			return withWireCount(k, 2)
		default:
			return withWireCount(k, 3)
		}

	default:
		panic("unknown scale")
	}
}

// Keep a separate radiation response per sampled position. This also
// represents controls with the same response duplicated across a panel.
type fieldState struct {
	bridgeRound
	Nodes [][]float64 `json:",omitempty"`
}

func fieldStart(base bridgeRound, layout string) fieldState {
	r := fieldState{bridgeRound: base.copyState()}
	r.Bodies = make([]bridgeBody, len(r.Keys))
	for i, k := range r.Keys {
		r.Keys[i] = fieldScale(k, layout)
		r.Bodies[i] = base.Bodies[i/6]
	}
	return r
}

func (r fieldState) fork() fieldState {
	return fieldState{r.copyState(), r.Nodes}
}

func (r fieldState) costs(train [][]trainingPair) []float64 {
	v := make([]float64, len(train))
	kit.Parallel(len(train), runtime.GOMAXPROCS(0), func(i int) {
		v[i] = bridgeCost(r.Bodies[i], r.Keys[i], train[i])
	})
	return v
}

type fieldFile struct {
	State  fieldState
	Digest string
}

func fieldRun(t *testing.T, dir, name string, parent fieldState, d actionInput, base bridgeRound, run func(*fieldState)) fieldState {
	t.Helper()
	train := d.Data.training()
	checkIdentificationSplit(parent.Keys, train)
	hash := campaignHash(parent)
	file := filepath.Join(dir, "field-"+name+".json")
	data, err := os.ReadFile(file)
	r := parent.fork()
	if err == nil {
		var f fieldFile
		kit.Check(json.Unmarshal(data, &f))
		r = f.State
		if r.Parent != hash || r.Input != base.Input || r.Protocol != "field-1" || r.Family != name || f.Digest != campaignHash(r) {
			t.Fatal("mismatched field checkpoint", name)
		}
		if os.Getenv("FIELD_REPLAY") == "1" {
			actionCompare(t, r.Rows, r.measureWith(d, func(i int) bridgeBody { return r.Bodies[i] }))
			if !slices.Equal(r.Training, r.costs(train)) {
				t.Fatal("training drift", name)
			}
		}
	} else {
		if !os.IsNotExist(err) || os.Getenv("FIELD_REPLAY") == "1" {
			t.Fatal(err)
		}
		start := time.Now()
		run(&r)
		r.Parent, r.Input, r.Protocol, r.Family = hash, base.Input, "field-1", name
		r.Training = r.costs(train)
		r.TrainingRenders += 4 * len(r.Keys)
		r.Rows = r.measureWith(d, func(i int) bridgeBody { return r.Bodies[i] })
		r.ImprovedKeys, r.GuardFailures = decision(base.Rows, r.Rows)
		r.Summary = summarize(r.Rows)
		r.Seconds = time.Since(start).Seconds()
	}
	wins, reasons := decision(base.Rows, r.Rows)
	if len(r.Keys) != 72 || len(r.Bodies) != 72 || len(r.Training) != 72 || r.Summary != summarize(r.Rows) || r.Summary.MaxExcess > 1e-10 || !kit.Finite(r.Training) || wins != r.ImprovedKeys || !slices.Equal(reasons, r.GuardFailures) {
		t.Fatal("invalid field result", name)
	}
	for i, k := range r.Keys {
		x := parent.Keys[i]
		b := r.Bodies[i]
		if k.Count != x.Count || k.Hz != x.Hz || k.B != x.B || !multiBounds(k, x) || k.Top != x.Top || k.Exponent != x.Exponent || len(b.Poles) != len(b.Gains) || !kit.Finite(b.Gains) || kit.Peak(b.Gains) > 3+1e-12 || math.Abs(k.Skew) > .32*k.Cents {
			t.Fatal("field drift", name, i)
		}
	}
	if err != nil {
		kit.Check(os.WriteFile(file+".tmp", kit.Must(json.Marshal(fieldFile{r, campaignHash(r)})), 0600))
		kit.Check(os.Rename(file+".tmp", file))
	}
	m := r.Summary
	t.Logf("%s train %.6f held %.7f attack %.5f sustain %.5f pitch %.3f decay %.3f wins %d guards %v %.1fs", name, kit.Mean(r.Training), m.Score, m.Attack, m.Sustain, m.Cents, m.Decay, wins, reasons, r.Seconds)
	return r
}

func fieldInput(t *testing.T) (string, actionInput, bridgeRound) {
	t.Helper()
	dir := os.Getenv("FIELD_RUN")
	if dir == "" {
		t.Skip("offline Steinway field study")
	}
	d := readAction(dir)
	b := readBridge(dir, 43)
	if b.Input != campaignHash(d) || math.Abs(b.Summary.Score-.4019561364533178) > 1e-12 {
		t.Fatal("wrong field seed")
	}
	return dir, d, b
}

func TestFieldScale(t *testing.T) {
	dir, d, b := fieldInput(t)
	train := d.Data.training()
	for _, layout := range []string{"factory", "generic", "inherited"} {
		r := fieldStart(b, layout)
		for step, budget := range []int{0, 48, 96} {
			name := fmt.Sprintf("%s-%03d", layout, []int{0, 48, 144}[step])
			r = fieldRun(t, dir, name, r, d, b, func(r *fieldState) {
				if budget > 0 {
					r.searchBanks(train, "locked", 101+step, budget, 2, r.Bodies, 1)
				}
			})
			if step == 0 && layout == "inherited" {
				actionCompare(t, b.Rows, r.Rows)
			}
		}
	}
}

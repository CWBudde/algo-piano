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

type spatialTrial struct {
	name             string
	length           float64
	shift, bandwidth float64
}

var spatialTrials = []spatialTrial{
	{name: "uniform"}, {name: "two"},
	{name: "arc120", length: 120}, {name: "arc300", length: 300}, {name: "arc700", length: 700},
	{name: "fixed300", length: 300}, {name: "line300", length: 300},
}

func spatialBands() []spatialTrial {
	var trials []spatialTrial
	for width := range 3 {
		for i, name := range []string{"down", "center", "up"} {
			if width == 0 && i == 1 {
				continue
			} // already in the uniform test
			trials = append(trials, spatialTrial{name: fmt.Sprintf("uniform-%s%d", name, width), shift: float64(i-1) / 3, bandwidth: float64(width)})
		}
		trials = append(trials, spatialTrial{name: fmt.Sprintf("arc-width%d", width), bandwidth: float64(width)})
	}
	return trials
}

// Shift the entire bank by a fraction of its log spacing. The power
// bandwidth of an isolated damped pole is approximately ln(1000)/(π T60).
// Shorten the tails of modes narrower than a multiple of the local gap.
func (s spatialTrial) poles(bank []bridgePole) []bridgePole {
	result := slices.Clone(bank)
	step := math.Log(8200./75) / float64(len(bank))
	for j, p := range result {
		p.Hz *= math.Exp(step * s.shift)
		if s.bandwidth > 0 {
			width := s.bandwidth * p.Hz * step
			p.T60 = min(p.T60, math.Log(1000)/(math.Pi*width))
		}
		result[j] = p
	}
	return result
}

func TestSpatialBand(t *testing.T) {
	bank := bridgeBank(80, .4, .4, false)
	before := slices.Clone(bank)
	for _, s := range spatialBands() {
		p := s.poles(bank)
		for j, q := range p {
			if q.Hz <= 75 || q.Hz >= 8200 || q.T60 <= 0 || q.T60 > bank[j].T60 || q.Action {
				t.Fatal(s, q)
			}
			if j > 0 {
				d := math.Log(q.Hz / p[j-1].Hz)
				if math.Abs(math.Log(q.Hz/bank[j].Hz)-s.shift*d) > 1e-12 || math.Log(1000)/(math.Pi*q.T60*q.Hz*d)+1e-10 < s.bandwidth {
					t.Fatal(s, q)
				}
			}
		}
		if s.name == "arc-width0" && !slices.Equal(p, bank) {
			t.Fatal("unmodified control changed")
		}
	}
	if !slices.Equal(before, bank) {
		t.Fatal("modified parent")
	}
}

func (s spatialTrial) grid() ([]float64, int) {
	switch strings.Split(s.name, "-")[0] {
	case "uniform":
		return []float64{0}, 0
	case "two":
		return []float64{0, 0}, 1
	}
	x := make([]float64, 12)
	if s.name == "line300" {
		for i := range x {
			x[i] = 14 * 76 * float64(i) / 11
		}
		return x, 0
	}
	for j := range 4 {
		x[j] = fieldArc(25, 40) * float64(j) / 3
	}
	for j := range 8 {
		x[j+4] = fieldArc(41, 101) * float64(j) / 7
	}
	return x, 4
}

func (s spatialTrial) weights(key int) []float64 {
	switch strings.Split(s.name, "-")[0] {
	case "uniform":
		return []float64{1}
	case "two":
		if key <= 40 {
			return []float64{1, 0}
		}
		return []float64{0, 1}
	case "line300":
		return fieldShape(key, "line", 12)
	default:
		return fieldShape(key, "arc", 12)
	}
}

func TestSpatialLayout(t *testing.T) {
	for _, s := range slices.Concat(spatialTrials, spatialBands()) {
		x, split := s.grid()
		for k := 25; k <= 101; k++ {
			w := s.weights(k)
			if len(w) != len(x) || kit.Sum(w) != 1 {
				t.Fatal(s, k, w)
			}
			for j, a := range w {
				if a < 0 || a > 0 && split > 0 && (k <= 40) != (j < split) {
					t.Fatal(s, k, w)
				}
			}
		}
	}
}

// Omit every third development key only in the spatial optimizer. In
// both arms clear all inherited gains before fitting, and keep mechanics
// and the common broadband filter identical to TestFieldTransfer.
func (s spatialTrial) predict(t *testing.T, d actionInput, base bridgeRound, parent fieldState, omit bool) []observation {
	t.Helper()
	train := d.Data.training()
	checkIdentificationSplit(parent.Keys, train)
	r := parent.fork()
	grid, split := s.grid()
	for _, v := range grandGrid {
		common, bank := bridgeCommon(base, v)
		poles := s.poles(bank.Poles)
		hz := make([]float64, len(poles))
		for j, p := range poles {
			hz[j] = p.Hz
			if s.name == "fixed300" {
				hz[j] = 400
			}
		}
		for i, k := range r.Keys {
			if k.Held != v {
				continue
			}
			k.Weights, k.Low, k.High, k.Decay = common.Weights, common.Low, common.High, common.Decay
			r.Keys[i] = k
			b := &r.Bodies[i]
			if !slices.Equal(b.Poles, bank.Poles) || !b.Reaction || b.Impact != nil {
				t.Fatal("mixed radiation")
			}
			b.Poles = poles
			b.Gains = nil
		}
		skips := []int{-1}
		if omit {
			skips = []int{0, 1, 2}
		}
		for _, skip := range skips {
			var idx, score []int
			var shapes [][]float64
			for i, k := range r.Keys {
				if k.Held != v {
					continue
				}
				held := fieldOmit(k.Key) == skip
				if held || !omit {
					score = append(score, i)
				}
				if held {
					continue
				}
				idx = append(idx, i)
				w := s.weights(k.Key)
				for range 4 {
					shapes = append(shapes, w)
				}
			}
			if omit && (len(score) != 8 || len(idx) != 16) || !omit && (len(score) != 24 || len(idx) != 24) {
				t.Fatal("incomplete field")
			}
			strike := func(j int) radiation.Strike {
				i := idx[j/4]
				x := train[i][j/2%2]
				k := r.Keys[i]
				if fieldOmit(k.Key) == skip || x.velocity == v {
					panic("omitted strike")
				}
				raw := r.Bodies[i].strike(k, x.velocity, j%2 == 1)
				raw.Mono, raw.Power = x.ref.mono, x.ref.power
				return raw
			}
			var g []float64
			if s.length == 0 {
				g = radiation.FitField(shapes, strike, make([]float64, len(grid)*len(hz)), 3, .00002, 92)
			} else {
				g = radiation.FitFlexural(shapes, strike, grid, split, hz, s.length, 3, .00002, 92)
			}
			for _, i := range score {
				if r.Bodies[i].Gains != nil {
					t.Fatal("repeated prediction")
				}
				r.Bodies[i].Gains = radiation.FieldMix(s.weights(r.Keys[i].Key), g)
			}
		}
	}
	for _, b := range r.Bodies {
		if len(b.Gains) != len(b.Poles) || !kit.Finite(b.Gains) || kit.Peak(b.Gains) > 3+1e-12 {
			t.Fatal("invalid gains")
		}
	}
	return r.measureWith(d, func(i int) bridgeBody { return r.Bodies[i] })
}

func TestSpatialTransfer(t *testing.T)  { runSpatial(t, spatialTrials) }
func TestSpatialBandwidth(t *testing.T) { runSpatial(t, spatialBands()) }

func runSpatial(t *testing.T, trials []spatialTrial) {
	dir, d, base := fieldInput(t)
	parent := loadField(dir, "factory-144")
	for _, s := range trials {
		t.Run(s.name, func(t *testing.T) {
			full := s.predict(t, d, base, parent, false)
			omitted := s.predict(t, d, base, parent, true)
			var out strings.Builder
			fmt.Fprintln(&out, "Shape,Key,Held,Solver,Fold,Full,Omitted")
			for i, a := range full {
				b := omitted[i]
				if a.Key != b.Key || a.Held != b.Held || a.Solver != b.Solver || !(a.Excess <= 1e-10 && a.Excess == b.Excess && a.Score > 0 && b.Score > 0) || !kit.Finite([]float64{a.Score, b.Score}) {
					t.Fatal("mismatched prediction")
				}
				fmt.Fprintf(&out, "%s,%d,%d,%s,%d,%.17g,%.17g\n", s.name, a.Key, a.Held, a.Solver, fieldOmit(a.Key), a.Score, b.Score)
			}
			path := filepath.Join(dir, "spatial-"+s.name+".csv")
			kit.Check(os.WriteFile(path+".tmp", []byte(out.String()), 0600))
			kit.Check(os.Rename(path+".tmp", path))
			t.Log(s.name, summarize(full), summarize(omitted))
		})
	}
}

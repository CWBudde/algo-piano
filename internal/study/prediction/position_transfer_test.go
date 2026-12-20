package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/radiation"
)

// On a rectangular simply supported plate the ratio of (1,2) to
// twice (1,1) displacement is cos(pi*y), with y a fraction of length.
// The common coefficient and this contrast are represented as two
// endpoint values, so every local gain stays within their bounds.
type positionTrial struct {
	name  string
	axis  string
	span  float64
	shift int
}

func (p positionTrial) weights(key int) []float64 {
	x, y := landing(key)
	var d float64
	switch p.axis {
	case "length":
		d = math.Cos(math.Pi * y)
	case "width":
		d = math.Cos(math.Pi * x)
	case "pitch":
		d = float64(key-63) / 38
	case "one", "plate", "signed", "power":
		return []float64{1}
	default:
		panic("unknown spatial law")
	}
	a := .5 + .5*p.span*d
	return []float64{a, 1 - a}
}

func positionTrials() []positionTrial {
	return []positionTrial{
		{"length", "length", 1, 0},
		{"width", "width", 1, 0},
		{"pitch", "pitch", 1, 0},
		{"plate", "plate", 0, 0},
		{"signed", "signed", 0, 0},
		{"weak", "length", .25, 0},
		{"down", "width", 1, -1},
		{"up", "width", 1, 1},
		{"power", "power", 0, 0},
		{"control", "one", 0, 0},
	}
}

func TestPositionLaw(t *testing.T) {
	for _, p := range positionTrials() {
		for k := 25; k <= 101; k++ {
			w := p.weights(k)
			if math.Abs(kit.Sum(w)-1) > 1e-14 {
				t.Fatal(k, w)
			}
			for _, a := range w {
				if !(a >= 0 && a <= 1) {
					t.Fatal(k, w)
				}
			}
			if p.axis == "length" {
				_, y := landing(k)
				if math.Abs(w[0]-w[1]-p.span*math.Sin(2*math.Pi*y)/(2*math.Sin(math.Pi*y))) > 1e-14 {
					t.Fatal("incorrect plate contrast", k)
				}
			}
		}
	}
}

// For the matched plate-bank comparison, replace the log grid by
// the frequencies and decay rates of the support model. The force
// coefficient for excitation on a single mode is its displacement
// at the excitation point. Its sign matters in the acoustic mixture.
func (p positionTrial) bank(parent []bridgePole) ([]bridgePole, map[int][]float64) {
	if p.axis != "plate" && p.axis != "signed" {
		poles := (spatialTrial{bandwidth: 2, shift: float64(p.shift) / 3}).poles(parent)
		if p.axis == "power" {
			return poles, positionPower(poles)
		}
		return poles, nil
	}
	b := mobilityPlates[0].board()
	poles := make([]bridgePole, len(b.Modes))
	for j, m := range b.Modes {
		poles[j] = bridgePole{Hz: m.Hz, T60: math.Log(1000) / m.Loss}
	}
	if p.axis == "plate" {
		return poles, nil
	}
	for _, factors := range b.Shapes {
		for j := range factors {
			factors[j] *= .5
		}
	}
	return poles, b.Shapes
}

// The time-averaged power input from sinusoidal forcing is
// proportional to Re Y. Use the square root of band-mean Re Y as a
// proxy for pressure, relative to the strongest bridge position. This
// is an incoherent energy hypothesis. It cannot determine phase.
func positionPower(poles []bridgePole) map[int][]float64 {
	b := mobilityPlates[0].board()
	factors := map[int][]float64{}
	for k := 25; k <= 101; k++ {
		factors[k] = make([]float64, len(poles))
	}
	step := math.Log(8200./75) / float64(len(poles))
	for j, p := range poles {
		var peak float64
		for k := 25; k <= 101; k++ {
			var sum float64
			for q := -8; q <= 8; q++ {
				sum += real(b.response(k, k, p.Hz*math.Exp(step*float64(q)/8)))
			}
			factors[k][j] = sum
			peak = max(peak, sum)
		}
		for k := 25; k <= 101; k++ {
			factors[k][j] = math.Sqrt(factors[k][j] / peak)
		}
	}
	return factors
}

// As in TestSpatialTransfer, rotate each omitted dynamic and every
// third position. Reset all additional radiation gains before any fit.
// Each call trains only on the two permitted dynamics at included keys.
func (p positionTrial) predict(t *testing.T, d actionInput, base bridgeRound, parent fieldState, omit bool) []observation {
	train := d.Data.training()
	checkIdentificationSplit(parent.Keys, train)
	r := parent.fork()
	for _, v := range grandGrid {
		common, bank := bridgeCommon(base, v)
		poles, factors := p.bank(bank.Poles)
		for i, k := range r.Keys {
			if k.Held != v {
				continue
			}
			k.Weights, k.Low, k.High, k.Decay = common.Weights, common.Low, common.High, common.Decay
			r.Keys[i] = k
			if !r.Bodies[i].Reaction || r.Bodies[i].Impact != nil {
				t.Fatal("wrong field parent")
			}
			r.Bodies[i].Poles = poles
			r.Bodies[i].Gains = nil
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
				if fieldOmit(k.Key) == skip || !omit {
					score = append(score, i)
				}
				if fieldOmit(k.Key) == skip {
					continue
				}
				idx = append(idx, i)
				w := p.weights(k.Key)
				for range 4 {
					shapes = append(shapes, w)
				}
			}
			if omit && (len(idx) != 16 || len(score) != 8) || !omit && (len(idx) != 24 || len(score) != 24) {
				t.Fatal("wrong position counts")
			}
			strike := func(j int) radiation.Strike {
				i := idx[j/4]
				x := train[i][j/2%2]
				k := r.Keys[i]
				if fieldOmit(k.Key) == skip || x.velocity == v {
					panic("withheld strike")
				}
				raw := r.Bodies[i].strike(k, x.velocity, j%2 == 1)
				for q, a := range factors[k.Key] {
					for i := range raw.Modes[q] {
						raw.Modes[q][i] *= a
					}
				}
				raw.Mono, raw.Power = x.ref.mono, x.ref.power
				return raw
			}
			g := radiation.FitField(shapes, strike, make([]float64, len(shapes[0])*len(poles)), 3, .00002, 92)
			for _, i := range score {
				if r.Bodies[i].Gains != nil {
					t.Fatal("duplicate score")
				}
				local := radiation.FieldMix(p.weights(r.Keys[i].Key), g)
				for q, a := range factors[r.Keys[i].Key] {
					local[q] *= a
				}
				r.Bodies[i].Gains = local
			}
		}
	}
	for _, b := range r.Bodies {
		if len(b.Gains) != len(b.Poles) || !kit.Finite(b.Gains) || kit.Peak(b.Gains) > 3+1e-12 {
			t.Fatal("missing or invalid gain")
		}
	}
	return r.measureWith(d, func(i int) bridgeBody { return r.Bodies[i] })
}

func TestPositionTransfer(t *testing.T) {
	dir, d, base := fieldInput(t)
	parent := loadField(dir, "factory-144")
	for _, p := range positionTrials() {
		t.Run(p.name, func(t *testing.T) {
			full := p.predict(t, d, base, parent, false)
			omitted := p.predict(t, d, base, parent, true)
			var out strings.Builder
			fmt.Fprintln(&out, "Shape,Key,Held,Solver,Fold,Full,Omitted")
			for i, a := range full {
				b := omitted[i]
				if a.Key != b.Key || a.Held != b.Held || a.Solver != b.Solver || !(a.Excess <= 1e-10 && a.Excess == b.Excess && a.Score > 0 && b.Score > 0) || !kit.Finite([]float64{a.Score, b.Score}) {
					t.Fatal("bad score")
				}
				fmt.Fprintf(&out, "%s,%d,%d,%s,%d,%.17g,%.17g\n", p.name, a.Key, a.Held, a.Solver, fieldOmit(a.Key), a.Score, b.Score)
			}
			path := filepath.Join(dir, "position-"+p.name+".csv")
			kit.Check(os.WriteFile(path+".tmp", []byte(out.String()), 0600))
			kit.Check(os.Rename(path+".tmp", path))
			t.Log(p.name, summarize(full).Score, summarize(omitted).Score)
		})
	}
}

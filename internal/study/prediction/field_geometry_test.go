package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/radiation"
)

func TestFieldGeometry(t *testing.T) {
	for _, mode := range []string{"line", "split", "arc"} {
		for _, nodes := range []int{4, 8, 12} {
			prev := -1.
			for key := 25; key <= 101; key++ {
				w := fieldShape(key, mode, nodes)
				var sum, pos float64
				for j, a := range w {
					if a < 0 || a > 1 || mode != "line" && a > 0 && (key <= 40) != (j < nodes/4+1) {
						t.Fatal(mode, nodes, key, w)
					}
					sum += a
					pos += float64(j) * a
				}
				if math.Abs(sum-1) > 1e-12 || pos <= prev {
					t.Fatal(mode, nodes, key, w)
				}
				if mode == "line" && nodes == 4 {
					x := bridgeShape(key)
					if !slices.Equal(w, x[:]) {
						t.Fatal(key, w, x)
					}
				}
				prev = pos
			}
		}
	}
}

// Approximate the length gradient from the original B scale chart.
// See docs/experiments/steinway-scale.md for provenance and uncertainty.
func fieldArc(first, key int) float64 {
	p := [][2]int{{21, 125}, {25, 139}, {29, 157}, {33, 177}, {37, 199}, {40, 216}, {41, 131}, {45, 156}, {47, 169}, {50, 200}, {54, 239}, {60, 287}, {66, 323}, {72, 349}, {81, 371}, {93, 390}, {101, 398}, {108, 403}}
	var length float64
	for i, b := range p[1:] {
		a := p[i]
		n := min(key, b[0]) - max(first, a[0])
		if n > 0 {
			slope := float64(b[1]-a[1]) / float64(b[0]-a[0])
			length += float64(n) * math.Hypot(14, 5.24*slope)
		}
	}
	return length
}

func fieldShape(key int, mode string, nodes int) []float64 {
	if key < 25 || key > 101 || nodes < 4 {
		panic("outside field")
	}
	start, n, lo, hi := 0, nodes, 25, 101
	switch mode {
	case "line":
	case "split", "arc":
		bass := nodes/4 + 1
		if key <= 40 {
			n, hi = bass, 40
		} else {
			start, n, lo = bass, nodes-bass, 41
		}
	default:
		panic("unknown geometry")
	}
	pos := float64(n-1) * float64(key-lo) / float64(hi-lo)
	if mode == "arc" {
		pos = float64(n-1) * (fieldArc(lo, key) / fieldArc(lo, hi))
	}
	j := min(n-2, int(pos))
	w := make([]float64, nodes)
	w[start+j], w[start+j+1] = 1-(pos-float64(j)), pos-float64(j)
	return w
}

func loadField(dir, name string) fieldState {
	base := readBridge(dir, 43)
	var f fieldFile
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(dir, "field-"+name+".json"))), &f))
	if f.Digest != campaignHash(f.State) || f.State.Family != name || f.State.Input != base.Input || f.State.Protocol != "field-1" || len(f.State.Keys) != len(base.Keys) {
		panic("bad parent")
	}
	for i, k := range f.State.Keys {
		c := base.Keys[i]
		if k.Key != c.Key || k.Held != c.Held || k.Count != fieldScale(c, "factory").Count || k.Hz != c.Hz || k.B != c.B {
			panic("invalid field seed")
		}
	}
	return f.State
}

// Use one mean broadband response per velocity fold. No acoustic
// property is chosen independently per velocity at rendering time.
func (r *fieldState) fitField(base bridgeRound, train [][]trainingPair, mode string, nodes, steps int, penalty float64, fresh bool) {
	r.fitSmooth(base, train, mode, nodes, steps, penalty, fresh, 0)
}
func (r *fieldState) fitSmooth(base bridgeRound, train [][]trainingPair, mode string, nodes, steps int, penalty float64, fresh bool, smooth float64) {
	checkIdentificationSplit(r.Keys, train)
	if fresh {
		r.Nodes = make([][]float64, len(grandGrid))
	} else {
		r.Nodes = slices.Clone(r.Nodes)
	}
	for l, held := range grandGrid {
		c, _ := bridgeCommon(base, held)
		var idx []int
		var shapes [][]float64
		for i, k := range r.Keys {
			if k.Held != held {
				continue
			}
			k.Weights, k.Low, k.High, k.Decay = c.Weights, c.Low, c.High, c.Decay
			r.Keys[i] = k
			idx = append(idx, i)
			w := fieldShape(k.Key, mode, nodes)
			for range 4 {
				shapes = append(shapes, w)
			}
		}
		if len(idx) != 24 {
			panic("wrong fold")
		}
		first := r.Bodies[idx[0]]
		for _, i := range idx {
			if !slices.Equal(r.Bodies[i].Poles, first.Poles) || !r.Bodies[i].Reaction {
				panic("mixed field")
			}
		}
		strike := func(j int) radiation.Strike {
			i := idx[j/4]
			x := train[i][j/2%2]
			s := r.Bodies[i].strike(r.Keys[i], x.velocity, j%2 == 1)
			s.Mono, s.Power = x.ref.mono, x.ref.power
			return s
		}
		if fresh {
			r.Nodes[l] = make([]float64, nodes*len(first.Poles))
		}
		if len(r.Nodes[l]) != nodes*len(first.Poles) {
			panic("missing field nodes")
		}
		r.Nodes[l] = radiation.FitSmooth(shapes, strike, r.Nodes[l], 3, penalty, steps, nodes/4+1, smooth)
		for j, i := range idx {
			r.Bodies[i].Gains = radiation.FieldMix(shapes[j*4], r.Nodes[l])
		}
		r.TrainingRenders += len(shapes)
	}
}

func TestFieldCompare(t *testing.T) {
	dir, d, b := fieldInput(t)
	parent := loadField(dir, "factory-144")
	train := d.Data.training()
	for _, nodes := range []int{4, 8, 12} {
		for _, mode := range []string{"line", "split", "arc"} {
			name := fmt.Sprintf("%s-%02d", mode, nodes)
			fieldRun(t, dir, name, parent, d, b, func(r *fieldState) {
				r.fitField(b, train, mode, nodes, 92, .00002, true)
			})
		}
	}
}

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/radiation"
)

func fieldOmit(key int) int {
	keys := slices.Concat(campaignPanels...)
	slices.Sort(keys)
	j, ok := slices.BinarySearch(keys, key)
	if !ok {
		panic("outside development grid")
	}
	return j % 3
}

func TestFieldOmit(t *testing.T) {
	for skip := range 3 {
		var n, bass int
		for _, key := range slices.Concat(campaignPanels...) {
			if fieldOmit(key) == skip {
				n++
				if key <= 40 {
					bass++
				}
			}
		}
		if n != 8 || bass != 2 {
			t.Fatal(skip, n, bass)
		}
	}
}

// Leave every third development key out of the radiation optimizer.
// Keep the original reference mechanics and common broadband response,
// which have already seen training strikes from all keys in this fold.
// This is a sensitivity test, not a held-key validation of the piano.
func TestFieldTransfer(t *testing.T) {
	for _, nodes := range []int{12, 8, 4} {
		transferGeometry(t, "arc", nodes, 0)
	}
	transferGeometry(t, "line", 12, 0)
}

func TestFieldSmooth(t *testing.T) {
	for _, penalty := range []float64{.0002, .002} {
		transferGeometry(t, "arc", 12, penalty)
	}
}

func transferGeometry(t *testing.T, mode string, nodes int, penalty float64) {
	dir, d, b := fieldInput(t)
	parent := loadField(dir, "factory-144")
	train := d.Data.training()
	checkIdentificationSplit(parent.Keys, train)
	label := fmt.Sprintf("%s-%02d", mode, nodes)
	original := loadField(dir, label)
	if penalty > 0 {
		label = fmt.Sprintf("smooth-%04d", int(penalty*1e6))
		original = fieldRun(t, dir, label, parent, d, b, func(r *fieldState) {
			r.fitSmooth(b, train, mode, nodes, 92, .00002, true, penalty)
		})
	}
	r := original.fork()
	for i := range r.Bodies {
		r.Bodies[i].Gains = nil
	}
	for _, v := range grandGrid {
		for skip := range 3 {
			var idx, omitted []int
			var shapes [][]float64
			for i, k := range r.Keys {
				if k.Held != v {
					continue
				}
				if k.Hz != parent.Keys[i].Hz || k.Count != parent.Keys[i].Count {
					t.Fatal("mismatched source")
				}
				if fieldOmit(k.Key) == skip {
					omitted = append(omitted, i)
					continue
				}
				idx = append(idx, i)
				w := fieldShape(k.Key, mode, nodes)
				for range 4 {
					shapes = append(shapes, w)
				}
			}
			if len(idx) != 16 || len(omitted) != 8 {
				t.Fatal("incomplete split")
			}
			strike := func(j int) radiation.Strike {
				i := idx[j/4]
				x := train[i][j/2%2]
				k := r.Keys[i]
				if fieldOmit(k.Key) == skip || x.velocity == v {
					panic("omitted strike")
				}
				s := r.Bodies[i].strike(k, x.velocity, j%2 == 1)
				s.Mono, s.Power = x.ref.mono, x.ref.power
				return s
			}
			g := radiation.FitSmooth(shapes, strike, make([]float64, nodes*len(r.Bodies[idx[0]].Poles)), 3, .00002, 92, nodes/4+1, penalty)
			for _, i := range omitted {
				if r.Bodies[i].Gains != nil {
					t.Fatal("double prediction")
				}
				r.Bodies[i].Gains = radiation.FieldMix(fieldShape(r.Keys[i].Key, mode, nodes), g)
			}
		}
	}
	for _, bank := range r.Bodies {
		if len(bank.Gains) != len(bank.Poles) {
			t.Fatal("missing prediction")
		}
	}
	rows := r.measureWith(d, func(i int) bridgeBody { return r.Bodies[i] })
	var out strings.Builder
	fmt.Fprintln(&out, "Shape,Key,Held,Solver,Fold,Full,Omitted")
	for i, x := range rows {
		fmt.Fprintf(&out, "%s,%d,%d,%s,%d,%.17g,%.17g\n", label, x.Key, x.Held, x.Solver, fieldOmit(x.Key), original.Rows[i].Score, x.Score)
	}
	t.Log(label, original.Summary.Score, summarize(rows))
	path := filepath.Join(dir, "transfer-"+label+".csv")
	kit.Check(os.WriteFile(path+".tmp", []byte(out.String()), 0600))
	kit.Check(os.Rename(path+".tmp", path))
}

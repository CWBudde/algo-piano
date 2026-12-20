package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/radiation"
)

// A field has twelve fixed supports on the two bridges. Project only
// the bridge-driven low band, never the hammer-driven action poles.
type combinedField struct {
	nodes   []float64
	factors map[int][]float64
}

func combinedProjection(poles []bridgePole) map[int][]float64 {
	var low []bridgePole
	var idx []int
	for j, p := range poles {
		if !p.Action && p.Hz < 200 {
			low = append(low, p)
			idx = append(idx, j)
		}
	}
	field := geometryField(48, geometryModes(false), low, 200, false)
	for k, row := range field {
		gains := make([]float64, len(poles))
		for j := range gains {
			gains[j] = 1
		}
		for j, q := range idx {
			gains[q] = row[j]
		}
		field[k] = gains
	}
	return field
}

func (f combinedField) gains(key int) []float64 {
	g := radiation.FieldMix(fieldShape(key, "arc", 12), f.nodes)
	if f.factors != nil && len(f.factors[key]) != len(g) {
		panic("projection size")
	}
	for j, w := range f.factors[key] {
		g[j] *= w
	}
	if !kit.Finite(g) || kit.Peak(g) > 3+1e-12 {
		panic("invalid field gain")
	}
	return g
}

func TestCombinedProjection(t *testing.T) {
	poles := append(bridgeBank(80, .4, .4, false), impactModes(true)...)
	factors := combinedProjection(poles)
	oracle := geometryField(48, geometryModes(false), poles[:80], 200, false)
	nodes := make([]float64, 12*len(poles))
	for j := range nodes {
		nodes[j] = math.Sin(float64(j))
	}
	for key := 25; key <= 101; key++ {
		a := (combinedField{nodes, nil}).gains(key)
		b := (combinedField{nodes, factors}).gains(key)
		for j, p := range poles {
			want := a[j]
			if !p.Action {
				want *= oracle[key][j]
			}
			if want != b[j] || !(factors[key][j] > 0 && factors[key][j] <= 1) {
				t.Fatal(key, j, p, b[j], want)
			}
		}
	}
}

func combinedSettings(dir string, r fieldState, guard bool) []feltSetting {
	x := make([]feltSetting, len(r.Keys))
	for i, k := range r.Keys {
		x[i].K = k
	}
	if guard {
		raw := kit.Must(os.ReadFile(filepath.Join(dir, "felt-guard.json")))
		if fmt.Sprintf("%x", sha256.Sum256(raw)) != "fa0301c978330cd3904f369b68159921378dbbe21add82178807bc3cecc811f5" {
			panic("wrong guard")
		}
		trials := loadTrials(dir, "guard")
		n := 0
		for i, k := range r.Keys {
			if k.Key < 73 {
				continue
			}
			y := trials[n].X
			check := y.K
			check.GapLeft, check.GapRight, check.RateLoss, check.Stiffness = k.GapLeft, k.GapRight, k.RateLoss, k.Stiffness
			if check != k {
				panic("guard changed a shared property")
			}
			x[i] = y
			n++
		}
		if n != len(trials) {
			panic("missing guard")
		}
	}
	return x
}

func combinedMotion(r fieldState, i int, x feltSetting, v int) bodyTrace {
	p, n := feltPanel(r, r.Keys[i], x)
	h, z, a := x.S.Impact(p.keys, n, oldSpeed(x.K, v), launchG, letOff, p.b.Modes, p.shape, 120, p.mass, false)
	if !(a.MaxResidual < 1e-10 && a.Work > 0 && a.FeltLoss >= 0 && a.FeltStored == 0 && slices.Min(h) >= 0) {
		panic("combined energy")
	}
	p.banks[n].Impact.apply(x.K, v, h, z)
	return bodyTrace{force: z, impact: h, audit: a}
}

type combinedFit struct {
	Name       string
	Held, Skip int
	Nodes      []float64
}

func (c combinedFit) path(dir string) string {
	return filepath.Join(dir, fmt.Sprintf("combined-%s-%d-%d.json", c.Name, c.Held, c.Skip))
}
func (c combinedFit) save(dir string) {
	path := c.path(dir)
	kit.Check(os.WriteFile(path+".tmp", kit.Must(json.Marshal(c)), 0600))
	kit.Check(os.Rename(path+".tmp", path))
}
func (c combinedFit) load(dir string) []float64 {
	var f combinedFit
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(c.path(dir))), &f))
	if f.Name != c.Name || f.Skip != c.Skip || f.Held != c.Held || len(f.Nodes) != 12*112 || !kit.Finite(f.Nodes) || kit.Peak(f.Nodes) > 3 {
		panic("bad checkpoint")
	}
	return f.Nodes
}

// The optimizer sees only the two allowed references for each included
// position. Omission reinitializes all node weights, including action.
func (c combinedFit) calibrate(r fieldState, train [][]trainingPair, x []feltSetting, field combinedField, steps int) combinedFit {
	return c.fitSubset(r, train, x, field, steps, -1)
}

// A nonnegative side fits the incremental acoustic change on just
// one of the two training dynamics for the cross-dynamic check.
func (c combinedFit) fitSubset(r fieldState, train [][]trainingPair, x []feltSetting, field combinedField, steps, side int) combinedFit {
	var idx []int
	var pairs []trainingPair
	var shapes [][]float64
	for i, k := range r.Keys {
		if k.Held != c.Held || fieldOmit(k.Key) == c.Skip {
			continue
		}
		if len(train[i]) != 2 || k.Key != x[i].K.Key || k.Held != x[i].K.Held {
			panic("wrong training split")
		}
		for m, q := range train[i] {
			if q.velocity == c.Held {
				panic("held recording")
			}
			if side >= 0 && side != m {
				continue
			}
			idx = append(idx, i)
			pairs = append(pairs, q)
			shapes = append(shapes, fieldShape(k.Key, "arc", 12))
		}
	}
	n := 2
	if side >= 0 {
		n = 1
	}
	if c.Skip < 0 && len(idx) != 24*n || c.Skip >= 0 && (len(idx) != 16*n || kit.Peak(field.nodes) != 0) {
		panic("field split")
	}
	strike := func(j int) radiation.Strike {
		i := idx[j]
		k := x[i].K
		q := pairs[j]
		tr := combinedMotion(r, i, x[i], q.velocity)
		s := radiation.Strike{Base: k.Radiate(tr.force), Mono: q.ref.mono, Power: q.ref.power}
		for _, pole := range r.Bodies[i].Poles {
			s.Modes = append(s.Modes, pole.response(k, tr.force, tr.impact))
		}
		for l, w := range field.factors[k.Key] {
			if w != 1 {
				for m := range s.Modes[l] {
					s.Modes[l][m] *= w
				}
			}
		}
		return s
	}
	c.Nodes = radiation.FitField(shapes, strike, field.nodes, 3, .00002, steps)
	return c
}

func TestCombinedFit(t *testing.T) {
	dir, r := launchState(t)
	_, d, _ := fieldInput(t)
	train := d.Data.training()
	checkIdentificationSplit(r.Keys, train)
	factors := combinedProjection(r.Bodies[0].Poles)
	for _, b := range r.Bodies {
		if !slices.Equal(b.Poles, r.Bodies[0].Poles) {
			t.Fatal("different grids")
		}
	}
	for _, name := range []string{"combined", "hammer", "geometry", "control"} {
		x := combinedSettings(dir, r, name == "combined" || name == "hammer")
		for _, skip := range []int{-1, 0, 1, 2} {
			if skip >= 0 && (name == "geometry" || name == "control") {
				continue
			}
			kit.Parallel(3, min(runtime.GOMAXPROCS(0), 3), func(l int) {
				c := combinedFit{Name: name, Held: grandGrid[l], Skip: skip}
				field := combinedField{nodes: r.Nodes[l]}
				if skip >= 0 {
					field.nodes = make([]float64, len(field.nodes))
				}
				if name == "combined" || name == "geometry" {
					field.factors = factors
				}
				c.calibrate(r, train, x, field, 192).save(dir)
				t.Log(name, skip, c.Held)
			})
		}
	}
}

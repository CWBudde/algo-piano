package main

import (
	"fmt"
	"math"
	"runtime"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const shrinkSteps = 16

type shrinkPath [shrinkSteps + 1]float64

// Compare the *change* against the best update on the same keys.
// Count the two directions of prediction on one key as a single unit.
func shrinkChoice(paths []shrinkPath) (best, selected int) {
	if len(paths) < 2 {
		panic("too few positions")
	}
	var mean shrinkPath
	for _, p := range paths {
		if !kit.Finite(p[:]) {
			panic("invalid transfer")
		}
		for j, v := range p {
			mean[j] += v / float64(len(paths))
		}
	}
	for j, v := range mean {
		if v < mean[best] {
			best = j
		}
	}
	for j := 0; j < best; j++ {
		d := mean[j] - mean[best]
		var variance float64
		for _, p := range paths {
			e := p[j] - p[best] - d
			variance += e * e
		}
		se := math.Sqrt(variance / float64(len(paths)*(len(paths)-1)))
		if d <= se {
			return best, j
		}
	}
	return best, best
}

func TestShrinkChoice(t *testing.T) {
	var p, q shrinkPath
	for i := range p {
		p[i] = float64(shrinkSteps - i)
		q[i] = p[i]
	}
	if a, b := shrinkChoice([]shrinkPath{p, q}); a != 16 || b != 16 {
		t.Fatal(a, b)
	}
	for i := range q {
		q[i] = .5 * float64(i)
	}
	if a, b := shrinkChoice([]shrinkPath{p, q}); a != 16 || b != 0 {
		t.Fatal(a, b)
	}
	if a, b := shrinkChoice([]shrinkPath{q, q}); a != 0 || b != 0 {
		t.Fatal(a, b)
	}
}

func shrinkGains(a, b []float64, step int) []float64 {
	if len(a) != len(b) || step < 0 || step > shrinkSteps {
		panic("invalid update")
	}
	w := make([]float64, len(a))
	for j := range a {
		w[j] = (float64(shrinkSteps-step)*a[j] + float64(step)*b[j]) / shrinkSteps
	}
	return w
}

// Search a single update fraction for the whole field. The initial
// field and mechanics already used both training levels. Only the
// transfer of this last acoustic change is tested by this split.
func (c combinedFit) transfer(r fieldState, x []feltSetting, train [][]trainingPair, initial combinedField, side int) []shrinkPath {
	fit := c.fitSubset(r, train, x, initial, 192, side)
	changed := combinedField{fit.Nodes, initial.factors}
	paths := make([]shrinkPath, len(x))
	kit.Parallel(len(x), runtime.GOMAXPROCS(0), func(i int) {
		k := x[i].K
		if k.Held != c.Held {
			return
		}
		q := train[i][1-side]
		if q.velocity == c.Held || q.velocity == train[i][side].velocity {
			panic("wrong transfer split")
		}
		tr := combinedMotion(r, i, x[i], q.velocity)
		bank := r.Bodies[i]
		bank.Gains = initial.gains(k.Key)
		y := bank.mix(k, tr.force, tr.impact)
		bank.Gains = changed.gains(k.Key)
		z := bank.mix(k, tr.force, tr.impact)
		for j := range paths[i] {
			// The gain map is linear. Interpolate unnormalized simulated
			// outputs only to evaluate the path, then normalize each strike.
			v := shrinkGains(y, z, j)
			paths[i][j] = (actionLoss{}).score(actionTake{trainingPair: q}, v)
		}
	})
	return paths
}

func TestMatchedAcoustics(t *testing.T) {
	dir, r := launchState(t)
	_, d, _ := fieldInput(t)
	train := d.Data.training()
	checkIdentificationSplit(r.Keys, train)
	for _, project := range []bool{true, false} {
		name, file, out, full := "hammer", "matched.json", "limited-plain", "plain-refit"
		var factors map[int][]float64
		if project {
			name, file, out, full = "combined", "contacts.json", "limited-projected", "joint"
			factors = combinedProjection(r.Bodies[0].Poles)
		}
		x, _ := loadContactSearch(dir, r, file)
		rows := make([]string, 3)
		kit.Parallel(3, 3, func(l int) {
			c := combinedFit{Name: name, Held: grandGrid[l], Skip: -1}
			field := combinedField{nodes: c.load(dir), factors: factors}
			a := c.transfer(r, x, train, field, 0)
			b := c.transfer(r, x, train, field, 1)
			var pairs []shrinkPath
			for i, k := range r.Keys {
				if k.Held != c.Held {
					continue
				}
				var p shrinkPath
				for j := range p {
					p[j] = .5 * (a[i][j] + b[i][j])
				}
				pairs = append(pairs, p)
			}
			if len(pairs) != 24 {
				panic("split size")
			}
			best, selected := shrinkChoice(pairs)
			c.Name = full
			if !project {
				c.calibrate(r, train, x, field, 192).save(dir)
			}
			w := c.load(dir)
			c.Name = out
			c.Nodes = shrinkGains(field.nodes, w, selected)
			c.save(dir)
			var buf strings.Builder
			for i, k := range r.Keys {
				if k.Held == c.Held {
					for j := range a[i] {
						fmt.Fprintf(&buf, "%s,%d,%d,%d,%d,%d,%g,%g,%d,%d\n", out, k.Key, k.Held, j, train[i][1].velocity, train[i][0].velocity, a[i][j], b[i][j], best, selected)
					}
				}
			}
			rows[l] = buf.String()
			t.Log(out, c.Held, best, selected)
		})
		feltWrite(dir, "validation-"+out, "Arm,Key,Held,Step,TargetA,TargetB,ErrorA,ErrorB,Best,Selected", rows)
	}
}

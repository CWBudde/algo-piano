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

type geometryPoint struct{ x, y float64 }

// Scale the lateral position of a concert grand bridge to the Model B.
// Infer the other coordinate from speaking length, ignoring string angles.
func geometryLanding(k int) geometryPoint {
	x, _ := landing(k)
	chart := [][2]int{{21, 125}, {25, 139}, {29, 157}, {33, 177}, {37, 199}, {40, 216}, {41, 131}, {45, 156}, {47, 169}, {50, 200}, {54, 239}, {60, 287}, {66, 323}, {72, 349}, {81, 371}, {93, 390}, {101, 398}, {108, 403}}
	for i, q := range chart[1:] {
		p := chart[i]
		if k >= p[0] && k <= q[0] {
			row := float64(p[1]) + float64((k-p[0])*(q[1]-p[1]))/float64(q[0]-p[0])
			return geometryPoint{1.36 * x, .06 + (412-row)*.00524}
		}
	}
	panic("outside chart")
}

func geometryMic(k int) geometryPoint {
	p := geometryLanding(k)
	front := .68 + .014*(float64(k)-64.5)
	return geometryPoint{.5 * (p.x + front), .5 * (p.y + .06)}
}

func (p geometryPoint) distance(q geometryPoint) float64 {
	return math.Hypot(p.x-q.x, p.y-q.y)
}

func (p geometryPoint) ranges() [2]float64 {
	const height = 8*.0254 + .045
	var d [2]float64
	for i, k := range []int{31, 75} {
		d[i] = math.Hypot(p.distance(geometryMic(k)), height)
	}
	return d
}

// Midpoint quadrature. Taper the width on the treble side towards the
// tail. The dimensions are proxies; the recorded board was not surveyed.
func geometrySurface(n int, emit func(geometryPoint)) {
	for j := range n {
		y := 1.65 * (float64(j) + .5) / float64(n)
		width := geometryWidth(y)
		for i := range n {
			x := 1.36 * (float64(i) + .5) / float64(n)
			if x < width {
				emit(geometryPoint{x, y})
			}
		}
	}
}

// Localized incoherent energy with exponential falloff, integrated
// over square-law receivers. Return pressure magnitudes up to a common
// scale, which cancels on normalizing the relative microphone weights.
func geometryPatch(p geometryPoint, n int, decay float64) [2]float64 {
	var power [2]float64
	geometrySurface(n, func(q geometryPoint) {
		w := math.Exp(-decay * p.distance(q))
		for i, r := range q.ranges() {
			power[i] += w / (r * r)
		}
	})
	return [2]float64{math.Sqrt(power[0]), math.Sqrt(power[1])}
}

type geometryTrial struct {
	name  string
	shift int
}

func geometryTrials() []geometryTrial {
	return []geometryTrial{{"point", 0}, {"patch", 0}, {"rayleigh", 0}, {"tuned", 0}, {"down", -1}, {"up", 1}, {"local", 0}, {"late", 0}, {"incoherent", 0}, {"low", 0}, {"lowdown", -1}, {"lowup", 1}}
}

func (g geometryTrial) weights(key int) []float64 {
	p := geometryLanding(key)
	var a [2]float64
	switch g.name {
	case "point":
		d := p.ranges()
		a = [2]float64{1 / d[0], 1 / d[1]}
	case "rayleigh", "tuned", "incoherent", "low", "lowdown", "lowup":
		return []float64{1}
	case "patch", "up", "down", "local", "late":
		a = geometryPatch(p, 48, 1.5)
	default:
		panic("unknown geometry")
	}
	first := a[0] / (a[0] + a[1])
	return []float64{first, 1 - first}
}

func (g geometryTrial) bank(parent []bridgePole) ([]bridgePole, map[int][]float64) {
	poles := (spatialTrial{bandwidth: 2, shift: float64(g.shift) / 3}).poles(parent)
	switch g.name {
	case "rayleigh", "tuned", "incoherent", "low", "lowdown", "lowup":
		limit := geometryTransition
		if strings.HasPrefix(g.name, "low") {
			limit = 200
		}
		return poles, geometryField(48, geometryModes(g.name == "tuned"), poles, limit, g.name == "incoherent")
	}
	return poles, nil
}

// For two nodes one unit apart the field smoother multiplies the
// left-right contrast by tanh(f/(1600*length²)). Choose half contrast
// at the nominal onset of localized behavior. Mean gain is unchanged.
func (p geometryTrial) fit(shapes [][]float64, strike func(int) radiation.Strike, poles []bridgePole) []float64 {
	if p.name == "local" || p.name == "late" {
		threshold := geometryTransition
		if p.name == "late" {
			threshold = 3000
		}
		hz := make([]float64, len(poles))
		for j, m := range poles {
			hz[j] = m.Hz
		}
		length := math.Sqrt(threshold / (800 * math.Log(3)))
		return radiation.FitFlexural(shapes, strike, []float64{0, 1}, 0, hz, length, 3, .00002, 92)
	}
	return radiation.FitField(shapes, strike, make([]float64, len(shapes[0])*len(poles)), 3, .00002, 92)
}

// As in TestSpatialTransfer, rotate each omitted dynamic and every
// third position. Reset all additional radiation gains before any fit.
// Each call trains only on the two permitted dynamics at included keys.
func (p geometryTrial) predict(t *testing.T, d actionInput, base bridgeRound, parent fieldState, omit bool) []observation {
	train := d.Data.training()
	checkIdentificationSplit(parent.Keys, train)
	r := parent.fork()
	var first, poles []bridgePole
	var factors map[int][]float64
	for _, v := range grandGrid {
		common, bank := bridgeCommon(base, v)
		if poles == nil {
			first = bank.Poles
			poles, factors = p.bank(bank.Poles)
		} else if !slices.Equal(bank.Poles, first) {
			t.Fatal("different grids")
		}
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
			g := p.fit(shapes, strike, poles)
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

func TestGeometryTransfer(t *testing.T) {
	dir, d, base := fieldInput(t)
	parent := loadField(dir, "factory-144")
	for _, p := range geometryTrials() {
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
			path := filepath.Join(dir, "geometry-"+p.name+".csv")
			kit.Check(os.WriteFile(path+".tmp", []byte(out.String()), 0600))
			kit.Check(os.Rename(path+".tmp", path))
			t.Log(p.name, summarize(full).Score, summarize(omitted).Score)
		})
	}
}

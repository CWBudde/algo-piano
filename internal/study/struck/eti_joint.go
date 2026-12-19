package struck

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Preserve all prior anchors. The common test set excludes the union
// of training ranks, including the additional soft and loud neighbors.
var jointDense = []int{1, 3, 5, 6, 7, 9, 11, 13, 16, 18, 21, 22, 24, 26, 28, 31, 33, 36, 38, 40, 42}
var jointModels = []string{"previous", "hammer9", "joint9", "hammer21", "joint21"}

type jointControl struct{ Stiffness, Bell, Upper float64 }
type jointPoint struct {
	Rank    int
	Control jointControl
}
type jointPatch struct {
	Base   impactPatch
	Curves map[string][]jointPoint
}

func (m jointPatch) at(rank int, name string) jointControl {
	if name == "previous" {
		return jointControl{m.Base.law(rank, "velocity").Stiffness, 1, 1}
	}
	points := m.Curves[name]
	j := 0
	for j+2 < len(points) && points[j+1].Rank < rank {
		j++
	}
	a, b := points[j], points[j+1]
	t := float64(rank-a.Rank) / float64(b.Rank-a.Rank)
	lerp := func(x, y float64) float64 { return x * math.Pow(y/x, t) }
	return jointControl{lerp(a.Control.Stiffness, b.Control.Stiffness), lerp(a.Control.Bell, b.Control.Bell), lerp(a.Control.Upper, b.Control.Upper)}
}

// Effective hammer participation changes at the strike point only.
// Apply it to both modal force and contact feedback, including the
// pressure quadrature, without changing mode masses or tip readout.
func (m jointPatch) render(rank int, c jointControl, n int) ([]float64, impactStats) {
	return m.traceRender(rank, c, n, nil)
}

func (m jointPatch) traceRender(rank int, c jointControl, n int, trace *etiTransitionTrace) ([]float64, impactStats) {
	base := m.Base.Tine.Base
	profile := slices.Clone(m.Base.Tine.Profiles["both"])
	law := m.Base.Models["both"]
	law.Stiffness = c.Stiffness
	tip := impactContact{Law: law, trace: trace}
	if law.Width > 0 {
		tip.Shapes = make([][]float64, len(m.Base.Shapes))
		for i, x := range m.Base.Shapes {
			tip.Shapes[i] = slices.Clone(x)
		}
	}
	for j := range profile {
		gain := c.Upper
		if j == 0 {
			gain = c.Bell
		}
		profile[j].Contact *= gain
		for _, shape := range tip.Shapes {
			shape[j+1] *= gain
		}
	}
	y := base.renderImpact(rank, base.Models["both"], nil, profile, n, &tip)
	return y, tip.impactStats
}

// An onset-weighted spectral proxy, not a calibrated listening model.
// Triangular bands widen with frequency. Fourth-root power reduces
// dominance of the loudest partials. Below -60 dB contributions vanish.
type jointFeatures struct {
	attack, body []float64
	bell         float64
}

func jointAnalyzer(hz float64) func([]float64) jointFeatures {
	const size = 1024
	const bands = 32
	fast := etiPowerWindow(size, size)
	slow := etiPowerWindow(4096, 8192)
	bin := int(math.Round(hz * 8192 / sr))
	var pos [size / 4]float64
	for i := range pos {
		pos[i] = float64(bands-1) * math.Log1p(float64(i)*sr/size/200) / math.Log1p(12000./200)
	}
	return func(x []float64) jointFeatures {
		var f jointFeatures
		power := kit.Energy(x[:opening]) / opening
		for start := 0; start+size <= sr/10; start += size / 2 {
			var e [bands]float64
			for j, p := range fast(x[start:])[:len(pos)] {
				b := int(pos[j])
				t := pos[j] - float64(b)
				e[b] += (1 - t) * p
				e[b+1] += t * p
			}
			weight := math.Sqrt(1 + 2*math.Exp(-float64(start)/(.025*sr)))
			for _, p := range e {
				f.attack = append(f.attack, weight*(math.Sqrt(math.Sqrt(max(1e-6, p/power)))-math.Sqrt(.001)))
			}
		}
		for _, start := range []int{0, 2400, 5280, 9600, 16800} {
			s := slow(x[start:])
			if start == 0 {
				f.bell = etiPowerDB(kit.Sum(s[bin-2:bin+3]) / power)
			}
			for j := 0; j < 2048; j += 2 {
				f.body = append(f.body, math.Sqrt((s[j]+s[j+1])/power))
			}
		}
		return f
	}
}

func jointCost(ref, y jointFeatures) float64 {
	return gapRelative(ref.body, y.body) + .8*gapRelative(ref.attack, y.attack) + 1.5*math.Abs(ref.bell-y.bell)
}

func jointGrid() []jointControl {
	var out []jointControl
	for i := -8; i <= 16; i++ {
		for _, bell := range []float64{1, .5, .7071067811865476, math.Sqrt2, 2} {
			for _, upper := range []float64{1, .6, 1.6} {
				out = append(out, jointControl{math.Exp2(float64(i) / 4), bell, upper})
			}
		}
	}
	return out
}

func jointPenalty(a, b jointControl) float64 {
	k := math.Log2(a.Stiffness / b.Stiffness)
	e := math.Log2(a.Bell / b.Bell)
	u := math.Log2(a.Upper / b.Upper)
	return k*k + 3*(e*e+u*u)
}

// Globally minimize the discrete trajectory with a smoothness cost per
// octave of estimated hammer speed. Equal speeds share one state.
func jointPath(ranks []int, f forkPatch, grid []jointControl, cost map[int][]float64, hammerOnly bool) []jointPoint {
	var indices []int
	for i, c := range grid {
		if !hammerOnly || c.Bell == 1 && c.Upper == 1 {
			indices = append(indices, i)
		}
	}
	n := len(indices)
	distance := make([]float64, n*n)
	for i, a := range indices {
		for j, b := range indices {
			distance[i*n+j] = jointPenalty(grid[a], grid[b])
		}
	}
	prev := make([]float64, n)
	parent := make([]int, len(ranks)*n)
	last := 0
	for j, rank := range ranks {
		step := 0.
		if j > 0 {
			step = math.Log2(f.at(rank).Speed / f.at(ranks[j-1]).Speed)
		}
		next := make([]float64, n)
		for i, k := range indices {
			best := prev[i]
			parent[j*n+i] = i
			if step > 0 {
				for h, v := range prev {
					v += distance[i*n+h] / max(.15, step)
					if v < best {
						best, parent[j*n+i] = v, h
					}
				}
			}
			c := grid[k]
			next[i] = best + cost[rank][k] + .25*jointPenalty(c, jointControl{c.Stiffness, 1, 1})
			if i == 0 || next[i] < next[last] {
				last = i
			}
		}
		prev = next
	}
	out := make([]jointPoint, len(ranks))
	for j := len(ranks) - 1; j >= 0; j-- {
		out[j] = jointPoint{ranks[j], grid[indices[last]]}
		last = parent[j*n+last]
	}
	return out
}

type jointScore struct {
	impactScore
	Onset float64
}

func etiJoint(args []string) {
	kit.Args(args, 3, 3, "eti-joint ZIP IMPACT NEWDIR")
	root := workspace(args[2])
	kit.Check(os.Mkdir(root, 0700))
	z := kit.Must(zip.OpenReader(args[0]))
	defer z.Close()
	ix := etiCatalog(&z.Reader)
	save := func(name string, v any) {
		kit.Check(os.WriteFile(filepath.Join(root, name), kit.Must(json.Marshal(v)), 0600))
	}
	kit.Parallel(3, 3, func(i int) {
		k := etiDiagnosisKeys[i]
		var m jointPatch
		name := fmt.Sprintf("%d.json", k)
		kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(args[1], name))), &m.Base))
		f := m.Base.Tine.Base.Orbit.Fork
		analyze := jointAnalyzer(f.Modes[0])
		grid := jointGrid()
		costs := map[int][]float64{}
		for _, rank := range jointDense {
			target := analyze(ix[k][rank-1].decode(root, sr))
			scores := make([]float64, len(grid))
			for j, c := range grid {
				y, _ := m.render(rank, c, tineLength)
				scores[j] = jointCost(target, analyze(y))
			}
			costs[rank] = scores
		}
		m.Curves = map[string][]jointPoint{}
		for _, n := range []int{9, 21} {
			ranks := jointDense
			if n == 9 {
				ranks = etiTrain[2]
			}
			m.Curves[fmt.Sprintf("hammer%d", n)] = jointPath(ranks, f, grid, costs, true)
			m.Curves[fmt.Sprintf("joint%d", n)] = jointPath(ranks, f, grid, costs, false)
		}
		save(name, m)
		fmt.Println(k, "soft", m.at(8, "joint21"), "loud", m.at(41, "joint21"))
		fft := etiPowerWindow(4096, 8192)
		var rows []jointScore
		for _, r := range etiHeldRanks(etiJob{key: k, ranks: jointDense}) {
			raw := ix[k][r-1].decode(root, sr)
			ref := gapMeasure(raw[:6*sr])
			target := tineBands(raw, f.Modes, fft)
			onset := analyze(raw).attack
			for _, model := range jointModels {
				y, stats := m.render(r, m.at(r, model), 6*sr)
				kit.Assert(kit.Finite(y) && kit.Peak(y) > 0, "invalid joint output")
				v := ref.compare(gapMeasure(y))
				bands := tineBands(y, f.Modes, fft)
				t := tineScore{forkScore{k, r, model, v.spectral, v.attack, v.envelope}, tineMAE(target, bands), math.Abs(target[0] - bands[0])}
				rows = append(rows, jointScore{impactScore{t, stats, target[0], bands[0]}, gapRelative(onset, analyze(y).attack)})
			}
		}
		save(fmt.Sprintf("%d-scores.json", k), rows)
	})
}

package struck

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"gonum.org/v1/gonum/integrate/quad"
)

// groovedPole integrates the axial field over the projected head,
// including the lateral displacement y of each volume element.
// Integrate the chord along y analytically; quadrature across x.
type poleChord struct{ x, half, depth, weight float64 }

func poleChords(n int) []poleChord {
	const radius = .125
	const depth = .120
	edge := grooveEdge - depth/math.Sqrt(3)
	ends := []float64{-radius, -grooveEdge, -edge, edge, grooveEdge, radius}
	var out []poleChord
	for i, end := range ends[1:] {
		theta, w := make([]float64, n), make([]float64, n)
		quad.Legendre{}.FixedLocations(theta, w, math.Asin(ends[i]/radius), math.Asin(end/radius))
		for j, t := range theta {
			x, h := radius*math.Sin(t), radius*math.Cos(t)
			out = append(out, poleChord{x, h, min(depth, max(0., (grooveEdge-math.Abs(x))*math.Sqrt(3))), w[j] * h})
		}
	}
	return out
}
func volumeField(chords []poleChord, x, y, z float64) float64 {
	if len(chords) == 0 {
		return 1 / (x*x + y*y + z*z)
	}
	var sum float64
	for _, c := range chords {
		g := z + c.depth
		a := g*g + (x-c.x)*(x-c.x)
		hi, lo := c.half-y, -c.half-y
		sum += c.weight * g / a * (hi/math.Sqrt(a+hi*hi) - lo/math.Sqrt(a+lo*lo))
	}
	return sum
}

// Nominal .060 inch diameter straight tip. Integrate over radius
// squared, half the azimuth by symmetry, and log axial distance.
// For a linear perturbation with proportional drive and receive
// fields the added permeance is proportional to the integral of H².
func tinePermeance(chords []poleChord, gap, length float64, n int) func(float64) float64 {
	return tineSegment(chords, gap, length, n, false)
}

func tineSegment(chords []poleChord, gap, length float64, n int, swage bool) func(float64) float64 {
	r2, rw := make([]float64, n), make([]float64, n)
	quad.Legendre{}.FixedLocations(r2, rw, 0, .03*.03)
	depth, dw := make([]float64, 4*n), make([]float64, 4*n)
	quad.Legendre{}.FixedLocations(depth, dw, math.Log(gap), math.Log(gap+length))
	type node struct{ x, y, z, w float64 }
	var nodes []node
	for j, u := range r2 {
		for i := range 3 * n {
			angle := (float64(i) + .5) * math.Pi / float64(3*n)
			x, y := math.Sqrt(u)*math.Cos(angle), math.Sqrt(u)*math.Sin(angle)
			for l, d := range depth {
				z := math.Exp(d)
				r := 1.
				if swage {
					r += .04 / .06 * (z - gap) / length
				}
				nodes = append(nodes, node{r * x, r * y, z, r * r * rw[j] * dw[l] * z * math.Pi / float64(3*n)})
			}
		}
	}
	return func(center float64) float64 {
		var sum float64
		for _, p := range nodes {
			f := volumeField(chords, p.x+center, p.y, p.z)
			sum += p.w * f * f
		}
		return sum
	}
}

func volumeTable(gap float64, groove bool) map[int]lowFluxTable {
	var chords []poleChord
	if groove {
		chords = poleChords(12)
	}
	const near = .40
	perm := tinePermeance(chords, gap, near, 3)
	a := lowFluxTable{values: make([]float64, 48*lowDensity+4)}
	if groove {
		a.edge = grooveEdge / gap
	}
	for i := range a.values {
		a.values[i] = perm(float64(i-1) * gap / lowDensity)
	}
	// The distant shaft field varies slowly. Reuse the near-tip integral
	// and interpolate the rest at a coarser spacing. Approximate the
	// moving volume as translated by the tip displacement throughout.
	out := map[int]lowFluxTable{}
	for _, s := range lowPanel() {
		if _, ok := out[s.Key]; ok {
			continue
		}
		length := nominalTine(s.Key) / rhodesInch
		kit.Assert(length > near+.5, "short tine")
		shaft := tinePermeance(chords, gap+near, length-near-.5, 2)
		root := tineSegment(chords, gap+length-.5, .5, 2, true)
		const stride = 32
		far := lowFluxTable{values: make([]float64, len(a.values)/stride+4)}
		for i := range far.values {
			x := float64((i-1)*stride) * gap / lowDensity
			far.values[i] = shaft(x) + root(x)
		}
		b := lowFluxTable{edge: a.edge, values: make([]float64, len(a.values))}
		for i, v := range a.values {
			b.values[i] = v + far.flux(orbitField{}, float64(i-1)/(stride*lowDensity), 0)
		}
		peak := kit.Peak(b.values)
		for j := range b.values {
			b.values[j] /= peak
		}
		out[s.Key] = b
	}
	return out
}

// Fixed source MMF, return reluctance in series with leakage and
// tine paths in parallel. After subtracting static flux and scaling,
// delta Phi is P/(1+beta P) for normalized added permeance P.
func (a lowFluxTable) circuit(beta float64) lowFluxTable {
	b := lowFluxTable{edge: a.edge, values: make([]float64, len(a.values))}
	for j, v := range a.values {
		b.values[j] = v * (1 + beta) / (1 + beta*v)
	}
	return b
}

type volumeTrial struct {
	name  string
	beta  float64
	field map[int]lowFluxTable
}

func TestLowVolumeStudy(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" {
		t.Skip()
	}
	p, law := circuitParams(root)
	initial := stagedField{p.Clearance, p.GapSlope, p.Offset}
	inverse := lowRawField(0)
	base := map[int]lowFluxTable{}
	for _, s := range lowPanel() {
		base[s.Key] = inverse
	}
	trials := []volumeTrial{{"inverse", 0, base}}
	for _, groove := range []bool{false, true} {
		for _, gap := range []float64{.03, .06} {
			field := volumeTable(gap, groove)
			name := fmt.Sprintf("volume%.0f", gap*1000)
			if groove {
				name = "groove" + name
			}
			for _, beta := range []float64{0, .5, 2} {
				tables := map[int]lowFluxTable{}
				for k, a := range field {
					tables[k] = a.circuit(beta)
				}
				trials = append(trials, volumeTrial{name, beta, tables})
			}
		}
	}
	samples := lowFieldSamples(root, p, law)
	starts := make([]int, len(decayStarts))
	for i := range starts {
		starts[i] = stageHead + 4098*i + 2
	}
	rows := [][]string{strings.Fields("key rank split model beta scale slope offset score attack body early late h1_db h2to5_db h6plus_db between_db excursion")}
	parts := make([][][]string, len(trials))
	kit.Parallel(len(trials), 6, func(i int) {
		tr := trials[i]
		analyze := panelAnalyzer(starts...)
		fft := etiPowerWindow(8192, 8192)
		y := make([]float64, len(samples[0].motion))
		render := func(f stagedField, x lowSample) decayScore {
			f.read(x.k, y, x.motion, tr.field[x.k].flux)
			return decayMetric(x.ref, analyze(y))
		}
		cost := func(f stagedField) float64 {
			sum, n := 0., 0
			for _, x := range samples {
				if x.split != "train" || x.r < 30 {
					continue
				}
				sum += stageSpectral(render(f, x))
				n++
			}
			kit.Assert(n == 144 && !math.IsNaN(sum), "invalid calibration")
			return sum / float64(n)
		}
		best, score := lowFieldFit(initial, cost, true)
		fmt.Println(tr.name, tr.beta, best, score)
		for _, x := range samples {
			c := render(best, x)
			b := lowBands(fft(y[starts[len(starts)-1]:]), kit.PitchHz(x.k))
			norm := kit.Power(y[:opening])
			vals := []float64{tr.beta, best.Scale, best.Slope, best.Offset, stageSpectral(c), c.Attack, c.Body, c.Tail, c.Late}
			for j := range b {
				vals = append(vals, 10*math.Log10(max(1e-20, b[j]/norm)/max(1e-20, x.recorded[j])))
			}
			vals = append(vals, kit.Peak(x.motion[starts[len(starts)-1]:])/(best.Scale*math.Pow(kit.PitchHz(x.k)/110, best.Slope)))
			kit.Assert(kit.Finite(vals), "invalid output")
			row := phaseRow(x.k, x.r, tr.name, vals...)
			parts[i] = append(parts[i], append([]string{row[0], row[1], x.split}, row[2:]...))
		}
	})
	for _, a := range parts {
		rows = append(rows, a...)
	}
	writeGapCSV(filepath.Join(root, "volume-full.csv"), rows)
}

func TestLowTineQuadrature(t *testing.T) {
	for _, g := range []float64{.03, .06} {
		a, b := poleChords(12), poleChords(24)
		coarse := tinePermeance(a, g, .85, 3)
		fine := tinePermeance(b, g, .85, 6)
		longer := tinePermeance(b, g, 6.16, 6)
		for _, x := range []float64{0, .05, .1, .125, .18, .3} {
			ref := fine(x)
			err := math.Abs(coarse(x)/ref - 1)
			trunc := math.Abs(ref/longer(x) - 1)
			t.Log(g, x, err, trunc)
			if err > .002 || trunc > .05 {
				t.Error("field integral", g, x, err, trunc)
			}
			if math.Abs(volumeField(a, x, 0, g)/surfaceAtGap(x, g, 1024)-1) > .0001 {
				t.Error("off-axis integral centerline", g, x)
			}
		}
	}
	a := lowRawField(0)
	b := a.circuit(2)
	if a.values[1] != 1 || b.values[1] != 1 || math.Abs(b.values[1+lowDensity]-.75) > 1e-10 {
		t.Fatal("reluctance limits")
	}
}

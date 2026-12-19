package struck

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Symmetric centerline field, in units of axial clearance. Only the
// illustrative pole geometry has physical dimensions. Normalize peak
// field before testing a static, anhysteretic saturation curve.
type lowFluxTable struct {
	values []float64
	edge   float64
}

const lowDensity = 256

func lowRawField(gap float64) lowFluxTable {
	tab := lowFluxTable{values: make([]float64, 48*lowDensity+4)}
	if gap > 0 {
		tab.edge = grooveEdge / gap
	}
	for i := range tab.values {
		x := float64(i-1) / lowDensity
		if gap == 0 {
			tab.values[i] = 1 / (1 + x*x)
		} else {
			tab.values[i] = surfaceAtGap(x*gap, gap, 128)
		}
	}
	peak := kit.Peak(tab.values)
	for i := range tab.values {
		tab.values[i] /= peak
	}
	return tab
}
func (a lowFluxTable) saturate(s float64) lowFluxTable {
	if s == 0 {
		return a
	}
	b := lowFluxTable{edge: a.edge, values: make([]float64, len(a.values))}
	for i, y := range a.values {
		b.values[i] = math.Tanh(s*y) / math.Tanh(s)
	}
	return b
}
func (a lowFluxTable) flux(p orbitField, x, _ float64) float64 {
	u := math.Abs(a.edge+p.Offset+x) * lowDensity
	i := int(u)
	t := u - float64(i)
	v := a.values[i : i+4]
	return v[1] + .5*t*(v[2]-v[0]+t*(2*v[0]-5*v[1]+4*v[2]-v[3]+t*(3*(v[1]-v[2])+v[3]-v[0])))
}

type lowSample struct {
	k, r     int
	split    string
	ref      pilotFeatures
	motion   []float64
	recorded [4]float64
}

func lowFieldSamples(root string, p tunedParams, law modeLoss) []lowSample {
	panel := lowPanel()
	var keys []int
	for _, s := range panel {
		if len(keys) == 0 || keys[len(keys)-1] != s.Key {
			keys = append(keys, s.Key)
		}
	}
	groups := make([][]lowSample, len(keys))
	kit.Parallel(len(keys), 6, func(i int) {
		k := keys[i]
		v, m, q, _ := p.voice(k, 48)
		analyze := panelAnalyzer(decayStarts...)
		fft := etiPowerWindow(8192, 8192)
		for _, s := range panel {
			if k != s.Key {
				continue
			}
			x := kit.ReadF32(s.path())
			b := lowBands(fft(x[4*sr:]), kit.PitchHz(k))
			norm := kit.Power(x[:opening])
			for j := range b {
				b[j] /= norm
			}
			s.Voice, s.Loss = stagedVoice{v: v, m: m, q: q}, law
			tr, _ := lowMechanical(s, 4*sr+8192)
			motion := append(stageExcerpt(tr.x), tr.x[decayLength:]...)
			groups[i] = append(groups[i], lowSample{k, s.Rank, s.Split, analyze(x), motion, b})
		}
	})
	var out []lowSample
	for _, g := range groups {
		out = append(out, g...)
	}
	return out
}

func TestLowFieldStudy(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" {
		t.Skip()
	}
	var reg registerParams
	var law modeLoss
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(root, "LOW_REGISTER.json"))), &reg))
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(root, "LOW_LOSS.json"))), &law))
	samples := lowFieldSamples(root, tunedDecode(reg, make([]float64, tunedDim)), law)
	initial := stagedField{reg.Clearance, reg.GapSlope, reg.Offset}
	starts := make([]int, len(decayStarts))
	for i := range starts {
		starts[i] = stageHead + 4098*i + 2
	}
	type trial struct {
		gap, sat float64
		raw      lowFluxTable
	}
	var trials []trial
	for _, gap := range []float64{0, .03, .06} {
		raw := lowRawField(gap)
		for _, s := range []float64{0, 1, 2} {
			trials = append(trials, trial{gap, s, raw.saturate(s)})
		}
	}
	rows := [][]string{strings.Fields("key rank split field_gap saturation scale slope offset score attack body early late h1_db h2to5_db h6plus_db between_db excursion")}
	parts := make([][][]string, len(trials)+1)
	kit.Parallel(len(parts), 6, func(i int) {
		analyze := panelAnalyzer(starts...)
		fft := etiPowerWindow(8192, 8192)
		y := make([]float64, len(samples[0].motion))
		gap, sat, flux := -1., 0., orbitField.flux
		if i > 0 {
			tr := trials[i-1]
			gap, sat, flux = tr.gap, tr.sat, tr.raw.flux
		}
		render := func(p stagedField, x lowSample) decayScore {
			p.read(x.k, y, x.motion, flux)
			return decayMetric(x.ref, analyze(y))
		}
		cost := func(p stagedField) float64 {
			sum, n := 0., 0
			for _, x := range samples {
				if x.split != "train" || x.r < 30 {
					continue
				}
				sum += stageSpectral(render(p, x))
				n++
			}
			kit.Assert(n == 144 && !math.IsNaN(sum), "invalid calibration")
			return sum / float64(n)
		}
		best, score := lowFieldFit(initial, cost, i > 0)
		fmt.Println("field", gap, sat, best, score)
		for _, x := range samples {
			c := render(best, x)
			b := lowBands(fft(y[starts[len(starts)-1]:]), kit.PitchHz(x.k))
			norm := kit.Power(y[:opening])
			vals := []float64{gap, sat, best.Scale, best.Slope, best.Offset, stageSpectral(c), c.Attack, c.Body, c.Tail, c.Late}
			for j := range b {
				vals = append(vals, 10*math.Log10(max(1e-20, b[j]/norm)/max(1e-20, x.recorded[j])))
			}
			vals = append(vals, kit.Peak(x.motion[starts[len(starts)-1]:])/(best.Scale*math.Pow(kit.PitchHz(x.k)/110, best.Slope)))
			kit.Assert(kit.Finite(vals), "invalid output")
			parts[i] = append(parts[i], phaseRow(x.k, x.r, x.split, vals...))
		}
	})
	for _, p := range parts {
		rows = append(rows, p...)
	}
	writeGapCSV(filepath.Join(root, "flux-fields.csv"), rows)
}

func TestLowFieldLookup(t *testing.T) {
	p := orbitField{Offset: .296}
	tab := lowRawField(0)
	for j := -200; j <= 200; j++ {
		x := float64(j) / 25
		if math.Abs(tab.flux(p, x, 0)-p.flux(x, 0)) > 1e-8 {
			t.Fatal("inverse lookup", x)
		}
	}
	for _, gap := range []float64{.03, .06} {
		a := lowRawField(gap)
		ref := surfaceAtGap(grooveEdge+gap*p.Offset, gap, 256)
		for _, x := range []float64{-3.1, -.72, .123, 1.4, 6.33} {
			exact := surfaceAtGap(math.Abs(grooveEdge+gap*(p.Offset+x)), gap, 256) / ref
			approx := a.flux(p, x, 0) / a.flux(p, 0, 0)
			if math.Abs(exact-approx) > 1e-4 {
				t.Fatal("surface", x, exact, approx)
			}
		}
		b := a.saturate(2)
		if kit.Peak(a.values) != 1 || kit.Peak(b.values) != 1 || b.values[0] <= a.values[0] {
			t.Fatal("saturation")
		}
	}
}

func TestLowFundamentalHandoff(t *testing.T) {
	m := forkCoordinate{omega: turn * 50, q: .0004, v: .04, decay: .15, energyLoss: 3}
	v := geometryContact{primary: []float64{1}}
	tr := mountTrace{x: make([]float64, 2*sr)}
	tr.Handoff.capture([]forkCoordinate{m}, 100, 1, .1, .25)
	y := lowFundamental(tr, v)
	if kit.Peak(y[:100]) != 0 || math.Abs(y[100]-m.q*m.omega/(.5*forkParticipation(0, .18))) > 1e-10 {
		t.Fatal("handoff alignment")
	}
	f := orbitField{Gap: 1, Offset: .3}
	z := make([]float64, len(y))
	f.pickup(z, y, y, 1, 4)
	fft := etiPowerWindow(8192, 8192)
	motion, induced := lowBands(fft(y[sr:]), 50), lowBands(fft(z[sr:]), 50)
	if motion[2] > 1e-8*motion[0] || induced[2] < .001*induced[0] {
		t.Fatal(motion, induced)
	}
}
func lowFieldFit(initial stagedField, cost func(stagedField) float64, fit bool) (stagedField, float64) {
	best := initial
	score := cost(initial)
	if fit {
		try := func(p stagedField) {
			if v := cost(p); v < score {
				best, score = p, v
			}
		}
		for _, scale := range []float64{.7, 1., 1.4} {
			for _, offset := range []float64{-.45, .3, .75} {
				try(stagedField{initial.Scale * scale, initial.Slope, offset})
			}
		}
		for _, h := range []float64{.2, .1, .05, .025} {
			for j := range 3 {
				center := best
				for _, d := range []float64{-h, h} {
					a := center
					switch j {
					case 0:
						a.Scale *= math.Exp(d)
					case 1:
						a.Slope += d
					case 2:
						a.Offset += d
					}
					try(a)
				}
			}
		}
	}
	return best, score
}

package struck

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Indentation is in the hammer model's internal units. At this depth
// changing the exponent leaves force unchanged. Width is the contact
// half-width as a fraction of tine length at the same indentation.
const impactReference = .0005
const impactLimit = .18
const impactSteps = 48

type impactLaw struct{ Stiffness, Exponent, Width float64 }
type impactStats struct{ DurationMS, Compression, HalfWidth float64 }
type impactContact struct {
	relax      *relaxTip
	audit      *contactAudit
	hammerMass float64 // ratio to reference modal mass, zero uses the original ratio
	compliance float64
	handoff    *mountHandoff
	trace      *etiTransitionTrace
	support    *rhodesSupport
	Law        impactLaw
	Shapes     [][]float64
	impactStats
}

// Elastic contact and a linear tip backing in series. At reference
// indentation the backing deflects compliance times the indentation.
// Solve q + compliance*q^exponent = total in reference units. The
// existing dissipative multiplier still acts on total closing speed.
func (t *impactContact) indentation(depth float64) float64 {
	if t.compliance == 0 || depth <= 0 {
		return depth
	}
	d := depth / impactReference
	q := d
	for range 16 {
		k := t.compliance * math.Pow(q, t.Law.Exponent-1)
		next := (d + (t.Law.Exponent-1)*k*q) / (1 + t.Law.Exponent*k)
		if math.Abs(next-q) < 1e-12*d {
			return next * impactReference
		}
		q = next
	}
	return q * impactReference
}

type impactPatch struct {
	Stiffness []float64
	Tine      tinePatch
	Models    map[string]impactLaw
	Shapes    [][]float64
}

// Precompute pressure-weighted participation. The nodes at the center
// and +/- radius/sqrt(2) integrate the first five polynomial degrees
// of a semicircular pressure profile. Preserve the selected beam basis.
func (m *impactPatch) prepare() {
	t := m.Tine
	f := t.Base.Orbit.Fork
	p := t.Base.Models["both"]
	profile := t.Profiles["both"]
	beam := tineBeam{}
	if math.Abs(profile[0].Tip-1) > 1e-8 {
		beam = t.Beam
	}
	at := func(pos float64) []float64 {
		g := f
		g.Position = pos
		modes, _ := beam.modes(g)
		out := []float64{forkParticipation(0, pos)}
		for i, v := range modes {
			out = append(out, v.Contact/math.Sqrt(profile[i].Mass))
		}
		if p.Coupling > 0 {
			s, c := math.Sincos(p.Coupling * math.Pi / 180)
			out = append(out, out[0]*s)
			out[0] *= c
		}
		return out
	}
	center := at(f.Position)
	m.Shapes = make([][]float64, impactSteps+1)
	m.Shapes[0] = center
	for i := 1; i <= impactSteps; i++ {
		offset := impactLimit * float64(i) / impactSteps / math.Sqrt2
		a, b := at(f.Position-offset), at(f.Position+offset)
		for j := range a {
			a[j] = .5*center[j] + .25*(a[j]+b[j])
		}
		m.Shapes[i] = a
	}
}

// Use central indentation to set the patch radius. The same averaged
// shapes project force and measure relative displacement and velocity.
func (t *impactContact) spread(coords []forkCoordinate, hammer float64) {
	depth := hammer
	for j, m := range coords {
		depth -= m.q * t.Shapes[0][j]
	}
	radius := min(impactLimit, t.Law.Width*math.Sqrt(max(0., t.indentation(depth))/impactReference))
	t.HalfWidth = max(t.HalfWidth, radius)
	u := radius * impactSteps / impactLimit
	i := min(int(u), impactSteps-1)
	for j := range coords {
		a, b := t.Shapes[i][j], t.Shapes[i+1][j]
		coords[j].shape = a + (b-a)*(u-float64(i))
	}
}

func (m impactPatch) render(rank int, law impactLaw, n int) ([]float64, impactStats) {
	tip := impactContact{Law: law, Shapes: m.Shapes}
	b := m.Tine.Base
	y := b.renderImpact(rank, b.Models["both"], nil, m.Tine.Profiles["both"], n, &tip)
	return y, tip.impactStats
}

func (m *impactPatch) fit(train [][]float64) {
	f := m.Tine.Base.Orbit.Fork
	fft := etiPowerWindow(4096, 8192)
	var targets [][]float64
	var refs []gapFeatures
	for _, x := range train {
		targets = append(targets, tineBands(x, f.Modes, fft))
		refs = append(refs, gapMeasure(x[:tineLength]))
	}
	strikeCost := func(j int, law impactLaw) float64 {
		y, _ := m.render(f.Anchors[j].Rank, law, tineLength)
		diff := refs[j].compare(gapMeasure(y))
		bands := tineBands(y, f.Modes, fft)
		return diff.spectral + .35*diff.attack + 1.5*tineMAE(targets[j], bands) + math.Abs(targets[j][0]-bands[0])
	}
	cache := map[impactLaw]float64{}
	cost := func(law impactLaw) float64 {
		if s, ok := cache[law]; ok {
			return s
		}
		sum := 0.
		for j := range f.Anchors {
			sum += strikeCost(j, law)
		}
		cache[law] = sum
		return sum
	}
	baseline := impactLaw{1, 1.5, 0}
	stiffness, compression, area := baseline, baseline, baseline
	choose := func(best *impactLaw, p impactLaw) {
		if cost(p) < cost(*best) {
			*best = p
		}
	}
	for _, k := range []float64{.35, .5, .7, 1, 1.4, 2, 3, 5, 8, 12} {
		for _, exponent := range []float64{1, 1.1, 1.2, 1.35, 1.5, 1.65, 1.8} {
			p := impactLaw{k, exponent, 0}
			if exponent == 1.5 {
				choose(&stiffness, p)
			}
			choose(&compression, p)
		}
	}
	widths := []float64{.01, .025, .05, .08, .12, .16}
	for _, w := range widths {
		choose(&area, impactLaw{1, 1.5, w})
	}
	joint := compression
	choose(&joint, area)
	for _, w := range widths {
		p := compression
		p.Width = w
		choose(&joint, p)
	}
	for _, step := range []float64{.15, .06, .025} {
		start := joint
		for _, a := range []float64{-1, 0, 1} {
			for _, b := range []float64{-1, 0, 1} {
				p := start
				p.Stiffness = min(16., max(.25, p.Stiffness*math.Exp(a*step)))
				p.Exponent = min(1.9, max(1., p.Exponent+b*step*.5))
				choose(&joint, p)
			}
		}
		for _, w := range append([]float64{0}, widths...) {
			p := joint
			p.Width = w
			choose(&joint, p)
		}
	}
	// Penalize abrupt changes in log stiffness per log speed. Repeated
	// speeds share an identical parameter. No validation strike enters here.
	const count = 25
	var prev [count]float64
	parent := make([][count]int, len(f.Anchors))
	grid := func(i int) float64 { return math.Exp2(float64(i-8) / 4) }
	last := 0
	for j, a := range f.Anchors {
		var next [count]float64
		for i := range next {
			p := joint
			p.Stiffness = grid(i)
			penalty := 0.
			if j > 0 {
				delta := math.Log2(a.Speed / f.Anchors[j-1].Speed)
				penalty = math.Inf(1)
				for h, c := range prev {
					if delta == 0 && h != i {
						continue
					}
					v := c + 2*math.Pow(float64(i-h)/4, 2)/max(.1, delta)
					if v < penalty {
						penalty, parent[j][i] = v, h
					}
				}
			}
			next[i] = strikeCost(j, p) + penalty
			if next[i] < next[last] || i == 0 {
				last = i
			}
		}
		prev = next
	}
	m.Stiffness = make([]float64, len(parent))
	for j := len(parent) - 1; j >= 0; j-- {
		m.Stiffness[j] = grid(last)
		last = parent[j][last]
	}
	m.Models = map[string]impactLaw{"original": baseline, "stiffness": stiffness, "compression": compression, "area": area, "both": joint}
}

func (m impactPatch) law(rank int, model string) impactLaw {
	if model != "velocity" {
		return m.Models[model]
	}
	p := m.Models["both"]
	anchors := m.Tine.Base.Orbit.Fork.Anchors
	i := 0
	for i+2 < len(anchors) && anchors[i+1].Rank < rank {
		i++
	}
	t := float64(rank-anchors[i].Rank) / float64(anchors[i+1].Rank-anchors[i].Rank)
	p.Stiffness = m.Stiffness[i] * math.Pow(m.Stiffness[i+1]/m.Stiffness[i], t)
	return p
}

type impactScore struct {
	tineScore
	impactStats
	TargetDB, FitDB float64
}

func etiImpact(args []string) {
	kit.Args(args, 3, 3, "eti-impact ZIP TINE NEWDIR")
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
		var m impactPatch
		name := fmt.Sprintf("%d.json", k)
		kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(args[1], name))), &m.Tine))
		m.prepare()
		f := m.Tine.Base.Orbit.Fork
		var train [][]float64
		for _, a := range f.Anchors {
			train = append(train, ix[k][a.Rank-1].decode(root, sr)[:tineLength])
		}
		m.fit(train)
		fmt.Println(k, m.Stiffness, m.Models)
		save(name, m)
		fft := etiPowerWindow(4096, 8192)
		var rows []impactScore
		for _, r := range etiHeldRanks(etiFullJob(k)) {
			raw := ix[k][r-1].decode(root, sr)
			ref := gapMeasure(raw[:6*sr])
			target := tineBands(raw, f.Modes, fft)
			for _, model := range []string{"original", "stiffness", "compression", "area", "both", "velocity"} {
				y, stats := m.render(r, m.law(r, model), 6*sr)
				kit.Assert(kit.Finite(y) && kit.Peak(y) > 0, "invalid contact output")
				v := ref.compare(gapMeasure(y))
				bands := tineBands(y, f.Modes, fft)
				row := tineScore{forkScore{k, r, model, v.spectral, v.attack, v.envelope}, tineMAE(target, bands), math.Abs(target[0] - bands[0])}
				rows = append(rows, impactScore{row, stats, target[0], bands[0]})
			}
		}
		save(fmt.Sprintf("%d-scores.json", k), rows)
	})
}

// Optional contact-only instrumentation. The observer sees each state
// immediately before the impulse, including zero-force steps.
type contactAudit struct {
	sub     int
	observe func(coords []forkCoordinate, depth, closing, impulse float64)
}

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
	"gonum.org/v1/gonum/mat"
)

// Effective weights refer to the unloaded fundamental modal mass. Only
// relative changes are estimated, with the original fundamental fixed.
type tineMode struct{ Contact, Tip, Mass, Decay float64 }
type tineBeam struct{ Load, Location, Compliance, RatioError float64 }
type tinePatch struct {
	Base     resonatorPatch
	Beam     tineBeam
	Profiles map[string][]tineMode
}

func tineIndex(ratio float64) int {
	i := 1
	for _, boundary := range []float64{13, 29, 50} {
		if ratio > boundary {
			i++
		}
	}
	return i
}

// Rayleigh-Ritz basis on a unit uniform beam. The rigid rotation x
// adds a root torsional spring. A point mass represents the tuning
// spring. Diagonalize K^(-1/2) M K^(-1/2) for inverse squared frequencies.
// Tip-normalized clamped modes have integral phi^2=1/4 and
// integral x*phi=(-1)^j/beta_j^2. The free tip is at x=1.
func (b tineBeam) modes(f forkPatch) ([]tineMode, float64) {
	const n = 10
	var contact, tip, load, inv [n]float64
	for i := range n - 1 {
		contact[i] = forkParticipation(i, f.Position)
		tip[i] = 1
		load[i] = forkParticipation(i, b.Location)
		root := forkRoot(i)
		inv[i] = 2 / (root * root)
	}
	contact[n-1], tip[n-1], load[n-1], inv[n-1] = f.Position, 1, b.Location, math.Sqrt(b.Compliance)
	a := mat.NewSymDense(n, nil)
	for i := range n {
		for j := 0; j <= i; j++ {
			mass := b.Load * load[i] * load[j]
			switch {
			case i == n-1 && j == i:
				mass += 1. / 3
			case i == n-1:
				mass += float64(1-2*(j%2)) * .5 * inv[j]
			case i == j:
				mass += .25
			}
			a.SetSym(i, j, mass*inv[i]*inv[j])
		}
	}
	var eig mat.EigenSym
	kit.Assert(eig.Factorize(a, true), "tine eigensolve failed")
	vals := eig.Values(nil)
	var vec mat.Dense
	eig.VectorsTo(&vec)
	hz := f.Anchors[0].Hz
	var out []tineMode
	var loss float64
	for _, v := range f.Modes {
		h := tineIndex(v / hz)
		col := n - 1 - h
		ratio := math.Sqrt(vals[n-1] / vals[col])
		loss += math.Pow(math.Log(ratio*hz/v), 2)
		m := tineMode{Mass: 1, Decay: f.Damping + 3 + float64(h)}
		if h == 1 {
			m.Decay += 6
		}
		for i := range n {
			scale := .5 * inv[i] * vec.At(i, col) / math.Sqrt(vals[col])
			m.Contact += contact[i] * scale
			m.Tip += tip[i] * scale
		}
		if m.Tip < 0 {
			m.Contact, m.Tip = -m.Contact, -m.Tip
		}
		out = append(out, m)
	}
	return out, math.Sqrt(loss / float64(len(out)))
}

func tineFitBeam(f forkPatch) tineBeam {
	best := tineBeam{RatioError: math.Inf(1)}
	for _, compliance := range []float64{0, .001, .005, .01, .025, .05, .1} {
		for j := 0; j <= 30; j++ {
			for k := 0; k <= 20; k++ {
				b := tineBeam{Load: float64(j) * .005, Location: .6 + float64(k)*.02, Compliance: compliance}
				_, b.RatioError = b.modes(f)
				if b.RatioError < best.RatioError {
					best = b
				}
			}
		}
	}
	return best
}

// Compare log levels around each overtone at several attack/decay
// windows. These are pickup bands, including any unresolved harmonics.
func tineBands(x []float64, modes []float64, fft func([]float64) []float64) []float64 {
	var out []float64
	rms := kit.RMS(x[:opening])
	for _, ms := range []int{0, 70, 180, 360} {
		p := fft(x[ms*sr/1000:])
		for _, hz := range modes {
			bin := int(math.Round(hz * 8192 / sr))
			out = append(out, etiPowerDB(kit.Sum(p[bin-2:bin+3])/(rms*rms)))
		}
	}
	return out
}
func tineMAE(a, b []float64) float64 {
	v := 0.
	for j, x := range a {
		v += math.Abs(x - b[j])
	}
	return v / float64(len(a))
}

type tineScore struct {
	forkScore
	Bands, Bell float64
}

const tineLength = sr / 2

func (m *tinePatch) fit(train [][]float64) {
	f := m.Base.Orbit.Fork
	m.Beam = tineFitBeam(f)
	original, _ := tineBeam{}.modes(f)
	loaded, _ := m.Beam.modes(f)
	fft := etiPowerWindow(4096, 8192)
	var targets [][]float64
	var refs []gapFeatures
	for _, x := range train {
		targets = append(targets, tineBands(x, f.Modes, fft))
		refs = append(refs, gapMeasure(x[:tineLength]))
	}
	cost := func(profile []tineMode) float64 {
		total := 0.
		for i, a := range f.Anchors {
			y := m.Base.renderTine(a.Rank, m.Base.Models["both"], nil, profile, tineLength)
			diff := refs[i].compare(gapMeasure(y))
			total += diff.spectral + .35*diff.attack + 1.5*tineMAE(targets[i], tineBands(y, f.Modes, fft))
		}
		return total
	}
	optimize := func(initial []tineMode, mass, decay bool) []tineMode {
		p := slices.Clone(initial)
		best := cost(p)
		for _, step := range []float64{math.Log(3), math.Log(1.7), math.Log(1.3)} {
			for i := range p {
				for _, parameter := range []bool{false, true} {
					if parameter && !decay || !parameter && !mass {
						continue
					}
					before := p[i]
					chosen := before
					for _, sign := range []float64{-1, 1} {
						p[i] = before
						factor := math.Exp(sign * step)
						if parameter {
							p[i].Decay = min(80., max(.5, before.Decay*factor))
						} else {
							p[i].Mass = min(8., max(.15, before.Mass*factor))
						}
						if c := cost(p); c < best {
							best, chosen = c, p[i]
						}
					}
					p[i] = chosen
				}
			}
		}
		return p
	}
	start := original
	if cost(loaded) < cost(original) {
		start = loaded
	}
	mass := optimize(original, true, false)
	decay := optimize(original, false, true)
	combined := optimize(start, true, true)
	m.Profiles = map[string][]tineMode{"original": nil, "beam": loaded, "mass": mass, "decay": decay, "both": combined}
}

func etiTine(args []string) {
	kit.Args(args, 3, 3, "eti-tine ZIP RESONATOR NEWDIR")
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
		var m tinePatch
		name := fmt.Sprintf("%d.json", k)
		kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(args[1], name))), &m.Base))
		f := m.Base.Orbit.Fork
		var train [][]float64
		for _, a := range f.Anchors {
			train = append(train, ix[k][a.Rank-1].decode(root, sr)[:tineLength])
		}
		m.fit(train)
		_, before := tineBeam{}.modes(f)
		fmt.Println(k, before, m.Beam, m.Profiles["both"])
		save(name, m)
		fft := etiPowerWindow(4096, 8192)
		var rows []tineScore
		for _, r := range etiHeldRanks(etiFullJob(k)) {
			raw := ix[k][r-1].decode(root, sr)
			ref := gapMeasure(raw[:6*sr])
			target := tineBands(raw, f.Modes, fft)
			for _, model := range []string{"original", "beam", "mass", "decay", "both"} {
				y := m.Base.renderTine(r, m.Base.Models["both"], nil, m.Profiles[model], 6*sr)
				kit.Assert(kit.Finite(y) && kit.Peak(y) > 0, "invalid tine output")
				v := ref.compare(gapMeasure(y))
				bands := tineBands(y, f.Modes, fft)
				rows = append(rows, tineScore{forkScore{k, r, model, v.spectral, v.attack, v.envelope}, tineMAE(target, bands), math.Abs(target[0] - bands[0])})
			}
		}
		save(fmt.Sprintf("%d-scores.json", k), rows)
	})
}

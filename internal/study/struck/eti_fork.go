package struck

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"math"
	"math/cmplx"
	"os"
	"path/filepath"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// The gap and transverse offset are effective lengths relative to peak
// tip travel. Only their ratios to displacement are identifiable from DI.
type forkPatch struct {
	Modes                                    []float64
	Gap, Offset, Damping, Hardness, Position float64
	Anchors                                  []forkAnchor
}
type forkAnchor struct {
	Rank      int
	Hz, Speed float64
}
type forkEdit struct{ Speed, Hardness, Position, Damping, Gap, Offset, Linear float64 }

func forkNeutral() forkEdit { return forkEdit{1, 1, .18, 1, 1, 0, 0} }

// Use the five softer training anchors only. Seek a recurrent strongest
// line in each broad transverse-mode region, requiring two separate hits.
func forkTrainModes(frames []forkFrame) []float64 {
	var out []float64
	for _, band := range [][2]float64{{6, 8}, {18, 23}, {35, 45}, {55, 70}} {
		var lines []forkLine
		for _, f := range frames {
			if f.LengthMS != 200 || f.Rank > 21 {
				continue
			}
			best := forkLine{DB: -70}
			for _, l := range f.Lines {
				ratio := l.Hz / f.F0
				if ratio >= band[0] && ratio <= band[1] && l.DB > best.DB {
					best = l
				}
			}
			if best.Hz > 0 {
				lines = append(lines, best)
			}
		}
		var cluster []float64
		for _, a := range lines {
			var group []float64
			for _, b := range lines {
				if math.Abs(a.Hz-b.Hz) < 3 {
					group = append(group, b.Hz)
				}
			}
			if len(group) > len(cluster) {
				cluster = group
			}
		}
		if len(cluster) >= 2 {
			out = append(out, kit.Median(cluster))
		}
	}
	return out
}

const forkH = 32

type forkSpectrum [forkH]float64

// Surrogate magnetic flux Phi=1/(1+(offset+x/gap)^2). For sinusoidal
// motion, decompose Phi into two complex simple poles. The Fourier
// coefficients form geometric series. Differentiating multiplies by h.
// This shortcut is only used for the search, never in the audio path.
func forkSpectrumAt(excursion, offset float64) (s forkSpectrum) {
	z := complex(offset, 1)
	root := cmplx.Sqrt(z*z - complex(excursion*excursion, 0))
	ratio := complex(-excursion, 0) / (z + root)
	coeff := 1 / root
	for j := range s {
		coeff *= ratio
		s[j] = float64(j+1) * math.Abs(imag(coeff))
	}
	return
}

const forkSteps = 91

func forkTravel(i int) float64 { return .02 * math.Exp(float64(i)*.08) }

type forkTarget struct {
	seconds   float64
	harmonics forkSpectrum
}

func forkTargets(frames []forkFrame, rank int) ([]forkTarget, float64) {
	var target []forkTarget
	var hz []float64
	for _, f := range frames {
		if f.Rank != rank || f.LengthMS != 400 || f.F0 == 0 {
			continue
		}
		a := forkTarget{seconds: float64(f.StartMS+200) / 1000}
		hz = append(hz, f.F0)
		for _, l := range f.Lines {
			h := math.Round(l.Hz / f.F0)
			if h >= 1 && h <= forkH && math.Abs(l.Hz-h*f.F0) < 4 {
				a.harmonics[int(h)-1] = max(a.harmonics[int(h)-1], math.Pow(10, l.DB/20))
			}
		}
		target = append(target, a)
	}
	kit.Assert(len(hz) > 0, "no measurable pitch for rank %d", rank)
	return target, kit.Median(hz)
}

// Minimize gain-independent spectral error with a common geometry and
// decay, imposing nondecreasing strike speed by dynamic programming.
func forkFit(frames []forkFrame) forkPatch {
	ranks := etiTrain[2]
	var training []forkFrame
	for _, f := range frames {
		if slices.Contains(ranks, f.Rank) {
			training = append(training, f)
		}
	}
	m := forkPatch{Modes: forkTrainModes(training)}
	targets := make([][]forkTarget, len(ranks))
	for i, r := range ranks {
		t, hz := forkTargets(training, r)
		targets[i] = t
		m.Anchors = append(m.Anchors, forkAnchor{Rank: r, Hz: hz})
	}
	best := math.Inf(1)
	for o := 1; o <= 40; o++ {
		offset := float64(o) * .05
		for d := 3; d <= 17; d++ {
			damping := float64(d) * .02
			var bank [forkSteps][6]forkSpectrum
			for i := range bank {
				for j, t := range [...]float64{.4, .8, 1.4, 2.2, 3.2, 4.2} {
					bank[i][j] = forkSpectrumAt(forkTravel(i)*math.Exp(-t*damping), offset)
				}
			}
			var prev [forkSteps]float64
			parent := make([][forkSteps]int, len(ranks))
			for r, ts := range targets {
				var score [forkSteps]float64
				low := 0
				for i := range bank {
					if prev[i] < prev[low] {
						low = i
					}
					parent[r][i] = low
					var xx, xy, yy float64
					for _, t := range ts {
						j := slices.Index([]float64{.4, .8, 1.4, 2.2, 3.2, 4.2}, t.seconds)
						for h, x := range t.harmonics {
							y := bank[i][j][h]
							xx += x * x
							xy += x * y
							yy += y * y
						}
					}
					score[i] = prev[low] + 1 - xy/math.Sqrt(max(1e-30, xx*yy))
				}
				prev = score
			}
			for i, cost := range prev {
				if cost >= best {
					continue
				}
				best = cost
				m.Gap = 1 / forkTravel(i)
				m.Offset = offset
				m.Damping = damping
				for r := len(ranks) - 1; r >= 0; r-- {
					m.Anchors[r].Speed = forkTravel(i) * m.Gap
					i = parent[r][i]
				}
			}
		}
	}
	return m
}

func (m forkPatch) at(rank int) forkAnchor {
	i := 0
	for i+2 < len(m.Anchors) && m.Anchors[i+1].Rank < rank {
		i++
	}
	a, b := m.Anchors[i], m.Anchors[i+1]
	t := float64(rank-a.Rank) / float64(b.Rank-a.Rank)
	return forkAnchor{rank, a.Hz + t*(b.Hz-a.Hz), a.Speed * math.Pow(b.Speed/a.Speed, t)}
}

// Average four flux samples per step before differentiating. The linear
// control uses identical mechanical motion and a constant flux gradient.
func forkPickup(x []float64, gap, offset float64, linear bool) {
	last := 0.
	prev := 1 / (1 + offset*offset)
	for i, v := range x {
		if linear {
			x[i] = v - last
		} else {
			flux := 0.
			for j := 1; j <= 4; j++ {
				u := offset + (last+(v-last)*float64(j)/4)/gap
				flux += .25 / (1 + u*u)
			}
			x[i] = flux - prev
			prev = flux
		}
		last = v
	}
}
func (m forkPatch) render(rank int, e forkEdit) []float64 {
	a := m.at(rank)
	x := forkMotion(a.Hz, m.Modes, a.Speed*e.Speed, m.Hardness*e.Hardness, e.Position, m.Damping*e.Damping)
	forkPickup(x, m.Gap*e.Gap, m.Offset+e.Offset, e.Linear != 0)
	return x
}

type forkScore struct {
	Key, Rank                  int
	Model                      string
	Spectrum, Attack, Envelope float64
}

func etiFork(args []string) {
	kit.Args(args, 3, 3, "eti-fork ZIP MECHANICS NEWDIR")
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
		var frames []forkFrame
		name := fmt.Sprintf("%d.json", k)
		kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(args[1], name))), &frames))
		m := forkFit(frames)
		// Calibrate a single hammer per key against the nine training attacks.
		refs := map[int]gapFeatures{}
		for _, r := range etiTrain[2] {
			refs[r] = gapMeasure(ix[k][r-1].decode(root, sr)[:opening])
		}
		best := math.Inf(1)
		initial := m
		for _, position := range []float64{.12, .15, .18, .21, .24, .27} {
			for _, hardness := range []float64{.5, 1, 2, 4, 8} {
				candidate := initial
				candidate.Hardness = hardness
				candidate.Position = position
				candidate.Gap *= forkParticipation(0, position) / forkParticipation(0, .18)
				e := forkNeutral()
				e.Position = position
				cost := 0.
				for _, r := range etiTrain[2] {
					v := refs[r].compare(gapMeasure(candidate.render(r, e)[:opening]))
					cost += v.attack + v.spectral
				}
				if cost < best {
					best, m = cost, candidate
				}
			}
		}
		fmt.Println(k, m)
		save(name, m)
		var rows []forkScore
		for _, r := range etiHeldRanks(etiFullJob(k)) {
			raw := ix[k][r-1].decode(root, sr)
			ref := gapMeasure(raw[:6*sr])
			for _, model := range []string{"linear", "pickup"} {
				e := forkNeutral()
				e.Position = m.Position
				if model == "linear" {
					e.Linear = 1
				}
				y := m.render(r, e)
				kit.Assert(kit.Finite(y) && kit.Peak(y) > 0, "invalid physical output")
				v := ref.compare(gapMeasure(y))
				rows = append(rows, forkScore{k, r, model, v.spectral, v.attack, v.envelope})
			}
		}
		save(fmt.Sprintf("%d-scores.json", k), rows)
	})
}

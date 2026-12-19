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

type resonatorParams struct {
	BarHz, BarLoss, Coupling  float64
	ExtraLoss, Glide, TipLoss float64
	Recontact                 bool
}

type resonatorPatch struct {
	Orbit orbitPatch
	// Change in fundamental frequency per normalized squared amplitude.
	Slopes   []float64
	Models   map[string]resonatorParams
	Repeated int
	LowHz    float64
}

// Average the nonlinear oscillator over its fast phase. The frequency
// correction and excess damping follow the remaining squared amplitude.
// Phase and amplitude are continuous across the 5 ms integration steps.
func resonatorFree(out []float64, m forkCoordinate, scale float64, p resonatorParams) {
	const block = sr / 200
	a, b := m.q, (m.v+m.decay*m.q)/m.omega
	energy := 1.
	for len(out) > 0 {
		n := min(block, len(out))
		omega := m.omega + 2*math.Pi*p.Glide*(energy-math.Exp(-3.6*m.decay))
		loss := m.decay + p.ExtraLoss*energy
		r := math.Exp(-loss / sr)
		s, c := math.Sincos(omega / sr)
		sc, cc := s*r, c*r
		q, next := scale*a, scale*(cc*a+sc*b)
		for i := range out[:n] {
			out[i] += q
			q, next = next, 2*cc*next-r*r*q
		}
		dt := float64(n) / sr
		s, c = math.Sincos(omega * dt)
		g := math.Exp(-loss * dt)
		a, b = g*(c*a+s*b), g*(c*b-s*a)
		energy *= g * g
		out = out[n:]
	}
}

func (m resonatorPatch) render(rank int, p resonatorParams, count *int) []float64 {
	return m.renderTine(rank, p, count, nil, 6*sr)
}
func (m resonatorPatch) renderTine(rank int, p resonatorParams, count *int, profile []tineMode, samples int) []float64 {
	return m.renderImpact(rank, p, count, profile, samples, nil)
}
func (m resonatorPatch) dynamicLoss(rank int, p resonatorParams) resonatorParams {
	f := m.Orbit.Fork
	a := f.at(rank)
	i := 0
	for i+2 < len(f.Anchors) && f.Anchors[i+1].Rank < rank {
		i++
	}
	t := float64(rank-f.Anchors[i].Rank) / float64(f.Anchors[i+1].Rank-f.Anchors[i].Rank)
	p.Glide *= m.Slopes[i] + t*(m.Slopes[i+1]-m.Slopes[i])
	p.ExtraLoss *= a.Speed * a.Speed
	return p
}
func (m resonatorPatch) renderImpact(rank int, p resonatorParams, count *int, profile []tineMode, samples int, tip *impactContact) []float64 {
	f := m.Orbit.Fork
	a := f.at(rank)
	field := m.Orbit.Fields["both"]
	p = m.dynamicLoss(rank, p)
	motion := func(split float64, n *int) []float64 {
		use := tip
		if split != 0 && tip != nil {
			use = &impactContact{Law: tip.Law, Shapes: tip.Shapes}
		}
		return impactMotion(a.Hz+split, f.Modes, a.Speed, f.Hardness, f.Position, f.Damping, p, n, profile, samples, use)
	}
	x, z := motion(0, count), motion(field.Split, nil)
	if tip != nil && tip.trace != nil && tip.trace.keepMotion {
		tip.trace.second = z
		tip.trace.motion = append([]float64(nil), x...)
	}
	field.pickup(x, x, z, f.Gap, 4)
	return x
}

// Restrict discovery and regression to the existing nine anchors. Use
// recurring low peaks as candidates only, not as evidence of provenance.
func (m *resonatorPatch) identify(frames []forkFrame) []float64 {
	var peaks []float64
	f := m.Orbit.Fork
	for _, a := range f.Anchors {
		var xx, xy float64
		for _, v := range frames {
			if v.Rank != a.Rank || v.LengthMS != 400 || v.F0 <= 0 {
				continue
			}
			t := float64(v.StartMS+200) / 1000
			x := math.Exp(-2*f.Damping*t) - math.Exp(-3.6*f.Damping)
			xx += x * x
			xy += x * (v.F0 - a.Hz)
			if v.StartMS > 600 {
				continue
			}
			for _, l := range v.Lines {
				if l.Hz > .45*v.F0 && l.Hz < min(.88*v.F0, v.F0-6) && l.DB > -61 {
					peaks = append(peaks, l.Hz)
				}
			}
		}
		m.Slopes = append(m.Slopes, xy/(.02+xx))
	}
	var centers []float64
	for len(peaks) >= 3 && len(centers) < 2 {
		var best []float64
		for _, hz := range peaks {
			var group []float64
			for _, v := range peaks {
				if math.Abs(v-hz) < 2 {
					group = append(group, v)
				}
			}
			if len(group) > len(best) {
				best = group
			}
		}
		if len(best) < 3 {
			break
		}
		center := kit.Median(best)
		centers = append(centers, center)
		peaks = slices.DeleteFunc(peaks, func(v float64) bool { return math.Abs(v-center) < 4 })
	}
	return centers
}

// Project a 400 ms low-sidelobe window onto a candidate sub-fundamental.
// The level is relative to opening RMS, with a -70 dB floor.
func resonatorLow(x []float64, hz float64) float64 {
	var re, im, sum float64
	const n = 2 * sr / 5
	for i, v := range x[sr/5 : sr/5+n] {
		a := 2 * math.Pi * float64(i) / n
		w := .35875 - .48829*math.Cos(a) + .14128*math.Cos(2*a) - .01168*math.Cos(3*a)
		si, co := math.Sincos(a * hz * n / sr)
		re += v * w * co
		im += v * w * si
		sum += w
	}
	return max(-70., 20*math.Log10(math.Sqrt2*math.Hypot(re, im)/(sum*kit.RMS(x[:opening]))))
}

type resonatorScore struct {
	forkScore
	TargetLow, RenderedLow float64
}

func (m *resonatorPatch) fit(centers []float64, refs []gapFeatures, levels []float64) {
	// Score the same temporal slices as the pickup study, plus the first
	// 100 ms at higher time resolution. Only use training strikes here.
	score := func(p resonatorParams) float64 {
		loss := 0.
		for j, a := range m.Orbit.Fork.Anchors {
			y := m.render(a.Rank, p, nil)
			loss += resonatorLoss(refs[j], resonatorFeatures(y))
			// Give the weak low mode a separate vote so it is not masked by
			// the gain of the fundamental in the whole-spectrum criterion.
			loss += .10 * math.Abs(levels[j]-resonatorLow(y, centers[0]))
		}
		return loss
	}
	selectBest := func(start resonatorParams, variants []resonatorParams) resonatorParams {
		best := score(start)
		for _, p := range variants {
			if v := score(p); v < best {
				best, start = v, p
			}
		}
		return start
	}
	bar := func(p resonatorParams) resonatorParams {
		var variants []resonatorParams
		for _, hz := range centers {
			for _, loss := range []float64{2, 5, 10} {
				for _, coupling := range []float64{1, 2, 4, 7, 10} {
					q := p
					q.BarHz, q.BarLoss, q.Coupling = hz, loss, coupling
					variants = append(variants, q)
				}
			}
		}
		return selectBest(p, variants)
	}
	dynamics := func(p resonatorParams) resonatorParams {
		var variants []resonatorParams
		for _, loss := range []float64{-.05, -.02, 0, .02, .06, .15} {
			for _, glide := range []float64{0, .2, .5, 1} {
				q := p
				q.Glide, q.ExtraLoss = glide, loss
				variants = append(variants, q)
			}
		}
		return selectBest(p, variants)
	}
	hammer := func(p resonatorParams) resonatorParams {
		var variants []resonatorParams
		for _, loss := range []float64{.05, .1, .2, .6, 1.2, 2.4} {
			q := p
			q.TipLoss, q.Recontact = loss, true
			variants = append(variants, q)
		}
		return selectBest(p, variants)
	}
	base := resonatorParams{}
	coupled := bar(base)
	moving := dynamics(base)
	tip := hammer(base)
	both := hammer(bar(moving))
	m.Models = map[string]resonatorParams{"original": base, "bar": coupled, "dynamic": moving, "tip": tip, "both": both}
}

func resonatorFeatures(x []float64) gapFeatures {
	y := kit.Scaled(x, 1/kit.RMS(x[:opening]))
	v := gapFeatures{attack: gapSpectrum(y[:sr/10], 512)}
	w := kit.Hann(orbitSize)
	for _, start := range orbitStarts {
		for _, z := range kit.RFFT(kit.Windowed(y[start:start+orbitSize], w), orbitSize)[:orbitSize/4] {
			v.spectrum = append(v.spectrum, math.Hypot(real(z), imag(z)))
		}
	}
	return v
}
func resonatorLoss(ref, y gapFeatures) float64 {
	return gapRelative(ref.spectrum, y.spectrum) + .25*gapRelative(ref.attack, y.attack)
}

func etiResonator(args []string) {
	kit.Args(args, 4, 4, "eti-resonator ZIP MECHANICS ORBIT NEWDIR")
	root := workspace(args[3])
	kit.Check(os.Mkdir(root, 0700))
	z := kit.Must(zip.OpenReader(args[0]))
	defer z.Close()
	ix := etiCatalog(&z.Reader)
	save := func(name string, v any) {
		kit.Check(os.WriteFile(filepath.Join(root, name), kit.Must(json.Marshal(v)), 0600))
	}
	kit.Parallel(3, 3, func(i int) {
		k := etiDiagnosisKeys[i]
		var m resonatorPatch
		var frames []forkFrame
		name := fmt.Sprintf("%d.json", k)
		kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(args[1], name))), &frames))
		kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(args[2], name))), &m.Orbit))
		centers := m.identify(frames)
		kit.Assert(len(centers) > 0, "no recurring low modes")
		var levels []float64
		var refs []gapFeatures
		for _, a := range m.Orbit.Fork.Anchors {
			x := ix[k][a.Rank-1].decode(root, sr)
			refs = append(refs, resonatorFeatures(x))
			levels = append(levels, resonatorLow(x, centers[0]))
		}
		m.LowHz = centers[0]
		m.fit(centers, refs, levels)
		for r := 1; r <= 42; r++ {
			var count int
			m.render(r, resonatorParams{Recontact: true}, &count)
			if count > 1 {
				m.Repeated++
			}
		}
		fmt.Println(k, centers, m.Slopes, m.Models, m.Repeated)
		save(name, m)
		var rows []resonatorScore
		for _, r := range etiHeldRanks(etiFullJob(k)) {
			raw := ix[k][r-1].decode(root, sr)
			ref := gapMeasure(raw[:6*sr])
			for _, model := range []string{"original", "bar", "dynamic", "tip", "both"} {
				y := m.render(r, m.Models[model], nil)
				kit.Assert(kit.Finite(y) && kit.Peak(y) > 0, "invalid resonator output")
				v := ref.compare(gapMeasure(y))
				rows = append(rows, resonatorScore{forkScore{k, r, model, v.spectral, v.attack, v.envelope}, resonatorLow(raw, centers[0]), resonatorLow(y, centers[0])})
			}
		}
		save(fmt.Sprintf("%d-scores.json", k), rows)
	})
}

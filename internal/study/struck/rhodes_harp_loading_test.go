package struck

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Compare the analytic voltage and dissipation with independent angular
// quadrature of the flux and its derivative, including large excursions.
func TestHarpGradient(t *testing.T) {
	const n = 4096
	for _, a := range []float64{.01, .5, 1, 3, 5, 8} {
		for _, off := range []float64{0, .29655333, .7} {
			var want [40]float64
			var g float64
			for i := range n {
				p := turn * (float64(i) + .5) / n
				u := off + a*math.Cos(p)
				flux := 1 / (1 + u*u)
				g += math.Pow(-2*u*flux*flux*math.Sin(p), 2) / n
				for j := range want {
					h := float64(j + 1)
					want[j] += h * flux * math.Cos(h*p) / n
				}
			}
			got := harpVoltage(a, off)
			for i, y := range want {
				if math.Abs(got[i]-y) > 1e-10 {
					t.Fatal(a, off, i, got[i], y)
				}
			}
			if v := harpGradient(a, off); math.Abs(v-g) > 1e-9 {
				t.Fatal(a, off, v, g)
			}
		}
	}
}

func TestHarpEnvelope(t *testing.T) {
	m := fluxMotion{start: 3.3, linear: .09, quadratic: .004, offset: .3, scale: 1}
	for _, law := range []fluxLoad{{}, {magnetic: .4}} {
		a, b := m.start, m.start
		for i := range 600 {
			prev := a
			a = m.advance(a, .01, law)
			for range 4 {
				b = m.advance(b, .0025, law)
			}
			if !(a > 0 && a < prev && math.Abs(a/b-1) < 1e-6) {
				t.Fatal(i, a, b)
			}
			if law.magnetic == 0 {
				r := math.Exp(-m.linear * float64(i+1) * .01)
				want := m.start * r / math.Sqrt(1+m.quadratic*m.start*m.start*(1-r*r)/m.linear)
				if math.Abs(a/want-1) > 1e-6 {
					t.Fatal(i, a, want)
				}
			}
		}
	}
}

// W converts normalized displacement to the convention used by the
// handoff. For an incident velocity scale of 1 m/s, W is in metres.
// The excited coil sees the other parallel coils as a return path.
// Drop current through the external load in this limiting experiment.
func fluxParameters(s lowStrike, h mountHandoff) fluxMotion {
	m := h.state[0]
	mode := s.Voice.v.modes[0]
	o := s.Voice.m.Tine.Base.Orbit
	field := o.Fields["both"]
	kit.Assert(field.Width == 0 && field.Focus == 0 && field.Gap == 1 && s.Voice.v.primary[0] == 1, "requires inverse point field")
	w := .5 * forkParticipation(0, .18) * o.Fork.Gap / m.omega
	scale := math.Pow(mode.Tip/w, 2) * (2. / 3)
	if s.Key < 32 {
		scale *= .75 / (2. / 3)
	}
	pitch := math.Log(m.omega / (turn * 110))
	return fluxMotion{
		start: math.Hypot(m.q, (m.v+m.decay*m.q)/m.omega) / w, linear: m.decay, quadratic: m.energyLoss * math.Pow(m.omega*w, 2),
		offset: field.Offset, scale: scale, release: h.TimeMS / 1000,
		tine: s.Loss.Tine110 * math.Exp(s.Loss.Slope*pitch) * mode.strain.Tine, logPitch: pitch,
	}
}

type fluxTarget struct {
	m   fluxMotion
	low [identEarly][5]float64
}

func measureFluxTarget(m fluxMotion, key int, rec []float64, fft func([]float64) []float64) fluxTarget {
	target := fluxTarget{m: m}
	var first float64
	for j := range identEarly {
		center := (3 + 2*j) * sr / 10
		r := identMeasure(fft(rec[center-4096:]), kit.PitchHz(key))
		if j == 0 {
			first = r.level
		}
		for h := range target.low[j] {
			target.low[j][h] = r.low[h] * kit.FromDB(r.level-first)
		}
	}
	return target
}

func fluxObjective(train []fluxTarget, law fluxLoad) float64 {
	var total float64
	for _, s := range train {
		a, last := s.m.start, s.m.release
		var first [5]float64
		var norm float64
		for i, ref := range s.low {
			t := .3 + .2*float64(i)
			steps := 1 // The nonmagnetic update is analytic.
			if law.magnetic != 0 {
				steps = 10
			}
			dt := (t - last) / float64(steps)
			for range steps {
				a = s.m.advance(a, dt, law)
			}
			last = t
			v := harpVoltage(a, s.m.offset)
			if i == 0 {
				norm = kit.Norm(v[:5])
				for j := range first {
					first[j] = math.Abs(v[j]) / norm
				}
				continue
			}
			for j, y := range ref {
				d := math.Abs(v[j])/norm - first[j] - (y - s.low[0][j])
				total += d * d
			}
		}
	}
	return math.Sqrt(total / float64(len(train)*(identEarly-1)))
}

// One coefficient per mechanism. Always include the zero-change case.
func fitFluxLoad(train []fluxTarget, kind string) fluxLoad {
	var best fluxLoad
	score := fluxObjective(train, best)
	for step := .1; step >= .00039; step /= 4 {
		center := best
		for i := -9; i <= 9; i++ {
			x := center
			d := float64(i) * step
			switch kind {
			case "constant":
				x.constant += d
			case "magnetic":
				x.magnetic += d
			case "slope":
				x.linearTilt += d
				x.energyTilt += d
			default:
				panic(kind)
			}
			if x.constant < 0 || x.magnetic < 0 || math.Abs(x.linearTilt) > .89 {
				continue
			}
			if y := fluxObjective(train, x); y < score {
				score, best = y, x
			}
		}
	}
	return best
}

// Replace only the carrier's free envelope. Retain its actual phase,
// all other modes, and every contact sample. Linear interpolation in
// log amplitude matches the original 5 ms propagation blocks.
func fluxProject(x, fund []float64, m fluxMotion, law fluxLoad) []float64 {
	y := append([]float64(nil), x...)
	a, base := m.start, m.start
	for i := int(math.Round(m.release * sr)); i < len(y); {
		n := min(sr/200, len(y)-i)
		dt := float64(n) / sr
		next, nextBase := m.advance(a, dt, law), m.advance(base, dt, fluxLoad{})
		g := a / base
		ratio := math.Pow(next/nextBase/g, 1/float64(n))
		for j := i; j < i+n; j++ {
			y[j] += (g - 1) * fund[j]
			g *= ratio
		}
		a, base = next, nextBase
		i += n
	}
	return y
}

func TestLowFluxDecay(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_DECAY") != "1" {
		t.Skip()
	}
	panel := harpPanel(root)
	motions := make([]fluxMotion, len(panel))
	var scale float64
	for i, s := range panel {
		h, _ := lowMechanical(s, 0)
		m := fluxParameters(s, h.Handoff)
		motions[i] = m
		if s.Key == 45 {
			scale = m.scale * harpGradient(1, m.offset)
		}
	}
	var train []fluxTarget
	fft := etiPowerWindow(8192, 16384)
	for i, s := range panel {
		motions[i].scale /= scale
		if s.Split != "train" || s.Rank < 30 {
			continue
		}
		train = append(train, measureFluxTarget(motions[i], s.Key, kit.ReadF32(s.path()), fft))
	}
	kit.Assert(len(train) == 144, "training size")
	names := []string{"wired", "constant", "magnetic", "slope"}
	laws := make([]fluxLoad, len(names))
	params := [][]string{strings.Fields("key rank method constant magnetic tilt training_rms")}
	for j, name := range names {
		if j > 0 {
			laws[j] = fitFluxLoad(train, name)
		}
		l := laws[j]
		err := fluxObjective(train, l)
		t.Log(name, l, err)
		params = append(params, phaseRow(0, 0, name, l.constant, l.magnetic, l.linearTilt, err))
	}
	batch := make([][][]string, len(panel))
	kit.Parallel(len(panel), 6, func(i int) {
		s := panel[i]
		rec := kit.ReadF32(s.path())
		tr, o := lowMechanical(s, len(rec))
		fund := lowFundamental(tr, s.Voice.v)
		fft := etiPowerWindow(8192, 16384)
		analyze := panelAnalyzer(decayStarts...)
		ref := analyze(rec)
		for j, law := range laws {
			y := harpRead(o, fluxProject(tr.x, fund, motions[i], law), 1)
			z := decayMetric(ref, analyze(y))
			p := kit.Power(y[:opening])
			vals := []float64{stageSpectral(z), z.Attack, z.Late}
			for _, b := range decayFrames(y, s.Key, false, fft) {
				for _, v := range b {
					vals = append(vals, 10*math.Log10(max(1e-20, v/p)))
				}
			}
			batch[i] = append(batch[i], phaseRow(s.Key, s.Rank, names[j], vals...))
		}
	})
	header := strings.Fields("key rank method broadband attack late")
	for _, w := range []string{"05", "21", "39", "55"} {
		for _, band := range strings.Fields("low h6_12 h13_24 h25_40 band_2_6k h1") {
			header = append(header, band+"_"+w)
		}
	}
	rows := [][]string{header}
	for _, v := range batch {
		rows = append(rows, v...)
	}
	writeGapCSV(filepath.Join(root, "harp-loading.csv"), rows)
	writeGapCSV(filepath.Join(root, "harp-loading-fit.csv"), params)
}

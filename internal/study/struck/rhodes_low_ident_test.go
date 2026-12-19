package struck

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"gonum.org/v1/gonum/mat"
)

const identEarly = 10

type identFrame struct {
	sec, hz, h1, level, physical float64
	spectrum, low                poleSpectrum
}
type identTake struct {
	key, rank int
	split     string
	frames    []identFrame
}

func identLow(a poleSpectrum) poleSpectrum {
	clear(a[5:])
	a.normalize()
	return a
}
func identDiff(a, b poleSpectrum, n int) float64 {
	var sum float64
	for i := range n {
		d := a[i] - b[i]
		sum += d * d
	}
	return sum
}

// Locate the strongest harmonic comb using only H1–5. H6–12 never
// affect pitch, inversion or field selection. Use disjoint 171 ms
// Hann windows. Keep unscaled file levels for within-key comparisons.
func identMeasure(power []float64, nominal float64) identFrame {
	bin := float64(sr) / (2 * float64(len(power)-1))
	best, hz := -1., nominal
	for i := -80; i <= 80; i++ {
		f := nominal * math.Exp2(float64(i)/1200)
		var score float64
		for h := 1; h <= 5; h++ {
			u := float64(h) * f / bin
			j := int(u)
			score += power[j] + (u-float64(j))*(power[j+1]-power[j])
		}
		if score > best {
			best, hz = score, f
		}
	}
	var s poleSpectrum
	for h := range s {
		center := float64(h+1) * hz
		width := min(.35*hz, 14+.003*center)
		i, j := int(math.Ceil((center-width)/bin)), int(math.Ceil((center+width)/bin))
		// At the top of the keyboard some of H6–12 cross Nyquist.
		if j > len(power) {
			break
		}
		s[h] = math.Sqrt(kit.Sum(power[i:j]))
	}
	m := identFrame{hz: hz, h1: kit.DB20(max(1e-12, s[0])), level: kit.DB20(max(1e-12, kit.Norm(s[:5]))), low: identLow(s)}
	s.normalize()
	m.spectrum = s
	return m
}

func identPanel(root string) []identTake {
	p, law := circuitParams(root)
	panel := lowPanel()
	takes := make([]identTake, len(panel))
	kit.Parallel(73, 6, func(index int) {
		k := index + 28
		var u stagedVoice
		fft := etiPowerWindow(8192, 16384)
		for i, s := range panel {
			if k != s.Key {
				continue
			}
			if u.v.modes == nil {
				u.v, u.m, u.q, _ = p.voice(k, 48)
			}
			s.Voice, s.Loss = u, law
			tr, orbit := lowMechanical(s, opening)
			x := kit.ReadF32(s.path())
			floor := kit.DB20(kit.RMS(x[:opening])) - 45
			a := identTake{k, s.Rank, s.Split, nil}
			for j := range 28 {
				center := (3 + 2*j) * sr / 10
				if center+4096 > len(x) {
					break
				}
				m := identMeasure(fft(x[center-4096:]), kit.PitchHz(k))
				if m.level < floor {
					break
				}
				m.sec = float64(center) / sr
				m.physical = math.Sqrt(phaseEnergy(tr.Handoff, 1, m.sec)) * u.v.primary[0] / (.5 * forkParticipation(0, .18) * orbit.Fork.Gap)
				a.frames = append(a.frames, m)
			}
			takes[i] = a
		}
	})
	return takes
}

// A positive even flux kernel of unit width, offset from rest.
// Voltage is the time derivative of flux, so coefficient h is
// weighted by h. Absolute displacement and field scale are confounded.
type identField struct{ exponent, offset float64 }

const identCount = 451

type identLibrary struct {
	field     identField
	full, low [identCount]poleSpectrum
}

func identIndex(logAmp float64) int { return max(0, min(identCount-1, int(math.Round(logAmp*50))+325)) }
func identLog(j int) float64        { return float64(j-325) / 50 }
func identBuild(f identField) *identLibrary {
	g := &identLibrary{field: f}
	const n = 256
	var cos [n]poleSpectrum
	for i := range cos {
		for h := range cos[i] {
			cos[i][h] = math.Cos(turn * (float64(i) + .5) * float64(h+1) / n)
		}
	}
	for j := range g.full {
		a := math.Exp(identLog(j))
		s := &g.full[j]
		for _, c := range cos {
			x := f.offset + a*c[0]
			y := math.Pow(1+x*x, -f.exponent)
			for h := range s {
				s[h] += y * c[h]
			}
		}
		for h := range s {
			s[h] = float64(h+1) * math.Abs(s[h])
		}
		s.normalize()
		g.low[j] = identLow(*s)
	}
	return g
}

// Fit a non-increasing exponential excursion from early low harmonics.
// Precompute the per-frame distances to handle multiple branches
// of the inverse map without greedy phase or amplitude unwrapping.
type identDecay struct{ logStart, loss float64 }

func (d identDecay) at(t float64) float64 { return d.logStart - d.loss*(t-.3) }
func (g *identLibrary) infer(frames []identFrame) (identDecay, float64) {
	var err [identEarly][identCount]float64
	for i, x := range frames[:identEarly] {
		for j := range g.low {
			err[i][j] = identDiff(g.low[j], x.low, 5)
		}
	}
	best := math.Inf(1)
	var d identDecay
	for j := 50; j < identCount; j++ {
		for r := 0; r <= 100; r++ {
			cost := 0.
			for i := range identEarly {
				idx := j - (r*i+2)/5
				if idx < 0 {
					cost = math.Inf(1)
					break
				}
				cost += err[i][idx]
				if cost >= best {
					break
				}
			}
			if cost < best {
				best = cost
				d = identDecay{identLog(j), float64(r) * .02}
			}
		}
	}
	return d, best / identEarly
}

func identTraining(a identTake) bool { return a.split == "train" && a.rank >= 30 }
func identCalibrate(takes []identTake, root string) *identLibrary {
	var fields []identField
	for _, p := range []float64{.25, .5, .75, 1, 1.25, 1.5, 2, 3} {
		for _, off := range []float64{.05, .1, .15, .2, .25, .3, .35, .4, .5, .65, .8, 1, 1.25} {
			fields = append(fields, identField{p, off})
		}
	}
	costs := make([]float64, len(fields))
	kit.Parallel(len(fields), 6, func(i int) {
		g := identBuild(fields[i])
		n := 0
		for _, a := range takes {
			if !identTraining(a) {
				continue
			}
			_, c := g.infer(a.frames)
			costs[i] += c
			n++
		}
		kit.Assert(n == 144, "missing identification strikes")
		costs[i] = 100 * math.Sqrt(costs[i]/float64(n))
	})
	rows := [][]string{strings.Fields("exponent offset train_low_error")}
	best := 0
	for i, v := range costs {
		rows = append(rows, strings.Fields(fmt.Sprintln(fields[i].exponent, fields[i].offset, v)))
		if v < costs[best] {
			best = i
		}
	}
	writeGapCSV(filepath.Join(root, "kernel.csv"), rows)
	fmt.Println("training", fields[best], costs[best])
	return identBuild(fields[best])
}

// Shared register prediction trained solely on fitted bass openings.
func identPredict(takes []identTake, ds []identDecay) func(identTake) identDecay {
	var x, y []float64
	features := func(a identTake) []float64 { return []float64{1, float64(a.key-40) / 12, float64(a.rank-36) / 6} }
	for i, a := range takes {
		if !identTraining(a) {
			continue
		}
		x = append(x, features(a)...)
		y = append(y, ds[i].logStart, ds[i].loss)
	}
	n := len(y) / 2
	var b mat.Dense
	kit.Check(b.Solve(mat.NewDense(n, 3, x), mat.NewDense(n, 2, y)))
	fmt.Println("log excursion and loss", mat.Formatted(&b))
	return func(a identTake) identDecay {
		var d identDecay
		for j, f := range features(a) {
			d.logStart += b.At(j, 0) * f
			d.loss += b.At(j, 1) * f
		}
		d.loss = max(0., d.loss)
		return d
	}
}

// Match a distinct rank on the same key. Compare the upper-harmonic
// share against that same donor at the target time. Only use reference
// donors from the non-reserved ranks, even on a wholly withheld key.
func identCross(takes []identTake, root string) {
	rows := [][]string{strings.Fields("key rank split sec match donor_rank donor_sec mismatch target_high matched_high same_time_high")}
	for _, a := range takes {
		if a.key >= 52 || a.rank < 30 {
			continue
		}
		for j, m := range a.frames {
			for _, kind := range []string{"h1", "level", "shape"} {
				var r int
				var matched, same identFrame
				best := math.Inf(1)
				for _, b := range takes {
					if b.key != a.key || b.rank == a.rank || b.rank < 30 || b.split == "both" || b.split == "rank" || len(b.frames) <= j {
						continue
					}
					for _, u := range b.frames {
						if math.Abs(u.sec-m.sec) < .59 {
							continue
						}
						d := math.Abs(u.h1 - m.h1)
						if kind == "level" {
							d = math.Abs(u.level - m.level)
						}
						if kind == "shape" {
							d = math.Sqrt(identDiff(u.low, m.low, 5))
						}
						if d < best {
							best, r, matched, same = d, b.rank, u, b.frames[j]
						}
					}
				}
				if r == 0 {
					continue
				}
				high := func(f identFrame) float64 { return kit.Norm(f.spectrum[5:]) }
				row := phaseRow(a.key, a.rank, a.split, m.sec, float64(r), matched.sec, best, high(m), high(matched), high(same))
				rows = append(rows, append(row[:4:4], append([]string{kind}, row[4:]...)...))
			}
		}
	}
	writeGapCSV(filepath.Join(root, "cross.csv"), rows)
}

func TestLowIdentify(t *testing.T) {
	parent := os.Getenv("LOW_ROOT")
	if parent == "" {
		t.Skip()
	}
	root := filepath.Join(parent, "identification-paired")
	kit.Check(os.Mkdir(root, 0700))
	takes := identPanel(parent)
	identCross(takes, root)
	p, _ := circuitParams(parent)
	original := identBuild(identField{1, p.Offset})
	g := identCalibrate(takes, root)
	ds := make([]identDecay, len(takes))
	fixed := make([]identDecay, len(takes))
	for i, a := range takes {
		if len(a.frames) >= identEarly {
			ds[i], _ = g.infer(a.frames)
			fixed[i], _ = original.infer(a.frames)
		}
	}
	predict := identPredict(takes, ds)
	predictFixed := identPredict(takes, fixed)
	frames := [][]string{strings.Fields("key rank split sec hz h1_dbfs low_dbfs high_share h2_h1_db h3_h1_db h4_h1_db h5_h1_db h6to12_h1_db model_amp inferred_amp local_amp")}
	rows := [][]string{strings.Fields("key rank split method n early_low_error early_high_error late_low_error late_high_error late_full_error amp_300ms loss_per_s")}
	for i, a := range takes {
		if len(a.frames) <= identEarly {
			continue
		}
		d := ds[i]
		pred := predict(a)
		physical := identDecay{math.Log(a.frames[0].physical), math.Log(a.frames[0].physical/a.frames[9].physical) / 1.8}
		for _, m := range a.frames {
			best, j := math.Inf(1), 0
			for h, v := range g.low {
				if c := identDiff(m.low, v, 5); c < best {
					best, j = c, h
				}
			}
			high := kit.Norm(m.spectrum[5:])
			vals := []float64{m.sec, m.hz, m.h1, m.level, high}
			for _, h := range append(m.spectrum[1:5:5], high) {
				vals = append(vals, kit.DB20(max(h, 1e-12)/max(m.spectrum[0], 1e-12)))
			}
			vals = append(vals, m.physical, math.Exp(d.at(m.sec)), math.Exp(identLog(j)))
			frames = append(frames, phaseRow(a.key, a.rank, a.split, vals...))
		}
		for _, model := range []struct {
			name string
			lib  *identLibrary
			d    identDecay
		}{
			{"physical", original, physical},
			{"fixed_inferred", original, fixed[i]},
			{"shared_inferred", g, d},
			{"fixed_predicted", original, predictFixed(a)},
			{"shared_predicted", g, pred},
			{"persistence", nil, identDecay{}},
		} {
			var sums [5]float64
			for j, m := range a.frames {
				s := a.frames[identEarly-1].spectrum
				if model.lib != nil {
					logA := model.d.at(m.sec)
					if model.name == "physical" {
						logA = math.Log(m.physical)
					}
					s = model.lib.full[identIndex(logA)]
				}
				low := identDiff(identLow(s), m.low, 5)
				high := math.Pow(kit.Norm(s[5:])-kit.Norm(m.spectrum[5:]), 2)
				if j < identEarly {
					sums[0] += low
					sums[1] += high
				} else {
					sums[2] += low
					sums[3] += high
					sums[4] += s.distance(m.spectrum)
				}
			}
			n := len(a.frames) - identEarly
			vals := []float64{float64(n)}
			for j, v := range sums {
				count := n
				if j < 2 {
					count = identEarly
				}
				vals = append(vals, 100*math.Sqrt(v/float64(count)))
			}
			vals = append(vals, math.Exp(model.d.logStart), model.d.loss)
			if model.name == "persistence" {
				vals[1], vals[2], vals[6], vals[7] = math.NaN(), math.NaN(), math.NaN(), math.NaN()
			}
			row := phaseRow(a.key, a.rank, a.split, vals...)
			rows = append(rows, append(row[:3:3], append([]string{model.name}, row[3:]...)...))
		}
	}
	writeGapCSV(filepath.Join(root, "frames.csv"), frames)
	writeGapCSV(filepath.Join(root, "forecast.csv"), rows)
}

func TestIdentHarmonics(t *testing.T) {
	fft := etiPowerWindow(8192, 16384)
	for _, hz := range []float64{41.2, 110, 740} {
		x := make([]float64, 8192)
		for i := range x {
			w := turn * hz * float64(i) / sr
			x[i] = math.Sin(w) + .5*math.Sin(3*w) + .25*math.Sin(7*w)
		}
		f := identMeasure(fft(x), hz)
		g := identMeasure(fft(kit.Scaled(x, .1)), hz)
		if math.Abs(f.spectrum[6]/f.spectrum[0]-.25) > .004 || math.Abs(f.low[2]/f.low[0]-.5) > .004 || math.Abs(f.h1-g.h1-20) > 1e-6 || f.spectrum.distance(g.spectrum) > 1e-12 {
			t.Fatal(hz, f, g)
		}
	}
}

func TestIdentForecastBlind(t *testing.T) {
	g := identBuild(identField{.75, .4})
	d := identDecay{.76, .3}
	var frames []identFrame
	for i := range 28 {
		sec := .3 + .2*float64(i)
		s := g.full[identIndex(d.at(sec))]
		frames = append(frames, identFrame{sec: sec, low: identLow(s), spectrum: s})
	}
	fit, cost := g.infer(frames)
	if fit != d || cost > 1e-20 {
		t.Fatal(fit, cost)
	}
	for i := range frames {
		if i >= identEarly {
			frames[i] = identFrame{}
			continue
		}
		clear(frames[i].spectrum[5:])
		frames[i].low = identLow(frames[i].spectrum)
	}
	if b, c := g.infer(frames); b != fit || c != cost {
		t.Fatal(b, c)
	}
}

func TestLowIdentifyReport(t *testing.T) {
	parent := os.Getenv("LOW_ROOT")
	if parent == "" {
		t.Skip()
	}
	root := filepath.Join(parent, "identification-paired")
	data := lowReadCSV(root, "forecast.csv")
	cross := lowReadCSV(root, "cross.csv")
	type group struct {
		name                string
		lo, hi, first, last int
		split               string
	}
	groups := []group{{"held", 28, 51, 30, 42, ""}, {"both", 28, 51, 30, 42, "both"}, {"low", 28, 39, 30, 42, ""}, {"loud_low", 28, 39, 39, 42, ""}, {"loud_next", 40, 51, 39, 42, ""}, {"soft", 28, 51, 6, 24, ""}, {"upper", 52, 100, 30, 42, ""}, {"upper_soft", 52, 100, 6, 24, ""}}
	summary := [][]string{strings.Fields("group method n median_high_error median_full_error wins median_amp median_loss")}
	match := [][]string{strings.Fields("group common_windows h1_mae level_mae shape_mae same_time_mae")}
	for _, g := range groups {
		accept := func(r []string) bool {
			k, v := int(lowFloat(r[0])), int(lowFloat(r[1]))
			return k >= g.lo && k <= g.hi && v >= g.first && v <= g.last && r[2] != "train" && (g.split == "" || g.split == r[2])
		}
		scores := map[string]float64{}
		for _, r := range data {
			if accept(r) && r[3] == "physical" {
				scores[r[0]+"/"+r[1]] = lowFloat(r[9])
			}
		}
		for _, method := range strings.Fields("physical fixed_inferred shared_inferred fixed_predicted shared_predicted persistence") {
			var stats [4][]float64
			wins := 0
			for _, r := range data {
				if !accept(r) || r[3] != method {
					continue
				}
				for j := range stats {
					stats[j] = append(stats[j], lowFloat(r[8+j]))
				}
				if lowFloat(r[9]) < scores[r[0]+"/"+r[1]] {
					wins++
				}
			}
			if len(stats[0]) != len(scores) {
				t.Fatal(g, method)
			}
			summary = append(summary, strings.Fields(fmt.Sprintln(g.name, method, len(scores), kit.Median(stats[0]), kit.Median(stats[1]), wins, kit.Median(stats[2]), kit.Median(stats[3]))))
		}
		var errors [4]float64
		n := 0
		for i := 0; i < len(cross); i += 3 {
			a, b, c := cross[i], cross[i+1], cross[i+2]
			if !accept(a) {
				continue
			}
			if a[4] != "h1" || b[4] != "level" || c[4] != "shape" || !slices.Equal(a[:4], b[:4]) || !slices.Equal(a[:4], c[:4]) {
				t.Fatal("unpaired windows", i)
			}
			if lowFloat(a[7]) > .5 || lowFloat(b[7]) > .5 || lowFloat(c[7]) > .1 {
				continue
			}
			for j, r := range [][]string{a, b, c} {
				if r[5] == r[1] || math.Abs(lowFloat(r[3])-lowFloat(r[6])) < .59 {
					t.Fatal("not a distinct strike and time")
				}
				errors[j] += math.Abs(lowFloat(r[8]) - lowFloat(r[9]))
			}
			errors[3] += math.Abs(lowFloat(c[8]) - lowFloat(c[10]))
			n++
		}
		if n > 0 {
			row := []string{g.name, fmt.Sprint(n)}
			for _, x := range errors {
				row = append(row, fmt.Sprint(100*x/float64(n)))
			}
			match = append(match, row)
		}
	}
	writeGapCSV(filepath.Join(root, "summary.csv"), summary)
	writeGapCSV(filepath.Join(root, "matched.csv"), match)
}

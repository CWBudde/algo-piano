package main

import (
	"fmt"
	"math"
	"math/cmplx"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Why does the fundamental of 93 fade faster the louder it is struck? After
// 0.85 s it has fallen by 14 dB at pp, 21 at mf and 29 at ff. Two answers.
//
//	mixture  the tones decay alike at any loudness, but a loud strike
//	         excites them in other proportions
//	loss     the proportions stay, but a loud strike decays faster
//	same     neither, as a control
//
// Describe the band around the fundamental by decaying tones, as in
// treble_tones_test.go. More freedom always fits better, so compare
// predictions. One microphone hears all three strikes and the other only pp.
// Predict mf and ff in the other one. Nothing is fitted to them.
//
//	mixture  the share of each tone changes from pp as in the first microphone
//	loss     all tones decay faster by a factor and by a rate that the first
//	         microphone shows, both levels grow alike
//	same     only the common level and phase change
//
// All three may also shift the pitch of a strike, because the tuning can
// drift between recordings. Both microphones take turns, with three tones
// for the three wires and with six.
//
// The error is that of the predicted band relative to its size, averaged as
// root mean square over both microphones and mf and ff. An answer holds on 93
// if with three tones and with six its error is at most fadeLess of that of
// same and at most fadeAhead of that of the other answer. If none does, the
// question stays open. The rule was fixed before the first measurement and
// after trials on artificial notes. The other keys decide nothing. A first
// run was stopped on 88, before 93, because loss fitted worse there than same,
// which it contains. Its search now also starts from the fits of same.
//
// Loss that falls as a note gets softer would act within a strike as well.
// This test only knows one factor per strike.
const (
	fadeLess   = .7
	fadeAhead  = .8
	fadeStarts = 240
)

var (
	fadeModels = []string{"same", "loss", "mixture"}
	fadeCounts = []int{3, 6}
)

// fadeStrike is how a loud strike differs from pp.
type fadeStrike struct {
	shift, faster, extra float64 // Hz, factor, per second
	gain                 complex128
}

func fadeShifted(tones []tone, s fadeStrike) []tone {
	out := slices.Clone(tones)
	for i := range out {
		out[i].Offset += s.shift
		out[i].Decay = out[i].Decay*s.faster + s.extra
	}
	return out
}

// fadeTake is one microphone of one strike with the weight of the distance.
type fadeTake struct {
	y []complex128 // weighted
	w []float64
}

func (b fadeTake) size() float64 { return math.Sqrt(real(inner(b.y, b.y))) }

func fadeOf(b tonesBand, mic int) fadeTake {
	y := make([]complex128, len(b.weight))
	for i, w := range b.weight {
		y[i] = b.y[mic][i] * complex(w, 0)
	}
	return fadeTake{y, b.weight}
}

func (b fadeTake) columns(tones []tone) [][]complex128 {
	out := make([][]complex128, len(tones))
	for i, p := range tones {
		out[i] = p.column(len(b.w))
		for j, w := range b.w {
			out[i][j] *= complex(w, 0)
		}
	}
	return out
}

// fadeLevels finds the best common levels for stacked takes.
func fadeLevels(q [][]complex128, y []complex128) (level, rest []complex128) {
	n := len(q)
	r := make([][]complex128, n)
	for i := range q {
		q[i], r[i] = slices.Clone(q[i]), make([]complex128, i+1)
		for range 2 {
			for j := range i {
				a := inner(q[j], q[i])
				r[i][j] += a
				for k := range q[i] {
					q[i][k] -= a * q[j][k]
				}
			}
		}
		size := math.Max(1e-12, math.Sqrt(real(inner(q[i], q[i]))))
		r[i][i] = complex(size, 0)
		for k := range q[i] {
			q[i][k] /= complex(size, 0)
		}
	}
	level, rest = make([]complex128, n), slices.Clone(y)
	for i := range q {
		level[i] = inner(q[i], rest)
		for k := range rest {
			rest[k] -= level[i] * q[i][k]
		}
	}
	for i := n - 1; i >= 0; i-- {
		level[i] /= r[i][i]
		for j := range i {
			level[j] -= r[i][j] * level[i]
		}
	}
	return
}

// fadeFit holds what the fit may read: all strikes of one microphone and pp
// of the other.
type fadeFit struct {
	model string
	count int
	hz    float64
	first [3]fadeTake
	other fadeTake
}

// split reads the search point. Tones come first, then two loud strikes.
func (f *fadeFit) split(x []float64) ([]tone, [3]fadeStrike) {
	s := [3]fadeStrike{{faster: 1, gain: 1}}
	for l := 1; l < 3; l++ {
		p := x[2*f.count+5*(l-1):]
		s[l] = fadeStrike{shift: f.hz * (math.Exp2(3*math.Sin(p[0])/1200) - 1), faster: 1, gain: 1}
		if f.model != "mixture" {
			s[l].gain = cmplx.Rect(math.Exp(p[1])*f.first[l].size()/f.first[0].size(), p[2])
		}
		if f.model == "loss" {
			s[l].faster, s[l].extra = math.Exp(p[3]), 10*math.Expm1(math.Abs(p[4]))
		}
	}
	return tonesLimit(x[:2*f.count], f.hz), s
}

// solve returns the levels of the first microphone for each strike and of
// the other one for pp, and what remains.
func (f *fadeFit) solve(x []float64) (level [3][]complex128, other, rest []complex128) {
	tones, s := f.split(x)
	other, rest = fadeLevels(f.other.columns(tones), f.other.y)
	if f.model == "mixture" {
		for l, b := range f.first {
			var r []complex128
			level[l], r = fadeLevels(b.columns(fadeShifted(tones, s[l])), b.y)
			rest = append(rest, r...)
		}
		return
	}
	q, y := make([][]complex128, f.count), []complex128(nil)
	for l, b := range f.first {
		// Divide by the gain, so that the levels are those of pp. Multiply
		// again for the error.
		for i, c := range b.columns(fadeShifted(tones, s[l])) {
			for _, z := range c {
				q[i] = append(q[i], z*s[l].gain)
			}
		}
		y = append(y, b.y...)
	}
	a, r := fadeLevels(q, y)
	for l := range level {
		for _, z := range a {
			level[l] = append(level[l], z*s[l].gain)
		}
	}
	return level, other, append(rest, r...)
}

// predict gives loud strike l in the other microphone, sampled like take.
func (f *fadeFit) predict(x []float64, l int, take fadeTake) []complex128 {
	tones, s := f.split(x)
	level, other, _ := f.solve(x)
	out := make([]complex128, len(take.y))
	for i, c := range take.columns(fadeShifted(tones, s[l])) {
		a := other[i] * level[l][i] / level[0][i]
		for j, z := range c {
			out[j] += a * z
		}
	}
	return out
}

// search starts from random points. Loss contains same, so half of its
// points are finished fits of same.
func (f *fadeFit) search(starts int, seed uint64) (best []float64, cost float64) {
	found, costs := f.descend(starts, seed, nil)
	if f.model == "loss" {
		g := *f
		g.model = "same"
		from, _ := g.descend(starts, seed, nil)
		more, cost := f.descend(starts, seed+1000, from)
		found, costs = append(found, more...), append(costs, cost...)
	}
	i := kit.ArgMin(costs)
	return found[i], costs[i]
}

func (f *fadeFit) descend(starts int, seed uint64, from [][]float64) (found [][]float64, costs []float64) {
	found, costs = make([][]float64, starts), make([]float64, starts)
	kit.Parallel(starts, runtime.GOMAXPROCS(0), func(i int) {
		rng := rand.New(rand.NewPCG(seed, uint64(i)))
		x := make([]float64, 2*f.count+10)
		for j := range 2 * f.count {
			x[j] = math.Pi * (rng.Float64() - .5)
		}
		for l := range 2 {
			p := x[2*f.count+5*l:]
			p[0], p[2], p[3], p[4] = .2*rng.NormFloat64(), 2*math.Pi*rng.Float64(), .5*rng.Float64(), .3*rng.Float64()
		}
		if from != nil {
			x = slices.Clone(from[i])
			for l := range 2 {
				// A small step off the place where the rate has no slope.
				x[2*f.count+5*l+3], x[2*f.count+5*l+4] = 0, .02
			}
		}
		found[i], costs[i] = tonesLeast(x, func(x []float64) (out []float64) {
			_, _, rest := f.solve(x)
			for _, z := range rest {
				out = append(out, real(z), imag(z))
			}
			return
		})
	})
	return
}

// fadeScore fits one model to the first microphone and pp of the other. Fit
// is the relative error of what it heard, miss that of the predicted mf and
// ff.
func fadeScore(model string, count int, hz float64, bands [3]tonesBand, mic, starts int, seed uint64) (x []float64, f *fadeFit, fit float64, miss [2]float64) {
	f = &fadeFit{model: model, count: count, hz: hz, other: fadeOf(bands[0], 1-mic)}
	total := math.Pow(f.other.size(), 2)
	for l := range bands {
		f.first[l] = fadeOf(bands[l], mic)
		total += math.Pow(f.first[l].size(), 2)
	}
	x, cost := f.search(starts, seed)
	for l := range miss {
		take := fadeOf(bands[l+1], 1-mic)
		var e float64
		for i, z := range f.predict(x, l+1, take) {
			e += math.Pow(cmplx.Abs(z-take.y[i]), 2)
		}
		miss[l] = math.Sqrt(e) / take.size()
	}
	return x, f, math.Sqrt(cost / total), miss
}

func TestFasterFadeMeasure(t *testing.T) {
	if os.Getenv("FADE_RUN") == "" {
		t.Skip("offline measurement")
	}
	in, _ := lawData(t)
	takes := tonesRead(in.dir)
	var rows []string
	for _, key := range tonesKeys {
		hz := in.tonesHz(key)
		var bands [3]tonesBand
		for l := range bands {
			bands[l] = newTonesBand(takes[key][l], hz)
		}
		for _, count := range fadeCounts {
			for _, model := range fadeModels {
				for mic := range 2 {
					x, f, fit, miss := fadeScore(model, count, hz, bands, mic, fadeStarts, uint64(10*key+mic))
					_, s := f.split(x)
					row := fmt.Sprintf("%d,%d,%s,%s,%.6g,%.6g,%.6g", key, count, model, []string{"left", "right"}[mic], fit, miss[0], miss[1])
					for _, p := range s[1:] {
						row += fmt.Sprintf(",%.5g,%.5g,%.5g", 1200*math.Log2(1+p.shift/hz), p.faster, p.extra)
					}
					rows = append(rows, row+"\n")
					t.Log(row)
				}
			}
		}
	}
	feltWrite(in.dir, "fade", "Key,Tones,Model,Hears,Heard,MissMiddle,MissLoud,ShiftMiddle,FasterMiddle,ExtraMiddle,ShiftLoud,FasterLoud,ExtraLoud", rows)
}

// Artificial notes of either kind lead to the right answer, also with noise.
func TestFasterFade(t *testing.T) {
	const hz = 1773.
	tones := []tone{{-1.6, 2.5}, {.3, 7}, {1.9, 1.4}}
	pickup := [2][]complex128{{1, .8 + .3i, -.6}, {.5i, -.9, .7 + .2i}}
	for _, kind := range fadeModels {
		var bands [3]tonesBand
		rng := rand.New(rand.NewPCG(3, 4))
		for l := range bands {
			s := fadeStrike{shift: .1 * float64(l), faster: 1, gain: 1}
			part := []complex128{1, 1, 1}
			switch {
			case kind == "loss":
				s.faster += .6 * float64(l)
			case kind == "mixture" && l > 0:
				part = []complex128{1, complex(1+float64(l), 0), cmplx.Rect(1/float64(1+l), .4)}
			}
			var level [2][]complex128
			for c := range level {
				for i, z := range pickup[c] {
					level[c] = append(level[c], z*part[i])
				}
			}
			x := tonesRender(fadeShifted(tones, s), level, hz)
			size := .003 * x.size()
			for i := range x.Left {
				x.Left[i] += size * rng.NormFloat64()
				x.Right[i] += size * rng.NormFloat64()
			}
			bands[l] = newTonesBand(x, hz)
		}
		errs := map[string]float64{}
		for _, model := range fadeModels {
			_, _, fit, miss := fadeScore(model, 3, hz, bands, 0, 16, 7)
			errs[model] = math.Hypot(miss[0], miss[1]) / math.Sqrt2
			t.Logf("%s note, %s: heard %.4f, predicted %.4f", kind, model, fit, errs[model])
		}
		switch kind {
		case "same":
			if errs["same"] > .05 {
				t.Fatal(kind, errs)
			}
		default:
			other := map[string]string{"loss": "mixture", "mixture": "loss"}[kind]
			if errs[kind] > fadeLess*errs["same"] || errs[kind] > fadeAhead*errs[other] {
				t.Fatal(kind, errs)
			}
		}
	}
}

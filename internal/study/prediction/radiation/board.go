package radiation

import (
	"math"
	"runtime"
	"slices"

	"github.com/cwbudde/algo-vecmath"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Board keeps the spectra of a set of strikes, so that many fields can be
// fitted to parts of the same set without preparing it again. It has the
// objective and the search of FitSmooth. Its sums run in vector registers, so
// the last digits depend on the processor. Older studies keep FitSmooth.
type Board struct {
	n int // resonances
	p []boardStrike
}

type boardStrike struct {
	gram   [][]float64
	frames [frames]boardFrame
}

type boardFrame struct {
	mono, power           []float64
	monoScale, powerScale float64
	// Real and imaginary parts alternate, the direct path before each mode.
	basis []float64
}

// BoardFit is one field. A strike without a shape is not heard.
type BoardFit struct {
	Shapes  [][]float64
	Initial []float64
	Penalty float64
	// Smooth and Split are those of FitSmooth.
	Smooth float64
	Split  int
}

// NewBoard prepares count strikes with n resonances each. The generator must
// be safe to call from several goroutines. Its waveforms are not kept.
func NewBoard(count, n int, strike func(int) Strike) *Board {
	if count <= 0 || n <= 0 {
		panic("empty board")
	}
	b := &Board{n, make([]boardStrike, count)}
	kit.Parallel(count, runtime.GOMAXPROCS(0), func(i int) {
		q := prepare([]Strike{strike(i)}, n)[0]
		s := &b.p[i]
		s.gram = q.gram
		for j := range q.frames {
			f := &q.frames[j]
			g := boardFrame{f.mono, f.power, f.monoScale, f.powerScale, make([]float64, 2*len(f.basis))}
			for k, z := range f.basis {
				g.basis[2*k], g.basis[2*k+1] = real(z), imag(z)
			}
			f.basis = nil
			s.frames[j] = g
		}
	})
	return b
}

// Score is the distance of a strike with the given gains, without penalty.
func (b *Board) Score(i int, gains []float64) float64 {
	s := newBoardSum(b.n, 1)
	s.start(&b.p[i], [][]float64{gains})
	for j := range b.p[i].frames {
		s.frame(&b.p[i].frames[j])
	}
	return s.score[0] / (2 * frames)
}

// boardSum adds the loss of one strike for several gain vectors at once. Each
// block of the spectra then leaves memory only once for all of them.
type boardSum struct {
	w, g                       [][]float64
	mix                        [][]float64
	gain, mean, score, logGain []float64
}

func newBoardSum(n, fits int) *boardSum {
	s := &boardSum{}
	for range fits {
		s.g = append(s.g, make([]float64, n))
		s.mix = append(s.mix, make([]float64, 2*bins))
	}
	s.gain, s.mean = make([]float64, fits), make([]float64, fits)
	s.score, s.logGain = make([]float64, fits), make([]float64, fits)
	return s
}

func (s *boardSum) start(a *boardStrike, w [][]float64) {
	s.w = w
	for q, x := range w {
		clear(s.g[q])
		s.score[q], s.logGain[q] = 0, 0
		mean := a.gram[0][0] + vecmath.DotProduct(x, a.gram[0][1:])
		for j, v := range x {
			mean += v * (a.gram[j+1][0] + vecmath.DotProduct(x, a.gram[j+1][1:]))
		}
		s.mean[q], s.gain[q] = mean, 1/math.Sqrt(mean)
		if !(mean > 0) {
			s.score[q] = math.Inf(1)
		}
	}
}

func (s *boardSum) frame(f *boardFrame) {
	const size = 2 * bins
	for q := range s.w {
		copy(s.mix[q], f.basis[:size])
	}
	modes := f.basis[size:]
	for j := range s.g[0] {
		x := modes[j*size : (j+1)*size]
		for q, w := range s.w {
			if w[j] != 0 {
				vecmath.AddScaledBlockInPlace(s.mix[q], x, w[j])
			}
		}
	}
	for q := range s.w {
		e, d := f.loss(s.mix[q], s.gain[q])
		s.score[q] += e
		s.logGain[q] += d
	}
	for j := range s.g[0] {
		x := modes[j*size : (j+1)*size]
		for q := range s.w {
			s.g[q][j] += vecmath.DotProduct(x, s.mix[q])
		}
	}
}

// loss replaces the mixture by the derivative of the loss with respect to it.
// The second result is the derivative with respect to the logarithm of gain.
func (f *boardFrame) loss(mix []float64, gain float64) (score, logGain float64) {
	var amplitude [bins]float64
	var em, ep float64
	for k := range amplitude {
		re, im := mix[2*k], mix[2*k+1]
		q := gain * math.Sqrt(re*re+im*im)
		amplitude[k] = q
		m, p := q-f.mono[k], q-f.power[k]
		em += m * m
		ep += p * p
	}
	em, ep = math.Sqrt(em), math.Sqrt(ep)
	var dm, dp float64
	if em > 0 {
		dm = f.monoScale / em
	}
	if ep > 0 {
		dp = f.powerScale / ep
	}
	for k, q := range amplitude {
		if q == 0 {
			mix[2*k], mix[2*k+1] = 0, 0
			continue
		}
		d := (q-f.mono[k])*dm + (q-f.power[k])*dp
		logGain += q * d
		scale := d * gain * gain / q
		mix[2*k] *= scale
		mix[2*k+1] *= scale
	}
	return em*f.monoScale + ep*f.powerScale, logGain
}

// finish adds what the gains change through the level of the attack.
func (s *boardSum) finish(a *boardStrike) {
	for q, w := range s.w {
		for j := range w {
			row := a.gram[j+1]
			s.g[q][j] -= s.logGain[q] * (row[0] + vecmath.DotProduct(w, row[1:])) / s.mean[q]
		}
	}
}

// Fit searches all fields side by side with the same number of steps. Each
// result is the one the field would get alone. The second value is its
// objective on the strikes it heard, which can choose between several starts.
func (b *Board) Fit(fits []BoardFit, limit float64, steps int) ([][]float64, []float64) {
	if len(fits) == 0 || steps < 0 || !(limit > 0) || math.IsInf(limit, 0) {
		panic("invalid board fit")
	}
	search := make([]*boardSearch, len(fits))
	for q, f := range fits {
		search[q] = b.search(f, limit, steps)
	}
	type part struct {
		score []float64
		g     [][]float64
	}
	parts := make([]part, len(b.p))
	heard := make([][]int, len(b.p))
	for i := range b.p {
		for q, f := range fits {
			if f.Shapes[i] != nil {
				heard[i] = append(heard[i], q)
			}
		}
	}
	for range steps + 1 {
		kit.Parallel(len(b.p), runtime.GOMAXPROCS(0), func(i int) {
			if len(heard[i]) == 0 {
				return
			}
			var w [][]float64
			for _, q := range heard[i] {
				w = append(w, FieldMix(fits[q].Shapes[i], search[q].w))
			}
			s := newBoardSum(b.n, len(w))
			s.start(&b.p[i], w)
			for j := range b.p[i].frames {
				s.frame(&b.p[i].frames[j])
			}
			s.finish(&b.p[i])
			parts[i] = part{s.score, s.g}
		})
		// Add in the order of the strikes, whoever was first.
		for _, s := range search {
			clear(s.g)
			s.value = 0
		}
		for i := range b.p {
			for n, q := range heard[i] {
				s := search[q]
				s.value += parts[i].score[n]
				for k, a := range fits[q].Shapes[i] {
					if a != 0 {
						vecmath.AddScaledBlockInPlace(s.g[k*b.n:(k+1)*b.n], parts[i].g[n], a)
					}
				}
			}
		}
		for _, s := range search {
			s.step()
		}
	}
	out, value := make([][]float64, len(fits)), make([]float64, len(fits))
	for q, s := range search {
		out[q], value[q] = s.best, s.minimum
	}
	return out, value
}

// boardSearch is minimize, one step at a time.
type boardSearch struct {
	BoardFit
	size, count, i, steps int
	limit                 float64
	w, g, m, v, best      []float64
	value, minimum        float64
	b1, b2                float64
	done                  bool
}

func (b *Board) search(f BoardFit, limit float64, steps int) *boardSearch {
	if len(f.Shapes) != len(b.p) || len(f.Initial) == 0 || len(f.Initial)%b.n != 0 || !kit.Finite(f.Initial) || kit.Peak(f.Initial) > limit || !(f.Penalty >= 0) || !(f.Smooth >= 0) {
		panic("invalid board fit")
	}
	s := &boardSearch{BoardFit: f, size: b.n, steps: steps, limit: limit, minimum: math.Inf(1), b1: 1, b2: 1}
	for _, x := range f.Shapes {
		if x == nil {
			continue
		}
		s.count++
		if len(x) != len(f.Initial)/b.n || slices.Min(x) < 0 || !(math.Abs(kit.Sum(x)-1) <= 1e-12) {
			panic("invalid shape")
		}
	}
	if s.count == 0 {
		panic("field without a strike")
	}
	s.w, s.best = slices.Clone(f.Initial), slices.Clone(f.Initial)
	s.g, s.m, s.v = make([]float64, len(s.w)), make([]float64, len(s.w)), make([]float64, len(s.w))
	return s
}

func (s *boardSearch) step() {
	if s.done {
		return
	}
	scale, count := 1/float64(2*frames*s.count), float64(len(s.w)/s.size)
	for j, v := range s.w {
		s.g[j] = scale*s.g[j] + 2*s.Penalty*v/count
	}
	s.value = s.value*scale + s.Penalty*kit.Energy(s.w)/count
	if s.Smooth > 0 {
		s.value += differencePenalty(s.w, s.g, s.size, s.Split, s.Smooth)
	}
	if s.value < s.minimum {
		s.minimum = s.value
		copy(s.best, s.w)
	}
	if s.i == s.steps || !kit.Finite(s.g) || math.IsNaN(s.value) || math.IsInf(s.value, 0) {
		s.done = true
		return
	}
	s.b1 *= .9
	s.b2 *= .99
	step := s.limit * .04 * (1 + math.Cos(math.Pi*float64(s.i)/float64(s.steps)))
	for j, d := range s.g {
		s.m[j] = .9*s.m[j] + .1*d
		s.v[j] = .99*s.v[j] + .01*d*d
		delta := step * (s.m[j] / (1 - s.b1)) / (math.Sqrt(s.v[j]/(1-s.b2)) + 1e-12)
		s.w[j] = kit.Clip(s.w[j]-delta, -s.limit, s.limit)
	}
	s.i++
}

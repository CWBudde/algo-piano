package kit

import (
	"math"
	"math/big"
	"slices"
	"sort"
	"sync"

	"github.com/cwbudde/algo-dsp/dsp/filter/biquad"
	"github.com/cwbudde/algo-dsp/dsp/filter/design/pass"
	"github.com/cwbudde/algo-dsp/dsp/interp"
	"github.com/cwbudde/algo-dsp/dsp/window"
	algofft "github.com/cwbudde/algo-fft"
	"gonum.org/v1/gonum/mat"
)

// SampleRate is the rate of all prepared recordings.
const SampleRate = 48000

// Map applies f to every element.
func Map[T, U any](x []T, f func(T) U) []U {
	y := make([]U, len(x))
	for i, v := range x {
		y[i] = f(v)
	}
	return y
}

// Float64s converts a slice of numbers.
func Float64s[T ~int | ~int16 | ~int64 | ~float32](x []T) []float64 {
	return Map(x, func(v T) float64 { return float64(v) })
}

// Sum adds all elements.
func Sum(x []float64) float64 {
	s := 0.0
	for _, v := range x {
		s += v
	}
	return s
}

// Mean is the arithmetic mean.
func Mean(x []float64) float64 { return Sum(x) / float64(len(x)) }

// Energy is the sum of squares.
func Energy(x []float64) float64 {
	s := 0.0
	for _, v := range x {
		s += v * v
	}
	return s
}

// Power is the mean square.
func Power(x []float64) float64 { return Energy(x) / float64(len(x)) }

// RMS is the root mean square.
func RMS(x []float64) float64 { return math.Sqrt(Power(x)) }

// Norm is the Euclidean length.
func Norm(x []float64) float64 { return math.Sqrt(Energy(x)) }

// Peak is the largest magnitude.
func Peak(x []float64) float64 {
	p := 0.0
	for _, v := range x {
		p = max(p, math.Abs(v))
	}
	return p
}

// Dot is the scalar product.
func Dot(a, b []float64) float64 {
	s := 0.0
	for i, v := range a {
		s += v * b[i]
	}
	return s
}

// Scaled returns x·gain.
func Scaled(x []float64, gain float64) []float64 {
	return Map(x, func(v float64) float64 { return v * gain })
}

// Added returns the elementwise sum of equally long slices.
func Added(xs ...[]float64) []float64 {
	y := slices.Clone(xs[0])
	for _, x := range xs[1:] {
		for i, v := range x {
			y[i] += v
		}
	}
	return y
}

// Sub returns a-b.
func Sub(a, b []float64) []float64 {
	y := make([]float64, len(a))
	for i, v := range a {
		y[i] = v - b[i]
	}
	return y
}

// Abs returns the magnitudes of x.
func Abs(x []float64) []float64 { return Map(x, math.Abs) }

// Finite reports whether x holds neither NaN nor infinities.
func Finite(x []float64) bool {
	return !slices.ContainsFunc(x, func(v float64) bool { return math.IsNaN(v) || math.IsInf(v, 0) })
}

// Clip limits v to [lo, hi].
func Clip(v, lo, hi float64) float64 { return min(hi, max(lo, v)) }

// Round rounds halves to even, like NumPy and Python.
func Round(v float64) int { return int(math.RoundToEven(v)) }

// Decimals rounds to n decimals.
func Decimals(v float64, n int) float64 {
	s := math.Pow(10, float64(n))
	return math.RoundToEven(v*s) / s
}

// ArgMax returns the first index of the largest element.
func ArgMax(x []float64) int {
	best := 0
	for i, v := range x {
		if v > x[best] {
			best = i
		}
	}
	return best
}

// ArgMin returns the first index of the smallest element.
func ArgMin(x []float64) int {
	best := 0
	for i, v := range x {
		if v < x[best] {
			best = i
		}
	}
	return best
}

// Percentile interpolates linearly between order statistics, 0 <= p <= 100.
func Percentile(x []float64, p float64) float64 {
	if len(x) == 0 {
		return math.NaN()
	}
	s := slices.Clone(x)
	sort.Float64s(s)
	if math.IsNaN(s[0]) {
		return math.NaN()
	}
	at := p / 100 * float64(len(s)-1)
	i := min(int(at), len(s)-1)
	j := min(i+1, len(s)-1)
	if s[i] == s[j] || at == float64(i) {
		return s[i]
	}
	return s[i] + (at-float64(i))*(s[j]-s[i])
}

// Median of x, or NaN without data.
func Median(x []float64) float64 {
	if len(x) == 0 {
		return math.NaN()
	}
	s := slices.Clone(x)
	sort.Float64s(s)
	if math.IsNaN(s[0]) {
		return math.NaN()
	}
	m := len(s) / 2
	if len(s)%2 == 1 {
		return s[m]
	}
	return (s[m-1] + s[m]) / 2
}

// Present returns the elements that are not NaN.
func Present(x []float64) []float64 {
	var y []float64
	for _, v := range x {
		if !math.IsNaN(v) {
			y = append(y, v)
		}
	}
	return y
}

// NaNMedian is the median of the elements that are not NaN.
func NaNMedian(x []float64) float64 { return Median(Present(x)) }

// NaNMean is the mean of the elements that are not NaN.
func NaNMean(x []float64) float64 { return Mean(Present(x)) }

// Interp interpolates linearly and holds the end values outside xs.
func Interp(x float64, xs, ys []float64) float64 {
	n := len(xs)
	if x <= xs[0] {
		return ys[0]
	}
	if x >= xs[n-1] {
		return ys[n-1]
	}
	i := sort.SearchFloat64s(xs, x)
	if xs[i] == x {
		return ys[i]
	}
	return ys[i-1] + (ys[i]-ys[i-1])*(x-xs[i-1])/(xs[i]-xs[i-1])
}

// Linspace returns n evenly spaced values including both ends.
func Linspace(a, b float64, n int) []float64 {
	y := make([]float64, n)
	step := (b - a) / float64(max(1, n-1))
	for i := range y {
		y[i] = a + step*float64(i)
	}
	if n > 1 {
		y[n-1] = b
	}
	return y
}

// Geomspace returns n logarithmically spaced values including both ends.
func Geomspace(a, b float64, n int) []float64 {
	y := Map(Linspace(math.Log10(a), math.Log10(b), n), func(v float64) float64 { return math.Pow(10, v) })
	y[0], y[n-1] = a, b
	return y
}

// Range returns the integers lo..hi-1.
func Range(lo, hi int) []int {
	y := make([]int, max(0, hi-lo))
	for i := range y {
		y[i] = lo + i
	}
	return y
}

// Cumulative returns the running sums of x with a leading zero.
func Cumulative(x []float64) []float64 {
	y := make([]float64, len(x)+1)
	for i, v := range x {
		y[i+1] = y[i] + v
	}
	return y
}

// Column extracts one column of a matrix.
func Column(x [][]float64, j int) []float64 {
	return Map(x, func(row []float64) float64 { return row[j] })
}

// Transpose swaps the axes of a matrix.
func Transpose(x [][]float64) [][]float64 {
	y := make([][]float64, len(x[0]))
	for j := range y {
		y[j] = Column(x, j)
	}
	return y
}

// Matrix allocates zeros.
func Matrix(rows, cols int) [][]float64 {
	data := make([]float64, rows*cols)
	x := make([][]float64, rows)
	for i := range x {
		x[i] = data[i*cols : (i+1)*cols : (i+1)*cols]
	}
	return x
}

// Fill returns n copies of v.
func Fill(n int, v float64) []float64 {
	x := make([]float64, n)
	for i := range x {
		x[i] = v
	}
	return x
}

// Combinations lists all k-element subsets of 0..n-1 in lexical order.
func Combinations(n, k int) [][]int {
	var out [][]int
	var grow func(prefix []int, from int)
	grow = func(prefix []int, from int) {
		if len(prefix) == k {
			out = append(out, slices.Clone(prefix))
			return
		}
		for i := from; i < n; i++ {
			grow(append(prefix, i), i+1)
		}
	}
	grow(nil, 0)
	return out
}

// Dense copies a matrix for gonum.
func Dense(x [][]float64) *mat.Dense {
	m := mat.NewDense(len(x), len(x[0]), nil)
	for i, row := range x {
		m.SetRow(i, row)
	}
	return m
}

// Solve returns the solution of a·x = b for a square, regular matrix a.
func Solve(a, b mat.Matrix) *mat.Dense {
	var x mat.Dense
	var lu mat.LU
	lu.Factorize(a)
	Assert(!math.IsInf(lu.Cond(), 1), "singular matrix")
	if err := lu.SolveTo(&x, false, b); err != nil {
		_, bad := err.(mat.Condition)
		Assert(bad, "solving: %v", err)
	}
	return &x
}

// PitchHz is the equal-tempered frequency of a MIDI key.
func PitchHz(key int) float64 { return 440 * Exp2(float64(key-69)/12) }

// Exp2 returns the double closest to 2**x, as the C library does in almost
// all cases. The solvers search at random from their start values, so the last
// bit of math.Exp2 can lead to another bank than the published one.
func Exp2(x float64) float64 {
	const precision = 160
	whole := math.Round(x)
	// Sum the series of exp((x-whole) log 2).
	ln2, _, err := big.ParseFloat("0.693147180559945309417232121458176568075500134360255254120680", 10, precision, big.ToNearestEven)
	Check(err)
	number := func(v float64) *big.Float { return new(big.Float).SetPrec(precision).SetFloat64(v) }
	step := ln2.Mul(ln2, number(x-whole))
	sum, term := number(1), number(1)
	for i := 1; i < 40; i++ {
		term.Quo(term.Mul(term, step), number(float64(i)))
		sum.Add(sum, term)
	}
	v, _ := sum.Float64()
	return math.Ldexp(v, int(whole))
}

// DB10 converts a power ratio to dB.
func DB10(v float64) float64 { return 10 * math.Log10(v) }

// DB20 converts an amplitude ratio to dB.
func DB20(v float64) float64 { return 20 * math.Log10(v) }

// FromDB converts dB to an amplitude ratio.
func FromDB(v float64) float64 { return math.Pow(10, v/20) }

var plans, hanns sync.Map

// Hann is the symmetric window with zero end points. Do not modify it.
func Hann(n int) []float64 {
	if w, ok := hanns.Load(n); ok {
		return w.([]float64)
	}
	w := window.Generate(window.TypeHann, n)
	hanns.Store(n, w)
	return w
}

// Windowed returns x·w. A nil window copies x.
func Windowed(x, w []float64) []float64 {
	y := slices.Clone(x)
	for i := range w {
		y[i] *= w[i]
	}
	return y
}

// RFFT returns the n/2+1 bins of the real transform of x, zero-padded to n.
func RFFT(x []float64, n int) []complex128 {
	p, ok := plans.Load(n)
	if !ok {
		p, _ = plans.LoadOrStore(n, Must(algofft.NewPlanReal64(n)))
	}
	if len(x) != n {
		x = append(slices.Clone(x), make([]float64, n-len(x))...)
	}
	out := make([]complex128, n/2+1)
	Check(p.(*algofft.PlanReal[float64, complex128]).Forward(out, x))
	return out
}

// Spectrum returns the power per bin of the windowed signal.
func Spectrum(x, w []float64) []float64 { return PaddedSpectrum(x, w, len(x)) }

// PaddedSpectrum is Spectrum with a transform of n points.
func PaddedSpectrum(x, w []float64, n int) []float64 {
	return Map(RFFT(Windowed(x, w), n), func(c complex128) float64 {
		return real(c)*real(c) + imag(c)*imag(c)
	})
}

// Highpass applies the fourth-order Butterworth high-pass used for recordings.
func Highpass(x []float64, hz float64) []float64 {
	y := slices.Clone(x)
	biquad.NewChain(Must(pass.ButterworthHP(hz, 4, SampleRate))).ProcessBlock(y)
	return y
}

// PCHIP is the monotone cubic through the knots, evaluated at each position.
func PCHIP(xs, ys, at []float64) []float64 {
	return Map(at, Must(interp.NewPCHIP(xs, ys)).At)
}

// ResamplePoly changes the rate by up/down with the zero-phase Kaiser filter
// (beta 5, ten zero crossings per side) of SciPy's resample_poly.
func ResamplePoly(x []float64, up, down int) []float64 {
	half := 10 * max(up, down)
	h := Must(window.Kaiser(2*half+1, 5))
	cutoff := 1 / float64(max(up, down))
	sum := 0.0
	for i := range h {
		if t := float64(i-half) * cutoff; t != 0 {
			h[i] *= math.Sin(math.Pi*t) / (math.Pi * t)
		}
		sum += h[i]
	}
	y := make([]float64, (len(x)*up+down-1)/down)
	for i := range y {
		at := i * down
		for k := max(0, (at-half+up-1)/up); k < len(x) && k*up <= at+half; k++ {
			y[i] += x[k] * h[at-k*up+half]
		}
		y[i] *= float64(up) / sum
	}
	return y
}

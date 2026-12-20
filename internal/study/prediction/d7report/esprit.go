package d7report

import (
	"cmp"
	"math"
	"math/cmplx"
	"slices"

	"gonum.org/v1/gonum/mat"
)

const (
	rate   = 48000
	center = 2375
	tau    = 2 * math.Pi
)

// Signals are channel-major. For matrices each inner slice is a column.

type signal [][]complex128

func power(z complex128) float64 { return sq(real(z)) + sq(imag(z)) }

func scale(x float64) complex128 { return complex(x, 0) }

func norm(y signal) float64 {
	var n float64
	for _, ch := range y {
		for _, z := range ch {
			n += power(z)
		}
	}
	return math.Sqrt(n)
}

func stack(takes ...signal) signal {
	var out signal
	for _, take := range takes {
		n := scale(norm(take))
		for _, ch := range take {
			v := slices.Clone(ch)
			for i := range v {
				v[i] /= n
			}
			out = append(out, v)
		}
	}
	return out
}

// A 120 ms FIR leaves the prefix and forecast windows disjoint.

func baseband(x []float64, hz float64) []complex128 {
	const half = 2880
	var kernel [2*half + 1]complex128
	var sum float64
	for j := range kernel {
		n := float64(j - half)
		a := tau * 45 * n / rate
		w := .42 + .5*math.Cos(math.Pi*n/half) + .08*math.Cos(tau*n/half)
		if n != 0 {
			w *= math.Sin(a) / a
		}
		sum += w
		kernel[j] = cmplx.Rect(w, -tau*hz*n/rate)
	}
	y := make([]complex128, 160)
	for i := range y {
		m := (20 + i) * 240
		window := x[m-half : m+half+1]
		var v complex128
		for j, h := range kernel {
			v += scale(window[j]) * h
		}
		y[i] = v * cmplx.Rect(1/sum, -tau*hz*float64(m)/rate)
	}
	return y
}

func dot(a, b []complex128) complex128 {
	var z complex128
	for j, x := range a {
		z += cmplx.Conj(x) * b[j]
	}
	return z
}

func subtract(v, q []complex128, x complex128) {
	for j := range v {
		v[j] -= q[j] * x
	}
}

// Gonum's real symmetric decomposition gives two real vectors for each
// complex direction. Recover an orthonormal complex basis for the delay space.

type delaySpace struct {
	q       signal
	values  []float64
	windows signal
}

func delays(y signal, span int) delaySpace {
	var w signal
	for _, ch := range y {
		for i := 0; i+span <= len(ch); i++ {
			w = append(w, ch[i:i+span])
		}
	}
	a := mat.NewSymDense(2*span, nil)
	for i := range span {
		for j := i; j < span; j++ {
			var z complex128
			for _, v := range w {
				z += v[i] * cmplx.Conj(v[j])
			}
			a.SetSym(i, j, real(z))
			a.SetSym(i+span, j+span, real(z))
			a.SetSym(i, j+span, -imag(z))
			a.SetSym(j, i+span, imag(z))
		}
	}
	var eigen mat.EigenSym
	require(eigen.Factorize(a, true), "delay eigensystem")
	var u mat.Dense
	eigen.VectorsTo(&u)
	vals := eigen.Values(nil)
	out := delaySpace{windows: w}
	for k := 2*span - 1; k >= 0 && len(out.q) < min(12, span); k-- {
		v := make([]complex128, span)
		for j := range v {
			v[j] = complex(u.At(j, k), u.At(j+span, k))
		}
		for _, q := range out.q {
			subtract(v, q, dot(q, v))
		}
		n := norm(signal{v})
		if n < .5 {
			continue
		}
		for j := range v {
			v[j] /= scale(n)
		}
		out.q = append(out.q, v)
		out.values = append(out.values, math.Sqrt(max(0, vals[k])))
	}
	return out
}

// Compute the tail directly to avoid subtracting nearly equal energies.

func (d delaySpace) tail(order int) float64 {
	var total float64
	v := make([]complex128, len(d.q[0]))
	for _, w := range d.windows {
		copy(v, w)
		for _, q := range d.q[:order] {
			subtract(v, q, dot(q, w))
		}
		for _, x := range v {
			total += power(x)
		}
	}
	return math.Sqrt(total)
}

func (d delaySpace) residue(order int) float64 { return d.tail(order) / norm(d.windows) }

// Modified Gram-Schmidt with reorthogonalization, multiple right hand sides.

func solve(x, y signal) signal {
	q, r := make(signal, len(x)), make(signal, len(x))
	for i, col := range x {
		q[i] = slices.Clone(col)
		r[i] = make([]complex128, i+1)
		for range 2 {
			for j := range i {
				a := dot(q[j], q[i])
				r[i][j] += a
				subtract(q[i], q[j], a)
			}
		}
		r[i][i] = scale(norm(q[i : i+1]))
		for j := range col {
			q[i][j] /= r[i][i]
		}
	}
	out := make(signal, len(y))
	for i, col := range y {
		z := make([]complex128, len(q))
		for j := range q {
			z[j] = dot(q[j], col)
		}
		for j := len(q) - 1; j >= 0; j-- {
			z[j] /= r[j][j]
			subtract(z[:j], r[j][:j], z[j])
		}
		out[i] = z
	}
	return out
}

// ESPRIT estimates the shift operator over one 5 ms sample.

func (d delaySpace) poles(n int) []complex128 {
	left, right := make(signal, n), make(signal, n)
	for j, q := range d.q[:n] {
		left[j] = q[:len(q)-1]
		right[j] = q[1:]
	}
	a := mat.NewDense(2*n, 2*n, nil)
	for j, col := range solve(left, right) {
		for i, x := range col {
			a.Set(i, j, real(x))
			a.Set(i+n, j+n, real(x))
			a.Set(i, j+n, -imag(x))
			a.Set(i+n, j, imag(x))
		}
	}
	var eig mat.Eigen
	require(eig.Factorize(a, mat.EigenRight), "shift eigensystem")
	var vec mat.CDense
	eig.VectorsTo(&vec)
	var poles []complex128
	for j, x := range eig.Values(nil) {
		// Drop the conjugate copy introduced by the real block representation.
		var p float64
		for i := range n {
			p += power(vec.At(i, j) + 1i*vec.At(i+n, j))
		}
		if p > .5 {
			poles = append(poles, 200*cmplx.Log(x))
		}
	}
	slices.SortFunc(poles, func(a, b complex128) int { return cmp.Compare(imag(a), imag(b)) })
	require(len(poles) >= n, "pole count", len(poles), n)
	return poles[:n]
}

func frequencies(z []complex128, hz float64) []float64 {
	f := make([]float64, len(z))
	for j, x := range z {
		f[j] = hz + imag(x)/tau
	}
	return f
}

func decay(z []complex128) []float64 {
	f := make([]float64, len(z))
	for j, x := range z {
		f[j] = -real(x)
	}
	return f
}

func basis(z []complex128) signal {
	x := make(signal, len(z))
	for i, p := range z {
		x[i] = make([]complex128, 160)
		for j := range x[i] {
			x[i][j] = cmplx.Exp(p * scale(float64(j)/200))
		}
	}
	return x
}

func stereoPair(y signal) ([]complex128, float64) {
	var a, b float64
	var c complex128
	for i := 0; i < len(y); i += 2 {
		a += real(dot(y[i], y[i]))
		b += real(dot(y[i+1], y[i+1]))
		c += dot(y[i], y[i+1])
	}
	lambda := (a + b + math.Hypot(a-b, 2*cmplx.Abs(c))) / 2
	v := []complex128{scale(lambda - b), c}
	n := scale(norm(signal{v}))
	if n == 0 {
		return []complex128{0, 1}, lambda / (a + b)
	}
	return []complex128{v[0] / n, v[1] / n}, lambda / (a + b)
}

func response(z []complex128, y signal) (signal, []float64) {
	g := solve(basis(z), y)
	v := make(signal, len(z))
	fraction := make([]float64, len(z))
	for i := range z {
		pairs := make(signal, len(g))
		for j := range g {
			pairs[j] = g[j][i : i+1]
		}
		v[i], fraction[i] = stereoPair(pairs)
	}
	return v, fraction
}

func projection(z []complex128, y, stereo signal) row {
	x := basis(z)
	step := 1
	if stereo != nil {
		step = 2
		for i, col := range x {
			var v []complex128
			for _, a := range col {
				v = append(v, a*stereo[i][0], a*stereo[i][1])
			}
			x[i] = v
		}
		var b []complex128
		for j := range y[0] {
			b = append(b, y[0][j], y[1][j])
		}
		y = signal{b}
	}
	cut := func(m signal, start, end int) signal {
		var out signal
		for _, v := range m {
			out = append(out, v[start*step:end*step])
		}
		return out
	}
	residual := func(start, end, score int) float64 {
		coeff := solve(cut(x, start, end), cut(y, start, end))
		var e signal
		for i, col := range cut(y, score, 160) {
			v := slices.Clone(col)
			for j, a := range coeff[i] {
				subtract(v, x[j][score*step:], a)
			}
			e = append(e, v)
		}
		return norm(e) / norm(cut(y, score, 160))
	}
	return row{"projection": residual(0, 160, 0), "forecast": residual(0, 60, 84), "future_floor": residual(84, 160, 84)}
}

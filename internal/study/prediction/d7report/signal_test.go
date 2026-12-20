package d7report

import (
	"math"
	"math/cmplx"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if !(math.Abs(got-want) <= tol) {
		t.Fatalf("got %.12g, want %.12g ± %g", got, want, tol)
	}
}

func TestSixModes(t *testing.T) {
	var z []complex128
	for j, f := range []float64{-9, -7, -1, 2, 14, 17} {
		z = append(z, complex(-[]float64{6, 8, 5, 7, 6, 10}[j], tau*f))
	}
	var y signal
	for j, p := range z {
		for _, mix := range []complex128{1, complex(.4, float64(j+1)/10)} {
			x := make([]float64, rate)
			for k := range x {
				x[k] = real(mix * cmplx.Exp((p+1i*tau*center)*scale(float64(k)/rate)))
			}
			y = append(y, baseband(x, center))
		}
	}
	poles := delays(y, 64).poles(6)
	v, fraction := response(poles, y)
	for j, p := range poles {
		near(t, cmplx.Abs(p-z[j]), 0, 1e-4)
		near(t, fraction[j], 1, 1e-7)
		near(t, cmplx.Abs(v[j][1]/v[j][0]-complex(.4, float64(j+1)/10)), 0, 1e-5)
	}
	near(t, projection(poles, y[:2], v)["forecast"], 0, 1e-4)
	x := basis(z)
	d := delays(x, 64)
	near(t, d.residue(6), 0, 1e-12)
	if d.residue(3) <= 0 || d.values[5]/d.values[0] < .01 {
		t.Fatal("missing weak modes")
	}
	for n := 1; n < 6; n++ {
		if d.tail(n)/(8*norm(x)) > projection(z[:n], x, nil)["projection"] {
			t.Fatal("invalid rank bound", n)
		}
	}
	a, b := frequencies(z, center), frequencies(split(z), center)
	for j := 0; j < 6; j += 2 {
		near(t, a[j]*a[j+1], b[j]*b[j+1], 1e-8)
		near(t, b[j+1]/b[j], b[1]/b[0], 1e-12)
	}
	louder := slices.Clone(x[0])
	for j := range louder {
		louder[j] *= 7
	}
	both := stack(x[:1], signal{louder})
	for j, v := range both[0] {
		near(t, cmplx.Abs(v-both[1][j]), 0, 1e-15)
	}
}

func TestBlindForecast(t *testing.T) {
	x := kit.Fill(rate, 1)
	y := baseband(x, center)
	clear(x[22080:])
	changed := baseband(x, center)
	if !slices.Equal(y[:60], changed[:60]) || norm(signal{changed[84:]}) != 0 {
		t.Fatal("FIR overlaps")
	}
	z := []complex128{-5 + 3i, -7 + 10i}
	b := basis(z)
	for _, ch := range b {
		for j := 84; j < len(ch); j++ {
			ch[j] *= -1
		}
	}
	r := projection(z, b, nil)
	near(t, r["forecast"], 2, 1e-10)
	near(t, r["future_floor"], 0, 1e-10)
}

func TestSpectralWork(t *testing.T) {
	x := kit.Matrix(8, rate)
	for j := range rate {
		phase := tau * float64(j) / rate
		a, b := math.Cos(2351*phase), math.Sin(2399*phase)
		x[0][j], x[1][j], x[2][j], x[3][j] = a+b+math.Cos(2400*phase), 2*a-b, b, 2*a
	}
	r := spectralWork(x, 2400)
	near(t, r["BandDrive"], rate, 1e-7)
	near(t, r["Drive"], 1.5*rate, 1e-7)
	near(t, r["BandWork"], .5*rate, 1e-7)
	near(t, r["BandWire"], 1.5*rate, 1e-7)
}

func TestOpeningFeatures(t *testing.T) {
	x := kit.Matrix(2, 3*rate)
	for j := range 3 * rate {
		phase := tau * float64(j) / rate
		a, b := math.Sin(2200*phase), .01*math.Sin(2375*phase)
		if j >= 19200 {
			b *= .1
		}
		x[0][j], x[1][j] = a+b, a-b
	}
	r, _, _ := features(x, false)
	near(t, r["Level"], -40, 1e-4)
	near(t, r["Peak"], 2375, 0)
	near(t, r["Decay"], -20, 1e-4)
	for j := range rate {
		phase := tau * float64(j) / rate
		a, b := math.Sin(2100*phase), .01*math.Sin(2375*phase)
		if j >= 19200 {
			a *= .1
			b *= 30
		}
		x[0][j] = a + b
	}
	r, _, _ = features(x[:1], true)
	near(t, r["MainHz"], 2100, 0)
	near(t, r["MainDecay"], -20, 1e-4)
	near(t, r["Decay"], kit.DB20(30), 1e-4)
}

func TestOpposedAxes(t *testing.T) {
	x := kit.Matrix(5, rate)
	for j := range rate {
		phase := tau * float64(j) / rate
		b := math.Sin(2375 * phase)
		x[0][j], x[1][j], x[2][j], x[3][j], x[4][j] = math.Sin(2100*phase)+.1*b, b, -.5*b, -.25*b, -.1*b
	}
	r := radiation(x, 1)
	if r["WireBound"] <= r["AxisBound"]+5 || r["AxisBound"] <= r["Receiver"]+10 || r["Aligned"] < r["Dry"] {
		t.Fatal(r)
	}
}

func TestMidpoint(t *testing.T) {
	r := row{"Frequency": 2200, "Q": 142.7, "Mass": 2.56, "Frequency2": 1850, "Q2": 420}
	o := osc(r, "")
	p, q := 0., 0.
	y := make([]float64, rate)
	for j := range y {
		drive := math.Cos(tau*2375*float64(j)/rate) / r["Mass"]
		y[j] = (2*p - o.t*q + drive) / (2 + o.d + .5*o.t*o.t)
		p, q = 2*y[j]-p, q+o.t*y[j]
	}
	near(t, math.Sqrt(2*kit.Power(y[rate-9600:])), cmplx.Abs(o.response(2375))/r["Mass"], 1e-8)
	c := coeffs{{.2, -.1}, {.1, .3}, {-.3, .4}}
	for f := 1800.; f <= 3000; f += 25 {
		near(t, cmplx.Abs(c.transfer(r, f, 0, 1)-c.transfer(r, f, 1, 0)), 0, 1e-12)
		if real(c.transfer(r, f, 0, 0)) < 0 {
			t.Fatal(f)
		}
	}
	for _, suffix := range []string{"", "2"} {
		o = osc(r, suffix)
		p, q = 0, 0
		y = y[:128]
		drive := 1.
		for j := range y {
			y[j] = (2*p - o.t*q + drive) / (2 + o.d + .5*o.t*o.t)
			p, q = 2*y[j]-p, q+o.t*y[j]
			drive = 0
		}
		fft := kit.RFFT(y, 128)
		for j := 1; j < 64; j++ {
			f := float64(j) * rate / 128
			near(t, cmplx.Abs(o.velocity(f, 1, p, q)-fft[j]), 0, 1e-12*(1+cmplx.Abs(fft[j])))
		}
	}
}

func TestBandBreakdown(t *testing.T) {
	ref, a, b := make([]float64, 1024), make([]float64, 1024), make([]float64, 1024)
	a[bin(2375)], b[bin(2110)] = 3, 2
	r := breakdown(ref, a, b)
	near(t, r["Hz2050_2170"], .8, 1e-12)
	near(t, r["Hz2351_2400"], -1.8, 1e-12)
	near(t, breakdown(ref, ref, ref)["Hz2050_2170"], 0, 0)
	ref[bin(2110)] = 1
	r = breakdown(ref, ref, b)
	near(t, splitMain(r, ref), 1, 1e-12)
	b[bin(2110)], b[bin(2110)+1] = 0, 1
	r = breakdown(ref, ref, b)
	near(t, r["Hz2050_2170"]-splitMain(r, ref), math.Sqrt2, 1e-12)
}

package main

import (
	"encoding/gob"
	"fmt"
	"math"
	"math/cmplx"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Does the later fundamental of 93, 98 and 101 need more than three tones?
//
// Describe the band around it by decaying tones without any mechanics.
// Pitch and decay of a tone belong to the key. Every strike and microphone
// has its own level and phase. Three free tones can do more than three
// wires that move in one direction. So where three tones fail, no choice of
// wires can succeed as long as the bridge and the soundboard add no
// resonance of their own to the band.
//
// Fit one to eight tones to the two heard strikes of a split. Then score the
// omitted mf or ff strike with the later part of the distance around the
// fundamental in three ways.
//
//	copied  tones and levels come from the other loud strike
//	own     only the tones are learned, the strike has its own levels
//	random  like own with pitches drawn between the lowest and the highest
//	        learned tone. More tones fit anything better, so this is the control
//
// The rule was fixed after trials on heard strikes and before any omitted
// strike was scored. Six tones pass if on each of 93, 98 and 101
//
//  1. six copied tones beat three in both splits, and by more than tonesGain
//     averaged over them
//  2. six learned tones beat at least 95% of the random ones in both splits.
//
// If they pass, add the second direction of vibration to the string model. If
// not, keep three wires, allow a wider detuning and look at the damping.
const (
	tonesGain   = .03
	tonesDraws  = 400
	tonesFrom   = 4096 // the later part of the distance starts here
	tonesWindow = 2400
	tonesHop    = 240
	tonesRange  = 20. // cents around the tuning of the key
	tonesSlow   = .3  // decay per second
	tonesFast   = 60.
	tonesSteps  = 60
	tonesNear   = 6 // spectral bins on each side of the fundamental, 70 Hz
)

var tonesKeys = []int{88, 93, 98, 101} // the first one as a control
var tonesCounts = []int{1, 2, 3, 4, 5, 6, 7, 8}

func tonesStarts(count int) int {
	if count == 3 || count == 6 {
		return 240
	}
	return 96
}

// tonesTake is one second of a recording in both microphones. It starts
// where the reference of the string model does.
type tonesTake struct{ Left, Right []float64 }

func tonesPath(dir string) string { return filepath.Join(dir, "tones.gob") }

func TestTrebleTonesPrepare(t *testing.T) {
	in, d := lawData(t)
	if os.Getenv("IOWA_DIR") == "" || kit.Exists(tonesPath(in.dir)) {
		t.Skip("offline input extraction")
	}
	takes := map[int][3]tonesTake{}
	for _, key := range tonesKeys {
		var three [3]tonesTake
		for l := range grandGrid {
			raw, mid, start := iowaStrike(iowaPath(os.Getenv("IOWA_DIR"), "", key, l), key, l)
			var x tonesTake
			for i := start; i < start+frames; i++ {
				x.Left, x.Right = append(x.Left, raw[2*i]), append(x.Right, raw[2*i+1])
			}
			// It must be the recording behind the reference.
			ref := d.Targets[key][l].Mono
			for i, z := range globalfit.FrameSpectra(kit.Scaled(mid[start:start+frames], 1/kit.RMS(mid[start:start+9600]))) {
				kit.Assert(kit.Norm(kit.Sub(z, ref[i])) < 1e-6*kit.Norm(z), "tones source %d %d", key, l)
			}
			three[l] = x
		}
		takes[key] = three
	}
	f := kit.Must(os.OpenFile(tonesPath(in.dir), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600))
	kit.Check(gob.NewEncoder(f).Encode(takes))
	kit.Check(f.Close())
}

func tonesRead(dir string) (takes map[int][3]tonesTake) {
	f := kit.Must(os.Open(tonesPath(dir)))
	kit.Check(gob.NewDecoder(f).Decode(&takes))
	kit.Check(f.Close())
	return
}

// tonesBand is the band of one strike, sampled every 5 ms. A decaying tone
// stays one after the filter, because no window reaches into the attack.
type tonesBand struct {
	y      [2][]complex128
	weight []float64
}

func tonesFilter(x []float64, hz float64) (out []complex128) {
	w := kit.Hann(tonesWindow)
	for at := tonesFrom; at+tonesWindow <= frames; at += tonesHop {
		var z complex128
		for j, a := range w {
			z += cmplx.Rect(a*x[at+j], -2*math.Pi*hz*float64(at+j)/frames)
		}
		out = append(out, z*complex(2/kit.Sum(w), 0))
	}
	return
}

// The distance divides by the size of each frame. Weight the fit likewise.
func newTonesBand(x tonesTake, hz float64) tonesBand {
	b := tonesBand{y: [2][]complex128{tonesFilter(x.Left, hz), tonesFilter(x.Right, hz)}}
	size := kit.Map(stereoPower(x.Left, x.Right), kit.Norm)
	var total float64
	for i := range b.y[0] {
		centre := float64(tonesFrom+tonesWindow/2+i*tonesHop-2048) / 2048
		j := min(int(centre), len(size)-2)
		f := min(1, centre-float64(j))
		w := 1 / math.Exp((1-f)*math.Log(size[j])+f*math.Log(size[j+1]))
		b.weight = append(b.weight, w)
		for _, y := range b.y {
			total += w * w * real(y[i]*cmplx.Conj(y[i]))
		}
	}
	for i := range b.weight {
		b.weight[i] /= math.Sqrt(total)
	}
	return b
}

// tone has a pitch in Hz from the centre of the band and a decay per second.
type tone struct{ Offset, Decay float64 }

func (p tone) at(s float64) complex128 { return cmplx.Rect(math.Exp(-p.Decay*s), 2*math.Pi*p.Offset*s) }

// column is what tonesFilter makes of a tone of level 1. The window is the sum
// of three exponentials, so each part is a geometric series.
func (p tone) column(n int) []complex128 {
	var first complex128
	for i, a := range []float64{.5, -.25, -.25} {
		q := complex(-p.Decay/frames, 2*math.Pi*(p.Offset/frames+[]float64{0, 1, -1}[i]/(tonesWindow-1)))
		first += complex(a, 0) * (cmplx.Exp(q*tonesWindow) - 1) / (cmplx.Exp(q) - 1)
	}
	first *= p.at(float64(tonesFrom)/frames) / complex(.5*(tonesWindow-1), 0)
	step := p.at(float64(tonesHop) / frames)
	out := make([]complex128, n)
	for i := range out {
		out[i] = first
		first *= step
	}
	return out
}

// tonesSolve finds the best levels of the tones on one strike, and what
// remains of it. Both microphones use the same tones.
func tonesSolve(tones []tone, b tonesBand) (level [2][]complex128, rest []complex128) {
	n := len(b.weight)
	q, r := make([][]complex128, len(tones)), make([][]complex128, len(tones))
	for i, p := range tones {
		q[i], r[i] = p.column(n), make([]complex128, i+1)
		for j := range q[i] {
			q[i][j] *= complex(b.weight[j], 0)
		}
		for range 2 {
			for j := range i {
				a := inner(q[j], q[i])
				r[i][j] += a
				for k := range q[i] {
					q[i][k] -= a * q[j][k]
				}
			}
		}
		size := math.Sqrt(real(inner(q[i], q[i])))
		r[i][i] = complex(size, 0)
		for k := range q[i] {
			q[i][k] /= complex(size, 0)
		}
	}
	for c, y := range b.y {
		z := make([]complex128, n)
		for i, v := range y {
			z[i] = v * complex(b.weight[i], 0)
		}
		a := make([]complex128, len(tones))
		for i := range q {
			a[i] = inner(q[i], z)
			for k := range z {
				z[k] -= a[i] * q[i][k]
			}
		}
		for i := len(a) - 1; i >= 0; i-- {
			a[i] /= r[i][i]
			for j := range i {
				a[j] -= r[i][j] * a[i]
			}
		}
		level[c], rest = a, append(rest, z...)
	}
	return
}

// The search moves freely. A sine keeps every tone within the limits.
func tonesLimit(x []float64, hz float64) []tone {
	wide := hz * (math.Exp2(tonesRange/1200) - 1)
	out := make([]tone, len(x)/2)
	for i := range out {
		u := .5 + .5*math.Sin(x[2*i+1])
		out[i] = tone{wide * math.Sin(x[2*i]), tonesSlow * math.Pow(tonesFast/tonesSlow, u)}
	}
	return out
}

func tonesRest(x []float64, hz float64, bands []tonesBand) (out []float64) {
	for _, b := range bands {
		_, rest := tonesSolve(tonesLimit(x, hz), b)
		for _, z := range rest {
			out = append(out, real(z), imag(z))
		}
	}
	return
}

func tonesDescend(x []float64, hz float64, bands []tonesBand) ([]float64, float64) {
	return tonesLeast(x, func(x []float64) []float64 { return tonesRest(x, hz, bands) })
}

// tonesLeast is Levenberg-Marquardt on what rest leaves over.
func tonesLeast(x []float64, rest func(x []float64) []float64) ([]float64, float64) {
	r := rest(x)
	cost, damp := kit.Energy(r), 1e-2
	n := len(x)
	for range tonesSteps {
		jac := make([][]float64, n)
		for i := range x {
			y := slices.Clone(x)
			y[i] += 1e-6
			jac[i] = kit.Scaled(kit.Sub(rest(y), r), 1e6)
		}
		a, g := make([][]float64, n), make([]float64, n)
		for i := range a {
			a[i], g[i] = make([]float64, n), -kit.Dot(jac[i], r)
			for j := range a[i] {
				a[i][j] = kit.Dot(jac[i], jac[j])
			}
		}
		before := cost
		for damp < 1e8 {
			m := make([][]float64, n)
			for i := range m {
				m[i] = append(slices.Clone(a[i]), g[i])
				m[i][i] += damp * (a[i][i] + 1e-9)
			}
			y := kit.Added(x, tonesGauss(m))
			if s := rest(y); kit.Energy(s) < cost {
				x, r, cost, damp = y, s, kit.Energy(s), max(damp/5, 1e-9)
				break
			}
			damp *= 4
		}
		if before-cost < 1e-9*before {
			break
		}
	}
	return x, cost
}

func tonesGauss(m [][]float64) []float64 {
	n := len(m)
	for i := range n {
		p := i
		for j := i; j < n; j++ {
			if math.Abs(m[j][i]) > math.Abs(m[p][i]) {
				p = j
			}
		}
		m[i], m[p] = m[p], m[i]
		for j := i + 1; j < n; j++ {
			f := m[j][i] / m[i][i]
			for k := i; k <= n; k++ {
				m[j][k] -= f * m[i][k]
			}
		}
	}
	x := make([]float64, n)
	for i := n - 1; i >= 0; i-- {
		x[i] = m[i][n]
		for k := i + 1; k < n; k++ {
			x[i] -= m[i][k] * x[k]
		}
		x[i] /= m[i][i]
	}
	return x
}

// tonesFit returns the remaining share of the band per start, best first.
func tonesFit(count, starts int, seed uint64, hz float64, bands []tonesBand) (best []tone, cost []float64) {
	cost = make([]float64, starts)
	found := make([][]float64, starts)
	kit.Parallel(starts, runtime.GOMAXPROCS(0), func(i int) {
		rng := rand.New(rand.NewPCG(seed, uint64(i)))
		x := make([]float64, 2*count)
		for j := range x {
			x[j] = math.Pi * (rng.Float64() - .5)
		}
		found[i], cost[i] = tonesDescend(x, hz, bands)
		cost[i] /= float64(len(bands))
	})
	best = tonesLimit(found[kit.ArgMin(cost)], hz)
	slices.SortFunc(best, func(a, b tone) int { return b2i(a.Offset > b.Offset) - b2i(a.Offset < b.Offset) })
	slices.Sort(cost)
	return
}

// tonesRender adds the tones up again.
func tonesRender(tones []tone, level [2][]complex128, hz float64) (x tonesTake) {
	var out [2][]float64
	for c := range out {
		out[c] = make([]float64, frames)
		for i, p := range tones {
			z, step := level[c][i], p.at(1./frames)*cmplx.Rect(1, 2*math.Pi*hz/frames)
			for j := range out[c] {
				out[c][j] += real(z)
				z *= step
			}
		}
	}
	return tonesTake{out[0], out[1]}
}

func (x tonesTake) size() float64 {
	return math.Sqrt(.5 * (kit.Power(x.Left[:9600]) + kit.Power(x.Right[:9600])))
}

// views scales like the reference of the string model does.
func (x tonesTake) views(mono, power float64) view {
	mid := kit.Scaled(kit.Added(x.Left, x.Right), 1/math.Sqrt2/mono)
	return view{globalfit.FrameSpectra(mid), scaledChannelSpectra(x.Left, x.Right, 1/power)}
}

func (x tonesTake) scales() (mono, power float64) {
	return kit.RMS(kit.Scaled(kit.Added(x.Left[:9600], x.Right[:9600]), 1/math.Sqrt2)), x.size()
}

// tonesDistance is the later part of the distance in one band alone: the
// half octaves around the fundamental, and tonesNear bins on each side.
func tonesDistance(y, ref view, hz float64) (around, near float64) {
	peak := hz * 4096 / 48000
	for i := 2; i < len(ref.mono); i++ {
		for _, v := range [][2][]float64{{y.mono[i], ref.mono[i]}, {y.power[i], ref.power[i]}} {
			var sum, close float64
			for j := range v[0] {
				e := (v[0][j] - v[1][j]) * (v[0][j] - v[1][j])
				if limitsBand(calibration{Hz: hz}, j) == 1 {
					sum += e
				}
				if math.Abs(float64(j)-peak) <= tonesNear {
					close += e
				}
			}
			size := max(1, kit.Norm(v[1])) * 44
			around += math.Sqrt(sum) / size
			near += math.Sqrt(close) / size
		}
	}
	return
}

type tonesResult struct {
	Tones []tone
	Cost  []float64 // of all starts
}

func tonesResults(dir string, key, held int) string {
	return filepath.Join(dir, fmt.Sprintf("tones-%d-%d.json", key, held))
}

func (in *lawInput) tonesHz(key int) float64 { return in.s.Keys[keyIndices(in.s, key)[0]].Hz }

func TestTrebleTonesFit(t *testing.T) {
	in, _ := lawData(t)
	takes := tonesRead(in.dir)
	for _, key := range tonesKeys {
		hz := in.tonesHz(key)
		for _, held := range heightsSplits {
			path := tonesResults(in.dir, key, held)
			if kit.Exists(path) {
				continue
			}
			var bands []tonesBand
			for l, v := range grandGrid {
				if v != held {
					bands = append(bands, newTonesBand(takes[key][l], hz))
				}
			}
			out := map[int]tonesResult{}
			for _, n := range tonesCounts {
				best, cost := tonesFit(n, tonesStarts(n), uint64(key*1000+held), hz, bands)
				out[n] = tonesResult{best, cost}
				t.Logf("%d %d %d: %.4f, fifth %.4f, median %.4f", key, held, n, math.Sqrt(cost[0]), math.Sqrt(cost[4]), math.Sqrt(cost[len(cost)/2]))
			}
			limitsSave(path, out)
		}
	}
}

func TestTrebleTones(t *testing.T) {
	const hz = 2370.
	tones := []tone{{-9.3, 3}, {.4, 12}, {8.1, 1.2}}
	level := [2][]complex128{{1, 2i, .5}, {.3 - .2i, 1, -1i}}
	x := tonesRender(tones, level, hz)
	b := newTonesBand(x, hz)
	for i, p := range tones {
		w := kit.Hann(tonesWindow)
		var sum complex128
		for j, a := range w {
			sum += complex(a/kit.Sum(w), 0) * p.at(float64(tonesFrom+3*tonesHop+j)/frames)
		}
		if z := p.column(9)[3]; cmplx.Abs(z-sum) > 1e-12 {
			t.Fatal(i, z, sum)
		}
	}
	got, rest := tonesSolve(tones, b)
	for c := range got {
		for i, z := range got[c] {
			if cmplx.Abs(z-level[c][i]) > 1e-5 {
				t.Fatal("level", c, i, z)
			}
		}
	}
	if e := real(inner(rest, rest)); e > 1e-10 {
		t.Fatal("rest", e)
	}
	// Two strikes with other levels lead back to the same tones.
	y := tonesRender(tones, [2][]complex128{{1, -.5, .1i}, {1i, 1, .8}}, hz)
	bands := []tonesBand{b, newTonesBand(y, hz)}
	best, cost := tonesFit(3, 16, 1, hz, bands)
	for i, p := range best {
		if math.Abs(p.Offset-tones[i].Offset) > .01 || math.Abs(p.Decay-tones[i].Decay) > .01 {
			t.Fatal(best, cost)
		}
	}
	if _, two := tonesFit(2, 16, 1, hz, bands); two[0] < .005 {
		t.Fatal("two tones suffice", two)
	}
	m, p := x.scales()
	ref := x.views(m, p)
	if around, near := tonesDistance(ref, ref, hz); around != 0 || near != 0 {
		t.Fatal(around, near)
	}
	if around, near := tonesDistance(tonesRender(best, got, hz).views(m, p), ref, hz); around > 1e-3 || near > around+1e-12 {
		t.Fatal(around, near)
	}
}

package struck

import (
	"math"
	"math/cmplx"
	"os"
	"testing"

	algofft "github.com/cwbudde/algo-fft"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestHarpCurveNested(t *testing.T) {
	// Same flux, unrelated phase, polarity and gain. Supply more terms
	// than are scored so the compressed trace still resolves H24.
	signal := func(amp, phase, gain float64) cycleSpectrum {
		var z cycleSpectrum
		for i, v := range harpVoltage(amp, .35) {
			z[i+1] = cmplx.Rect(v*gain, float64(i+1)*phase-math.Pi/2)
		}
		return z
	}
	ref := signal(2.8, 1.39, 3)
	target := signal(2.1, -.53, -.08)
	lib := cycleLibrary(ref, 40)
	p := matchCycle(lib, target)
	if !(math.Abs(p.ratio-.75) < .003 && p.distance < .001 && math.Abs(p.high-cycleHigh(target)) < .1 && cycleError(target, p) < .005) {
		t.Fatalf("nested ratio %.4f distance %.5f high %.2f vs %.2f error %.4f", p.ratio, p.distance, p.high, cycleHigh(target), cycleError(target, p))
	}
	for h := 6; h <= 24; h++ {
		target[h] *= 3i
	}
	if q := matchCycle(lib, target); q.ratio != p.ratio || q.high != p.high || q.distance != p.distance {
		t.Fatal("upper lines affected amplitude inference")
	}
}

func TestHarpCurveSymmetry(t *testing.T) {
	var z cycleSpectrum
	for h := 1; h <= 24; h++ {
		z[h] = cmplx.Rect(1/float64(h), .775*float64(h)+math.Pi/2)
	}
	if d := cycleAsymmetry(z); !(d < 1e-5) {
		t.Fatalf("symmetric flux failed %.6f", d)
	}
	z[2] *= 1i
	if d := cycleAsymmetry(z); !(d > .1) {
		t.Fatalf("missed phase mismatch %.6f", d)
	}
}

func TestHarpCurveSampling(t *testing.T) {
	const hz = 43.82
	x := make([]float64, sr)
	for i := range x {
		p := turn * hz * float64(i) / sr
		x[i] = math.Sin(p+.4) + .09*math.Cos(17*p-.3)
	}
	m := foldCycle(x, .5, hz)
	if !(math.Abs(cycleHigh(m.z)-kit.DB20(.09)) < .01 && m.scatter < 1e-4) {
		t.Fatalf("high %.4f scatter %g", cycleHigh(m.z), m.scatter)
	}
}

func TestHarpCurveCircuit(t *testing.T) {
	// Compare the frequency response with the actual sample-by-sample
	// circuit, including phase. Integer periods avoid frame leakage.
	x := make([]float64, sr)
	for i := range x {
		a := turn * 42 * float64(i) / sr
		x[i] = math.Sin(a) + .32*math.Cos(4*a) + .08*math.Sin(21*a)
	}
	source := foldCycle(x, .75, 42)
	for _, c := range []lowCircuit{{hp: true}, {l: .9}, {l: .9, hp: true}} {
		y := make([]float64, len(x))
		c.apply(y, x)
		got := foldCycle(y, .75, 42)
		g := cycleResponse(cycleChain{lowCircuit: c}, 42)
		for _, h := range []int{1, 4, 21} {
			if d := cmplx.Abs(got.z[h]/g[h] - source.z[h]); !(d < 1e-6) {
				t.Fatalf("circuit %+v H%d complex error %g", c, h, d)
			}
		}
	}
}

// Positive-frequency peak phasors. Ignore DC. Keep a second octave
// above the scoring band in the reference to limit truncation bias.
type cycleSpectrum [49]complex128
type cycleObservation struct {
	z                        cycleSpectrum
	hz, scatter, highScatter float64
}

func cyclePower(z cycleSpectrum, lo, hi int) float64 {
	var p float64
	for _, a := range z[lo : hi+1] {
		p += real(a)*real(a) + imag(a)*imag(a)
	}
	return p
}
func cycleHigh(z cycleSpectrum) float64 {
	return 10 * math.Log10(max(1e-30, cyclePower(z, 13, 24))/cyclePower(z, 1, 5))
}

// Four complete cycles centered on a local clock estimate. Keep the
// individual cycles to estimate variation about the coherent mean.
func foldCycle(x []float64, sec, hz float64) cycleObservation {
	const n = 512
	plan := kit.Must(algofft.NewPlanReal64(n))
	var y [n]float64
	var bins [n/2 + 1]complex128
	var obs cycleObservation
	obs.hz = hz
	var cycles [4]cycleSpectrum
	for k := range cycles {
		for i := range y {
			pos := sec*sr - .5 + (float64(k-2)+float64(i)/n)*sr/hz
			j := int(pos)
			u := pos - float64(j)
			a, b, c, d := x[j-1], x[j], x[j+1], x[j+2]
			y[i] = b + .5*u*(c-a+u*(2*a-5*b+4*c-d+u*(3*(b-c)+d-a)))
		}
		kit.Check(plan.Forward(bins[:], y[:]))
		for h := 1; h < len(obs.z); h++ {
			cycles[k][h] = bins[h] * (2.0 / n)
			obs.z[h] += cycles[k][h] / 4
		}
	}
	var noise cycleSpectrum
	for _, v := range cycles {
		for h := range v {
			noise[h] = v[h] - obs.z[h]
		}
		obs.scatter += cyclePower(noise, 1, 24) / 4
		obs.highScatter += cyclePower(noise, 13, 24) / 4
	}
	obs.scatter = math.Sqrt(obs.scatter / cyclePower(obs.z, 1, 24))
	obs.highScatter = math.Sqrt(obs.highScatter / cyclePower(obs.z, 13, 24))
	return obs
}

// For x=A cos(theta), a single-valued flux is even in theta, so
// voltage must be odd. Find the time origin minimizing even power.
// The two directions separated by pi are physically equivalent.
func cycleOrigin(z cycleSpectrum, top int) float64 {
	cost := func(angle float64) float64 {
		step := cmplx.Rect(1, -angle)
		v := step
		var e float64
		for h := 1; h <= top; h++ {
			r := real(z[h] * v)
			e += r * r
			v *= step
		}
		return e
	}
	const step = math.Pi / 180
	best, loss := 0., math.Inf(1)
	for i := range 180 {
		a := float64(i) * step
		if e := cost(a); e < loss {
			best, loss = a, e
		}
	}
	for d := step / 2; d > 1e-9; d /= 2 {
		if e := cost(best - d); e < loss {
			best, loss = best-d, e
		} else if e := cost(best + d); e < loss {
			best, loss = best+d, e
		}
	}
	return best
}
func cycleRotate(z cycleSpectrum, angle float64) cycleSpectrum {
	step := cmplx.Rect(1, -angle)
	v := step
	for h := 1; h < len(z); h++ {
		z[h] *= v
		v *= step
	}
	return z
}
func cycleAsymmetry(z cycleSpectrum) float64 {
	z = cycleRotate(z, cycleOrigin(z, 24))
	var e float64
	for h := 1; h <= 24; h++ {
		e += real(z[h]) * real(z[h])
	}
	return math.Sqrt(e / cyclePower(z, 1, 24))
}

type cyclePrediction struct {
	ratio, distance, high float64
	low                   poleSpectrum
	z                     cycleSpectrum
}

func cycleEntry(z cycleSpectrum, r float64) cyclePrediction {
	p := cyclePrediction{z: z, ratio: r, high: cycleHigh(z)}
	n := math.Sqrt(cyclePower(z, 1, 5))
	for h := 1; h <= 5; h++ {
		p.low[h-1] = cmplx.Abs(z[h]) / n
	}
	return p
}

// Integrate the odd part of voltage once. With dimensionless donor
// excursion one, the h-th cosine in flux is T_h(x). Evaluate that
// same polynomial at x=r cos(theta) and differentiate after projection.
// No extrapolation beyond the donor motion and no target high lines.
func cycleLibrary(z cycleSpectrum, top int) []cyclePrediction {
	z = cycleRotate(z, cycleOrigin(z, 12))
	var flux [49]float64
	for h := 1; h <= top; h++ {
		flux[h] = imag(z[h]) / float64(h)
	}
	const n = 128
	plan := kit.Must(algofft.NewPlanReal64(n))
	var x, axis [n]float64
	var bins [n/2 + 1]complex128
	for i := range axis {
		axis[i] = math.Cos(turn * float64(i) / n)
	}
	var out []cyclePrediction
	for j := 20; j <= 400; j++ {
		r := float64(j) / 400
		for i, c := range axis {
			u := r * c
			a, b := 0., 0.
			for h := top; h >= 1; h-- {
				a, b = flux[h]+2*u*a-b, a
			}
			x[i] = u*a - b
		}
		kit.Check(plan.Forward(bins[:], x[:]))
		var v cycleSpectrum
		for h := 1; h <= 24; h++ {
			v[h] = complex(0, real(bins[h])*float64(h)*2/n)
		}
		out = append(out, cycleEntry(v, r))
	}
	return out
}

func matchCycle(lib []cyclePrediction, z cycleSpectrum) cyclePrediction {
	low := cycleEntry(z, 0).low
	best := cyclePrediction{distance: math.Inf(1)}
	for i := range lib {
		if d := identDiff(low, lib[i].low, 5); d < best.distance {
			best = lib[i]
			best.distance = d
		}
	}
	best.distance = math.Sqrt(best.distance)
	return best
}

// Use a single gain, polarity and displacement orientation chosen
// on H1–5. The common phase origin was chosen using H1–12.
func cycleFit(z cycleSpectrum, p cyclePrediction) cycleSpectrum {
	var best, scale, flip float64
	for _, f := range []float64{1, -1} {
		var dot float64
		for h := 1; h <= 5; h++ {
			v := real(z[h] * cmplx.Conj(p.z[h]))
			if h%2 == 1 {
				v *= f
			}
			dot += v
		}
		if math.Abs(dot) > best {
			best, scale, flip = math.Abs(dot), dot/cyclePower(p.z, 1, 5), f
		}
	}
	for h := 1; h <= 24; h++ {
		v := p.z[h] * complex(scale, 0)
		if h%2 == 1 {
			v *= complex(flip, 0)
		}
		z[h] = v
	}
	return z
}

func cycleError(z cycleSpectrum, p cyclePrediction) float64 {
	z = cycleRotate(z, cycleOrigin(z, 12))
	return cycleRelative(z, cycleFit(z, p), 1)
}

func cycleRelative(z, p cycleSpectrum, lo int) float64 {
	for h := lo; h <= 24; h++ {
		p[h] -= z[h]
	}
	return math.Sqrt(cyclePower(p, lo, 24) / cyclePower(z, lo, 24))
}

type cycleFrame struct {
	cycleObservation
	key, rank, tick int
	split           string
	highOK          bool
}

func cycleTake(s lowStrike, x []float64) []cycleFrame {
	track := measureClock(x, kit.PitchHz(s.Key))
	ref := kit.RMS(x[:opening])
	var frames []cycleFrame
	for i := 1; i+1 < len(track); i += 4 {
		f := track[i]
		angle := clockStep(track[i-1], f, 3, 12) + clockStep(f, track[i+1], 3, 12)
		hz := angle / (turn * 2 * clockHop)
		if !(hz > 0 && 24*hz <= 12000) {
			continue
		}
		m := foldCycle(x, f.sec, hz)
		level := func(lo, hi int) float64 { return kit.DB20(math.Sqrt(cyclePower(m.z, lo, hi)/2) / ref) }
		if !(m.scatter <= .25 && level(1, 5) >= -45) {
			continue
		}
		ok := m.highScatter <= .5 && level(13, 24) >= -60
		frames = append(frames, cycleFrame{m, s.Key, s.Rank, i, s.Split, ok})
	}
	return frames
}

type cycleChain struct {
	lowCircuit
	magnitudeOnly bool
}

// Harmonic response of the bypassed Stage network and/or the 35 Hz
// fourth-order edit used in the circuit study.
func cycleResponse(c cycleChain, hz float64) cycleSpectrum {
	var z cycleSpectrum
	const r = 10000 + 180*harpFactor
	for h := 1; h < len(z); h++ {
		f := float64(h) * hz
		z[h] = 1
		if f >= sr/2 {
			continue
		}
		if c.l != 0 {
			omega := 2 * sr * math.Tan(math.Pi*f/sr)
			z[h] = 10000 / complex(r, c.l*omega)
		}
		if c.hp {
			phase := clockHP(f)
			if c.magnitudeOnly {
				phase = 0
			}
			z[h] *= cmplx.Rect(1/math.Sqrt(1+math.Pow(math.Tan(math.Pi*35/sr)/math.Tan(math.Pi*f/sr), 8)), phase)
		}
	}
	return z
}

type cycleBank struct {
	key          int
	trace, curve []cyclePrediction
}

func cycleBanks(frames []cycleFrame) map[int]*cycleBank {
	banks := map[int]*cycleBank{}
	for _, f := range frames {
		if f.rank != 42 || f.split == "both" || f.split == "rank" {
			continue
		}
		if f.tick == 1 {
			top := min(48, int(12000/f.hz))
			banks[f.key] = &cycleBank{key: f.key, curve: cycleLibrary(f.z, top)}
		}
		if b := banks[f.key]; b != nil {
			z := cycleRotate(f.z, cycleOrigin(f.z, 12))
			b.trace = append(b.trace, cycleEntry(z, 1))
		}
	}
	return banks
}

// Select a single reference shape using H1–5 on training bass keys
// only. Integrating a real reference makes this a diagnostic of a
// common shape without free coefficients at each displacement.
func sharedCycle(banks map[int]*cycleBank, frames []cycleFrame) *cycleBank {
	var best *cycleBank
	loss := math.Inf(1)
	for key := 28; key < 52; key++ {
		b := banks[key]
		if b == nil || rhodesPanelHold(key) {
			continue
		}
		var sum float64
		for _, f := range frames {
			if f.key < 52 && f.rank >= 30 && f.split == "train" {
				p := matchCycle(b.curve, f.z)
				sum += p.distance * p.distance
			}
		}
		if sum < loss {
			best, loss = b, sum
		}
	}
	return best
}

type cycleResult struct {
	key, rank, tick                                          int
	ratio, distance, scatter, asym, wave, matchedWave, gain  float64
	high, bias, matched, frozen, shared, upper, matchedUpper float64
	measuredDB, predictedDB                                  float64
}

func scoreCycle(f cycleFrame, b, shared *cycleBank, c cycleChain) cycleResult {
	p := matchCycle(b.curve, f.z)
	q := matchCycle(b.trace, f.z)
	g := matchCycle(shared.curve, f.z)
	// Return every prediction to the recorded voltage domain before
	// scoring. The phase origin, gain and sign never use H13–24.
	response := cycleResponse(c, f.hz)
	forward := func(z cycleSpectrum) cycleSpectrum {
		for h := 1; h <= 24; h++ {
			z[h] *= response[h]
		}
		return z
	}
	target := cycleRotate(f.z, cycleOrigin(f.z, 12))
	z := forward(target)
	y := forward(cycleFit(target, p))
	match := forward(cycleFit(target, q))
	obs := cycleHigh(z)
	bias := cycleHigh(y) - obs
	// Absolute voltage is proportional to the angular frequency. One
	// unknown constant (including the donor speed) cancels across time.
	voltage := forward(p.z)
	return cycleResult{
		key: f.key, rank: f.rank, tick: f.tick,
		ratio: p.ratio, distance: p.distance, scatter: f.scatter, asym: cycleAsymmetry(f.z),
		wave: cycleRelative(z, y, 1), matchedWave: cycleRelative(z, match, 1),
		upper: cycleRelative(z, y, 13), matchedUpper: cycleRelative(z, match, 13),
		gain:        10*math.Log10(cyclePower(f.z, 1, 5)/cyclePower(p.z, 1, 5)) - kit.DB20(f.hz),
		measuredDB:  10 * math.Log10(cyclePower(z, 13, 24)),
		predictedDB: 10*math.Log10(cyclePower(voltage, 13, 24)) + kit.DB20(f.hz),
		high:        math.Abs(bias), bias: bias, matched: math.Abs(cycleHigh(match) - obs),
		frozen: math.Abs(cycleHigh(forward(b.curve[len(b.curve)-1].z)) - obs), shared: math.Abs(cycleHigh(forward(g.z)) - obs),
	}
}

func reportCycles(t *testing.T, name string, rows []cycleResult) {
	if len(rows) == 0 {
		t.Log(name, "no usable frames")
		return
	}
	type strike struct {
		n     int
		sum   [13]float64
		start cycleResult
	}
	by := map[[2]int]strike{}
	var close, under, over int
	var gainChange, measured, predicted, decayError, signed []float64
	for _, r := range rows {
		id := [2]int{r.key, r.rank}
		a := by[id]
		if r.tick == 1 {
			a.start = r
		}
		if r.tick == 69 && a.start.tick == 1 {
			gainChange = append(gainChange, math.Abs(r.gain-a.start.gain))
			actual := r.measuredDB - a.start.measuredDB
			model := r.predictedDB - a.start.predictedDB
			measured = append(measured, actual)
			predicted = append(predicted, model)
			signed = append(signed, model-actual)
			decayError = append(decayError, math.Abs(model-actual))
		}
		a.n++
		for j, v := range []float64{r.shared, r.high, r.matched, r.frozen, r.bias, r.distance, r.scatter, r.asym, r.wave, r.matchedWave, r.ratio, r.upper, r.matchedUpper} {
			a.sum[j] += v
		}
		by[id] = a
		if r.distance <= .1 {
			close++
			if r.bias < -3 {
				under++
			}
			if r.bias > 3 {
				over++
			}
		}
	}
	var vals [13][]float64
	var beatsFixed, beatsShared, beatsMatched int
	for _, a := range by {
		for j, v := range a.sum {
			vals[j] = append(vals[j], v/float64(a.n))
		}
		if a.sum[1] < a.sum[3] {
			beatsFixed++
		}
		if a.sum[1] < a.sum[0] {
			beatsShared++
		}
		if a.sum[1] < a.sum[2] {
			beatsMatched++
		}
	}
	var med [13]float64
	for j, v := range vals {
		med[j] = kit.Median(v)
	}
	t.Logf("%s strikes %d frames %d MAE [shared same matched fixed] bias distance scatter asym wave matchedWave ratio upper matchedUpper %.4f wins vs fixed/shared/matched %d %d %d close %d under/over %d %d gain change n %d %.3f dB", name, len(by), len(rows), med, beatsFixed, beatsShared, beatsMatched, close, under, over, len(gainChange), kit.Median(gainChange))
	if len(measured) > 0 {
		t.Logf("%s H13–24 0.55–3.95 s n %d measured %.3f predicted %.3f signed %.3f median absolute %.3f dB", name, len(measured), kit.Median(measured), kit.Median(predicted), kit.Median(signed), kit.Median(decayError))
	}
}

func readCyclePanel(t *testing.T) []cycleFrame {
	read := harpReader(t)
	panel := transferPanel()
	takes := make([][]cycleFrame, len(panel))
	kit.Parallel(len(panel), 5, func(i int) {
		s := panel[i]
		takes[i] = cycleTake(s, read(s))
	})
	var raw []cycleFrame
	for _, take := range takes {
		raw = append(raw, take...)
	}
	return raw
}

func correctCyclePanel(raw []cycleFrame, c cycleChain) []cycleFrame {
	frames := make([]cycleFrame, len(raw))
	for i, f := range raw {
		g := cycleResponse(c, f.hz)
		for h := 1; h < len(f.z); h++ {
			f.z[h] /= g[h]
		}
		frames[i] = f
	}
	return frames
}

func TestLowHarpCurve(t *testing.T) {
	if os.Getenv("LOW_ROOT") == "" || os.Getenv("HARP_CURVE") != "1" {
		t.Skip()
	}
	raw := readCyclePanel(t)
	for _, c := range []cycleChain{
		{},
		{lowCircuit: lowCircuit{l: .9}},
		{lowCircuit: lowCircuit{hp: true}, magnitudeOnly: true},
		{lowCircuit: lowCircuit{hp: true}},
		{lowCircuit: lowCircuit{hp: true, l: .9}},
	} {
		frames := correctCyclePanel(raw, c)
		banks := cycleBanks(frames)
		shared := sharedCycle(banks, frames)
		if shared == nil {
			t.Fatal("no reference curves")
		}
		t.Logf("%d takes, %d low-valid frames, %d reference keys, circuit %+v shared key %d", len(transferPanel()), len(frames), len(banks), c, shared.key)
		var groups [11][]cycleResult
		var qualified, missing int
		for _, f := range frames {
			if (f.split != "both" && f.split != "rank") || !f.highOK {
				continue
			}
			qualified++
			b := banks[f.key]
			if b == nil {
				missing++
				continue
			}
			r := scoreCycle(f, b, shared, c)
			k := (f.key - 28) / 12
			groups[k] = append(groups[k], r)
			if k == 0 && f.rank == 41 {
				groups[4] = append(groups[4], r)
				if f.tick <= 17 {
					groups[5] = append(groups[5], r)
				}
				if f.tick >= 61 {
					groups[6] = append(groups[6], r)
				}
			}
			if k < 2 && f.split == "both" {
				groups[7] = append(groups[7], r)
			}
			if k < 2 && r.ratio <= .75 {
				groups[8] = append(groups[8], r)
			}
			if k < 2 && r.ratio >= .95 {
				groups[9] = append(groups[9], r)
			}
			if f.rank < 30 {
				groups[10] = append(groups[10], r)
			}
		}
		t.Logf("reserved qualified %d missing bank %d", qualified, missing)
		for i, name := range []string{"lowest", "next", "third", "fourth", "lowest rank41", "lowest rank41 early", "lowest rank41 late", "bass both", "bass small", "bass near full", "soft"} {
			reportCycles(t, name, groups[i])
		}
	}
}

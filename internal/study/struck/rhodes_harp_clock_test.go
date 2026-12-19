package struck

import (
	"math"
	"math/cmplx"
	"os"
	"testing"

	algofft "github.com/cwbudde/algo-fft"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestHarpClockWinding(t *testing.T) {
	var a, b clockFrame
	a.hz, b.hz = 41.4, 41.2
	want := turn * 41.31 * clockHop
	for h := 1; h <= 24; h++ {
		a.lines[h] = rhodesLine{.27 * float64(h), -20, true}
		b.lines[h] = rhodesLine{math.Remainder(a.lines[h].phase+want*float64(h), turn), -20, true}
	}
	b.lines[1].phase += .7
	b.lines[2].phase -= .4
	b.lines[5].phase += math.Pi
	b.lines[7].phase += 1.2
	for _, band := range [][2]int{{3, 12}, {13, 24}} {
		got := clockStep(a, b, band[0], band[1])
		if !(math.Abs(got-want) < 1e-10) {
			t.Fatalf("step %g want %g", got, want)
		}
	}
	for h := 5; h <= 12; h++ {
		a.lines[h].ok = false
	}
	if !math.IsNaN(clockStep(a, b, 3, 12)) {
		t.Fatal("missing clock accepted")
	}
}

func TestHarpClockSecondary(t *testing.T) {
	for _, hp := range []bool{false, true} {
		x := make([]float64, 6*sr)
		for i := range x {
			sec := float64(i) / sr
			phase := turn * (41.2*sec + .3*(1-math.Exp(-sec)))
			for h := 1; h <= 24; h++ {
				x[i] += math.Exp(-.12*sec) * math.Sin(float64(h)*phase+.12*float64(h*h)) / math.Sqrt(float64(h))
			}
			x[i] += .15 * math.Exp(-.25*sec) * math.Sin(turn*42.7*sec)
		}
		if hp {
			(lowCircuit{hp: true}).apply(x, x)
		}
		track := measureClock(x, kit.PitchHz(28))
		q := clockResidual(track, 2.8)
		if len(q) < 90 {
			t.Fatalf("too few valid frames %d", len(q))
		}
		good, axis := beatErrors(q, 42.7, .25, lateBeat)
		bad := beatScore(q, 43.7, .25)
		if !(good < .1 && bad > .8 && axis > .8) {
			t.Fatalf("filter %t relative errors correct %g wrong %g axis %g", hp, good, bad, axis)
		}
	}
}

func TestHarpClockTransient(t *testing.T) {
	var points []clockPoint
	for tick := 0; tick <= 100; tick++ {
		u := float64(tick) / 20
		points = append(points, clockPoint{
			sec: u + .5, phase: turn * 41.2 * u, in: math.Exp(-.12 * u),
			q: (.05 - .07*u) * math.Exp(-.5*u),
		})
	}
	good := beatScore(points, 0, .5)
	bad := beatScore(points, 42.7, .5)
	if !(good < 1e-8 && bad > .5) {
		t.Fatalf("transient %g tone %g", good, bad)
	}
}

const clockHop = .05

type clockFrame struct {
	sec, hz float64
	lines   polePhases
	hannH1  float64
}

// Estimate pitch without H1 or H2. The bin maxima only guide cycle
// counting. Estimate phase advance from changes in complex coefficients.
func clockPitch(power []float64, nominal float64) float64 {
	bin := float64(sr) / (2 * float64(len(power)-1))
	peak, best := 0., nominal
	for i := -80; i <= 80; i++ {
		f := nominal * math.Exp2(float64(i)/1200)
		var sum float64
		for h := 3.; h <= 12; h++ {
			u := h * f / bin
			j := int(u)
			sum += power[j] + (u-float64(j))*(power[j+1]-power[j])
		}
		if sum > peak {
			peak, best = sum, f
		}
	}
	return refineHarmonicPitch(power, best, 3, 12)
}

func measureClock(x []float64, nominal float64) []clockFrame {
	const n = 16384
	const width = n / 2
	const bin = float64(sr) / n
	w := kit.Hann(width)
	gain := math.Sqrt2 / kit.Sum(w) / kit.RMS(x[:opening])
	squaredGain := gain * kit.Sum(w) / kit.Energy(w)
	plan := kit.Must(algofft.NewPlanReal64(n))
	var buf [n]float64
	var bins [n/2 + 1]complex128
	var power [n/2 + 1]float64
	var out []clockFrame
	for tick := 10; tick <= 110; tick++ {
		start := tick*sr/20 - width/2
		if start+width > len(x) {
			break
		}
		for i, v := range w {
			buf[i] = v * x[start+i]
		}
		clear(buf[width:])
		kit.Check(plan.Forward(bins[:], buf[:]))
		for i, v := range bins {
			power[i] = real(v)*real(v) + imag(v)*imag(v)
		}
		f := clockFrame{sec: float64(tick) / 20, hz: clockPitch(power[:], nominal)}
		area := func(hz float64) float64 {
			d := min(.18*f.hz, 12.)
			return kit.Sum(power[int(math.Ceil((hz-d)/bin)):int(math.Ceil((hz+d)/bin))])
		}
		for h := 1; h <= 24; h++ {
			hz := float64(h) * f.hz
			j := int(math.Round(hz / bin))
			v := bins[j]
			db := kit.DB20(gain * cmplx.Abs(v))
			if db < -60 || area(hz) < 10*max(area(hz-f.hz/2), area(hz+f.hz/2)) {
				continue
			}
			// Move the FFT phase origin to the exact center of the Hann window.
			phase := cmplx.Phase(v) + turn*float64(j)*(width-1)/(2*n)
			if h <= 2 {
				if h == 1 {
					f.hannH1 = phase
				}
				// Suppress leakage between the dominant H2 and weaker H1.
				// Use a squared Hann at the unrounded analysis frequency.
				step := cmplx.Rect(1, -turn*hz/sr)
				z := cmplx.Rect(1, turn*hz*(width-1)/(2*sr))
				var r complex128
				for k, b := range w {
					r += z * complex(x[start+k]*b*b, 0)
					z *= step
				}
				phase = cmplx.Phase(r)
				db = kit.DB20(squaredGain * cmplx.Abs(r))
			}
			f.lines[h] = rhodesLine{math.Remainder(phase, turn), db, true}
		}
		out = append(out, f)
	}
	return out
}

func clockStep(a, b clockFrame, lo, hi int) float64 {
	guess := turn * clockHop * (a.hz + b.hz) / 2
	var steps []float64
	for h := lo; h <= hi; h++ {
		u, v := a.lines[h], b.lines[h]
		if u.ok && v.ok {
			delta := math.Remainder(v.phase-u.phase-float64(h)*guess, math.Pi)
			steps = append(steps, guess+delta/float64(h))
		}
	}
	if len(steps) < 3 {
		return math.NaN()
	}
	center := kit.Median(steps)
	var agree []float64
	for _, s := range steps {
		if math.Abs(s-center) <= .5*math.Pi/180 {
			agree = append(agree, s)
		}
	}
	if len(agree) < 3 || len(agree)*2 <= len(steps) {
		return math.NaN()
	}
	return kit.Median(agree)
}

type clockPoint struct{ sec, phase, q, in float64 }

// Rotate H1 into the frame of the H3–12 clock. A single fixed phase
// with arbitrary signed amplitude describes a line through the origin.
// Estimate its direction from early observations only.
func clockResidual(track []clockFrame, until float64) []clockPoint {
	var axis complex128
	var points []clockPoint
	var angle float64
	for i, f := range track {
		if i > 0 {
			step := clockStep(track[i-1], f, 3, 12)
			if math.IsNaN(step) {
				break
			}
			angle += step
		}
		v := f.lines[1]
		if !v.ok || v.level < -40 {
			continue
		}
		amp := kit.FromDB(v.level)
		if f.sec <= until {
			axis += cmplx.Rect(amp*amp, 2*(v.phase-angle))
		}
		points = append(points, clockPoint{f.sec, angle, v.phase - angle, amp})
	}
	base := cmplx.Phase(axis) / 2
	for i, p := range points {
		points[i].q, points[i].in = p.in*math.Sin(p.q-base), p.in*math.Cos(p.q-base)
	}
	return points
}

type beatWindow struct{ until, start, end float64 }

var lateBeat = beatWindow{2.8, 3.1, 5.5}
var earlyBeat = beatWindow{1.8, 2.1, 3.1}

// Fit two quadratures of a free, decaying sinusoid.
// Score after a gap longer than the analysis window. The denominator
// is the error of the same axis without any additional component.
func beatScore(points []clockPoint, hz, loss float64) float64 {
	score, _ := beatErrors(points, hz, loss, lateBeat)
	return score
}

func beatErrors(points []clockPoint, hz, loss float64, interval beatWindow) (float64, float64) {
	var cc, cs, ss, cq, sq float64
	var ci, si, ii, iq float64
	var a, b, tilt, err, total, axisErr float64
	solved := false
	for _, p := range points {
		if p.sec > interval.end || (p.sec > interval.until && p.sec < interval.start) {
			continue
		}
		s, c := math.Sincos(turn*hz*(p.sec-.5) - p.phase)
		// Zero relative frequency limit of the two quadratures.
		// A smooth decaying transient can shift phase without beating.
		if hz == 0 {
			s, c = p.sec-.5, 1
		}
		env := math.Exp(-loss * (p.sec - .5))
		s, c = s*env, c*env
		if p.sec <= interval.until {
			cc += c * c
			cs += c * s
			ss += s * s
			cq += c * p.q
			sq += s * p.q
			ci += c * p.in
			si += s * p.in
			ii += p.in * p.in
			iq += p.in * p.q
			continue
		}
		if !solved {
			// Partial out the in-phase amplitude. The finite early window
			// need not contain an integer number of beat cycles, so a
			// secondary component can bias the initial axis estimate.
			if ii == 0 {
				return math.Inf(1), math.Inf(1)
			}
			cc -= ci * ci / ii
			cs -= ci * si / ii
			ss -= si * si / ii
			cq -= ci * iq / ii
			sq -= si * iq / ii
			det := cc*ss - cs*cs
			if det < 1e-8 {
				return math.Inf(1), math.Inf(1)
			}
			a, b = (ss*cq-cs*sq)/det, (cc*sq-cs*cq)/det
			tilt = (iq - a*ci - b*si) / ii
			solved = true
		}
		d := p.q - a*c - b*s - tilt*p.in
		axisErr += (p.q - tilt*p.in) * (p.q - tilt*p.in)
		err += d * d
		total += p.q * p.q
	}
	if total == 0 {
		return math.Inf(1), math.Inf(1)
	}
	return math.Sqrt(err / total), math.Sqrt(axisErr / total)
}

// Phase of the existing fourth-order 35 Hz high-pass at locally
// stationary pitch. The actual recording filter phase is unknown.
func clockHP(hz float64) float64 {
	z := cmplx.Rect(1, -turn*hz/sr)
	w := 2 * sr * math.Tan(math.Pi*35/sr)
	var phase float64
	for _, a := range []float64{math.Pi / 8, 3 * math.Pi / 8} {
		b := lowBilinear(0, 0, 1, w*w, 2*w*math.Cos(a), 1)
		r := func(x float64) complex128 { return complex(x, 0) }
		phase += cmplx.Phase((r(b.b0) + z*(r(b.b1)+z*r(b.b2))) / (1 + z*(r(b.a1)+z*r(b.a2))))
	}
	return phase
}

type clockTake struct {
	key, rank   int
	split       string
	drift       [][6]float64
	points      []clockPoint
	earlyPoints []clockPoint
	pitch       float64
}

func clockAnalyze(s lowStrike, x []float64) clockTake {
	track := measureClock(x, kit.PitchHz(s.Key))
	out := clockTake{key: s.Key, rank: s.Rank, split: s.Split}
	var pitch []float64
	for i := 0; i+4 < len(track); i += 4 {
		a, b := track[i], track[i+4]
		if a.sec >= 2.5 {
			pitch = append(pitch, a.hz)
		}
		if !polePair(a.lines, b.lines, 1, 2) || min(a.lines[1].level, b.lines[1].level) < -30 {
			continue
		}
		var mid, upper float64
		for j := i; j < i+4; j++ {
			mid += clockStep(track[j], track[j+1], 3, 12)
			upper += clockStep(track[j], track[j+1], 13, 24)
		}
		if math.IsNaN(mid) || math.IsNaN(upper) {
			continue
		}
		// Express all errors as equivalent fundamental degrees per 200 ms.
		// The H1 and H2 phase changes are never used in either reconstruction.
		d1 := b.lines[1].phase - a.lines[1].phase
		d2 := b.lines[2].phase - a.lines[2].phase
		hp := clockHP(b.hz) - clockHP(a.hz)
		angle := func(d float64) float64 { return math.Abs(math.Remainder(d, math.Pi)) * 180 / math.Pi }
		out.drift = append(out.drift, [6]float64{angle(d1 - mid), angle(d2-2*mid) / 2, angle(upper - mid), angle(hp), angle(d1 - mid - hp), angle(b.hannH1 - a.hannH1 - mid)})
	}
	out.pitch = kit.Median(pitch)
	pts := clockResidual(track, lateBeat.until)
	var early, late int
	for _, p := range pts {
		if p.sec <= 2.8 {
			early++
		}
		if p.sec >= 3.1 {
			late++
		}
	}
	if early >= 38 && late >= 39 {
		out.points = pts
		out.earlyPoints = clockResidual(track, earlyBeat.until)
	}
	return out
}

func reportClock(t *testing.T, name string, takes []clockTake) {
	var values [6][]float64
	var pooled [6][]float64
	frames, wins := 0, 0
	for _, a := range takes {
		if len(a.drift) == 0 {
			continue
		}
		frames += len(a.drift)
		var local [6][]float64
		for _, row := range a.drift {
			for j, d := range row {
				local[j] = append(local[j], d)
				pooled[j] = append(pooled[j], d)
			}
		}
		for j, v := range local {
			values[j] = append(values[j], kit.Median(v))
		}
		if kit.Median(local[0]) > kit.Median(local[1]) {
			wins++
		}
	}
	var med, all [6]float64
	for j := range values {
		med[j] = kit.Median(values[j])
		all[j] = kit.Median(pooled[j])
	}
	t.Logf("%s %d/%d strikes %d pairs median per strike [H1 H2 upper HP H1-HP Hann] %.4f pooled %.4f H2 wins %d", name, len(values[0]), len(takes), frames, med, all, wins)
}

type beatFit struct{ center, hz, loss, score float64 }

// Calibrate a possible free-mode frequency and damping on other ranks
// of this same key. No information is shared from reserved strikes.
func trainBeat(donors []clockTake) (beatFit, beatFit) {
	var pitches []float64
	for _, a := range donors {
		pitches = append(pitches, a.pitch)
	}
	center := kit.Median(pitches)
	best := beatFit{center: center, score: math.Inf(1)}
	smooth := best
	for i := -120; i <= 120; i++ {
		if i != 0 && i > -8 && i < 8 {
			continue
		}
		hz := center + float64(i)/20
		pick := &best
		if i == 0 {
			hz = 0
			pick = &smooth
		}
		for _, loss := range []float64{0, .25, .5, 1} {
			var ratios []float64
			for _, a := range donors {
				ratios = append(ratios, beatScore(a.points, hz, loss))
			}
			if score := kit.Median(ratios); score < pick.score {
				*pick = beatFit{center, hz, loss, score}
			}
		}
	}
	return best, smooth
}

func reportBeats(t *testing.T, takes []clockTake) {
	var fits, smooth [24]beatFit
	kit.Parallel(len(fits), 5, func(j int) {
		var donors []clockTake
		for _, a := range takes {
			if a.key == 28+j && a.rank >= 30 && (a.split == "train" || a.split == "key") && a.points != nil {
				donors = append(donors, a)
			}
		}
		if len(donors) >= 4 {
			fits[j], smooth[j] = trainBeat(donors)
		}
	})
	type result struct{ ratio, relative, axis, trend, early float64 }
	var sets [4][]result
	var possible [4]int
	for j, f := range fits {
		var scores []float64
		for _, a := range takes {
			if a.key != 28+j || a.rank < 30 || (a.split != "rank" && a.split != "both") {
				continue
			}
			var r result
			valid := f.hz > 0 && a.points != nil
			if valid {
				var signal, err float64
				for _, p := range a.points {
					if p.sec >= 3.1 {
						err += p.q * p.q
						signal += p.q*p.q + p.in*p.in
					}
				}
				r.relative = math.Sqrt(err / signal)
				r.ratio, r.axis = beatErrors(a.points, f.hz, f.loss, lateBeat)
				early, axis := beatErrors(a.earlyPoints, f.hz, f.loss, earlyBeat)
				r.early = early / axis
				r.trend = beatScore(a.points, 0, smooth[j].loss)
				scores = append(scores, r.ratio)
			}
			for k, on := range []bool{j < 12, j >= 12, j < 12 && a.rank == 41, a.split == "both"} {
				if on {
					possible[k]++
					if valid {
						sets[k] = append(sets[k], r)
					}
				}
			}
		}
		t.Logf("key %d center %.3f offset %+.2f loss %.2f train %.3f reserved %.3f", j+28, f.center, f.hz-f.center, f.loss, f.score, scores)
	}
	for k, set := range sets {
		wins, strong := 0, 0
		var ratio, q, axis, trend, net, early []float64
		var beatsTrend, beatsAxis, clear, earlyWins int
		for _, r := range set {
			ratio = append(ratio, r.ratio)
			q = append(q, r.relative)
			axis = append(axis, r.axis)
			trend = append(trend, r.trend)
			net = append(net, r.ratio/r.axis)
			if !math.IsNaN(r.early) {
				early = append(early, r.early)
				if r.early < 1 {
					earlyWins++
				}
			}
			if r.ratio < r.axis {
				beatsAxis++
			}
			if r.ratio < r.trend {
				beatsTrend++
			}
			if r.ratio < .8*min(1, r.axis, r.trend) {
				clear++
			}
			if r.ratio < 1 {
				wins++
			}
			if r.ratio < .8 {
				strong++
			}
		}
		t.Logf("%s %d/%d strikes median Q/H1 %.4f forecast ratio %.4f wins %d below .8 %d", []string{"lowest", "next", "lowest rank 41", "both"}[k], len(set), possible[k], kit.Median(q), kit.Median(ratio), wins, strong)
		t.Logf("axis alone %.4f smooth %.4f median paired full/axis %.4f wins over axis %d over smooth %d clear %d", kit.Median(axis), kit.Median(trend), kit.Median(net), beatsAxis, beatsTrend, clear)
		t.Logf("early paired full/axis %.4f wins %d/%d", kit.Median(early), earlyWins, len(early))
	}
}

func TestLowHarpClock(t *testing.T) {
	if os.Getenv("LOW_ROOT") == "" || os.Getenv("HARP_CLOCK") != "1" {
		t.Skip()
	}
	read := harpReader(t)
	panel := transferPanel()
	takes := make([]clockTake, len(panel))
	kit.Parallel(len(panel), 5, func(i int) {
		s := panel[i]
		takes[i] = clockAnalyze(s, read(s))
	})
	var groups [7][]clockTake
	for _, a := range takes {
		if a.split == "train" {
			continue
		}
		k := (a.key - 28) / 12
		groups[k] = append(groups[k], a)
		if k == 0 && a.rank >= 39 {
			groups[4] = append(groups[4], a)
		}
		if a.split == "both" {
			groups[5] = append(groups[5], a)
		}
		if a.rank < 30 {
			groups[6] = append(groups[6], a)
		}
	}
	for j, name := range []string{"lowest", "next", "third", "fourth", "loud lowest", "both", "soft"} {
		reportClock(t, name, groups[j])
	}
	reportBeats(t, takes)
}

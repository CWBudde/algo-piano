package struck

import (
	"math"
	"math/cmplx"
	"os"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestHarpLowerPair(t *testing.T) {
	const f, center = 261., 4086.
	for _, gain := range []float64{.01, 2} {
		for _, phase := range []float64{.2, -2.8} {
			x := make([]float64, 2*closureWidth)
			for i := range x {
				u := turn * float64(i) / sr
				a, b := f*u+phase, center*u+.3
				x[i] = gain * (math.Cos(a) + .002*math.Cos(b-a) + .0005*math.Cos(b+a+.63))
			}
			frame := familyCollector(60, center)(x)
			pair := lowerMatch(frame.frames[0], center+f)
			if !pair.both || math.Abs(pair.center-center) > .1 {
				t.Fatal(pair)
			}
			z := familyRead(x[:closureWidth], pair.center, frame.frames[0].Pitch)
			ratio := lowerRatio(z)
			if math.Abs(cmplx.Phase(ratio)-.63) > .01 || math.Abs(cmplx.Abs(ratio)-.25) > .001 {
				t.Fatal(ratio)
			}
		}
	}
}

func TestHarpLowerGate(t *testing.T) {
	f := harpFrame{Pitch: 270, Lines: []harpPeak{{4000, -60, 14, false}, {4550, -69, 18, false}}}
	if p := lowerMatch(f, 4540); p.both || !p.lower {
		t.Fatal(p)
	}
	f.Lines[1].Hz = 4540
	f.Lines[1].Harmonic = true
	if p := lowerMatch(f, 4540); p.both || !p.lower {
		t.Fatal(p)
	}
}

// Freeze the frequency transfer used in TestLowHarpBranchNeighbors.
// Neither the relative levels nor the phase determine detection.
func lowerTarget(ref, model strikeFork) float64 {
	idx := branchNearest(ref, harpPeakCenter(ref))
	j, _ := branchMatch(ref.vectors[idx], model.vectors)
	return branchTarget * model.contact.modes[j].Hz / ref.contact.modes[idx].Hz
}

type lowerPair struct {
	lo, hi             harpPeak
	center             float64
	lower, upper, both bool
}

func lowerMatch(f harpFrame, target float64) (p lowerPair) {
	lines := recurringLines(f)
	p.lo, p.lower = nearbyPeak(lines, target-2*f.Pitch, 12)
	p.hi, p.upper = nearbyPeak(lines, target, 12)
	if p.upper {
		if lo, ok := nearbyPeak(lines, p.hi.Hz-2*f.Pitch, 8); ok {
			p.both, p.lo = true, lo
			p.center = (lo.Hz + p.hi.Hz) / 2
		}
	}
	return
}

func lowerRatio(z familyVector) complex128 { return z[3] / z[1] }

// The wider check measures offsets -12 ... +5 from the lower
// peak. Only -12 ... -4 enter the fit. Orders 0 and +2 are targets.
type lowerWide [18]complex128
type lowerWideTemplate [31]complex128

func lowerWideSlope(slope, x []float64, f float64) (g lowerWideTemplate) {
	phase := cmplx.Phase(closureTone(x, f))
	for j := 0; j <= 15; j++ {
		v := closureTone(slope, float64(j)*f) * cmplx.Rect(1, -float64(j)*phase)
		g[15+j], g[15-j] = v, cmplx.Conj(v)
	}
	return
}

func (g lowerWideTemplate) pattern(lo, f float64, source int) (v lowerWide) {
	for i := range v {
		n := i - 12
		v[i] = g[15+n-source] * familyResponse(lo+float64(n)*f)
	}
	return
}

type lowerTransferResult struct {
	score, err, level, phase, upperPhase float64
}

func lowerTransfer(x, v lowerWide) lowerTransferResult {
	scale, score := lowerProjection(lowerVector(x[:9]), lowerVector(v[:9]), -1)
	return lowerPairPrediction(x, v, scale, score)
}

func lowerPairPrediction(x, v lowerWide, scale complex128, score float64) lowerTransferResult {
	a, b := scale*v[12], scale*v[14]
	err := (coexistPower(x[12]-a) + coexistPower(x[14]-b)) / (coexistPower(x[12]) + coexistPower(x[14]))
	return lowerTransferResult{score, err, kit.DB20(cmplx.Abs(a / x[12])), closureDegrees(x[12] / a), closureDegrees(x[14] / b)}
}

type lowerWideRow struct {
	rank  int
	lo, f float64
	x     lowerWide
	g     lowerWideTemplate
}

func lowerWideReport(t *testing.T, k, h int, fixed bool, rows []lowerWideRow) {
	if len(rows) == 0 {
		return
	}
	var scores [6]float64
	train := 0
	for _, r := range rows {
		if familyHeld(r.rank) {
			continue
		}
		train++
		for i := range scores {
			p := r.g.pattern(r.lo, r.f, i-10)
			_, score := lowerProjection(lowerVector(r.x[:9]), lowerVector(p[:9]), -1)
			scores[i] += score
		}
	}
	if train == 0 {
		return
	}
	m := 0
	for i, v := range scores {
		if v > scores[m] {
			m = i
		}
	}
	source := m - 10
	for _, r := range rows {
		g := r.g.pattern(r.lo, r.f, source)
		a := lowerTransfer(r.x, g)
		var levels []float64
		for _, z := range r.x {
			levels = append(levels, kit.DB20(cmplx.Abs(z/r.x[12])))
		}
		t.Logf("wide %d %d %t %d source %d %.1f score %.3f err %.3f dB %.1f phase %.1f %.1f levels %.1f", k, h, fixed, r.rank, source, r.lo+float64(source)*r.f, a.score, a.err, a.level, a.phase, a.upperPhase, levels)
		// Direct check on the strongest recurrent peaks in the
		// scanner band. Use only their complex voltage as the input,
		// so unrelated low-frequency energy cannot drive the fit.
		if k == 60 || k == 62 {
			m := -7
			if k == 62 {
				m = -8
			}
			v := r.g.pattern(r.lo, r.f, m)
			direct := lowerPairPrediction(r.x, v, r.x[12+m]/v[12+m], 0)
			t.Logf("direct %d %d %t %d source %.1f err %.3f dB %.1f phase %.1f %.1f", k, h, fixed, r.rank, r.lo+float64(m)*r.f, direct.err, direct.level, direct.phase, direct.upperPhase)
		}
	}
}

func lowerWideRead(x []float64, lo, f float64) (z lowerWide) {
	phase := cmplx.Phase(closureTone(x, f))
	for i := range z {
		n := float64(i - 12)
		z[i] = closureTone(x, lo+n*f) * cmplx.Rect(1, -n*phase)
	}
	return
}

func TestHarpLowerTransfer(t *testing.T) {
	const f, lo = 270., 3910.
	slope, ref := make([]float64, closureWidth), make([]float64, closureWidth)
	for i := range ref {
		a := turn*f*float64(i)/sr + .2
		ref[i] = math.Cos(a)
		slope[i] = .4
		for j := 1; j <= 15; j++ {
			slope[i] += math.Cos(float64(j)*a) / float64(j)
		}
	}
	g := lowerWideSlope(slope, ref, f)
	for source := -10; source <= -5; source++ {
		v := g.pattern(lo, f, source)
		var x lowerWide
		for i := range x {
			x[i] = v[i] * (.005 - .2i)
		}
		r := lowerTransfer(x, v)
		if !(r.score > .999999 && r.err < 1e-20) {
			t.Fatal(source, r)
		}
		if d := lowerPairPrediction(x, v, x[source+12]/v[source+12], 0); !(d.err < 1e-20) {
			t.Fatal(source, d)
		}
		x[12] *= -1
		if changed := lowerTransfer(x, v); changed.score != r.score || changed.err < 1 {
			t.Fatal("target leaked into fit", changed)
		}
	}
}

// For a single weak carrier the real pickup slope has conjugate
// coefficients on opposite sides. Remove the circuit before taking
// a magnitude ratio. This check needs no fitted excursion or phase.
func lowerMirror(z lowerVector, center, f float64, source, line int) float64 {
	normalized := func(i int) float64 {
		return cmplx.Abs(z[4+i] / familyResponse(center+float64(i)*f))
	}
	return kit.DB20(normalized(2*source-line) / normalized(line))
}

// The lower and upper peaks occupy slots -1 and +1 about the midpoint.
// Include both first sidebands even for a source at the edge (+/-3).
type lowerVector [9]complex128
type lowerTemplate [15]complex128
type lowerCases [7]float64

func (g lowerWideTemplate) local() lowerTemplate {
	return lowerTemplate(g[8:23])
}

func (g lowerTemplate) pattern(center, f float64, source int) (v lowerVector) {
	for i := range v {
		v[i] = g[7+i-4-source] * familyResponse(center+float64(i-4)*f)
	}
	return
}

func lowerRead(x []float64, center, f float64) (z lowerVector) {
	phase := cmplx.Phase(closureTone(x, f))
	for i := range z {
		n := float64(i - 4)
		z[i] = closureTone(x, center+n*f) * cmplx.Rect(1, -n*phase)
	}
	return
}

func lowerProjection(x, v lowerVector, skip int) (complex128, float64) {
	var dot complex128
	var xx, vv float64
	for i, a := range x {
		if i == skip {
			continue
		}
		dot += cmplx.Conj(v[i]) * a
		xx += coexistPower(a)
		vv += coexistPower(v[i])
	}
	kit.Assert(vv > 0, "empty pickup template")
	return dot / complex(vv, 0), coexistPower(dot) / (vv * xx)
}

func lowerError(x, v lowerVector) float64 {
	var energy, err float64
	for i, a := range x {
		scale, _ := lowerProjection(x, v, i)
		err += coexistPower(a - scale*v[i])
		energy += coexistPower(a)
	}
	return err / energy
}

func lowerScores(x lowerVector, g lowerTemplate, center, f float64) (s lowerCases) {
	for i := range s {
		_, s[i] = lowerProjection(x, g.pattern(center, f, i-3), -1)
	}
	return
}

func (s lowerCases) best() int {
	best := 0
	for i, v := range s {
		if v > s[best] {
			best = i
		}
	}
	return best - 3
}

type lowerObservation struct {
	rank      int
	center, f float64
	x         lowerVector
	g         lowerTemplate
	scores    lowerCases
}

func lowerReport(t *testing.T, k, h int, fix bool, obs []lowerObservation) {
	var scores [2]lowerCases
	var counts [2]int
	for _, o := range obs {
		j := 0
		if familyHeld(o.rank) {
			j = 1
		}
		counts[j]++
		for i, s := range o.scores {
			scores[j][i] += s
		}
	}
	if counts[0] == 0 {
		return
	}
	for j, n := range counts {
		if n > 0 {
			for i := range scores[j] {
				scores[j][i] /= float64(n)
			}
		}
	}
	m := scores[0].best()
	t.Logf("scores %d %d fixed %t n %v m %d train %.3f held %.3f", k, h, fix, counts, m, scores[0], scores[1])
	for _, o := range obs {
		p := o.g.pattern(o.center, o.f, m)
		z := o.x
		obsRatio := z[5] / z[3]
		var phase, db lowerCases
		for i := range phase {
			w := o.g.pattern(o.center, o.f, i-3)
			ratio := w[5] / w[3]
			phase[i] = closureDegrees(obsRatio / ratio)
			db[i] = kit.DB20(cmplx.Abs(obsRatio / ratio))
		}
		t.Logf("fit %d %d fixed %t rank %d best %d source %.1f scores %.3f error %.3f phase %.1f db %.1f", k, h, fix, o.rank, o.scores.best(), o.center+float64(m)*o.f, o.scores, lowerError(z, p), phase, db)
	}
}

func TestLowHarpLowerPickup(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("LOW_ZIP") == "" || os.Getenv("HARP_LOWER") != "1" {
		t.Skip()
	}
	params, law := circuitParams(root)
	byKey, read := stagePanel(t, root)
	ref := strikeReference(params, law, 61, false)[1]
	kit.Parallel(11, 4, func(i int) {
		k := i + 53
		models := strikeReference(params, law, k, false)
		target := lowerTarget(ref, models[1])
		collect := familyCollector(k, target)
		rec := familyRecordings(byKey[i], read, collect)
		for h, model := range models {
			var groups [2][]lowerObservation
			var wide [2][]lowerWideRow
			for j, s := range rec {
				frame := s.frames[0]
				// Only the lower line is required. The upper one is being tested.
				lo, ok := nearbyPeak(recurringLines(frame), target-2*frame.Pitch, 12)
				if !ok {
					continue
				}
				slope := make([]float64, 2*closureWidth)
				sim := traceHarpPickup(byKey[i][j], model, 4, slope)
				v := collect(etiReference.voltage(sim[2]))
				full := lowerWideSlope(slope[:closureWidth], v.x[:closureWidth], v.frames[0].Pitch)
				g := full.local()
				f := frame.Pitch
				for b, center := range []float64{lo.Hz + f, target - f} {
					x := lowerRead(s.x[:closureWidth], center, f)
					groups[b] = append(groups[b], lowerObservation{j + 30, center, f, x, g, lowerScores(x, g, center, f)})
					wide[b] = append(wide[b], lowerWideRow{j + 30, center - f, f, lowerWideRead(s.x[:closureWidth], center-f, f), full})
				}
			}
			for b, set := range groups {
				lowerReport(t, k, h, b == 1, set)
				lowerWideReport(t, k, h, b == 1, wide[b])
			}
		}
	})
}

func TestHarpLowerSource(t *testing.T) {
	const f, m = 277., 4300.
	slope := make([]float64, closureWidth)
	ref := make([]float64, len(slope))
	for i := range ref {
		u := turn*f*float64(i)/sr + .4
		ref[i] = math.Cos(u)
		slope[i] = .2
		for h := 1; h <= 7; h++ {
			slope[i] += math.Cos(float64(h)*u) / float64(h)
		}
	}
	g := lowerWideSlope(slope, ref, f).local()
	for j := -3; j <= 3; j++ {
		v := g.pattern(m, f, j)
		var x lowerVector
		for i := range v {
			x[i] = v[i] * (.003 + .04i)
		}
		if math.Abs(lowerMirror(x, m, f, j, j+1)) > 1e-10 {
			t.Fatal("unequal mirror", j)
		}
		s := lowerScores(x, g, m, f)
		if s.best() != j || math.Abs(s[j+3]-1) > 1e-10 || lowerError(x, v) > 1e-20 {
			t.Fatal(j, s)
		}
		if j >= -2 && j <= 2 {
			want := familySlope(slope, ref, f).predict(m, f, j)
			for i, z := range want {
				if cmplx.Abs(v[i+2]-z) > 1e-10*cmplx.Abs(z) {
					t.Fatal("mismatch", i, j)
				}
			}
		}
	}
}

func TestLowHarpLowerPeaks(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("LOW_ZIP") == "" || os.Getenv("HARP_LOWER") != "1" {
		t.Skip()
	}
	params, law := circuitParams(root)
	ref := strikeReference(params, law, 61, false)[1]
	read := harpReader(t)
	kit.Parallel(11, 4, func(i int) {
		k := i + 53
		target := lowerTarget(ref, strikeReference(params, law, k, false)[1])
		collect := familyCollector(k, target)
		endpoints := newPeakScanFor([][2]int{{0, 80}, {40, 80}})
		var lower, upper, both, later, clear int
		var phases, raw complex128
		for rank := 30; rank <= 42; rank++ {
			s := collect(read(lowStrike{Key: k, Rank: rank}))
			f := s.frames[0].Pitch
			if math.Abs(target-math.Round(target/f)*f) >= 12+2.5*sr/closureWidth {
				clear++
			}
			p := lowerMatch(s.frames[0], target)
			if p.upper {
				upper++
			}
			if p.lower {
				lower++
			}
			if !p.lower && !p.both {
				continue
			}
			x := s.x[:closureWidth]
			center := p.lo.Hz + f
			if p.both {
				center = p.center
			}
			z := familyRead(x, center, f)
			ratio := lowerRatio(z)
			next := lowerMatch(s.frames[1], target)
			if p.both {
				both++
				for n := -10; n <= 6; n++ {
					q, ok := nearbyPeak(recurringLines(s.frames[0]), p.lo.Hz+float64(n)*f, 8)
					if ok {
						t.Logf("series %d %d %d %.1f %.1f", k, rank, n, q.Hz, q.DB-p.lo.DB)
					}
				}
				wide := lowerRead(x, p.lo.Hz+f, f)
				var mirrors []float64
				for _, q := range [][2]int{{-2, -1}, {-1, 1}, {0, -1}, {1, -1}, {2, 1}} {
					mirrors = append(mirrors, lowerMirror(wide, p.lo.Hz+f, f, q[0], q[1]))
				}
				supported := true
				for _, frame := range endpoints(s.x, k, target) {
					for _, hz := range []float64{p.lo.Hz, p.hi.Hz} {
						if _, ok := nearbyPeak(recurringLines(frame), hz, 12); !ok {
							supported = false
						}
					}
				}
				t.Logf("mirror %d %d support %t dB %.1f", k, rank, supported, mirrors)
				phases += phaseUnit(ratio)
				raw += phaseUnit(ratio * closureTone(x, f) * closureTone(x, f))
				if next.both {
					later++
				}
			}
			clock := halfTrace(x, f, 80)
			drift := clock(center/f+1).offset - clock(center/f-1).offset
			var levels []float64
			for _, v := range z {
				levels = append(levels, kit.DB20(cmplx.Abs(v/z[1])))
			}
			t.Logf("peak %d %d both %t low %.2f high %.2f phase %.1f drift %.2f levels %.1f later %t %t", k, rank, p.both, p.lo.Hz, p.hi.Hz, closureDegrees(ratio), drift, levels, next.lower, next.both)
		}
		t.Logf("coverage %d T %.2f clear %d lower %d upper %d both %d later %d", k, target, clear, lower, upper, both, later)
		if both > 0 {
			n := float64(both)
			t.Logf("coherence %d R %.3f angle %.1f raw %.3f", k, cmplx.Abs(phases)/n, closureDegrees(phases), cmplx.Abs(raw)/n)
		}
	})
}

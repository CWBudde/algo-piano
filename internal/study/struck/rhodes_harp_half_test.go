package struck

import (
	"archive/zip"
	"math"
	"math/cmplx"
	"os"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestHarpHalfClock(t *testing.T) {
	// Half-order locking, a common detuned parent with sidebands,
	// and a second independent, differently detuned line.
	const pitch = 277.25
	for _, tc := range []struct {
		name         string
		drift, extra float64
	}{
		{"locked", 0, 0}, {"mixed", 6, 0}, {"independent", -6, 10},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, gain := range []float64{.01, 2} {
				x := make([]float64, closureWidth)
				for i := range x {
					u := turn * float64(i) / sr
					f := pitch*u + .3
					b := 17.5*f + tc.drift*u + .23
					x[i] = gain * (math.Cos(f) + .2*math.Cos(2*f) + .001*math.Cos(b) + .0007*math.Cos(b+f+.8+tc.extra*u))
				}
				for _, width := range []int{60, 80} {
					clock := halfTrace(x, pitch-.2, width)
					a := clock(17.5)
					b := clock(18.5)
					if math.Abs(a.offset-tc.drift) > .04 || math.Abs(b.offset-a.offset-tc.extra) > .04 {
						t.Fatal(a, b)
					}
					if tc.extra == 0 && math.Abs(cmplx.Phase(b.phase*cmplx.Conj(a.phase))-.8) > .01 {
						t.Fatal("closure", a, b)
					}
					if tc.drift == 0 && math.Abs(cmplx.Phase(a.phase*a.phase)-.46) > .01 {
						t.Fatal("lock", a)
					}
				}
			}
		})
	}
}

// Reference the opening phase to H1. For a half order the sign depends
// on the H1 branch. Squaring, or taking a ratio between two half orders,
// cancels that ambiguity. Measure drift independently on shorter frames.
type halfLine struct {
	phase               complex128
	offset, early, late float64
}

func halfTrace(x []float64, pitch float64, ms int) func(float64) halfLine {
	const hop = sr / 100
	width := ms * sr / 1000
	steps := (len(x) - width) / hop
	track := func(f float64) []float64 {
		out := make([]float64, steps)
		var prev complex128
		for i := 0; i <= steps; i++ {
			start := i * hop
			v := closureTone(x[start:start+width], f)
			if i > 0 {
				z := v * cmplx.Conj(prev) * cmplx.Rect(1, -turn*f*hop/sr)
				out[i-1] = cmplx.Phase(z) * sr / (turn * hop)
			}
			prev = v
		}
		return out
	}
	base := track(pitch)
	h1 := cmplx.Phase(closureTone(x, pitch))
	return func(order float64) halfLine {
		hz := pitch * order
		v := phaseUnit(closureTone(x, hz)) * cmplx.Rect(1, -order*h1)
		diff := track(hz)
		for i := range diff {
			diff[i] -= order * base[i]
		}
		return halfLine{v, kit.Mean(diff), kit.Mean(diff[:steps/2]), kit.Mean(diff[steps/2:])}
	}
}

// Predict each of the five complex lines from the other four. Compare
// with predicting silence for the omitted line (independent amplitudes).
func halfPrediction(z, pattern familyVector) float64 {
	var energy, err float64
	for i, v := range z {
		var dot complex128
		var norm float64
		for j, w := range z {
			if i != j {
				dot += cmplx.Conj(pattern[j]) * w
				norm += coexistPower(pattern[j])
			}
		}
		kit.Assert(norm > 0, "empty slope pattern")
		err += coexistPower(v - pattern[i]*dot/complex(norm, 0))
		energy += coexistPower(v)
	}
	return err / energy
}

func TestHarpHalfPrediction(t *testing.T) {
	p := familyVector{1, .5i, .7, -.5i, -1}
	var z familyVector
	for j := range z {
		z[j] = p[j] * (.4 + .3i)
	}
	if !(halfPrediction(z, p) < 1e-20) {
		t.Fatal("failed known mixture")
	}
	if !(halfPrediction(familyVector{0, 0, 1}, p) > 1) {
		t.Fatal("predicted isolated tone")
	}
}

func TestLowHarpHalfPickup(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("LOW_ZIP") == "" || os.Getenv("HARP_HALF") != "1" {
		t.Skip()
	}
	params, law := circuitParams(root)
	byKey, read := stagePanel(t, root)
	const key = 61
	models := strikeReference(params, law, key, false)
	collect := familyCollector(key, harpPeakCenter(models[1]))
	targets := byKey[key-53]
	rec := familyRecordings(targets, read, collect)
	for h, model := range models {
		_, _, slopes := etiReference.familySignals(targets, model, collect)
		// Move the grid one slot each way to expose assignments
		// sensitive to which weak outer lines enter the projection.
		for _, order := range []float64{17.5, 16.5, 18.5, 0} {
			var train, held []familyFrame
			for i, s := range rec {
				f := s.frames[0].Pitch
				center := order * f
				if order == 0 {
					center = 4851
				}
				r := familyFrame{rank: i + 30, f: f, center: center, g: slopes[i][0]}
				r.obs = familyRead(s.x[:closureWidth], center, f)
				r.scores = familyScores(r.obs, r.g, center, f)
				if familyHeld(r.rank) {
					held = append(held, r)
				} else {
					train = append(train, r)
				}
			}
			m := familyBest(familyMean(train))
			t.Logf("template %d grid %.1f m %d train %.3f held %.3f", h, order, m, familyMean(train), familyMean(held))
			for _, set := range [][]familyFrame{train, held} {
				for _, r := range set {
					pred := r.g.predict(r.center, r.f, m)
					adj := func(i int) float64 {
						return closureDegrees(r.obs[i+1] * cmplx.Conj(r.obs[i]) * pred[i] * cmplx.Conj(pred[i+1]))
					}
					t.Logf("pickup %d %.1f %d score %.3f prediction %.3f phase %.1f %.1f %.1f %.1f", h, order, r.rank, r.scores[m+2], halfPrediction(r.obs, pred), adj(0), adj(1), adj(2), adj(3))
				}
			}
		}
	}
}

func TestLowHarpHalf(t *testing.T) {
	if os.Getenv("LOW_ZIP") == "" || os.Getenv("HARP_HALF") != "1" {
		t.Skip()
	}
	z := kit.Must(zip.OpenReader(os.Getenv("LOW_ZIP")))
	defer z.Close()
	ix := etiCatalog(&z.Reader)
	scan := newPeakScanFor([][2]int{{0, 120}, {0, 80}, {40, 80}, {0, 60}, {60, 60}, {120, 120}, {240, 120}})
	var group [2]halfGroup
	var pairs []closurePair
	for j, take := range ix[61] {
		rank := j + 1
		x := take.decode(os.TempDir(), sr)
		frames := scan(x, 61, 4938.3)
		f := frames[0].Pitch
		clock := halfTrace(x[:closureWidth], f, 80)
		short := halfTrace(x[:closureWidth], f, 60)
		var prev halfLine
		previous := 0.
		if rank >= 30 {
			for j := range 3 {
				y := x[j*closureWidth : (j+1)*closureWidth]
				pitch := f
				if j > 0 {
					pitch = frames[j+4].Pitch
				}
				db, above, peak := halfBase(y, pitch, kit.RMS(x[:opening]))
				t.Logf("sub %d %d F/2 %.1f above %.1f peakOffset %.1f", rank, j, db, above, peak-pitch/2)
			}
		}
		if rank >= 35 {
			t.Logf("base %d %.3f deviations %.3f %.3f %.3f %.3f", rank, f, clock(2).offset/2, clock(3).offset/3, clock(4).offset/4, clock(5).offset/5)
		}
		var peaks [5][]harpPeak
		for i := range peaks {
			peaks[i] = recurringLines(frames[i])
		}
		for h := 7.5; h <= 24.5; h++ {
			p, ok := nearbyPeak(peaks[0], h*f, 16)
			if !ok {
				continue
			}
			a, lo := nearbyPeak(peaks[1], h*f, 24)
			b, hi := nearbyPeak(peaks[2], h*f, 24)
			r := clock(h)
			_, first := nearbyPeak(peaks[3], h*f, 24)
			_, last := nearbyPeak(peaks[4], h*f, 24)
			t.Logf("line %d %.1f Hz %.1f db %.1f detune %.2f drift %.2f short %.2f early %.2f late %.2f phase %.1f lock %.1f ends %t %t %.1f %.1f shortOK %t", rank, h, p.Hz, p.DB, p.Hz-h*f, r.offset, short(h).offset, r.early, r.late, closureDegrees(r.phase), closureDegrees(r.phase*r.phase), lo, hi, a.DB, b.DB, first && last)
			if previous == h-1 {
				t.Logf("pair %d %.1f closure %.1f drift %.2f", rank, previous, closureDegrees(r.phase*cmplx.Conj(prev.phase)), r.offset-prev.offset)
				if previous == 17.5 {
					pairs = append(pairs, measureClosure(x[:closureWidth], f, 17.5*f, 18.5*f))
					group[0].add(prev, r)
					if rank >= 37 && rank <= 41 {
						group[1].add(prev, r)
					}
				}
			}
			prev, previous = r, h
		}
	}
	if len(pairs) > 1 {
		var unreferenced complex128
		for _, p := range pairs {
			unreferenced += p.high * cmplx.Conj(p.low)
		}
		t.Logf("onset n %d unreferenced %.3f", len(pairs), cmplx.Abs(unreferenced)/float64(len(pairs)))
		for _, h := range []int{-1, 17, 18} {
			mean, tail := closureShuffle(pairs, h)
			t.Logf("shuffle h %d mean %.3f tail %.5f", h, mean, tail)
		}
	}
	for i, g := range group {
		if len(g.drift) > 0 {
			n := float64(len(g.drift))
			t.Logf("concentration %d n %d lock %.3f %.3f adjacent %.3f angle %.1f median drift difference %.2f", i, len(g.drift), cmplx.Abs(g.low)/n, cmplx.Abs(g.high)/n, cmplx.Abs(g.pair)/n, closureDegrees(g.pair), kit.Median(g.drift))
		}
	}
}

type halfGroup struct {
	low, high, pair complex128
	drift           []float64
}

func (g *halfGroup) add(a, b halfLine) {
	g.low += a.phase * a.phase
	g.high += b.phase * b.phase
	g.pair += b.phase * cmplx.Conj(a.phase)
	g.drift = append(g.drift, math.Abs(b.offset-a.offset))
}

// The upper peak scanner starts at 1.8 kHz. Probe a direct half-rate
// component separately, with the same window and RMS convention.
func halfBase(x []float64, f, rms float64) (levelDB, aboveFloor, peakHz float64) {
	scale := math.Sqrt2 / (.42 * (closureWidth - 1) * rms)
	level := func(hz float64) float64 { return 20 * math.Log10(scale*cmplx.Abs(closureTone(x[:closureWidth], hz))) }
	var noise []float64
	for d := 30.; d <= 90; d += 5 {
		noise = append(noise, level(f/2-d), level(f/2+d))
	}
	db := level(f / 2)
	hz, best := f/2, db
	for d := -20.; d <= 20; d += .5 {
		if y := level(f/2 + d); y > best {
			best, hz = y, f/2+d
		}
	}
	return db, db - kit.Median(noise), hz
}

func TestHarpHalfBase(t *testing.T) {
	const f = 277.
	x := make([]float64, closureWidth)
	for i := range x {
		a := turn * f * float64(i) / sr
		x[i] = math.Cos(a) + .002*math.Cos(a/2)
	}
	db, above, peak := halfBase(x, f, 1/math.Sqrt2)
	if math.Abs(db-20*math.Log10(.002)) > .1 || above < 10 || peak != f/2 {
		t.Fatal(db, above, peak)
	}
}

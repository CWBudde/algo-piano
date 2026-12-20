package struck

import (
	"math"
	"math/cmplx"
	"os"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestHarpFamily(t *testing.T) {
	// Unknown gain, phase and time origin, including a stronger sideband
	// than carrier. The signed spectrum should locate the carrier.
	const f, center = 233., 4495.
	for shift := -2; shift <= 2; shift++ {
		for _, phase := range []float64{.23, 1.79} {
			slope := make([]float64, closureWidth)
			base := make([]float64, len(slope))
			x := make([]float64, len(slope))
			for i := range x {
				u := turn * float64(i) / sr
				a := f*u + phase
				base[i] = math.Cos(a)
				slope[i] = .4 - 2*math.Cos(a) + .9*math.Cos(2*a) - .5*math.Cos(3*a) + .17*math.Cos(4*a)
				x[i] = .01 * base[i]
				for j, c := range []float64{.085, -.25, .45, -1, .4, -1, .45, -.25, .085} {
					order := j - 4
					hz := center + float64(shift+order)*f
					x[i] += .0004 * c * real(familyResponse(hz)*cmplx.Rect(1, hz*u+float64(order)*phase+.37))
				}
			}
			template := familySlope(slope, base, f)
			obs := familyRead(x, center, f)
			scores := familyScores(obs, template, center, f)
			if familyBest(scores) != shift || scores[shift+2] < .999 {
				t.Fatal(shift, phase, scores)
			}
		}
	}
}

func TestHarpFamilyProbe(t *testing.T) {
	a, f := syntheticHarpStrike()
	slope := make([]float64, 2*closureWidth)
	got := traceHarpPickup(a, f, 4, slope)
	want := traceHarpStages(a, f, 4)
	for j := range got {
		if !slices.Equal(got[j], want[j]) {
			t.Fatal("slope probe changed stage", j)
		}
	}
	if !kit.Finite(slope) || !(kit.RMS(slope) > 0) {
		t.Fatal("invalid pickup slope")
	}
}

// From flux to line voltage. The common winding sign and scale get
// absorbed into the unknown complex carrier. Retain the 4x midpoint
// circuit's frequency warping and substep averaging.
func familyResponse(hz float64) complex128 {
	u := math.Pi * hz / (4 * sr)
	w := 8 * sr * math.Tan(u)
	avg := math.Sin(4*u) / (4 * math.Sin(u))
	return complex(0, -turn*hz*avg) / complex(harpR, harpL*w) * cmplx.Rect(1, clockHP(hz))
}

// Use the measured H1 voltage phase as each channel's clock. A weak
// carrier at offset m produces line j through slope harmonic j-m.
type familyTemplate [9]complex128
type familyVector [5]complex128

func familySlope(slope, voltage []float64, f float64) familyTemplate {
	var g familyTemplate
	phase := cmplx.Phase(closureTone(voltage, f))
	for j := 0; j <= 4; j++ {
		z := closureTone(slope, float64(j)*f) * cmplx.Rect(1, -float64(j)*phase)
		g[4+j], g[4-j] = z, cmplx.Conj(z)
	}
	return g
}

func familyRead(x []float64, center, f float64) familyVector {
	var v familyVector
	phase := cmplx.Phase(closureTone(x, f))
	for j := range v {
		n := float64(j - 2)
		v[j] = closureTone(x, center+n*f) * cmplx.Rect(1, -n*phase)
	}
	return v
}

func (g familyTemplate) predict(center, f float64, shift int) familyVector {
	var v familyVector
	for j := range v {
		hz := center + float64(j-2)*f
		v[j] = g[j+2-shift] * familyResponse(hz)
	}
	return v
}

// Fraction of complex line energy explained by one unknown carrier.
// Use all five slots for every assignment, even below the detection
// gates. A missing predicted companion therefore counts against it.
func familyScores(obs familyVector, g familyTemplate, center, f float64) [5]float64 {
	var scores [5]float64
	for m := range scores {
		pred := g.predict(center, f, m-2)
		var dot complex128
		var xx, yy float64
		for i, v := range pred {
			dot += cmplx.Conj(v) * obs[i]
			xx += real(v * cmplx.Conj(v))
			yy += real(obs[i] * cmplx.Conj(obs[i]))
		}
		if xx*yy > 0 {
			scores[m] = real(dot*cmplx.Conj(dot)) / (xx * yy)
		}
	}
	return scores
}

func familyBest(score [5]float64) int { return slices.Index(score[:], slices.Max(score[:])) - 2 }

type familyFrame struct {
	rank         int
	later, known bool
	center, f    float64
	detected     [5]bool
	obs          familyVector
	g            familyTemplate
	scores       [5]float64
	truth        int
}

func familyHeld(rank int) bool { return rank == 32 || rank == 35 || rank == 38 || rank == 41 }

// Select the recurring anchor without the reserved ranks. Retain a
// separate all-ranks view to compare directly with the earlier study.
func familyFrames(y []stageStrike, tip []stageStrike, templates [][2]familyTemplate, center float64, split bool) []familyFrame {
	var rows []harpPeakStudy
	for i, s := range y {
		if !split || !familyHeld(i+30) {
			rows = append(rows, harpPeakStudy{Center: center, Rec: s.frames})
		}
	}
	anchor := recurringAnchor(rows)
	var out []familyFrame
	for i, s := range y {
		c, ok := nearbyPeak(recurringLines(s.frames[0]), anchor, 12)
		if !ok {
			continue
		}
		for tick, frame := range s.frames {
			peaks := recurringLines(frame)
			a, ok := nearbyPeak(peaks, c.Hz, 8)
			if !ok {
				continue
			}
			r := familyFrame{rank: i + 30, center: a.Hz, f: frame.Pitch, g: templates[i][tick], later: tick == 1}
			n := 0
			var truth []int
			for j := range r.detected {
				hz := r.center + float64(j-2)*r.f
				if _, ok := nearbyPeak(peaks, hz, 8); ok {
					r.detected[j] = true
					n++
				}
				if tip != nil {
					if _, ok := nearbyPeak(recurringLines(tip[i].frames[tick]), hz, 8); ok {
						truth = append(truth, j-2)
					}
				}
			}
			if n < 2 {
				continue
			}
			if len(truth) == 1 {
				r.truth, r.known = truth[0], true
			}
			x := s.x[tick*closureWidth : (tick+1)*closureWidth]
			r.obs = familyRead(x, r.center, r.f)
			r.scores = familyScores(r.obs, r.g, r.center, r.f)
			out = append(out, r)
		}
	}
	return out
}

func familyMean(rows []familyFrame) [5]float64 {
	var score [5]float64
	for _, r := range rows {
		for j, v := range r.scores {
			score[j] += v / float64(len(rows))
		}
	}
	return score
}

func familyCheck(t *testing.T, k int, name string, split bool, group, m int, set []familyFrame) (one, two []float64) {
	var levels []float64
	for _, r := range set {
		pred := r.g.predict(r.center, r.f, m)
		for gap := 1; gap <= 2; gap++ {
			for i := 0; i+gap < 5; i++ {
				j := i + gap
				if !r.detected[i] || !r.detected[j] {
					continue
				}
				z := r.obs[j] * cmplx.Conj(r.obs[i]) * pred[i] * cmplx.Conj(pred[j])
				err := math.Abs(closureDegrees(z))
				if gap == 1 {
					one = append(one, err)
				} else {
					two = append(two, err)
					levels = append(levels, math.Abs(kit.DB20(cmplx.Abs(r.obs[j]*pred[i])/cmplx.Abs(r.obs[i]*pred[j]))))
				}
			}
		}
	}
	t.Logf("check %d %s split %t set %d one %d %.1f two %d %.1f dB %.1f", k, name, split, group, len(one), kit.Median(one), len(two), kit.Median(two), kit.Median(levels))
	return one, two
}

// A global recording polarity reversal changes the sign of odd-offset
// lines in the H1 clock. Apply this control uniformly, never choose
// polarity per key or strike. Pairs two steps apart are invariant.
func reverseFamily(rows []familyFrame) []familyFrame {
	out := slices.Clone(rows)
	for i := range out {
		r := &out[i]
		r.obs[1], r.obs[3] = -r.obs[1], -r.obs[3]
		r.scores = familyScores(r.obs, r.g, r.center, r.f)
	}
	return out
}

type familyValidation struct {
	score, anchor, one, two []float64
}

func familySummary(t *testing.T, k int, name string, rows []familyFrame, split bool) (validation familyValidation) {
	var train, held, later []familyFrame
	var hits [5]int
	var truth, votes [5]int
	var right int
	for _, r := range rows {
		if r.later {
			later = append(later, r)
			continue
		}
		for j, b := range r.detected {
			if b {
				hits[j]++
			}
		}
		m := familyBest(r.scores)
		votes[m+2]++
		if r.known {
			truth[r.truth+2]++
			if r.truth == m {
				right++
			}
		}
		if split && familyHeld(r.rank) {
			held = append(held, r)
		} else {
			train = append(train, r)
		}
	}
	if len(train) == 0 {
		t.Logf("empty %d %s split %t held %d", k, name, split, len(held))
		return
	}
	score := familyMean(train)
	m := familyBest(score)
	t.Logf("family %d %s split %t hits %v votes %v truth %v right %d", k, name, split, hits, votes, truth, right)
	for j, set := range [][]familyFrame{train, held, later} {
		if len(set) == 0 {
			continue
		}
		one, two := familyCheck(t, k, name, split, j, m, set)
		if j == 1 {
			validation.one, validation.two = one, two
			for _, r := range set {
				validation.score = append(validation.score, r.scores[m+2])
				validation.anchor = append(validation.anchor, r.scores[2])
			}
		}
		var carrier []float64
		var signs [4]complex128
		var counts [4]int
		for _, r := range set {
			carrier = append(carrier, r.center+float64(m)*r.f)
			for i := range 4 {
				if r.detected[i] && r.detected[i+1] {
					z := phaseUnit(r.obs[i+1] * cmplx.Conj(r.obs[i]))
					signs[i] += z
					counts[i]++
				}
			}
		}
		var angles [4]float64
		for i, z := range signs {
			angles[i] = math.NaN()
			if counts[i] > 0 {
				angles[i] = closureDegrees(z)
			}
		}
		t.Logf("scores %d %s split %t set %d n %d m %d Hz %.1f scores %.3f edges %v phase %.1f", k, name, split, j, len(set), m, kit.Median(carrier), familyMean(set), counts, angles)
	}
	return validation
}

func familyCollector(k int, center float64) func([]float64) stageStrike {
	scan := newPeakScanFor([][2]int{{0, 120}, {120, 120}})
	return func(x []float64) stageStrike { return stageStrike{x, scan(x, k, center)} }
}

func familyRecordings(targets []siTarget, read func(lowStrike) []float64, collect func([]float64) stageStrike) []stageStrike {
	kit.Assert(len(targets) == 13, "rank count")
	var rec []stageStrike
	for j, a := range targets {
		kit.Assert(a.s.Rank == 30+j, "rank mismatch")
		rec = append(rec, collect(slices.Clone(read(a.s)[:2*closureWidth])))
	}
	return rec
}

// Only the observation at the output jack changes sign for ETI.
// The calibration study comparing conventions explicitly requests
// the original voltage. Never change the feedback loop or winding map.
type voltageReference int

const (
	etiReference voltageReference = iota
	solverReference
)

func (ref voltageReference) voltage(raw []float64) []float64 {
	if ref == solverReference {
		return raw
	}
	return kit.Scaled(raw, -1)
}

func (ref voltageReference) familySignals(targets []siTarget, model strikeFork, collect func([]float64) stageStrike) (tip, volt []stageStrike, templates [][2]familyTemplate) {
	for _, a := range targets {
		slope := make([]float64, 2*closureWidth)
		y := traceHarpPickup(a, model, 4, slope)
		tip = append(tip, collect(y[0]))
		v := collect(ref.voltage(y[2]))
		volt = append(volt, v)
		var g [2]familyTemplate
		for j, f := range v.frames {
			l, r := j*closureWidth, (j+1)*closureWidth
			g[j] = familySlope(slope[l:r], v.x[l:r], f.Pitch)
		}
		templates = append(templates, g)
	}
	return tip, volt, templates
}

func TestLowHarpFamily(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_FAMILY") != "1" {
		t.Skip()
	}
	params, law := circuitParams(root)
	byKey, read := stagePanel(t, root)
	var checks [2][2][11]familyValidation
	kit.Parallel(11, 4, func(i int) {
		k := i + 53
		models := strikeReference(params, law, k, false)
		center := harpPeakCenter(models[1])
		collect := familyCollector(k, center)
		rec := familyRecordings(byKey[i], read, collect)
		for h, model := range models {
			name := [2]string{"original", "retuned"}[h]
			tip, volt, templates := etiReference.familySignals(byKey[i], model, collect)
			familySummary(t, k, name, familyFrames(volt, tip, templates, center, false), false)
			for _, split := range []bool{false, true} {
				rows := familyFrames(rec, nil, templates, center, split)
				a := familySummary(t, k, "eti-"+name, rows, split)
				b := familySummary(t, k, "opposite-"+name, reverseFamily(rows), split)
				if split {
					checks[h][0][i], checks[h][1][i] = a, b
				}
			}
		}
	})
	for h, model := range checks {
		for p, keys := range model {
			var score, anchor, one, two []float64
			for _, v := range keys {
				score = append(score, v.score...)
				anchor = append(anchor, v.anchor...)
				one = append(one, v.one...)
				two = append(two, v.two...)
			}
			t.Logf("reserved model %d opposite %d strikes %d score %.5f anchor %.5f one %d %.2f two %d %.2f", h, p, len(score), kit.Sum(score)/float64(len(score)), kit.Sum(anchor)/float64(len(anchor)), len(one), kit.Median(one), len(two), kit.Median(two))
		}
	}
}

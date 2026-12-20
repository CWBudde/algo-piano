package struck

import (
	"math"
	"math/cmplx"
	"os"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestHarpPolarity(t *testing.T) {
	// Changing the origin shifts harmonic phases by their order. A global
	// reversal adds pi to every order, distinguishable using H2 and H4.
	tone := func(f, phase, gain float64) []float64 {
		x := make([]float64, closureWidth)
		for i := range x {
			u := turn*f*float64(i)/sr + phase
			x[i] = gain * (.4*math.Cos(2*u+.1) + .07*math.Sin(3*u) + .2*math.Cos(4*u-.3) + .09*math.Sin(5*u))
			x[i] += math.Cos(u-.7) + .4*math.Cos(19*u+.3)
		}
		return x
	}
	a := lowPhasors(tone(233, .4, 1), 233)
	for _, sign := range []float64{1, -1} {
		b := lowPhasors(tone(234, -.9, .05*sign), 234)
		if d := lowSignMargin(a, b, 2); !(sign*d > 35) {
			t.Fatal(sign, d)
		}
		if d := evenClosure(a, b); !(sign*math.Cos(d) > .999) {
			t.Fatal(sign, d)
		}
	}
	var odd [6]complex128
	odd[3], odd[5] = .5i, 1
	if d := lowSignMargin(odd, odd, 2); math.Abs(d) > 1e-6 {
		t.Fatal("odd-only polarity must be ambiguous", d)
	}
}

// Feed the legacy difference operator the same linkage as the coupled
// solver. Compare one free mode before loading and wiring so neither
// pickup geometry nor circuit phase can account for the sign.
func TestHarpPolarityConvention(t *testing.T) {
	const dt = 1. / (4 * sr)
	p := coupledPickup{offset: .22, gap: .5, linkage: .00055, shortening: 12}
	m := []forkCoordinate{{omega: turn * 233, v: 1}}
	sys := newCoupled(coupledKey{mass: .001, pickup: p}, 1, 3, dt, m, []float64{1}, false)
	probe := attackProbe{velocity: make([]float64, 1)}
	x, emf, delta := make([]float64, 4096), make([]float64, 4096), make([]float64, 4096)
	for i := range x {
		sys.observedStep(&probe)
		x[i], emf[i] = sys.modes[0].q, probe.emf
	}
	orbitField{Gap: 1}.readFlux(delta, x, x, 1, 1, func(_ orbitField, q, _ float64) float64 {
		return p.linkage * p.field(q, q).axial
	})
	for i := range delta {
		delta[i] = delta[i]/dt + emf[i]
	}
	if err := kit.RMS(delta) / kit.RMS(emf); !(err < 1e-4) {
		t.Fatal("expected opposite flux derivatives", err)
	}
}

func lowPhasors(x []float64, f float64) (v [6]complex128) {
	for h := 1; h < len(v); h++ {
		v[h] = closureTone(x, float64(h)*f)
	}
	return v
}

// Signed dB advantage of the current output polarity, allowing a
// separate time origin under each sign. Normalize the two harmonic
// vectors so differences in recording gain do not weight the result.
func lowSignMargin(a, b [6]complex128, first int) float64 {
	var aa, bb float64
	var cross [6]complex128
	for h := first; h < len(a); h++ {
		aa += polarPower(a[h])
		bb += polarPower(b[h])
		cross[h] = a[h] * cmplx.Conj(b[h])
	}
	if aa*bb == 0 {
		return 0
	}
	var plus, minus float64
	for i := range 720 {
		q := cmplx.Rect(1, turn*float64(i)/720)
		var z complex128
		for h := len(a) - 1; h >= 1; h-- {
			z = (z + cross[h]) * q
		}
		plus = max(plus, real(z))
		minus = max(minus, -real(z))
	}
	norm := math.Sqrt(aa * bb)
	return 10 * math.Log10(max(1e-12, 1-minus/norm)/max(1e-12, 1-plus/norm))
}

// H2 + H2 - H4 cancels the time origin and the direction of motion.
// Unlike a voltage sign change, half a cycle of delay cannot invert it.
func evenClosure(a, b [6]complex128) float64 {
	z := func(v [6]complex128) complex128 { return v[2] * v[2] * cmplx.Conj(v[4]) }
	return cmplx.Phase(z(a) * cmplx.Conj(z(b)))
}

type lowSignRow struct {
	key, rank                    int
	primary, opening, full, even float64
}

func lowSignRows(rec, model []stageStrike, k int) []lowSignRow {
	var rows []lowSignRow
	for i, r := range rec {
		measure := func(s stageStrike, tick int) [6]complex128 {
			return lowPhasors(s.x[tick*closureWidth:(tick+1)*closureWidth], s.frames[tick].Pitch)
		}
		a, b := measure(r, 1), measure(model[i], 1)
		rows = append(rows, lowSignRow{
			key: k, rank: i + 30, primary: lowSignMargin(a, b, 2), full: lowSignMargin(a, b, 1),
			opening: lowSignMargin(measure(r, 0), measure(model[i], 0), 2),
			even:    math.Abs(evenClosure(a, b)) * 360 / turn,
		})
	}
	return rows
}

// Neither the high-frequency peak selection nor eligibility of upper
// pairs enters this vote. Every key contributes the same nine ranks.
func lowSignReport(t *testing.T, name string, keys [11][]lowSignRow) bool {
	var train, held []float64
	for _, rows := range keys {
		var vals [2][]float64
		for _, r := range rows {
			j := 0
			if familyHeld(r.rank) {
				j = 1
			}
			vals[j] = append(vals[j], r.primary)
		}
		t.Logf("key %d %s train %.2f held %.2f", rows[0].key, name, kit.Median(vals[0]), kit.Median(vals[1]))
		train = append(train, vals[0]...)
		held = append(held, vals[1]...)
	}
	if len(train) != 99 || len(held) != 44 {
		t.Fatal("incomplete polarity panel")
	}
	for _, test := range []bool{false, true} {
		var n, reverse, clear, clearPositive, open, full, even int
		var margins, angles []float64
		for _, rows := range keys {
			for _, r := range rows {
				if familyHeld(r.rank) != test {
					continue
				}
				n++
				if r.primary < 0 {
					reverse++
				}
				if r.primary < -1 {
					clear++
				}
				if r.primary > 1 {
					clearPositive++
				}
				if r.opening < 0 {
					open++
				}
				if r.full < 0 {
					full++
				}
				if r.even > 90 {
					even++
				}
				angles = append(angles, r.even)
				margins = append(margins, r.primary)
			}
		}
		t.Logf("low %s held %t n %d reverse %d clearReverse %d clearExisting %d median %.2f opening %d full %d H24 %d absDeg %.2f", name, test, n, reverse, clear, clearPositive, kit.Median(margins), open, full, even, kit.Median(angles))
	}
	return kit.Median(train) < 0
}

// Choose the sign before selecting the upper carrier on nonreserved
// strikes. For the opposite-sign control retain that same assignment.
func predictUpperSign(t *testing.T, name string, rows [11][]familyFrame, reverse bool) {
	var score, opposite, one, other, two []float64
	var right, improve int
	for i, all := range rows {
		if reverse {
			all = reverseFamily(all)
		}
		var train, held []familyFrame
		for _, r := range all {
			if r.later {
				continue
			}
			if familyHeld(r.rank) {
				held = append(held, r)
			} else {
				train = append(train, r)
			}
		}
		if len(train) == 0 || len(held) == 0 {
			continue
		}
		m := familyBest(familyMean(train))
		alt := reverseFamily(held)
		a, b := familyCheck(t, i+53, name, true, 1, m, held)
		c, _ := familyCheck(t, i+53, name+"-opposite", true, 1, m, alt)
		one = append(one, a...)
		other = append(other, c...)
		two = append(two, b...)
		for _, v := range a {
			if v < 90 {
				right++
			}
		}
		for j, r := range held {
			x, y := r.scores[m+2], alt[j].scores[m+2]
			score = append(score, x)
			opposite = append(opposite, y)
			if x > y {
				improve++
			}
		}
	}
	if len(score) != 26 || len(one) != 45 || len(two) != 46 {
		t.Fatal("upper panel changed", len(score), len(one), len(two))
	}
	t.Logf("upper %s reverse %t n %d score %.5f opposite %.5f wins %d adjacent %d %.2f opposite %.2f right %d two %d %.2f", name, reverse, len(score), kit.Sum(score)/float64(len(score)), kit.Sum(opposite)/float64(len(opposite)), improve, len(one), kit.Median(one), kit.Median(other), right, len(two), kit.Median(two))
}

func TestLowHarpPolarity(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_POLARITY") != "1" {
		t.Skip()
	}
	params, law := circuitParams(root)
	byKey, read := stagePanel(t, root)
	var low [3][11][]lowSignRow
	var upper [2][11][]familyFrame
	kit.Parallel(11, 4, func(i int) {
		k := i + 53
		models := strikeReference(params, law, k, false)
		center := harpPeakCenter(models[1])
		collect := familyCollector(k, center)
		rec := familyRecordings(byKey[i], read, collect)
		// Replay the earlier viscoelastic readout with the same wired73
		// grouping on these keys, to compare the two sign conventions.
		var legacy []stageStrike
		for _, a := range byKey[i] {
			u := a.s.Voice
			x, _ := u.v.renderLoss(u.m, a.s.Rank, 2*closureWidth, u.q, nil, &a.s.Loss)
			legacy = append(legacy, collect(x))
		}
		low[2][i] = lowSignRows(rec, legacy, k)
		for h, model := range models {
			_, volt, templates := solverReference.familySignals(byKey[i], model, collect)
			low[h][i] = lowSignRows(rec, volt, k)
			upper[h][i] = familyFrames(rec, nil, templates, center, true)
		}
	})
	lowSignReport(t, "legacy", low[2])
	for h, name := range []string{"original", "retuned"} {
		reverse := lowSignReport(t, name, low[h])
		predictUpperSign(t, name, upper[h], reverse)
	}
}

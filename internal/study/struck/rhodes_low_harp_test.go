package struck

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Compare changes rather than absolute tuning. Reject missing or
// conflicting harmonic estimates instead of falling back to weak H1.
func harpGlide(a, b [2]float64) float64 {
	d2, d4 := 1200*math.Log2(b[0]/a[0]), 1200*math.Log2(b[1]/a[1])
	if !(math.Abs(d2-d4) <= 1) {
		return math.NaN()
	}
	return (d2 + d4) / 2
}

func harpPanel(root string) []lowStrike {
	return harpStrikes(root, lowPanel())
}

func harpStrikes(root string, strikes []lowStrike) []lowStrike {
	panel, p, mass := contactStrikes(root, strikes)
	prepare := relaxPrepare("relax", relaxBest(root), p, mass)
	for i, s := range panel {
		b := prepare(s)
		o := &b.Voice.m.Tine.Base.Orbit
		o.Fields = map[string]orbitField{"both": o.Fields["both"].wired73(s.Key)}
		panel[i] = b
	}
	return panel
}

func TestLowHarpPitch(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_STUDY") != "1" {
		t.Skip()
	}
	panel := harpPanel(root)
	windows := [][2]float64{{.12, .22}, {.3, .45}, {.75, .9}, {1.8, 2}}
	batch := make([][][]string, len(panel))
	kit.Parallel(len(panel), 6, func(i int) {
		s := panel[i]
		rec := kit.ReadF32(s.path())[:22*sr/10]
		ref := phaseBands(rec, gapPitch(rec[:sr], s.Key))
		tr, _ := lowMechanical(s, 0)
		h := tr.Handoff
		// The scale convention is one metre per second per launch unit.
		// Use the physical deflection divided by nominal free tine length.
		divisor := h.state[0].omega * s.Voice.v.modes[0].length
		for _, w := range windows {
			mid := (w[0] + w[1]) / 2
			ratio := phaseEnergy(h, 1, mid) / (divisor * divisor)
			batch[i] = append(batch[i], phaseRow(s.Key, s.Rank, s.Split, mid, inspectHz(ref, 2, w[0], w[1]), inspectHz(ref, 4, w[0], w[1]), ratio))
		}
	})
	rows := [][]string{strings.Fields("key rank split center_s f2_over_2 f4_over_4 relative_amplitude_squared")}
	for _, a := range batch {
		rows = append(rows, a...)
	}
	writeGapCSV(filepath.Join(root, "harp-pitch.csv"), rows)
}

func TestLowHarpPitchReport(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_STUDY") != "1" {
		t.Skip()
	}
	panel := lowPanel()
	rows := lowReadCSV(root, "harp-pitch.csv")
	if len(rows) != 4*len(panel) {
		t.Fatal("incomplete pitch panel")
	}
	type point struct {
		hz    [2]float64
		ratio float64
	}
	data := make([][4]point, len(panel))
	for i, r := range rows {
		s := panel[i/4]
		if lowFloat(r[0]) != float64(s.Key) || lowFloat(r[1]) != float64(s.Rank) || s.Split != r[2] || lowFloat(r[3]) != [4]float64{.17, .375, .825, 1.9}[i%4] {
			t.Fatal("unpaired pitch row", i)
		}
		data[i/4][i%4] = point{[2]float64{lowFloat(r[4]), lowFloat(r[5])}, lowFloat(r[6])}
	}
	// Estimate a single weakly nonlinear frequency coefficient using
	// within-strike changes on training keys and ranks only.
	for _, span := range [][2]int{{0, 2}, {1, 2}, {2, 3}} {
		type pair struct{ d, x float64 }
		pairs := make([]pair, len(panel))
		var xx, xy float64
		var train []float64
		for i, s := range panel {
			a, b := data[i][span[0]], data[i][span[1]]
			p := pair{harpGlide(a.hz, b.hz), b.ratio - a.ratio}
			pairs[i] = p
			if s.Split == "train" && s.Rank >= 30 && !math.IsNaN(p.d) {
				xx += p.x * p.x
				xy += p.x * p.d
				train = append(train, p.d)
			}
		}
		slope := xy / xx
		kit.Assert(xx > 0 && !math.IsNaN(slope), "invalid pitch training")
		constant := kit.Median(train)
		t.Logf("span %v train %d cents per squared ratio %.3g constant %.3f", span, len(train), slope, constant)
		for _, g := range []struct {
			name               string
			lo, hi, rmin, rmax int
		}{
			{"held", 28, 51, 30, 42}, {"low", 28, 39, 30, 42}, {"next", 40, 51, 30, 42}, {"loud", 28, 39, 39, 42}, {"mid", 28, 39, 30, 36}, {"soft", 28, 51, 6, 24}, {"upper", 52, 100, 30, 42},
		} {
			var all, wins, drop int
			var before, after, signed, fixed []float64
			for i, s := range panel {
				if s.Key < g.lo || s.Key > g.hi || s.Rank < g.rmin || s.Rank > g.rmax || s.Split == "train" && g.rmin >= 30 {
					continue
				}
				all++
				p := pairs[i]
				if math.IsNaN(p.d) {
					continue
				}
				d, e := math.Abs(p.d), math.Abs(p.d-slope*p.x)
				if e < d {
					wins++
				}
				if p.d < -5 {
					drop++
				}
				before = append(before, d)
				after = append(after, e)
				signed = append(signed, p.d)
				fixed = append(fixed, math.Abs(p.d-constant))
			}
			t.Logf("%s n %d/%d median glide %.3f mean abs zero/amplitude/constant %.3f %.3f %.3f wins vs zero %d drops %d", g.name, len(before), all, kit.Median(signed), kit.Mean(before), kit.Mean(after), kit.Mean(fixed), wins, drop)
		}
	}
}

type harpPower struct{ total, near, between float64 }

// Equal-width masks on and halfway between harmonics. Leave the rest
// unassigned. Total band power is independent of pitch estimation.
func harpBand(x []float64, fft func([]float64) []float64, hz func(float64) float64) harpPower {
	var p harpPower
	var frames, valid float64
	for center := sr / 4; center <= 95*sr/100; center += sr / 50 {
		f0 := hz(float64(center) / sr)
		frames++
		if f0 > 0 {
			valid++
		}
		for j, v := range fft(x[center-4096:]) {
			f := float64(j) * sr / 8192
			if f < 2000 || f >= 6000 {
				continue
			}
			p.total += v
			if !(f0 > 0) {
				continue
			}
			d := math.Abs(math.Remainder(f, f0))
			width := math.Min(10, .24*f0)
			if d <= width {
				p.near += v
			} else if f0/2-d <= width {
				p.between += v
			}
		}
	}
	p.total /= frames
	if valid < .75*frames {
		p.near, p.between = math.NaN(), math.NaN()
	} else {
		p.near /= valid
		p.between /= valid
	}
	return p
}

func harpRead(o orbitPatch, x []float64, scale float64) []float64 {
	y := make([]float64, len(x))
	o.Fields["both"].pickup(y, x, x, o.Fork.Gap*scale, 4)
	return y
}

func TestLowHarpBand(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_STUDY") != "1" {
		t.Skip()
	}
	panel := harpPanel(root)
	batch := make([][][]string, len(panel))
	kit.Parallel(len(panel), 6, func(i int) {
		s := panel[i]
		rec := kit.ReadF32(s.path())[:decayLength]
		tr, o := lowMechanical(s, decayLength)
		fft := etiPowerWindow(8192, 8192)
		ref := phaseBands(rec[:sr*11/10], gapPitch(rec[:sr], s.Key))
		measured := func(t float64) float64 {
			a, b := inspectHz(ref, 2, t-.02, t+.02), inspectHz(ref, 4, t-.02, t+.02)
			if math.Abs(1200*math.Log2(a/b)) <= 1 {
				return (a + b) / 2
			}
			return math.NaN()
		}
		nominal := func(float64) float64 { return kit.PitchHz(s.Key) }
		db := func(x float64) float64 { return 10 * math.Log10(max(x, 1e-20)) }
		band := func(y []float64) float64 { return harpBand(y, fft, nominal).total }
		refPower := harpBand(rec, fft, measured)
		recLevel := db(refPower.total / kit.Power(rec[:opening]))
		analyze := panelAnalyzer(decayStarts...)
		target := analyze(rec)
		motion := tr.x
		short := motion[:sr*11/10]
		tr.x = short
		fund := lowFundamental(tr, s.Voice.v)
		// Preserve all modes in the contact. Read out only the fundamental
		// after separation. No windows here overlap the handoff.
		full := harpRead(o, short, 1)
		pure := harpRead(o, fund, 1)
		linear := make([]float64, len(short))
		o.Fields["both"].readFlux(linear, short, short, o.Fork.Gap, 4, func(_ orbitField, x, _ float64) float64 { return x })
		base := band(full)
		vals := []float64{recLevel, db(refPower.near / refPower.between), db(band(pure) / base), db(band(kit.Sub(full, pure)) / base), db(band(linear) / kit.Power(linear[:opening]))}
		// Keep the relative vertical offset constant and change only
		// effective field width. Use identical motion for every readout.
		for _, scale := range []float64{1, .8, .9, 1.1, 1.2} {
			y := harpRead(o, motion, scale)
			if scale == 1 {
				kit.Assert(kit.Peak(kit.Sub(y[:len(full)], full)) == 0, "readout mismatch")
			}
			z := decayMetric(target, analyze(y))
			p := harpBand(y, fft, nominal)
			high := db(p.total / kit.Power(y[:opening]))
			stats := []float64{scale, high - recLevel, stageSpectral(z), z.Attack, z.Body, z.Late, db(p.near / p.between)}
			batch[i] = append(batch[i], phaseRow(s.Key, s.Rank, s.Split, append(stats, vals...)...))
		}
	})
	rows := [][]string{strings.Fields("key rank split width high_error_db broadband attack body late model_contrast_db rec_high_db rec_contrast_db fund_over_full_db difference_over_full_db linear_high_db")}
	for _, a := range batch {
		rows = append(rows, a...)
	}
	writeGapCSV(filepath.Join(root, "harp-band.csv"), rows)
}

// Separate the free motion by mechanical origin before applying the
// nonlinear pickup. Removing a class also removes its cross-products.
func TestLowHarpModes(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_STUDY") != "1" {
		t.Skip()
	}
	panel := harpPanel(root)
	rows := make([][]string, len(panel))
	kit.Parallel(len(panel), 6, func(i int) {
		s := panel[i]
		tr, o := lowMechanical(s, 11*sr/10)
		v := s.Voice.v
		h := tr.Handoff
		n := int(math.Round(h.TimeMS * sr / 1000))
		fft := etiPowerWindow(8192, 8192)
		nom := func(float64) float64 { return kit.PitchHz(s.Key) }
		full := harpRead(o, tr.x, 1)
		base := harpBand(full, fft, nom)
		var parts [3][]float64
		for j := range parts {
			parts[j] = make([]float64, len(full))
		}
		for j, m := range h.state {
			if j == 0 {
				continue
			}
			class := 0
			if v.modes[j].Order > 0 {
				class = 1
				if m.omega >= turn*2000 {
					class = 2
				}
			}
			gain := h.state[0].omega * v.primary[j] / (.5 * forkParticipation(0, .18))
			ringImpact(parts[class][n:], m, gain, resonatorParams{}, false)
		}
		pure := lowFundamental(tr, v)
		for j := n; j < len(full); j++ {
			sum := pure[j] + parts[0][j] + parts[1][j] + parts[2][j]
			kit.Assert(math.Abs(sum-tr.x[j]) < 1e-8, "motion partition mismatch")
		}
		var values []float64
		for _, part := range parts {
			minus := harpRead(o, kit.Sub(tr.x, part), 1)
			diff := harpBand(kit.Sub(full, minus), fft, nom)
			remaining := harpBand(minus, fft, nom)
			values = append(values, 10*math.Log10(max(1e-20, diff.total/base.total)), 10*math.Log10(max(1e-20, remaining.total/base.total)))
		}
		rows[i] = phaseRow(s.Key, s.Rank, s.Split, values...)
	})
	header := strings.Fields("key rank split other_diff other_removed low_tine_diff low_tine_removed high_tine_diff high_tine_removed")
	writeGapCSV(filepath.Join(root, "harp-modes.csv"), append([][]string{header}, rows...))
}

func TestLowHarpReport(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_STUDY") != "1" {
		t.Skip()
	}
	band, modes := lowReadCSV(root, "harp-band.csv"), lowReadCSV(root, "harp-modes.csv")
	prior := lowReadCSV(root, "relax-scores.csv")
	panel := lowPanel()
	n := len(panel)
	if len(band) != 5*n || len(modes) != n || len(prior) != 3*n {
		t.Fatal("panel size")
	}
	for i, s := range panel {
		base := band[5*i]
		if lowFloat(base[0]) != float64(s.Key) || lowFloat(base[1]) != float64(s.Rank) || base[2] != s.Split || strings.Join(modes[i][:3], ",") != strings.Join(base[:3], ",") || lowFloat(base[5]) != lowFloat(prior[2*n+i][7]) {
			t.Fatal("baseline mismatch", i)
		}
	}
	for _, g := range []struct {
		name               string
		lo, hi, rmin, rmax int
	}{
		{"train", 28, 51, 30, 42}, {"held", 28, 51, 30, 42}, {"lowest held", 28, 39, 39, 42}, {"lowest all", 28, 39, 39, 42}, {"soft", 28, 51, 6, 24}, {"upper", 52, 100, 30, 42},
	} {
		for j := range 5 {
			var scores, high, attack, body, late, rec, model, removed []float64
			var wins int
			for i, s := range panel {
				if s.Key < g.lo || s.Key > g.hi || s.Rank < g.rmin || s.Rank > g.rmax {
					continue
				}
				if g.name != "lowest all" && g.name != "soft" && (s.Split == "train") != (g.name == "train") {
					continue
				}
				r := band[5*i+j]
				if lowFloat(r[5]) < lowFloat(band[5*i][5]) {
					wins++
				}
				scores = append(scores, lowFloat(r[5]))
				high = append(high, lowFloat(r[4]))
				attack = append(attack, lowFloat(r[6]))
				body = append(body, lowFloat(r[7]))
				late = append(late, lowFloat(r[8]))
				removed = append(removed, lowFloat(modes[i][8]))
				if v := lowFloat(r[11]); !math.IsNaN(v) {
					rec = append(rec, v)
					model = append(model, lowFloat(r[9]))
				}
			}
			if j == 0 || g.name == "train" || lowFloat(band[j][3]) == harpWidth {
				t.Logf("%s width %s n=%d wins=%d mean %.3f medians score %.2f attack %.2f body %.2f late %.2f high %.2f", g.name, band[j][3], len(scores), wins, kit.Mean(scores), kit.Median(scores), kit.Median(attack), kit.Median(body), kit.Median(late), kit.Median(high))
			}
			if j == 0 {
				t.Logf("near vs between n=%d recorded %.2f model %.2f, removing high tine %.2f dB", len(rec), kit.Median(rec), kit.Median(model), kit.Median(removed))
			}
		}
	}
}

package struck

import (
	"archive/zip"
	"math"
	"math/cmplx"
	"os"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestHarpCoexistPairs(t *testing.T) {
	f := harpFrame{Pitch: 277, Lines: []harpPeak{{4661, -65, 15, false}, {5215, -58, 17, false}, {5769, -60, 12, false}}}
	p := coexistPairs(f, 5215)
	if !p.low || !p.high || p.delta != 5 {
		t.Fatal(p)
	}
	f.Lines[2].Harmonic = true
	p = coexistPairs(f, 5215)
	if !p.low || p.high || !math.IsNaN(p.delta) {
		t.Fatal(p)
	}
	f.Lines = f.Lines[1:]
	p = coexistPairs(f, 5215)
	if p.low || p.high {
		t.Fatal("shared line counted twice")
	}
}

func TestHarpCoexistSeparate(t *testing.T) {
	f := harpFrame{Pitch: 277}
	for _, hz := range []float64{4661, 4938, 5215, 5492, 5769} {
		f.Lines = append(f.Lines, harpPeak{hz, -58, 17, false})
	}
	if len(coexistSeparate(f, 5215)) != 0 {
		t.Fatal("counted the original lines")
	}
	for _, hz := range []float64{4850, 5127, 5404} {
		f.Lines = append(f.Lines, harpPeak{hz, -64, 17, false})
	}
	if got := coexistSeparate(f, 5215); len(got) != 1 || got[0].Hz != 5127 || got[0].DB != -64 {
		t.Fatal(got)
	}
}

func TestHarpCoexistProjection(t *testing.T) {
	g := familyTemplate{.03, .1i, .2, 1i, .35, -1i, .2, -.1i, .03}
	a, b := g.predict(5215, 277, -1), g.predict(5215, 277, 1)
	for _, gain := range []float64{.01, 2} {
		for _, ratio := range []complex128{0, .3i, -1 + .2i, 3} {
			var z familyVector
			for i := range z {
				z[i] = complex(gain, 0) * (a[i] + ratio*b[i])
			}
			got := coexistFit(z, a, b)
			if !(got.both <= 1e-20 && math.Abs(got.ratio-cmplx.Abs(ratio)) <= 1e-10) {
				t.Fatal(got)
			}
			if ratio == 0 && got.single > 1e-20 || ratio != 0 && got.single < 1e-4 {
				t.Fatal(got)
			}
			// The middle coefficient must not enter the fit predicting it.
			z[2] += complex(gain, 0)
			if coexistFit(z, a, b).shared < .001 {
				t.Fatal("shared line leaked into prediction")
			}
		}
	}
}

// Midpoints from the previous nine-rank selection, in MIDI order.
var coexistCenters = [...]float64{5201.7, 4938.3, 5806.0}

func TestLowHarpCoexist(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("LOW_ZIP") == "" || os.Getenv("HARP_COEXIST") != "1" {
		t.Skip()
	}
	params, law := circuitParams(root)
	byKey, read := stagePanel(t, root)
	kit.Parallel(3, 3, func(i int) {
		k := 60 + i
		models := strikeReference(params, law, k, false)
		collect := familyCollector(k, harpPeakCenter(models[1]))
		targets := byKey[k-53]
		rec := familyRecordings(targets, read, collect)
		prior := coexistOrder(k)
		for h, model := range models {
			_, _, slopes := etiReference.familySignals(targets, model, collect)
			var fixed, detected, held, lower, upper coexistSummary
			for j, s := range rec {
				frame := s.frames[0]
				f := frame.Pitch
				mid := coexistMiddle(k, f)
				// Control for selecting the peak on the same strike.
				// This grid uses just the training median and low pitch.
				measure := func(center float64) coexistResult {
					z := familyRead(s.x[:closureWidth], center, f)
					g := slopes[j][0]
					return coexistFit(z, g.predict(center, f, prior), g.predict(center, f, -prior))
				}
				fixed.add(measure(mid))
				p := coexistPairs(frame, mid)
				if !p.low && !p.high {
					continue
				}
				rank := j + 30
				r := measure(p.center.Hz)
				detected.add(r)
				if familyHeld(rank) {
					held.add(r)
				}
				if rank <= 35 {
					lower.add(r)
				} else {
					upper.add(r)
				}
				t.Logf("predict %d %d %d competitor dB %.3f errors prior %.5f other %.5f both %.5f", k, h, rank, 20*math.Log10(r.ratio), r.single, r.other, r.both)
			}
			for idx, summary := range []coexistSummary{fixed, detected, held, lower, upper} {
				name := []string{"fixed", "detected", "held", "30-35", "36-42"}[idx]
				t.Logf("summary %d %d %s n %d competitor dB %.2f joint error change dB %.2f wins %d shared wins %d other wins %d", k, h, name, len(summary.ratios), kit.Median(summary.ratios), kit.Median(summary.changes), summary.wins, summary.shared, summary.other)
			}
		}
	})
}

type coexistSummary struct {
	ratios, changes     []float64
	wins, shared, other int
}

func (s *coexistSummary) add(r coexistResult) {
	s.ratios = append(s.ratios, 20*math.Log10(r.ratio))
	s.changes = append(s.changes, 10*math.Log10(r.both/r.single))
	if r.both < r.single {
		s.wins++
	}
	if r.shared < r.baseShared {
		s.shared++
	}
	if r.other < r.single {
		s.other++
	}
}

type coexistDetection struct {
	center    harpPeak
	low, high bool
	delta     float64
}

// Test a common middle peak flanked by lines at -2F and +2F.
// Report the outer-line difference only when both sides qualify.
func coexistPairs(f harpFrame, middle float64) coexistDetection {
	p := coexistDetection{delta: math.NaN()}
	lines := recurringLines(f)
	c, ok := nearbyPeak(lines, middle, 12)
	if !ok {
		return p
	}
	p.center = c
	l, lo := nearbyPeak(lines, c.Hz-2*f.Pitch, 8)
	h, hi := nearbyPeak(lines, c.Hz+2*f.Pitch, 8)
	p.low, p.high = lo, hi
	if lo && hi {
		p.delta = h.DB - l.DB
	}
	return p
}

type coexistResult struct {
	ratio, single, other, both, shared, baseShared float64
}

func coexistPower(x complex128) float64 { return real(x * cmplx.Conj(x)) }

// a is the carrier previously selected for this key, b the competing
// carrier two fundamentals away. Refit without each predicted slot.
// All errors use the same total observed energy for normalization.
func coexistFit(z, a, b familyVector) coexistResult {
	var r coexistResult
	var energy float64
	for _, v := range z {
		energy += coexistPower(v)
	}
	for skip := -1; skip < len(z); skip++ {
		var aa, bb float64
		var ab, az, bz complex128
		for i, v := range z {
			if i == skip {
				continue
			}
			aa += coexistPower(a[i])
			bb += coexistPower(b[i])
			ab += cmplx.Conj(a[i]) * b[i]
			az += cmplx.Conj(a[i]) * v
			bz += cmplx.Conj(b[i]) * v
		}
		det := aa*bb - coexistPower(ab)
		kit.Assert(energy > 0 && det > 1e-8*aa*bb, "degenerate line prediction")
		ca := (complex(bb, 0)*az - ab*bz) / complex(det, 0)
		cb := (complex(aa, 0)*bz - cmplx.Conj(ab)*az) / complex(det, 0)
		if skip < 0 {
			r.ratio = cmplx.Abs(cb) / cmplx.Abs(ca)
			continue
		}
		one := coexistPower(z[skip]-a[skip]*az/complex(aa, 0)) / energy
		two := coexistPower(z[skip]-a[skip]*ca-b[skip]*cb) / energy
		r.single += one
		r.other += coexistPower(z[skip]-b[skip]*bz/complex(bb, 0)) / energy
		r.both += two
		if skip == 2 {
			r.shared = two
			r.baseShared = one
		}
	}
	return r
}

func coexistOrder(key int) int {
	if key == 61 {
		return -1
	}
	return 1
}

func coexistMiddle(key int, f float64) float64 {
	return coexistCenters[key-60] - float64(coexistOrder(key))*f
}

// A distinct comb must have three consecutive detected lines in
// the same band, away from all five slots of the two proposed carriers.
// Adjacent triplets can share two lines and count as one strike.
func coexistSeparate(f harpFrame, middle float64) []harpPeak {
	var lines, out []harpPeak
	for _, q := range recurringLines(f) {
		d := q.Hz - middle
		if math.Abs(d) < 2.5*f.Pitch && math.Abs(d-math.Round(d/f.Pitch)*f.Pitch) > 25 {
			lines = append(lines, q)
		}
	}
	for _, q := range lines {
		l, lo := nearbyPeak(lines, q.Hz-f.Pitch, 8)
		h, hi := nearbyPeak(lines, q.Hz+f.Pitch, 8)
		if lo && hi && math.Abs(h.Hz-l.Hz-2*f.Pitch) <= 8 {
			out = append(out, q)
		}
	}
	return out
}

func TestLowHarpCoexistPeaks(t *testing.T) {
	if os.Getenv("LOW_ZIP") == "" || os.Getenv("HARP_COEXIST") != "1" {
		t.Skip()
	}
	z := kit.Must(zip.OpenReader(os.Getenv("LOW_ZIP")))
	defer z.Close()
	ix := etiCatalog(&z.Reader)
	kit.Parallel(3, 3, func(i int) {
		key := i + 60
		scan := newPeakScanFor([][2]int{{0, 120}, {120, 120}})
		for j, take := range ix[key] {
			x := take.decode(os.TempDir(), sr)
			for tick, f := range scan(x, key, coexistCenters[i]) {
				mid := coexistMiddle(key, f.Pitch)
				p := coexistPairs(f, mid)
				lines := recurringLines(f)
				// Allow twice the spacing tolerance for rank-dependent
				// drift in this descriptive direct-peak count only.
				direct, seen := nearbyPeak(lines, coexistCenters[i], 16)
				t.Logf("peak %d %d %d %.2f %t %t %.2f direct %t %.1f", key, j+1, tick, f.Pitch, p.low, p.high, p.delta, seen, direct.Hz)
				for _, q := range coexistSeparate(f, mid) {
					delta := math.NaN()
					if p.center.Hz > 0 {
						delta = q.DB - p.center.DB
					}
					t.Logf("separate %d %d %d %.1f %.1f %.1f %.3f", key, j+1, tick, q.Hz, q.DB, delta, q.Hz/f.Pitch)
				}
			}
		}
	})
}

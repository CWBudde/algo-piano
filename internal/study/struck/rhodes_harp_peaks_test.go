package struck

import (
	"archive/zip"
	"math"
	"os"
	"testing"

	algofft "github.com/cwbudde/algo-fft"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestHarpPeaks(t *testing.T) {
	const key = 58
	scan := newPeakScan()
	for _, gain := range []float64{.01, 2} {
		x := make([]float64, sr/2)
		for i := range x {
			u := float64(i) / sr
			tone := func(hz float64) float64 { return math.Sin(turn * hz * u) }
			x[i] = gain * (tone(233) + .05*tone(19*233) + math.Exp(-5*u)*(.012*tone(4358)+.01*tone(4482)))
		}
		p := scan(x, key, 4358)
		for _, frame := range p {
			if !(frame.RegionDB < -30 && frame.RegionDB > -70) {
				t.Fatal(frame.RegionDB)
			}
			var got []float64
			for _, q := range frame.Lines {
				if q.DB > -65 && q.Hz > 4300 && q.Hz < 4500 && !q.Harmonic {
					got = append(got, q.Hz)
				}
			}
			if !(len(got) == 2 && math.Abs(got[0]-4358) < .2 && math.Abs(got[1]-4482) < .2) {
				t.Fatal(gain, frame.Pitch, got)
			}
		}
	}
}

func TestHarpPeaksFamilies(t *testing.T) {
	f := harpFrame{Pitch: 233, Lines: []harpPeak{{4186, -40, 20, false}, {4419, -50, 20, false}, {4652, -45, 20, false}, {4427, -15, 35, true}}}
	if db, ok := peakFamily(f, 4419, -65); !ok || db != -40 {
		t.Fatal(db, ok)
	}
	if _, ok := peakFamily(f, 4419, -35); ok {
		t.Fatal("counted harmonic")
	}
	shifted := []harpPeak{{4408, -50, 20, false}, {4474, -52, 20, false}, {4533, -60, 22, false}}
	centers := []float64{4358, 4423, 4482}
	// The middle shifted line is only 8 Hz from the top original line.
	if peakMatch(shifted, centers, 0) != 1 || peakPair(shifted, centers, 200) != 3 {
		t.Fatal("shifted triplet")
	}
}

type harpPeak struct {
	Hz, DB, AboveFloor float64
	Harmonic           bool
}
type harpFrame struct {
	Pitch, RegionDB float64
	Lines           []harpPeak
}

type harpPeakStudy struct {
	Key, Rank              int
	Center                 float64
	Rec, Original, Retuned []harpFrame
}

// Include a short attack and two longer views to check persistence.
var harpPeakWindows = [][2]int{{0, 120}, {40, 240}, {240, 240}}

func newPeakScan() func([]float64, int, float64) []harpFrame {
	return newPeakScanFor(harpPeakWindows)
}

func newPeakScanFor(spans [][2]int) func([]float64, int, float64) []harpFrame {
	const n = 32768
	const bin = float64(sr) / n
	plan := kit.Must(algofft.NewPlanReal64(n))
	var x [n]float64
	var z [n/2 + 1]complex128
	var power [n/2 + 1]float64
	var windows [][]float64
	for _, span := range spans {
		w := make([]float64, sr*span[1]/1000)
		for i := range w {
			u := turn * float64(i) / float64(len(w)-1)
			w[i] = .42 - .5*math.Cos(u) + .08*math.Cos(2*u)
		}
		windows = append(windows, w)
	}
	return func(y []float64, k int, center float64) []harpFrame {
		var frames []harpFrame
		for j, w := range windows {
			start := sr * spans[j][0] / 1000
			scale := math.Sqrt2 / (kit.Sum(w) * kit.RMS(y[:opening]))
			for i, a := range w {
				x[i] = y[start+i] * a * scale
			}
			clear(x[len(w):])
			kit.Check(plan.Forward(z[:], x[:]))
			for i, v := range z {
				power[i] = real(v)*real(v) + imag(v)*imag(v)
			}
			// Locate a low-harmonic comb and refine its local peaks.
			nominal := kit.PitchHz(k)
			hz, best := nominal, 0.
			for c := -80; c <= 80; c++ {
				f := nominal * math.Exp2(float64(c)/1200)
				var s float64
				for h := 1; h <= 5; h++ {
					s += power[int(math.Round(float64(h)*f/bin))]
				}
				if s > best {
					best, hz = s, f
				}
			}
			for range 2 {
				hz = polePitch(power[:], hz)
			}
			// A level comparison independent of peak picking. Include the
			// central line and both first sidebands, even below the floor.
			var region float64
			for _, f := range []float64{center - hz, center, center + hz} {
				for i := int(math.Ceil((f - 12) / bin)); float64(i)*bin <= f+12; i++ {
					region = max(region, power[i])
				}
			}
			frame := harpFrame{Pitch: hz, RegionDB: 10 * math.Log10(max(1e-20, region))}
			guard := 2.5 * sr / float64(len(w))
			for i := 1800 * n / sr; i <= 7000*n/sr; i++ {
				a, b, c := power[i-1], power[i], power[i+1]
				if b < 1e-9 || b <= a || b < c {
					continue
				}
				l, r := math.Log(max(a/b, 1e-30)), math.Log(max(c/b, 1e-30))
				offset := .5 * (l - r) / (l + r)
				f := (float64(i) + offset) * bin
				db := (math.Log(b) + .25*(r-l)*offset) * 10 / math.Ln10
				const radius = int(250 * n / sr)
				noise := kit.Median(power[i-radius : i+radius+1])
				above := db - 10*math.Log10(max(noise, 1e-20))
				if above >= 6 {
					frame.Lines = append(frame.Lines, harpPeak{f, db, above, math.Abs(f-math.Round(f/hz)*hz) < guard})
				}
			}
			frames = append(frames, frame)
		}
		return frames
	}
}

func harpPeakCenter(f strikeFork) float64 {
	var center, largest float64
	for _, m := range f.contact.modes {
		if m.Hz > 3000 && m.Tip > largest {
			center, largest = m.Hz, m.Tip
		}
	}
	return center
}

func collectHarpPeaks(t *testing.T, root string) ([]harpPeakStudy, [][]float64) {
	p, law := circuitParams(root)
	z := kit.Must(zip.OpenReader(os.Getenv("LOW_ZIP")))
	defer z.Close()
	ix := etiCatalog(&z.Reader)
	var forks [11][2]strikeFork
	triplet := make([][]float64, 11)
	rows := make([]harpPeakStudy, 11*42)
	kit.Parallel(11, 4, func(i int) {
		k := i + 53
		models := strikeReference(p, law, k, false)
		forks[i] = models
		center := harpPeakCenter(models[1])
		for _, m := range models[0].contact.modes {
			if math.Abs(m.Hz-center) <= .05*center && m.Tip > 10 {
				triplet[i] = append(triplet[i], m.Hz)
			}
		}
		scan := newPeakScan()
		for j, take := range ix[k] {
			x := take.decode(os.TempDir(), sr)
			rows[i*42+j] = harpPeakStudy{Key: k, Rank: j + 1, Center: center, Rec: scan(x, k, center)}
		}
		t.Logf("scanned %d", k)
	})
	_, held, _ := siPanel(t, root, true)
	kit.Parallel(len(held), 4, func(i int) {
		a := held[i]
		if a.s.Key < 53 {
			return
		}
		r := &rows[(a.s.Key-53)*42+a.s.Rank-1]
		scan := newPeakScan()
		for j, f := range forks[a.s.Key-53] {
			sys, _ := f.system(a, 4)
			frames := scan(sys.render(a.s, 4, sr/2).audio, a.s.Key, r.Center)
			if j == 0 {
				r.Original = frames
			} else {
				r.Retuned = frames
			}
		}
	})
	return rows, triplet
}

func peakHits(frames []harpFrame, threshold float64, idx int, verify bool) []harpPeak {
	var peaks []harpPeak
	for _, p := range frames[idx].Lines {
		if p.DB < threshold || p.AboveFloor < 12 || p.Harmonic {
			continue
		}
		if verify {
			found := false
			for _, q := range frames[idx+1].Lines {
				if math.Abs(p.Hz-q.Hz) <= 8 && q.DB >= threshold && q.AboveFloor >= 12 && !q.Harmonic {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}
		peaks = append(peaks, p)
	}
	return peaks
}

func peakMatch(peaks []harpPeak, centers []float64, shift float64) int {
	var count int
	for _, c := range centers {
		for _, p := range peaks {
			if math.Abs(p.Hz-c-shift) <= 12 {
				count++
				break
			}
		}
	}
	return count
}

func peakPair(peaks []harpPeak, centers []float64, limit float64) int {
	// Seek the same spacing even if the group as a whole is displaced.
	hits := 0
	for _, p := range peaks {
		for _, c := range centers {
			shift := p.Hz - c
			if math.Abs(shift) <= limit {
				hits = max(hits, peakMatch(peaks, centers, shift))
			}
		}
	}
	return hits
}

func peakCompare(t *testing.T, rows []harpPeakStudy, triplet [][]float64, threshold float64, idx int, verify bool, detail bool) {
	type counts struct{ n, none, one, multi, three, single, shift2, shift3 int }
	var total [6]counts
	for i, centers := range triplet {
		var key [6]counts
		if len(centers) != 3 {
			t.Fatal(i, centers)
		}
		for _, r := range rows[i*42 : (i+1)*42] {
			for j, frames := range [][]harpFrame{r.Rec, r.Rec, r.Rec, r.Rec, r.Original, r.Retuned} {
				if len(frames) == 0 || (j == 1 && r.Rank < 30) || (j == 2 && len(r.Original) == 0) || (j == 3 && r.Rank != 41) {
					continue
				}
				p := peakHits(frames, threshold, idx, verify)
				hits := peakMatch(p, centers, 0)
				single := peakMatch(p, []float64{r.Center}, 0)
				shifted := peakPair(p, centers, .05*r.Center)
				for _, v := range []*counts{&key[j], &total[j]} {
					v.n++
					if hits == 0 {
						v.none++
					} else if hits == 1 {
						v.one++
					} else {
						v.multi++
					}
					if hits == 3 {
						v.three++
					}
					v.single += single
					if shifted >= 2 {
						v.shift2++
					}
					if shifted == 3 {
						v.shift3++
					}
				}
				if detail && r.Rank == 41 && (j == 3 || j >= 4) {
					var near []int
					for _, q := range p {
						if math.Abs(q.Hz-r.Center) < .12*r.Center {
							near = append(near, int(math.Round(q.Hz)), int(math.Round(q.DB)))
						}
					}
					t.Logf("key %d src %d pitch %.2f near %v", r.Key, j, frames[idx].Pitch, near)
				}
			}
		}
		if detail {
			t.Logf("key %d %.1f totals %v", i+53, centers, key)
		}
	}
	t.Logf("cut %.0f frame %d verify %v totals %v", threshold, idx, verify, total)
}

func nearbyPeak(p []harpPeak, center, tol float64) (harpPeak, bool) {
	var best harpPeak
	ok := false
	for _, x := range p {
		if math.Abs(x.Hz-center) <= tol && (!ok || x.DB > best.DB) {
			best, ok = x, true
		}
	}
	return best, ok
}

// The pickup can also give lines one fundamental away from a mode.
// Count the family once even if both sidebands and the center are seen.
// The three original targets are tested separately, never summed.
func peakFamily(frame harpFrame, center float64, cut float64) (float64, bool) {
	best := -1000.
	for _, q := range frame.Lines {
		if q.DB < cut || q.AboveFloor < 12 || q.Harmonic {
			continue
		}
		for _, c := range []float64{center - frame.Pitch, center, center + frame.Pitch} {
			if math.Abs(q.Hz-c) <= 12 {
				best = max(best, q.DB)
			}
		}
	}
	return best, best > -1000
}

func reportFamilies(t *testing.T, rows []harpPeakStudy, triplet [][]float64) {
	for _, cut := range []float64{-65, -75} {
		for source := range 3 {
			var singles, pairs, triples, clear, hitClear int
			var levels, region, difference []float64
			for _, r := range rows {
				if len(r.Original) == 0 {
					continue
				}
				frame := [3][]harpFrame{r.Rec, r.Original, r.Retuned}[source][0]
				count := 0
				for _, c := range triplet[r.Key-53] {
					if _, ok := peakFamily(frame, c, cut); ok {
						count++
					}
				}
				if count >= 2 {
					pairs++
				}
				if count == 3 {
					triples++
				}
				level, ok := peakFamily(frame, r.Center, cut)
				if ok {
					singles++
					levels = append(levels, level)
				}
				// Require clearance from the harmonic mask in both the recording
				// and retuned model, including the 12 Hz frequency tolerance.
				away := func(f float64) bool { return math.Abs(r.Center-math.Round(r.Center/f)*f) > 2.5/.12+12 }
				if away(r.Rec[0].Pitch) && away(r.Retuned[0].Pitch) {
					clear++
					region = append(region, frame.RegionDB)
					difference = append(difference, frame.RegionDB-r.Rec[0].RegionDB)
					if ok {
						hitClear++
					}
				}
			}
			t.Logf("families %.0f src %d multiple %d triple %d retuned %d level %.2f clear %d/%d region %.2f paired %.2f", cut, source, pairs, triples, singles, kit.Median(levels), hitClear, clear, kit.Median(region), kit.Median(difference))
		}
	}
}

func recurringLines(frame harpFrame) []harpPeak {
	var out []harpPeak
	for _, p := range frame.Lines {
		if !p.Harmonic && p.AboveFloor >= 10 && p.DB >= -85 {
			out = append(out, p)
		}
	}
	return out
}

type recurringHit struct {
	index           int
	line, companion harpPeak
	extra           bool
}

// Look for recurring quieter lines independently of the precise pole
// predictions. Count each strike at most once in a 24 Hz interval.
func recurringAnchor(panel []harpPeakStudy) float64 {
	center := panel[0].Center
	var candidates []float64
	var sets [][]harpPeak
	for _, r := range panel {
		peaks := recurringLines(r.Rec[0])
		for _, p := range peaks {
			if math.Abs(p.Hz-center) <= .05*center {
				candidates = append(candidates, p.Hz)
			}
		}
		sets = append(sets, peaks)
	}
	var anchor float64
	count, level := 0, -1000.
	for _, c := range candidates {
		var hits []float64
		for _, p := range sets {
			if q, ok := nearbyPeak(p, c, 12); ok {
				hits = append(hits, q.DB)
			}
		}
		if len(hits) > count || len(hits) == count && kit.Median(hits) > level {
			count, level, anchor = len(hits), kit.Median(hits), c
		}
	}
	return anchor
}

func recurringPeaks(panel []harpPeakStudy) []recurringHit {
	anchor := recurringAnchor(panel)
	var out []recurringHit
	for j, row := range panel {
		p := recurringLines(row.Rec[0])
		q, ok := nearbyPeak(p, anchor, 12)
		if !ok {
			continue
		}
		hit := recurringHit{index: j, line: q}
		frames := panel[j].Rec
		hz := frames[0].Pitch
		nearest := math.Inf(1)
		for _, v := range p {
			d := math.Abs(q.Hz - v.Hz)
			if math.Abs(d-hz) < math.Abs(nearest-hz) {
				nearest = d
				hit.companion = v
			}
			if d >= 35 && d <= 150 && math.Abs(d-hz) > 8 {
				hit.extra = true
			}
		}
		if math.Abs(nearest-hz) > 8 {
			hit.companion = harpPeak{}
		}
		out = append(out, hit)
	}
	return out
}

func reportRecurring(t *testing.T, rows []harpPeakStudy) {
	for k := range 11 {
		panel := rows[42*k+29 : 42*(k+1)]
		var line, level, spacing, drop []float64
		var extra, late int
		for _, hit := range recurringPeaks(panel) {
			q := hit.line
			line = append(line, q.Hz)
			level = append(level, q.DB)
			frames := panel[hit.index].Rec
			if hit.extra {
				extra++
			}
			if hit.companion.Hz > 0 {
				spacing = append(spacing, math.Abs(hit.companion.Hz-q.Hz))
			}
			for i := 1; i < 3; i++ {
				next := recurringLines(frames[i])
				if v, ok := nearbyPeak(next, q.Hz, 8); ok {
					if i == 1 {
						drop = append(drop, q.DB-v.DB)
					} else {
						late++
					}
				}
			}
		}
		t.Logf("recurring %d Hz %.1f dB %.1f n %d side %d spacing %.1f extra %d mid %d fall %.1f late %d", k+53, kit.Median(line), kit.Median(level), len(line), len(spacing), kit.Median(spacing), extra, len(drop), kit.Median(drop), late)
	}
}

func TestLowHarpPeaks(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_PEAKS") != "1" {
		t.Skip()
	}
	rows, triplet := collectHarpPeaks(t, root)
	var matched int
	for _, r := range rows {
		if len(r.Original) != 0 && len(r.Retuned) != 0 {
			matched++
		}
	}
	if matched != 44 {
		t.Fatal(matched)
	}
	t.Log("sources 0/1/2 = recording/original/retuned")
	reportFamilies(t, rows, triplet)
	reportRecurring(t, rows)
	t.Log("groups = all recordings, ranks 30-42, matched recordings, rank 41, original, retuned")
	t.Log("counts = n, none, one, multiple, three, retuned target, shifted multiple, shifted three")
	for _, cut := range []float64{-55, -65, -75} {
		for i := range 3 {
			peakCompare(t, rows, triplet, cut, i, false, i == 0 && cut == -65)
		}
		peakCompare(t, rows, triplet, cut, 0, true, cut == -65)
	}
}

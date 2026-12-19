package struck

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestHarpTransferInversion(t *testing.T) {
	const offset = .29655333
	table := transferTable(offset)
	fft := etiPowerWindow(8192, 16384)
	for _, hz := range []float64{43.65, 110, 155.56, 220, 440, 493.88} {
		for _, amp := range []float64{1.8, 3, 5} {
			x := make([]float64, 8192+128)
			voltage := make([]float64, len(x))
			for i := range x {
				s, c := math.Sincos(turn * hz * float64(i) / sr)
				x[i] = amp * c
				u := offset + x[i]
				// dPhi/dtheta for continuous sinusoidal displacement.
				voltage[i] = 2 * u * amp * s / math.Pow(1+u*u, 2)
			}
			exact := transferMeasure(fft(voltage[128:]), hz, kit.RMS(voltage[128:]))
			inferred := table.invert(exact.low)
			if !(math.Abs(inferred.high-exact.high) < .15 && inferred.dist < .01) {
				t.Fatalf("continuous pitch %g excursion %g measured %.3f predicted %+v", hz, amp, exact.high, inferred)
			}
			y := make([]float64, len(x))
			orbitField{Offset: offset, Gap: 1}.pickup(y, x, x, 1, 4)
			m := transferMeasure(fft(y[128:]), hz, kit.RMS(y[128:]))
			p := table.invert(m.low)
			// A sample difference and the four-substep average attenuate
			// high lines. Compare to the strongest attenuation in H13–24.
			w := math.Pi * 24 * hz / sr
			sinc := func(x float64) float64 { return math.Sin(x) / x }
			atten := -kit.DB20(sinc(w) * sinc(w) / sinc(w/4))
			t.Logf("%g Hz amplitude %g continuous minus sampled %.3f dB; sampled inversion bias %.3f dB", hz, amp, exact.high-m.high, p.high-m.high)
			if !(math.Abs(p.amp/amp-1) < .01 && p.dist < .01 && math.Abs(p.high-m.high) < .15+atten && p.min <= m.high && p.max >= m.high) {
				t.Errorf("pitch %g excursion %g measured %.3f predicted %+v", hz, amp, m.high, p)
			}
			for i := range y {
				y[i] *= .07
			}
			scaled := transferMeasure(fft(y[128:]), hz, kit.RMS(y[128:]))
			if !(math.Abs(scaled.high-m.high) < 1e-8 && identDiff(scaled.low, m.low, 5) < 1e-12) {
				t.Fatal("gain dependence")
			}
		}
	}
}

func TestHarpTransferBandwidth(t *testing.T) {
	power := make([]float64, 8193)
	hz := kit.PitchHz(72)
	power[int(math.Round(hz*16384/sr))] = 1
	if !math.IsInf(transferMeasure(power, hz, 1).level, -1) {
		t.Fatal("incomplete H13–24 band admitted")
	}
}

func TestHarpTransferMatch(t *testing.T) {
	makeTake := func(key, rank int, split string) transferTake {
		a := transferTake{key: key, rank: rank, split: split}
		for i := range 10 {
			a.frames = append(a.frames, transferFrame{low: poleSpectrum{1, .1 * float64(i)}})
		}
		return a
	}
	ref := makeTake(30, 41, "both")
	donor := makeTake(30, 36, "key")
	copy(donor.frames[5:8], ref.frames[1:4])
	// An isolated center match with the wrong trajectory must lose.
	bad := makeTake(30, 39, "key")
	bad.frames[6] = ref.frames[2]
	held := makeTake(30, 38, "both")
	copy(held.frames[5:8], ref.frames[1:4])
	other := makeTake(31, 35, "rank")
	train := makeTake(31, 36, "train")
	copy(train.frames[5:8], ref.frames[1:4])
	takes := []transferTake{ref, bad, held, other, donor, train}
	for _, cross := range []bool{false, true} {
		m := transferMatch(takes, ref, 2, cross)
		if m.rank != 36 || m.index != 6 || m.dist != 0 || cross != (m.key == 31) {
			t.Fatal(cross, m)
		}
		donor.frames[6].high = -90
		train.frames[6].high = -75
		if z := transferMatch(takes, ref, 2, cross); z.rank != 36 || z.index != 6 || z.dist != 0 {
			t.Fatal("high band affected selection")
		}
	}
}

// Ratios are in dB relative to simultaneous H1–5. The level relative
// to the opening RMS is used only for signal-quality checks.
type transferFrame struct {
	low                            poleSpectrum
	hz, level, mid, high, contrast float64
}

func transferMeasure(power []float64, nominal, openingRMS float64) transferFrame {
	m := identMeasure(power, nominal)
	high, on, off := 0., 0., 0.
	bin := float64(sr) / (2 * float64(len(power)-1))
	for h := 13; h <= 24; h++ {
		f := float64(h) * m.hz
		width := min(.35*m.hz, 14+.003*f)
		if f+width > 12000 {
			return transferFrame{level: math.Inf(-1), hz: m.hz}
		}
		area := func(center, width float64) float64 {
			i := int(math.Ceil((center - width) / bin))
			j := int(math.Ceil((center + width) / bin))
			return kit.Sum(power[i:j])
		}
		high += area(f, width)
		// Narrow masks avoid overlap between the line and the midpoint.
		w := min(.2*m.hz, width)
		on += area(f, w)
		off += area(f-.5*m.hz, w)
	}
	return transferFrame{
		low: m.low, hz: m.hz, level: m.level - kit.DB20(openingRMS),
		mid:      kit.DB20(max(1e-12, kit.Norm(m.spectrum[5:])) / max(1e-12, kit.Norm(m.spectrum[:5]))),
		high:     10*math.Log10(max(1e-30, high)) - m.level,
		contrast: 10 * math.Log10(max(1e-30, on)/max(1e-30, off)),
	}
}

type transferProjection struct {
	amp, dist, mid, high, min, max float64
}

type transferEntry struct {
	low            poleSpectrum
	amp, mid, high float64
}
type transferLibrary []transferEntry

func poleEntry(a float64, v [40]float64) transferEntry {
	n := kit.Norm(v[:5])
	e := transferEntry{amp: a, mid: kit.DB20(kit.Norm(v[5:12]) / n), high: kit.DB20(kit.Norm(v[12:24]) / n)}
	for j := range 5 {
		e.low[j] = math.Abs(v[j]) / n
	}
	return e
}

func transferTable(offset float64) transferLibrary {
	// Search log amplitude in effective field widths. No upper harmonics
	// enter the distance or the choice among multiple possible branches.
	table := make(transferLibrary, 4001)
	for i := range table {
		a := math.Exp(float64(i-2600) / 400)
		table[i] = poleEntry(a, harpVoltage(a, offset))
	}
	return table
}

const transferTolerance = .1

func (table transferLibrary) invert(low poleSpectrum) transferProjection {
	p := transferProjection{dist: math.Inf(1), min: math.Inf(1), max: math.Inf(-1)}
	for _, e := range table {
		d := identDiff(low, e.low, 5)
		if d < p.dist {
			p.dist, p.amp, p.mid, p.high = d, e.amp, e.mid, e.high
		}
		if d <= transferTolerance*transferTolerance {
			p.min = min(p.min, e.high)
			p.max = max(p.max, e.high)
		}
	}
	p.dist = math.Sqrt(p.dist)
	if p.min > p.max {
		p.min, p.max = math.NaN(), math.NaN()
	}
	return p
}

type transferTake struct {
	key, rank int
	split     string
	frames    []transferFrame
}

type transferDonor struct {
	key, rank, index int
	dist             float64
	match, same      transferFrame
}

func (a transferTake) valid(i int) bool {
	return i > 0 && i+1 < len(a.frames) && min(a.frames[i-1].level, a.frames[i].level, a.frames[i+1].level) >= -45
}

// Match three consecutive low spectra. Use only non-reserved donor
// ranks. For cross-key transfer require a fully training donor.
func transferMatch(takes []transferTake, ref transferTake, i int, cross bool) transferDonor {
	best := transferDonor{dist: math.Inf(1)}
	for _, b := range takes {
		if b.rank == ref.rank || b.split == "both" || b.split == "rank" || !b.valid(i) {
			continue
		}
		if cross {
			if b.split != "train" || b.key == ref.key {
				continue
			}
		} else if b.key != ref.key {
			continue
		}
		for j := 1; j+1 < len(b.frames); j++ {
			if (j > i-3 && j < i+3) || !b.valid(j) {
				continue
			}
			var d float64
			for k := -1; k <= 1; k++ {
				d += identDiff(ref.frames[i+k].low, b.frames[j+k].low, 5)
			}
			if d < best.dist {
				best = transferDonor{b.key, b.rank, j, d, b.frames[j], b.frames[i]}
			}
		}
	}
	best.dist = math.Sqrt(best.dist / 3)
	return best
}

func transferPanel() []lowStrike {
	var panel []lowStrike
	for _, s := range strikePanel(true) {
		// Retain every nominal key with the full band inside 12 kHz.
		top := 24 * kit.PitchHz(s.Key)
		if top+14+.003*top <= 12000 {
			panel = append(panel, s)
		}
	}
	return panel
}

func TestLowHarpTransfer(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_TRANSFER") != "1" {
		t.Skip()
	}
	read := harpReader(t)
	params, _ := circuitParams(root)
	if params.PoleWidth != 0 || params.Focus != 0 {
		t.Fatal("requires inverse point pickup")
	}
	table := transferTable(params.Offset)
	panel := transferPanel()
	takes := make([]transferTake, len(panel))
	kit.Parallel(len(panel), 5, func(i int) {
		s := panel[i]
		x := read(s)
		ref := kit.RMS(x[:opening])
		a := transferTake{key: s.Key, rank: s.Rank, split: s.Split}
		fft := etiPowerWindow(8192, 16384)
		for j := range 28 {
			center := (3 + 2*j) * sr / 10
			if center+4096 > len(x) {
				break
			}
			a.frames = append(a.frames, transferMeasure(fft(x[center-4096:]), kit.PitchHz(s.Key), ref))
		}
		takes[i] = a
	})
	t.Logf("measured %d strikes, MIDI %d–%d, offset %.6f", len(takes), takes[0].key, takes[len(takes)-1].key, params.Offset)
	batch := make([][][]string, len(takes))
	kit.Parallel(len(takes), 5, func(i int) {
		a := takes[i]
		if a.split == "train" {
			return
		}
		for j, m := range a.frames {
			if !a.valid(j) {
				continue
			}
			p := table.invert(m.low)
			vals := []float64{float64(3+2*j) / 10, m.hz, m.level, m.mid, m.high, m.contrast, p.amp, p.dist, p.mid, p.high, p.min, p.max}
			for _, cross := range []bool{false, true} {
				b := transferMatch(takes, a, j, cross)
				vals = append(vals, float64(b.key), float64(b.rank), float64(3+2*b.index)/10, b.dist, b.match.mid, b.match.high, b.same.high, b.match.level, b.match.contrast)
			}
			batch[i] = append(batch[i], phaseRow(a.key, a.rank, a.split, vals...))
		}
	})
	header := strings.Fields("key rank split sec hz low_db mid high contrast amp distance field_mid field_high field_min field_max")
	for _, prefix := range []string{"within_", "cross_"} {
		for _, col := range strings.Fields("key rank sec distance mid high same_time_high low_db contrast") {
			header = append(header, prefix+col)
		}
	}
	rows := [][]string{header}
	for _, b := range batch {
		rows = append(rows, b...)
	}
	t.Logf("%d held frames", len(rows)-1)
	writeGapCSV(filepath.Join(root, "harp-transfer.csv"), rows)
}

// Selection uses only the target's audibility and pitch concentration.
// Keep poor matches and weak donor bands in the main comparison.
type transferObservation struct {
	key, rank                       int
	split                           string
	sec, level, contrast, high, mid float64
	p                               transferProjection
	within, cross                   transferDonor
}

func (o transferObservation) usable() bool { return o.level+o.high >= -60 && o.contrast >= 6 }
func (o transferObservation) close() bool  { return o.p.dist <= transferTolerance }
func readHarpTransfer(t *testing.T, root string) []transferObservation {
	var out []transferObservation
	allowed := map[[2]int]string{}
	for _, s := range strikePanel(true) {
		allowed[[2]int{s.Key, s.Rank}] = s.Split
	}
	for _, a := range lowReadCSV(root, "harp-transfer.csv") {
		f := func(i int) float64 { return lowFloat(a[i]) }
		donor := func(j int) transferDonor {
			return transferDonor{key: int(f(j)), rank: int(f(j + 1)), index: int(math.Round((f(j+2) - .3) * 5)), dist: f(j + 3), match: transferFrame{mid: f(j + 4), high: f(j + 5), level: f(j + 7), contrast: f(j + 8)}, same: transferFrame{high: f(j + 6)}}
		}
		o := transferObservation{key: int(f(0)), rank: int(f(1)), split: a[2], sec: f(3), level: f(5), mid: f(6), high: f(7), contrast: f(8),
			p: transferProjection{f(9), f(10), f(11), f(12), f(13), f(14)}, within: donor(15), cross: donor(24)}
		if o.split == "train" || o.split != allowed[[2]int{o.key, o.rank}] {
			t.Fatal("invalid held strike", a)
		}
		for j, b := range []transferDonor{o.within, o.cross} {
			split := allowed[[2]int{b.key, b.rank}]
			if (split != "train" && split != "key") || (j == 1 && split != "train") || (j == 0) != (b.key == o.key) || b.rank == o.rank || math.Abs(.3+.2*float64(b.index)-o.sec) < .599 {
				t.Fatal("invalid donor", a)
			}
		}
		out = append(out, o)
	}
	return out
}

func reportTransfer(t *testing.T, name string, obs []transferObservation) {
	// First take a mean absolute error per strike, then the median across
	// strikes. Long, strong sustains should not dominate the summary.
	type errors [5]float64
	type strike struct {
		sum errors
		n   int
	}
	byStrike := map[[2]int]strike{}
	var distance, bias []float64
	var within, cross, close, under, over, below int
	for _, o := range obs {
		key := [2]int{o.key, o.rank}
		s := byStrike[key]
		predictions := errors{o.within.match.high, o.within.same.high, o.cross.match.high, o.cross.same.high, o.p.high}
		for i, v := range predictions {
			s.sum[i] += math.Abs(v - o.high)
		}
		s.n++
		byStrike[key] = s
		if o.within.dist <= transferTolerance {
			within++
		}
		if o.cross.dist <= transferTolerance {
			cross++
		}
		if o.close() {
			close++
			if o.high > o.p.max {
				below++
			}
			if o.high > o.p.max+3 {
				under++
			}
			if o.high < o.p.min-3 {
				over++
			}
		}
		distance = append(distance, o.p.dist)
		bias = append(bias, o.p.high-o.high)
	}
	if len(obs) == 0 {
		t.Log(name, "no usable frames")
		return
	}
	var v [5][]float64
	var wins [3]int
	for _, s := range byStrike {
		for i, e := range s.sum {
			v[i] = append(v[i], e/float64(s.n))
		}
		if s.sum[0] < s.sum[1] {
			wins[0]++
		}
		if s.sum[2] < s.sum[3] {
			wins[1]++
		}
		if s.sum[0] < s.sum[2] {
			wins[2]++
		}
	}
	var med errors
	for i := range med {
		med[i] = kit.Median(v[i])
	}
	t.Logf("%s strikes %d frames %d MAE [within same cross same field] %.3f wins [within cross within-vs-cross] %v close [within cross field] %d %d %d field below %d under/over by >3 dB %d %d median field distance %.3f bias %.2f",
		name, len(byStrike), len(obs), med, wins, within, cross, close, below, under, over, kit.Median(distance), kit.Median(bias))
}

func transferEndpoints(t *testing.T, obs []transferObservation) {
	var errors [4][]float64
	start := map[[2]int]transferObservation{}
	for _, o := range obs {
		key := [2]int{o.key, o.rank}
		if o.sec == .5 {
			start[key] = o
		}
		a, ok := start[key]
		if o.sec != 3.9 || !ok {
			continue
		}
		target := o.high - a.high
		for j, delta := range []float64{0, o.within.match.high - a.within.match.high, o.cross.match.high - a.cross.match.high, o.p.high - a.p.high} {
			errors[j] = append(errors[j], math.Abs(delta-target))
		}
	}
	t.Logf("loud lowest H13–24/H1–5 change 0.5–3.9 s n %d median absolute errors flat %.3f within %.3f cross %.3f field %.3f", len(errors[0]), kit.Median(errors[0]), kit.Median(errors[1]), kit.Median(errors[2]), kit.Median(errors[3]))
}

func TestLowHarpTransferReport(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_TRANSFER") != "1" {
		t.Skip()
	}
	rows := readHarpTransfer(t, root)
	var oct [4][]transferObservation
	var counts [4]int
	var loud, hard, soft, both, large, strict, close, loudClose, distant, smaller []transferObservation
	for _, o := range rows {
		k := (o.key - 28) / 12
		counts[k]++
		if !o.usable() {
			continue
		}
		oct[k] = append(oct[k], o)
		if o.rank < 30 {
			soft = append(soft, o)
		}
		if o.split == "both" {
			both = append(both, o)
		}
		if k == 0 && o.rank >= 39 {
			loud = append(loud, o)
			if math.Abs(float64(o.rank-o.within.rank)) >= 4 {
				distant = append(distant, o)
			}
			if o.close() {
				loudClose = append(loudClose, o)
			}
			if o.contrast >= 12 && o.high+o.level >= -50 {
				strict = append(strict, o)
			}
		}
		if k == 0 && o.rank >= 30 && o.rank < 39 {
			hard = append(hard, o)
		}
		if k < 2 && o.close() {
			close = append(close, o)
			if o.p.amp >= 2 {
				large = append(large, o)
			} else {
				smaller = append(smaller, o)
			}
		}
	}
	t.Log("low-valid frames per register", counts)
	for k, x := range oct {
		reportTransfer(t, []string{"E1–D#2", "E2–D#3", "E3–D#4", "E4–B4"}[k], x)
	}
	reportTransfer(t, "soft", soft)
	reportTransfer(t, "held key and rank", both)
	reportTransfer(t, "lowest ranks 30–38", hard)
	reportTransfer(t, "lowest ranks 39–42", loud)
	reportTransfer(t, "lowest ranks 39–42 strict", strict)
	reportTransfer(t, "lowest ranks 39–42 gap >=4 ranks", distant)
	reportTransfer(t, "lowest ranks 39–42 field close", loudClose)
	reportTransfer(t, "bass field close", close)
	reportTransfer(t, "bass field close large", large)
	reportTransfer(t, "bass field close smaller", smaller)
	transferEndpoints(t, loud)
}

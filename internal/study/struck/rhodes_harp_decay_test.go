package struck

import (
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestHarpDecayBands(t *testing.T) {
	fft := etiPowerWindow(8192, 16384)
	for _, hz := range []float64{41.15, 55, 147} {
		x := make([]float64, 8192)
		for i := range x {
			p := turn * hz * float64(i) / sr
			x[i] = math.Sin(2*p) + .5*math.Sin(9*p) + .1*math.Sin(17*p) + .04*math.Sin(33*p)
		}
		b := decayBands(fft(x), hz)
		for j, want := range []float64{1, .5, .1, .04} {
			if got := math.Sqrt(2 * b[j]); math.Abs(got/want-1) > .01 {
				t.Fatalf("%g group %d got %g want %g", hz, j, got, want)
			}
		}
	}
}

// Integrate harmonic groups separately from absolute frequency bands.
// Missing groups above the analysis bandwidth are explicitly marked.
type decayPower [6]float64

var decayOrders = [4]int{5, 12, 24, 40}
var decayCenters = [4][3]int{{3, 5, 7}, {19, 21, 23}, {37, 39, 41}, {53, 55, 57}}

func decayBands(power []float64, hz float64) decayPower {
	var b decayPower
	bin := float64(sr) / (2 * float64(len(power)-1))
	for j, v := range power {
		f := float64(j) * bin
		if f > 12000 {
			break
		}
		if f >= 2000 && f < 6000 {
			b[4] += v
		}
		h := int(math.Round(f / hz))
		if h < 1 || math.Abs(f-float64(h)*hz) > min(.35*hz, 14+.003*f) {
			continue
		}
		if h == 1 {
			b[5] += v
		}
		for k, limit := range decayOrders {
			if h <= limit {
				b[k] += v
				break
			}
		}
	}
	for k, limit := range decayOrders {
		if (float64(limit)+.35)*hz > 12000 {
			b[k] = math.NaN()
		}
	}
	return b
}

func decayFrames(y []float64, key int, observed bool, fft func([]float64) []float64) [4]decayPower {
	var out [4]decayPower
	for w, centers := range decayCenters {
		for _, ds := range centers {
			start := ds*sr/10 - 4096
			if start+8192 > len(y) {
				for k := range out[w] {
					out[w][k] = math.NaN()
				}
				break
			}
			pow := fft(y[start:])
			hz := kit.PitchHz(key)
			if observed {
				hz = identMeasure(pow, hz).hz
			}
			b := decayBands(pow, hz)
			for j, v := range b {
				out[w][j] += v / 3
			}
		}
	}
	return out
}

func TestLowHarpDecay(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_DECAY") != "1" {
		t.Skip()
	}
	panel := harpPanel(root)
	batch := make([][][]string, len(panel))
	kit.Parallel(len(panel), 6, func(i int) {
		s := panel[i]
		rec := kit.ReadF32(s.path())
		tr, o := lowMechanical(s, len(rec))
		fft := etiPowerWindow(8192, 16384)
		full := harpRead(o, tr.x, 1)
		pure := harpRead(o, lowFundamental(tr, s.Voice.v), 1)
		norm := kit.Power(full[:opening])
		ref := kit.Power(rec[:opening])
		motion := preparedMotion(s)
		for _, z := range []struct {
			name  string
			y     []float64
			level float64
		}{
			{"recording", rec, ref}, {"wired", full, norm}, {"fundamental", pure, norm}, {"interaction", kit.Sub(full, pure), norm}, {"narrow", harpRead(o, tr.x, harpWidth), 0},
		} {
			if z.level == 0 {
				z.level = kit.Power(z.y[:opening])
			}
			for w, b := range decayFrames(z.y, s.Key, z.name == "recording", fft) {
				sec := float64(decayCenters[w][1]) / 10
				vals := []float64{sec, math.Exp(motion(sec))}
				for _, v := range b {
					vals = append(vals, 10*math.Log10(max(1e-20, v/z.level)))
				}
				r := phaseRow(s.Key, s.Rank, s.Split, vals...)
				batch[i] = append(batch[i], append(append(r[:3:3], z.name), r[3:]...))
			}
		}
	})
	rows := [][]string{strings.Fields("key rank split source sec modeled_excursion low_db h6_12_db h13_24_db h25_40_db band_2_6k_db h1_db")}
	for _, a := range batch {
		rows = append(rows, a...)
	}
	writeGapCSV(filepath.Join(root, "harp-decay.csv"), rows)
}

// Compare changes within each strike before aggregating. Positive
// excess means the model retained more of the initial band power.
type harpChanges struct {
	rec, model, excess, relative, abs []float64
	slower                            int
}

func (c *harpChanges) add(rec, model, lowExcess float64) {
	d := model - rec
	c.rec = append(c.rec, rec)
	c.model = append(c.model, model)
	c.excess = append(c.excess, d)
	c.relative = append(c.relative, d-lowExcess)
	c.abs = append(c.abs, math.Abs(d))
	if d > 0 {
		c.slower++
	}
}

func TestLowHarpDecayReport(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_DECAY") != "1" {
		t.Skip()
	}
	panel := lowPanel()
	d := lowReadCSV(root, "harp-decay.csv")
	l := lowReadCSV(root, "harp-loading.csv")
	p := lowReadCSV(root, "harp-band.csv")
	fit := lowReadCSV(root, "harp-loading-fit.csv")
	if len(d) != 20*len(panel) || len(l) != 4*len(panel) || len(p) != 5*len(panel) || len(fit) != 4 {
		t.Fatal("incomplete harp tables")
	}
	var maxDrift float64
	for i, s := range panel {
		key, rank := strconv.Itoa(s.Key), strconv.Itoa(s.Rank)
		for j, src := range []string{"recording", "wired", "fundamental", "interaction", "narrow"} {
			for w, centers := range decayCenters {
				a := d[20*i+4*j+w]
				if a[0] != key || a[1] != rank || a[2] != s.Split || a[3] != src || lowFloat(a[4]) != float64(centers[1])/10 {
					t.Fatalf("decay row mismatch at %s/%s %s window %d", key, rank, src, w)
				}
				if j == 1 && !slices.Equal(a[6:], l[4*i][6+6*w:12+6*w]) {
					t.Fatalf("wired band mismatch at %s/%s window %d", key, rank, w)
				}
			}
		}
		for j, name := range []string{"wired", "constant", "magnetic", "slope"} {
			a := l[4*i+j]
			if a[0] != key || a[1] != rank || a[2] != name || fit[j][2] != name {
				t.Fatal("loading row mismatch", i, j)
			}
		}
		a := p[5*i]
		if a[0] != key || a[1] != rank || a[3] != "1" {
			t.Fatalf("prior broadband mismatch at %s/%s", key, rank)
		}
		maxDrift = max(maxDrift, math.Abs(lowFloat(a[5])-lowFloat(l[4*i][3])))
	}
	if !(maxDrift < 2e-8) {
		t.Fatalf("broadband score drift %g", maxDrift)
	}
	t.Logf("%d exact wired band matches, max prior broadband score drift %g", len(panel), maxDrift)
	for _, a := range fit {
		t.Log(a[2:])
	}
	var loud, heldLoud, first, second, bass, upper []int
	for i, s := range panel {
		if s.Rank < 30 {
			continue
		}
		if s.Key < 40 && s.Rank >= 39 {
			loud = append(loud, i)
			if s.Split != "train" {
				heldLoud = append(heldLoud, i)
			}
		}
		if s.Split == "train" {
			continue
		}
		if s.Key >= 52 {
			upper = append(upper, i)
			continue
		}
		bass = append(bass, i)
		if s.Key < 40 {
			first = append(first, i)
		} else {
			second = append(second, i)
		}
	}
	for w := 1; w < len(decayCenters); w++ {
		reportHarpBands(t, d, "loud", loud, w)
	}
	reportHarpBands(t, d, "held first", first, 2)
	reportHarpBands(t, d, "held second", second, 2)
	reportHarpLoads(t, l, d, "held loud", heldLoud)
	reportHarpLoads(t, l, nil, "held bass", bass)
	reportHarpLoads(t, l, nil, "upper", upper)
}

func reportHarpBands(t *testing.T, rows [][]string, name string, group []int, window int) {
	const (
		recording   = 0
		wired       = 1
		fundamental = 2
		narrow      = 4
	)
	for b, band := range []string{"H1–5", "H6–12", "H13–24"} {
		var c harpChanges
		var field []float64
		var early, late float64
		for _, i := range group {
			level := func(src, w, k int) float64 { return lowFloat(rows[i*20+src*4+w][6+k]) }
			// A fixed mask across readouts prevents quieter alternatives
			// from dropping their difficult cases from the comparison.
			valid := func(src int) bool { return min(level(src, 0, b), level(src, window, b)) >= -60 }
			if !valid(recording) || !valid(wired) {
				continue
			}
			change := func(src, k int) float64 { return level(src, window, k) - level(src, 0, k) }
			c.add(change(recording, b), change(wired, b), change(wired, 0)-change(recording, 0))
			field = append(field, change(narrow, b)-change(recording, b))
			diff := func(w int) float64 { return math.Abs(level(fundamental, w, b) - level(wired, w, b)) }
			early, late = max(early, diff(0)), max(late, diff(window))
		}
		t.Logf("%s %.1fs %s slower/valid/all %d/%d/%d medians rec %.3f wired %.3f excess %.3f relative %.3f narrow excess %.3f max fundamental difference %.5f %.5f",
			name, float64(decayCenters[window][1])/10, band, c.slower, len(c.rec), len(group),
			kit.Median(c.rec), kit.Median(c.model), kit.Median(c.excess), kit.Median(c.relative), kit.Median(field), early, late)
	}
}

// Include every held loud strike for all four models, even when a
// modified envelope takes a band below the reference selection floor.
func reportHarpLoads(t *testing.T, loads, decay [][]string, name string, group []int) {
	for j := range 4 {
		var scores, late []float64
		var h [2]harpChanges
		wins := 0
		for _, i := range group {
			a := loads[4*i+j]
			scores = append(scores, lowFloat(a[3]))
			late = append(late, lowFloat(a[5]))
			if lowFloat(a[3]) < lowFloat(loads[4*i][3]) {
				wins++
			}
			if decay != nil {
				for k := range h {
					// Windows 0 and 2, bands 1 and 2 after six metadata columns.
					col := 7 + k
					rec := lowFloat(decay[20*i+2][col]) - lowFloat(decay[20*i][col])
					model := lowFloat(a[col+12]) - lowFloat(a[col])
					h[k].add(rec, model, 0)
				}
			}
		}
		t.Logf("%s %s n %d wins %d median broadband %.3f late %.3f", name, loads[j][2], len(group), wins, kit.Median(scores), kit.Median(late))
		if decay != nil {
			t.Logf("H6–12 / H13–24 change MAE %.3f %.3f signed median %.3f %.3f slower %d %d",
				kit.Mean(h[0].abs), kit.Mean(h[1].abs), kit.Median(h[0].excess), kit.Median(h[1].excess), h[0].slower, h[1].slower)
		}
	}
}

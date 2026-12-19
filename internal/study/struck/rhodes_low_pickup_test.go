package struck

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Integrate power before comparing amplitudes to reduce sensitivity to
// pitch offsets and phase. "Between" is a spectral region, not a source.
func lowBands(p []float64, hz float64) [4]float64 {
	var a [4]float64
	for i, v := range p {
		f := float64(i) * sr / float64(2*(len(p)-1))
		if f < 25 || f > 12000 {
			continue
		}
		h := math.Round(f / hz)
		b := 3
		if h >= 1 && math.Abs(f-h*hz) <= math.Min(.32*hz, 12+.012*f) {
			switch {
			case h == 1:
				b = 0
			case h <= 5:
				b = 1
			default:
				b = 2
			}
		}
		a[b] += v
	}
	return a
}

func TestLowPanel(t *testing.T) {
	counts := map[string]int{}
	seen := map[[2]int]bool{}
	for _, s := range lowPanel() {
		id := [2]int{s.Key, s.Rank}
		if seen[id] {
			t.Fatal(id)
		}
		seen[id] = true
		counts[s.Split]++
	}
	for k, n := range map[string]int{"train": 192, "key": 96, "rank": 80, "both": 40, "upper": 136} {
		if counts[k] != n {
			t.Fatal(counts)
		}
	}
	p := make([]float64, 24001)
	p[100], p[300], p[600], p[650] = 1, 2, 3, 4
	if lowBands(p, 100) != [4]float64{1, 2, 3, 4} {
		t.Fatal("band assignment")
	}
}

type lowField struct{ gap, offset, width, focus float64 }
type lowExample struct {
	k, r   int
	split  string
	ref    pilotFeatures
	motion []float64
	orbit  orbitPatch
}

func (s lowExample) read(p lowField) []float64 {
	f := s.orbit.Fields["both"]
	f.Gap *= p.gap
	f.Offset *= p.offset
	f.Width, f.Focus = p.width, p.focus
	y := make([]float64, len(s.motion))
	f.pickup(y, s.motion, s.motion, s.orbit.Fork.Gap, 4)
	return y
}

func TestLowPickupStudy(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" {
		t.Skip()
	}
	bands := [][]string{strings.Fields("key rank split start_s band recorded_rms baseline_rms trial_rms")}
	rows := [][]string{strings.Fields("key rank split probe score attack body early late")}
	starts := make([]int, len(decayStarts))
	for i := range starts {
		starts[i] = stageHead + i*4098 + 2
	}
	analyze := panelAnalyzer(starts...)
	full := panelAnalyzer(decayStarts...)
	base := lowField{1, 1, 0, 0}
	probes := []lowField{base, {.8, 1, 0, 0}, {1.25, 1, 0, 0}, {1, .8, 0, 0}, {1, 1.25, 0, 0}, {1, 1, .5, 0}, {1, 1, 0, .4}}
	var train []lowExample
	makeExample := func(s lowStrike, n int) lowExample {
		var tr mountTrace
		v := s.Voice
		v.v.renderLoss(v.m, s.Rank, n, v.q, &tr, &s.Loss)
		return lowExample{s.Key, s.Rank, s.Split, full(s.X), tr.x, v.m.Tine.Base.Orbit}
	}
	lowEach(func(s lowStrike) {
		if s.Split != "train" || s.Rank < 30 {
			return
		}
		ex := makeExample(s, decayLength)
		ex.motion = stageExcerpt(ex.motion)
		if math.Abs(stageSpectral(decayMetric(full(s.Y), analyze(ex.read(base))))) > 1e-6 {
			t.Fatal("baseline mismatch", s.Key, s.Rank)
		}
		train = append(train, ex)
	})
	score := func(p lowField) (float64, map[int]float64) {
		var sum float64
		keys := map[int]float64{}
		for _, ex := range train {
			v := stageSpectral(decayMetric(ex.ref, analyze(ex.read(p))))
			sum += v
			keys[ex.k] += v
		}
		return sum / float64(len(train)), keys
	}
	control, keys := score(base)
	best, cost := base, control
	screen := [][]string{strings.Fields("gap_ratio offset_ratio width focus score keys_improved")}
	for _, p := range probes {
		v, b := score(p)
		wins := 0
		for k, val := range b {
			if val < keys[k] {
				wins++
			}
		}
		screen = append(screen, strings.Fields(fmt.Sprintln(p.gap, p.offset, p.width, p.focus, v, wins)))
		if wins > len(keys)/2 && v < .98*control && v < cost {
			best, cost = p, v
		}
	}
	writeGapCSV(filepath.Join(root, "pickup-screen.csv"), screen)
	// Refine only the supported axis within a bounded neighborhood.
	if best != base {
		for _, step := range []float64{.1, .05, .025} {
			center := best
			for _, d := range []float64{-step, step} {
				p := center
				switch {
				case p.gap != 1:
					p.gap += d
				case p.offset != 1:
					p.offset += d
				case p.width != 0:
					p.width += d
				case p.focus != 0:
					p.focus += d
				}
				if v, _ := score(p); v < cost {
					cost, best = v, p
				}
			}
		}
	}
	t.Log("selected", best, cost)
	writeGapCSV(filepath.Join(root, "pickup-fit.csv"), [][]string{screen[0][:5], strings.Fields(fmt.Sprintln(best.gap, best.offset, best.width, best.focus, cost))})
	fft := etiPowerWindow(8192, 8192)
	lowEach(func(s lowStrike) {
		ex := makeExample(s, len(s.X))
		y := ex.read(best)
		y = kit.Scaled(y, 1/kit.RMS(y[:opening]))
		for j, z := range [][]float64{s.Y, y} {
			c := decayMetric(ex.ref, full(z))
			rows = append(rows, strings.Fields(fmt.Sprintln(s.Key, s.Rank, s.Split, []string{"baseline", "trial"}[j], stageSpectral(c), c.Attack, c.Body, c.Tail, c.Late)))
		}
		for _, i := range []int{0, 9600, 24000, 48000, 72000, 120000, 192000, 240000} {
			if i+8192 > len(y) {
				continue
			}
			band := func(z []float64) [4]float64 { return lowBands(fft(z[i:]), kit.PitchHz(s.Key)) }
			a, b, c := band(s.X), band(s.Y), band(y)
			for j, label := range []string{"H1", "H2-5", "H6+", "between"} {
				bands = append(bands, strings.Fields(fmt.Sprintln(s.Key, s.Rank, s.Split, float64(i)/sr, label, math.Sqrt(a[j]), math.Sqrt(b[j]), math.Sqrt(c[j]))))
			}
		}
	})
	writeGapCSV(filepath.Join(root, "pickup.csv"), rows)
	writeGapCSV(filepath.Join(root, "bands.csv"), bands)
}

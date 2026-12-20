package struck

import (
	"math"
	"math/cmplx"
	"os"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestHarpStages(t *testing.T) {
	a, f := syntheticHarpStrike()
	for _, sub := range []int{4, 8} {
		y := traceHarpStages(a, f, sub)
		ref, _ := f.system(a, sub)
		if !slices.Equal(y[2], ref.render(a.s, sub, 2*closureWidth).audio) {
			t.Fatal("voltage probe changed the rendered samples", sub)
		}
		for i, x := range y {
			if !kit.Finite(x) || !(kit.RMS(x) > 0) {
				t.Fatal("missing signal", i)
			}
		}
	}
}

// Synthetic amplitude modulation has equal closure on both sides.
// Reversing the sign of one side gives opposite closures, and flipping
// the whole output must preserve that separation.
func TestHarpStagePhase(t *testing.T) {
	const base, center = 233., 4495.
	scan := newPeakScanFor([][2]int{{0, 120}, {120, 120}})
	for _, tc := range []struct {
		name             string
		side, gain, want float64
	}{{"equal", 1, 1, 0}, {"opposed", -1, 1, 180}, {"inverted", -1, -.005, 180}} {
		t.Run(tc.name, func(t *testing.T) {
			x := make([]float64, 2*closureWidth)
			for i := range x {
				u := turn * float64(i) / sr
				a, b := base*u+.4, center*u-.7
				x[i] = tc.gain * (math.Cos(a) + .002*math.Cos(b) + .0005*(math.Cos(b-a)+tc.side*math.Cos(b+a)))
			}
			s := stageStrike{x, scan(x, 58, center)}
			if s.measure(center+15).center != 0 {
				t.Fatal("unrelated center accepted")
			}
			r := s.measure(center)
			for _, z := range [][2]complex128{r.sides, r.later} {
				if z[0] == 0 || z[1] == 0 || math.Abs(math.Abs(closureDegrees(z[1]*cmplx.Conj(z[0])))-tc.want) > .2 {
					t.Fatal(z)
				}
			}
		})
	}
}

// Probe the same substeps used by the normal renderer. Subtract
// the static flux linkage before measuring the AC signal. The winding
// polarity and recording high-pass belong only to the jack voltage.
func traceHarpStages(a siTarget, fork strikeFork, sub int) [3][]float64 {
	return traceHarpPickup(a, fork, sub, nil)
}

func traceHarpPickup(a siTarget, fork strikeFork, sub int, slope []float64) [3][]float64 {
	sys, _ := fork.system(a, sub)
	probe := attackProbe{velocity: make([]float64, len(sys.modes))}
	p := sys.k.pickup
	sign := 1.
	if a.s.Voice.m.Tine.Base.Orbit.Fields["both"].reversed {
		sign = -1
	}
	var y [3][]float64
	for j := range y {
		y[j] = make([]float64, 2*closureWidth)
	}
	for i := range y[0] {
		var tip, flux, line float64
		for range sub {
			line += sys.observedStep(&probe)
			tip += probe.tip
			if slope != nil {
				// First-order flux response to a weak, independent tip
				// displacement along the existing fundamental trajectory.
				slope[i] += p.linkage * p.field(probe.fund, probe.fund).sense[0] / float64(sub)
			}
			flux += p.linkage * (p.field(probe.tip, probe.fund).axial - sys.rest.axial)
		}
		y[0][i] = tip / float64(sub)
		y[1][i] = flux / float64(sub)
		y[2][i] = sign * line / float64(sub)
	}
	lowCircuit{hp: true}.apply(y[2], y[2])
	return y
}

// A side is measured only when both lines pass the original peak gates.
// A center taken from another channel must also be found in this one.
type stageStrike struct {
	x      []float64
	frames []harpFrame
}

type stageResult struct {
	center float64
	other  [2]float64
	sides  [2]complex128
	later  [2]complex128
}

func (s stageStrike) measure(center float64) stageResult {
	first := s.frames[0]
	peaks := recurringLines(first)
	c, ok := nearbyPeak(peaks, center, 8)
	if !ok {
		return stageResult{}
	}
	r := stageResult{center: c.Hz}
	next := s.frames[1]
	later := recurringLines(next)
	for j, side := range []float64{-1, 1} {
		other, ok := nearbyPeak(peaks, c.Hz+side*first.Pitch, 8)
		if !ok {
			continue
		}
		r.other[j] = other.Hz
		lo, hi := min(c.Hz, other.Hz), max(c.Hz, other.Hz)
		r.sides[j] = measureClosure(s.x[:closureWidth], first.Pitch, lo, hi).value()
		l, okL := nearbyPeak(later, lo, 8)
		u, okU := nearbyPeak(later, hi, 8)
		if okL && okU {
			r.later[j] = measureClosure(s.x[closureWidth:], next.Pitch, l.Hz, u.Hz).value()
		}
	}
	return r
}

func stageAnchors(panel []stageStrike, center float64) []float64 {
	rows := make([]harpPeakStudy, len(panel))
	for i, x := range panel {
		rows[i] = harpPeakStudy{Center: center, Rec: x.frames}
	}
	anchors := make([]float64, len(panel))
	for _, hit := range recurringPeaks(rows) {
		anchors[hit.index] = hit.line.Hz
	}
	return anchors
}

func stageReport(t *testing.T, k int, name string, panel []stageStrike, anchors []float64) []stageResult {
	results := make([]stageResult, len(panel))
	var centers, sep []float64
	var drift [2][]float64
	var n [2]int
	var sum [2]complex128
	for i, s := range panel {
		r := s.measure(anchors[i])
		results[i] = r
		if r.center == 0 {
			continue
		}
		centers = append(centers, r.center)
		for j, z := range r.sides {
			if z == 0 {
				continue
			}
			n[j]++
			sum[j] += z
			if r.later[j] != 0 {
				drift[j] = append(drift[j], math.Abs(closureDegrees(r.later[j]*cmplx.Conj(z))))
			}
		}
		if r.sides[0] != 0 && r.sides[1] != 0 {
			sep = append(sep, math.Abs(closureDegrees(r.sides[1]*cmplx.Conj(r.sides[0]))))
		}
	}
	if len(centers) > 0 {
		angle := func(z complex128) float64 {
			if z == 0 {
				return math.NaN()
			}
			return closureDegrees(z)
		}
		t.Logf("stage %d %s Hz %.1f n %d sides %v angle %.1f %.1f R %.4f %.4f both %d sep %.1f later %d %d drift %.1f %.1f", k, name, kit.Median(centers), len(centers), n, angle(sum[0]), angle(sum[1]), cmplx.Abs(sum[0])/float64(n[0]), cmplx.Abs(sum[1])/float64(n[1]), len(sep), kit.Median(sep), len(drift[0]), len(drift[1]), kit.Median(drift[0]), kit.Median(drift[1]))
	}
	return results
}

// Test both frequencies at the same rank, independently of which peak
// the simulated voltage would select on its own.
func (r stageResult) matches(s stageResult, j int) bool {
	return r.sides[j] != 0 && s.sides[j] != 0 && math.Abs(r.center-s.center) <= 8 && math.Abs(r.other[j]-s.other[j]) <= 8
}

type stageCounts struct {
	recorded, matched, voltage, inTip, inFlux, persistent, twoSided int
}

func stageCompare(t *testing.T, k int, name string, rec, tip, flux, volt []stageResult, signals []stageStrike) stageCounts {
	var count stageCounts
	var shifts, change []float64
	for i, r := range volt {
		exact := signals[i].measure(rec[i].center)
		both := true
		for j, z := range r.sides {
			if rec[i].sides[j] != 0 {
				count.recorded++
				if rec[i].matches(exact, j) {
					count.matched++
				}
			}
			if z == 0 {
				both = false
				continue
			}
			count.voltage++
			if r.matches(tip[i], j) {
				count.inTip++
			}
			if r.matches(flux[i], j) {
				count.inFlux++
				shifts = append(shifts, closureDegrees(z*cmplx.Conj(flux[i].sides[j])))
			} else {
				both = false
			}
			if r.later[j] != 0 {
				count.persistent++
			}
		}
		if r.sides[0] != 0 && r.sides[1] != 0 {
			count.twoSided++
		}
		if both {
			sep := func(v stageResult) complex128 { return v.sides[1] * cmplx.Conj(v.sides[0]) }
			change = append(change, math.Abs(closureDegrees(sep(r)*cmplx.Conj(sep(flux[i])))))
		}
	}
	t.Logf("links %d %s %+v shift %.1f change %.2f", k, name, count, kit.Median(shifts), kit.Median(change))
	return count
}

func stagePanel(t *testing.T, root string) ([11][]siTarget, func(lowStrike) []float64) {
	params, _ := circuitParams(root)
	panel, fit, read := siCalibration(t, root)
	var byKey [11][]siTarget
	for _, s := range panel {
		if s.Key >= 53 {
			byKey[s.Key-53] = append(byKey[s.Key-53], siTargetFor(s, fit, params))
		}
	}
	return byKey, read
}

func TestLowHarpStages(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_STAGES") != "1" {
		t.Skip()
	}
	params, law := circuitParams(root)
	byKey, read := stagePanel(t, root)
	var counts [11][2][2]stageCounts
	kit.Parallel(11, 4, func(i int) {
		k := i + 53
		models := strikeReference(params, law, k, false)
		center := harpPeakCenter(models[1])
		scan := newPeakScanFor([][2]int{{0, 120}, {120, 120}})
		collect := func(x []float64) stageStrike { return stageStrike{x, scan(x, k, center)} }
		var recordings []stageStrike
		var sims [2][3][]stageStrike
		kit.Assert(len(byKey[i]) == 13, "wrong rank count")
		for j, a := range byKey[i] {
			kit.Assert(a.s.Rank == j+30, "rank mismatch")
			recordings = append(recordings, collect(slices.Clone(read(a.s)[:2*closureWidth])))
			for m, f := range models {
				for h, x := range traceHarpStages(a, f, 4) {
					if h == 2 {
						x = etiReference.voltage(x)
					}
					sims[m][h] = append(sims[m][h], collect(x))
				}
			}
		}
		rec := stageReport(t, k, "eti", recordings, stageAnchors(recordings, center))
		for m, name := range []string{"original", "retuned"} {
			y := sims[m]
			// The tip identifies the mechanical line. A second pass
			// treats the simulated output exactly like the recordings.
			for pass, src := range []int{0, 2} {
				label := name
				if pass == 1 {
					label += "-output"
				}
				anchors := stageAnchors(y[src], center)
				tip := stageReport(t, k, label+"-tip", y[0], anchors)
				flux := stageReport(t, k, label+"-flux", y[1], anchors)
				volt := stageReport(t, k, label+"-volt", y[2], anchors)
				counts[i][m][pass] = stageCompare(t, k, label, rec, tip, flux, volt, y[2])
			}
		}
	})
	for m, name := range []string{"original", "retuned"} {
		for pass, src := range []string{"tip", "output"} {
			var total stageCounts
			for _, key := range counts {
				c := key[m][pass]
				total.recorded += c.recorded
				total.matched += c.matched
				total.voltage += c.voltage
				total.inTip += c.inTip
				total.inFlux += c.inFlux
				total.persistent += c.persistent
				total.twoSided += c.twoSided
			}
			t.Logf("total %s %s %+v", name, src, total)
			if total.recorded != 88 {
				t.Errorf("ETI selection changed, got %d pairs", total.recorded)
			}
		}
	}
}

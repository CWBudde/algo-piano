package struck

import (
	"archive/zip"
	"math"
	"math/cmplx"
	"math/rand/v2"
	"os"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const closureWidth = 120 * sr / 1000

func TestHarpClosure(t *testing.T) {
	// Known product, independent upper phases at exactly the same spacing,
	// and a reproducible but detuned sum. All three pass the spacing gate.
	const f, carrier = 233., 4495.
	var mixed, repeat []closurePair
	var independent complex128
	for i := range 12 {
		x := make([]float64, 2*closureWidth)
		gain := .01
		if i%2 == 1 {
			gain = 2
		}
		render := func(base, parent, offset, detune float64) {
			for j := range x {
				u := float64(j) / sr
				a, b := turn*f*u+base, turn*carrier*u+parent
				x[j] = gain * (math.Cos(a) + .03*math.Cos(19*a) + .001*math.Exp(-5*u)*(math.Cos(b)+.5*math.Cos(a+b+offset+turn*detune*u)))
			}
		}
		// Span the circle on both clocks. A linear ramp close to
		// 19 times the base would almost cancel on the H1 clock.
		base, parent := .13*float64(i), turn*float64(3*i)/12
		render(base, parent, .7, 0)
		first := measureClosure(x[:closureWidth], f, carrier, carrier+f)
		mixed = append(mixed, first)
		if math.Abs(cmplx.Phase(first.value())-.7) > .01 {
			t.Fatal("mixed", first)
		}
		render(base, parent, turn*float64(i)/12, 0)
		independent += measureClosure(x[:closureWidth], f, carrier, carrier+f).value()

		render(.1, .4, 0, 2)
		a := measureClosure(x[:closureWidth], f, carrier, carrier+f+2)
		b := measureClosure(x[closureWidth:], f, carrier, carrier+f+2)
		repeat = append(repeat, a)
		if drift := closureDegrees(b.value() * cmplx.Conj(a.value())); math.Abs(drift-86.4) > .5 {
			t.Fatal("drift", drift)
		}
	}
	if cmplx.Abs(independent)/12 > .01 {
		t.Fatal("independent", independent)
	}
	for _, h := range []int{-1, 19} {
		if avg, p := closureShuffle(mixed, h); avg > .5 || p > .001 {
			t.Fatal("missed coupling", h, avg, p)
		}
		if avg, p := closureShuffle(repeat, h); avg < .999 || p < .99 {
			t.Fatal("repeatable onset mistaken for coupling", h, avg, p)
		}
	}
}

// Measure phase at the window midpoint, with independent frequencies.
// A frequency mismatch must remain free to change the closure over time.
func closureTone(x []float64, hz float64) complex128 {
	step := cmplx.Rect(1, -turn*hz/sr)
	v := cmplx.Rect(1, turn*hz*float64(len(x)-1)/(2*sr))
	var sum complex128
	for i, a := range x {
		u := turn * float64(i) / float64(len(x)-1)
		w := .42 - .5*math.Cos(u) + .08*math.Cos(2*u)
		sum += complex(w*a, 0) * v
		v *= step
	}
	return sum
}

type closurePair struct {
	low, high, base complex128
}

func measureClosure(x []float64, pitch, low, high float64) closurePair {
	tone := func(f float64) complex128 { return phaseUnit(closureTone(x, f)) }
	return closurePair{tone(low), tone(high), tone(pitch)}
}

func (p closurePair) value() complex128 {
	return p.high * cmplx.Conj(p.low*p.base)
}

func closureDegrees(z complex128) float64 { return cmplx.Phase(z) * 360 / turn }

// Exchange upper lines only within a key and side. h=-1 preserves the
// recording onset. With h near low/f0 both terms reference the H1 clock.
// Removing the same integer number of cycles from both leaves closure intact.
func closureShuffle(pairs []closurePair, h int) (float64, float64) {
	a, b := make([]complex128, len(pairs)), make([]complex128, len(pairs))
	for i, p := range pairs {
		shift := cmplx.Rect(1, -float64(h)*cmplx.Phase(p.base))
		a[i] = cmplx.Conj(p.low * shift)
		b[i] = p.high * cmplx.Conj(p.base) * shift
	}
	score := func() float64 {
		var z complex128
		for i, q := range a {
			z += q * b[i]
		}
		return cmplx.Abs(z) / float64(len(a))
	}
	obs := score()
	rng := rand.New(rand.NewPCG(1234, 5678))
	const draws = 19999
	count := 0
	var avg float64
	for range draws {
		rng.Shuffle(len(b), func(i, j int) { b[i], b[j] = b[j], b[i] })
		r := score()
		avg += r
		if r >= obs-1e-12 {
			count++
		}
	}
	return avg / draws, float64(count+1) / (draws + 1)
}

func checkClosures(t *testing.T, panel []harpPeakStudy, audio [][]float64) {
	k := panel[0].Key
	hits := recurringPeaks(panel)
	var matched int
	for _, hit := range hits {
		if hit.companion.Hz > 0 {
			matched++
		}
	}
	t.Logf("key %d anchors %d matched %d", k, len(hits), matched)
	below := make(map[int]complex128)
	var both []float64
	for _, side := range []int{-1, 1} {
		var sum complex128
		var pairs []closurePair
		var drift, spacing, guard, ratio []float64
		for _, hit := range hits {
			if hit.companion.Hz == 0 {
				continue
			}
			j := hit.index
			x := audio[j]
			f := panel[j].Rec[0].Pitch
			// The previous count kept only the nearer spacing. Retain
			// both sides for phase, without double counting strikes.
			other, ok := nearbyPeak(recurringLines(panel[j].Rec[0]), hit.line.Hz+float64(side)*f, 8)
			if !ok {
				continue
			}
			lo, hi := min(hit.line.Hz, other.Hz), max(hit.line.Hz, other.Hz)
			p := measureClosure(x[:closureWidth], f, lo, hi)
			pairs = append(pairs, p)
			sum += p.value()
			if side < 0 {
				below[j] = p.value()
			} else if a, ok := below[j]; ok {
				both = append(both, math.Abs(closureDegrees(p.value()*cmplx.Conj(a))))
			}
			spacing = append(spacing, math.Abs(hi-lo-f))
			ratio = append(ratio, lo/f)
			dist := func(hz float64) float64 { return math.Abs(hz - math.Round(hz/f)*f) }
			guard = append(guard, min(dist(lo), dist(hi)))
			next := panel[j].Rec[1]
			peaks := recurringLines(next)
			l, okL := nearbyPeak(peaks, lo, 8)
			u, okU := nearbyPeak(peaks, hi, 8)
			delta := math.NaN()
			if okL && okU {
				later := measureClosure(x[closureWidth:2*closureWidth], next.Pitch, l.Hz, u.Hz)
				delta = closureDegrees(later.value() * cmplx.Conj(p.value()))
				drift = append(drift, math.Abs(delta))
			}
			t.Logf("pair %d %d %d nearest %v %.2f %.2f %.2f offset %.2f guard %.1f angle %.1f later %.1f", k, panel[j].Rank, side, other.Hz == hit.companion.Hz, lo, hi, f, hi-lo-f, guard[len(guard)-1], closureDegrees(p.value()), delta)
		}
		if len(pairs) == 0 {
			continue
		}
		avg0, p0 := closureShuffle(pairs, -1)
		avg, p := closureShuffle(pairs, int(math.Round(kit.Median(ratio))))
		t.Logf("group %d %d n %d R %.4f angle %.1f absOffset %.3f minGuard %.1f onset %.3f p %.5f clock %.3f p %.5f later %d delta %.1f", k, side, len(pairs), cmplx.Abs(sum)/float64(len(pairs)), closureDegrees(sum), kit.Median(spacing), slices.Min(guard), avg0, p0, avg, p, len(drift), kit.Median(drift))
	}
	if len(both) > 0 {
		t.Logf("both %d strikes %d median separation %.1f", k, len(both), kit.Median(both))
	}
}

func TestLowHarpClosure(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_CLOSURE") != "1" {
		t.Skip()
	}
	p, law := circuitParams(root)
	z := kit.Must(zip.OpenReader(os.Getenv("LOW_ZIP")))
	defer z.Close()
	ix := etiCatalog(&z.Reader)
	kit.Parallel(11, 4, func(i int) {
		k := i + 53
		center := harpPeakCenter(strikeReference(p, law, k, false)[1])
		scan := newPeakScanFor([][2]int{{0, 120}, {120, 120}})
		var panel []harpPeakStudy
		var audio [][]float64
		for j, take := range ix[k][29:42] {
			x := take.decode(os.TempDir(), sr)
			panel = append(panel, harpPeakStudy{Key: k, Rank: j + 30, Center: center, Rec: scan(x, k, center)})
			audio = append(audio, slices.Clone(x[:2*closureWidth]))
		}
		checkClosures(t, panel, audio)
	})
}

package struck

import (
	"math"
	"os"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func TestHarpBarLengths(t *testing.T) {
	p := tunedParams{registerParams: registerParams{
		Mount: 400000, BarScale: [3]float64{1.03, .97, .94},
		SpringGrams: [4]float64{.3, .2, .15, .12},
	}}
	_, e := p.tuneFrame(52)
	_, last := p.tuneFrame(56)
	for k := 28; k <= 63; k++ {
		_, a := p.tuneFrame(k)
		a.SpringPosition = .83
		b := photoBar(p, k, a)
		want := a.Bar.Length
		switch {
		case k >= 50 && k <= 56:
			ratio := [...]float64{1.0625, 1.0293, 1, 1.1016, 1.1087, 1.0885, 1.0577}
			want = e.Bar.Length * ratio[k-50]
		case k > 56:
			want *= photoBar(p, 56, last).Bar.Length / last.Bar.Length
		}
		if !(math.Abs(b.Bar.Length/want-1) < .0002) {
			t.Fatal(k, b.Bar.Length, want)
		}
		if a.Tine != b.Tine || a.SpringMass != b.SpringMass || a.SpringPosition != b.SpringPosition ||
			a.Translation != b.Translation || a.Rotation != b.Rotation || a.SupportOffset != b.SupportOffset {
			t.Fatal("changed control", k)
		}
		// Moving a tip must leave the twist at the same physical station.
		for _, x := range []float64{.1, .24, 1, 1.8} {
			ei, rho := a.BarSection(x * rhodesInch / a.Bar.Length)
			f, r := b.BarSection(x * rhodesInch / b.Bar.Length)
			if !(math.Abs(f/ei-1) < 1e-12 && rho == r) {
				t.Fatal("shifted section", k, x)
			}
		}
	}
}

// Preserve E3 as the absolute reference. Average the two normalized
// projections in rhodes-bar-measurements.md before looking at audio.
// Beyond G#3 continue the pre-existing relative taper.
func photoBar(p tunedParams, k int, a forkAssembly) forkAssembly {
	if k < 50 || k == 52 {
		return a
	}
	skippy := [...]float64{478, 469, 451, 507, 505, 491, 480}
	wrench := [...]float64{229, 219, 215, 232, 236, 234, 226}
	i := min(k, 56) - 50
	_, e := p.tuneFrame(52)
	length := e.Bar.Length * .5 * (skippy[i]/skippy[2] + wrench[i]/wrench[2])
	if k > 56 {
		_, last := p.tuneFrame(56)
		length *= a.Bar.Length / last.Bar.Length
	}
	// Rebuild the section function because it captures length.
	d := pilotDimensions(k)
	_, _, zone := registerZones(k)
	d.Bar = length / p.BarScale[zone]
	_, b := p.frame(k, d)
	a.Bar, a.BarSection = b.Bar, b.BarSection
	return a
}

type lengthPrediction struct {
	support, intrinsic, elastic, frequency, overlap float64
}

// Same pitch normalization as the previous support study. Recompute
// material loss from the new strain shares at fixed coefficients.
// Keep raw pole frequencies for an independent tuning check.
func lengthPredict(a forkAssembly, k, n int, mix bool, law modeLoss) lengthPrediction {
	var pole complex128
	var omega float64
	// Only the two-plane solver reports a normalized overlap.
	overlap := math.NaN()
	var strain modeStrain
	if mix {
		m := barStudy(a, k, n, true, 1, law)
		pole, omega, strain, overlap = m.pole, m.w, m.strain, m.overlap
	} else {
		m := geometryFund(pilotModes(a, n, .5))
		basis, target := supportBasis(a, m, n)
		pole = supportPole(basis, target, law.Translation, law.Rotation)
		omega, strain = basis[target].w, m.strain
	}
	w := turn * kit.PitchHz(k)
	law.Translation, law.Rotation = 0, 0
	base, _ := law.rates(w, strain)
	kit.Assert(imag(pole) > 0 && real(pole) > 0 && base > 0, "invalid length prediction")
	return lengthPrediction{support: imag(pole) * w / omega, intrinsic: base, elastic: omega, frequency: real(pole), overlap: overlap}
}

type lengthPair struct {
	before, after lengthPrediction
}

type lengthKey struct {
	shape                restoringShape
	oldLength, newLength float64
	planes               [2]lengthPair
}

func lengthStudy(p tunedParams, law modeLoss, k, n int) lengthKey {
	v, _, _, pos := p.voice(k, 48)
	_, a := p.tuneFrame(k)
	a.SpringPosition = pos
	b := photoBar(p, k, a)
	key := lengthKey{shape: restoringBeam(a, v.modes[0].assemblyMode), oldLength: a.Bar.Length / rhodesInch, newLength: b.Bar.Length / rhodesInch}
	for j := range key.planes {
		x := lengthPredict(a, k, n, j == 1, law)
		y := x
		if b.Bar.Length != a.Bar.Length {
			y = lengthPredict(b, k, n, j == 1, law)
		}
		key.planes[j] = lengthPair{x, y}
	}
	return key
}

func reportLengths(t *testing.T, keys []lengthKey, data *restoringPanel, n, planes, lo, hi, end int, power float64) {
	var old, next, frozen, delta []float64
	var better, worse int
	f := .2 * float64(end) * 20 / math.Ln10
	for k := lo; k <= hi; k++ {
		i := k - 28
		w, s := data[i][32].points, data[i][41].points
		step, ok := rootTransition(w[0].excursion, w[end].excursion, s[0].excursion, s[end].excursion, power)
		if !ok {
			continue
		}
		pair := keys[i].planes[planes-1]
		x, y := pair.before, pair.after
		want := step.linearDB()
		err := func(support, intrinsic float64) float64 { return math.Abs(f*(support+intrinsic) - want) }
		a, b := err(x.support, x.intrinsic), err(y.support, y.intrinsic)
		old = append(old, a)
		next = append(next, b)
		frozen = append(frozen, err(y.support, x.intrinsic))
		delta = append(delta, b-a)
		if b < a {
			better++
		} else if b > a {
			worse++
		}
		if n == 48 && planes == 2 && lo == 50 && hi == 63 && end == 8 {
			t.Logf("MIDI %d p %.0f inferred %.3f predicted %.3f to %.3f err %.3f to %.3f", k, power, want, f*(x.support+x.intrinsic), f*(y.support+y.intrinsic), a, b)
		}
	}
	t.Logf("mesh %d planes %d MIDI %d-%d end %.2f p %.0f eligible %d better/worse %d/%d median abs err %.4f to %.4f frozen %.4f median paired change %.4f", n, planes, lo, hi, .55+.2*float64(end), power, len(old), better, worse, kit.Median(old), kit.Median(next), kit.Median(frozen), kit.Median(delta))
}

func TestLowHarpLength(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("HARP_LENGTH") != "1" {
		t.Skip()
	}
	p, law := circuitParams(root)
	frames := correctCyclePanel(readCyclePanel(t), cycleChain{lowCircuit: lowCircuit{l: harpL, hp: true}})
	var data *restoringPanel
	for _, n := range []int{48, 96} {
		var keys [36]lengthKey
		var shapes [36]restoringShape
		kit.Parallel(len(keys), 4, func(i int) {
			if n == 96 && i < 22 {
				return
			}
			keys[i] = lengthStudy(p, law, i+28, n)
			shapes[i] = keys[i].shape
		})
		if n == 48 {
			data, _ = restoringData(frames, shapes[:], .0625)
		}
		for j := range 2 {
			var shifts []float64
			var maxPitch float64
			minOverlap := 1.
			for i := 22; i < 36; i++ {
				b := keys[i]
				pair := b.planes[j]
				x, y := pair.before, pair.after
				minOverlap = min(minOverlap, x.overlap, y.overlap)
				shift := 1200 * math.Log2(y.frequency/x.frequency)
				if b.oldLength != b.newLength {
					shifts = append(shifts, math.Abs(shift))
					maxPitch = max(maxPitch, math.Abs(shift))
				}
				const f = 1.6 * 20 / math.Ln10
				t.Logf("mesh %d planes %d MIDI %d inches %.4f to %.4f support %.4f to %.4f intrinsic %.4f to %.4f cents elastic %.3f pole %.3f overlap %.4f", n, j+1, i+28, b.oldLength, b.newLength, f*x.support, f*y.support, f*x.intrinsic, f*y.intrinsic, 1200*math.Log2(y.elastic/x.elastic), shift, y.overlap)
			}
			if len(shifts) != 13 || !(maxPitch > 0) {
				t.Fatal("invalid length comparison", n, j+1, len(shifts), maxPitch)
			}
			t.Logf("mesh %d planes %d changed %d absolute pole cents median %.4f max %.4f", n, j+1, len(shifts), kit.Median(shifts), maxPitch)
			if j == 1 {
				t.Logf("mesh %d two-plane minimum overlap %.4f", n, minOverlap)
			}
			for _, power := range []float64{1, 2} {
				for _, group := range [][2]int{{28, 49}, {50, 56}, {57, 63}, {52, 63}, {50, 63}} {
					if n == 96 && group[0] < 50 {
						continue
					}
					reportLengths(t, keys[:], data, n, j+1, group[0], group[1], 8, power)
				}
				reportLengths(t, keys[:], data, n, j+1, 50, 63, 17, power)
			}
		}
	}
}

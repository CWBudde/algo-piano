package struck

import (
	"math"

	algofft "github.com/cwbudde/algo-fft"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// All levels use the first 200 ms RMS of the individual strike. Nil
// estimates remain distinguishable from measured zeros in the JSON report.
type etiSpectrum struct {
	Hz       float64
	BandHz   []float64
	Segments []etiSegment
	Partials []etiPartialTrack
}

type etiSegment struct {
	Name               string
	BandsDB            []float64
	BandMAE            *float64
	ValidBands         int
	FundamentalRatioDB float64
}

type etiPartialTrack struct {
	H                                 int
	LevelsDB                          []float64
	Cents                             []*float64
	Flags                             []string
	EarlySlope, LateSlope, Modulation *float64
}

const (
	etiFloorDB    = -60.
	etiHarmonics  = 12
	etiHopSamples = sr / 10
)

// Reuse plan and scratch across frames of one strike. Parseval scaling
// makes integrated one-sided powers comparable across FFT sizes and padding.
// The returned spectrum is overwritten by the next call.
func etiPowerWindow(length, n int) func([]float64) []float64 {
	plan := kit.Must(algofft.NewPlanReal64(n))
	w := kit.Hann(length)
	scale := 2 / (float64(n) * kit.Energy(w))
	input := make([]float64, n)
	bins := make([]complex128, n/2+1)
	power := make([]float64, len(bins))
	return func(x []float64) []float64 {
		for i, a := range w {
			input[i] = x[i] * a
		}
		clear(input[length:])
		kit.Check(plan.Forward(bins, input))
		for i, z := range bins {
			power[i] = (real(z)*real(z) + imag(z)*imag(z)) * scale
		}
		power[0] *= .5
		power[n/2] *= .5
		return power
	}
}

func etiPowerDB(power float64) float64 {
	if power <= 1e-6 {
		return etiFloorDB
	}
	return 10 * math.Log10(power)
}

// Each bin belongs to at most one harmonic. Use the same frequency
// boundaries in every prediction, even when a peak shifts or disappears.
func etiHarmonicRange(h int, f0, binHz float64) (int, int) {
	return int(math.Ceil((float64(h) - .45) * f0 / binHz)), int(math.Ceil((float64(h) + .45) * f0 / binHz))
}

func etiSegments(x []float64, f0 float64, ref *etiSpectrum, result *etiSpectrum) {
	const n = 16384
	const binHz = float64(sr) / n
	fft := etiPowerWindow(etiHopSamples, n)
	// Third octaves centered on 1 kHz, clipped at 20 Hz and 12 kHz.
	edges := []int{int(math.Ceil(20 / binHz))}
	lower := 20.
	for i := -17; i <= 11; i++ {
		upper := min(12000., 1000*math.Exp2((float64(i)+.5)/3))
		result.BandHz = append(result.BandHz, math.Sqrt(lower*upper))
		edges = append(edges, int(math.Ceil(upper/binHz)))
		lower = upper
	}
	for i, part := range []struct {
		name       string
		start, end int
	}{
		{"0–100 ms", 0, 1}, {"100–200 ms", 1, 2}, {"0.2–1 s", 2, 10}, {"1–6 s", 10, 60},
	} {
		s := etiSegment{Name: part.name}
		// Average power over 100 ms windows at 50% overlap. No window
		// straddles the attack/sustain or early/late boundary.
		power := make([]float64, n/2+1)
		frames := 0
		for start := part.start * etiHopSamples; start+etiHopSamples <= part.end*etiHopSamples; start += etiHopSamples / 2 {
			for j, p := range fft(x[start:]) {
				power[j] += p
			}
			frames++
		}
		for j := range power {
			power[j] /= float64(frames)
		}
		var err float64
		for b, l := range edges[:len(edges)-1] {
			level := etiPowerDB(kit.Sum(power[l:edges[b+1]]))
			s.BandsDB = append(s.BandsDB, level)
			if ref != nil {
				target := ref.Segments[i].BandsDB[b]
				if max(level, target) > etiFloorDB {
					err += math.Abs(level - target)
					s.ValidBands++
				}
			}
		}
		if s.ValidBands > 0 {
			mae := err / float64(s.ValidBands)
			s.BandMAE = &mae
		}
		var fund, upper float64
		for h := 1; h <= etiHarmonics; h++ {
			lo, hi := etiHarmonicRange(h, f0, binHz)
			p := kit.Sum(power[lo:hi])
			if h == 1 {
				fund = p
			} else {
				upper += p
			}
		}
		s.FundamentalRatioDB = etiPowerDB(fund) - etiPowerDB(upper)
		result.Segments = append(result.Segments, s)
	}
}

// Estimate the most prominent peak by parabolic interpolation of log
// power. Two comparable local maxima make a single frequency misleading.
func etiPeakHz(p []float64, binHz float64) (float64, string) {
	j := 0
	for i, v := range p {
		if v > p[j] {
			j = i
		}
	}
	if j == 0 || j == len(p)-1 {
		return 0, "edge"
	}
	for i := 1; i < len(p)-1; i++ {
		if i != j && p[i] >= p[j]/4 && p[i] > p[i-1] && p[i] >= p[i+1] {
			return 0, "split"
		}
	}
	a, b, c := math.Log(max(p[j-1], 1e-30)), math.Log(max(p[j], 1e-30)), math.Log(max(p[j+1], 1e-30))
	if a-2*b+c >= 0 {
		return 0, "flat"
	}
	return (float64(j) + .5*(a-c)/(a-2*b+c)) * binHz, ""
}

func etiEstimate(v float64) *float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return nil
	}
	return &v
}

func etiTracks(x []float64, f0 float64) []etiPartialTrack {
	const length = 4 * etiHopSamples
	const n = 65536
	const binHz = float64(sr) / n
	fft := etiPowerWindow(length, n)
	tracks := make([]etiPartialTrack, etiHarmonics)
	for start := opening; start+length <= len(x); start += etiHopSamples {
		power := fft(x[start:])
		var fundamental float64
		for i := range tracks {
			t := &tracks[i]
			t.H = i + 1
			lo, hi := etiHarmonicRange(t.H, f0, binHz)
			p := power[lo:hi]
			level := etiPowerDB(kit.Sum(p))
			t.LevelsDB = append(t.LevelsDB, level)
			var cents *float64
			hz, flag := etiPeakHz(p, binHz)
			if level <= etiFloorDB {
				flag = "weak"
			}
			if flag == "" {
				hz += float64(lo) * binHz
				if t.H == 1 {
					fundamental = hz
				}
				if fundamental > 0 {
					cents = etiEstimate(1200 * math.Log2(hz/(fundamental*float64(t.H))))
				} else {
					flag = "unreliable fundamental"
				}
			}
			t.Cents = append(t.Cents, cents)
			t.Flags = append(t.Flags, flag)
		}
	}
	// Include only frames entirely in 0.2–1 s or 1–6 s. Retain the
	// intervening windows on the chart, but not in either regression.
	minDB := math.Nextafter(etiFloorDB, 0)
	for i := range tracks {
		t := &tracks[i]
		early, _ := etiSlope(t.LevelsDB[:5], .1, minDB)
		late, mod := etiSlope(t.LevelsDB[8:], .1, minDB)
		t.EarlySlope, t.LateSlope, t.Modulation = etiEstimate(early), etiEstimate(late), etiEstimate(mod)
	}
	return tracks
}

// etiSpectral measures each unsequenced strike against the recording's
// F0 grid. Only the diagnostic uses the reference, after rendering.
func etiSpectral(k int, x []float64, ref *etiSpectrum) etiSpectrum {
	kit.Assert(len(x) == 6*sr && kit.Finite(x), "expected six seconds of finite samples")
	level := kit.RMS(x[:opening])
	kit.Assert(level > 0 && !math.IsInf(level, 0), "invalid strike opening")
	x = kit.Scaled(x, 1/level)
	result := etiSpectrum{Hz: gapPitch(x, k)}
	f0 := result.Hz
	if ref != nil {
		f0 = ref.Hz
	}
	etiSegments(x, f0, ref, &result)
	result.Partials = etiTracks(x, f0)
	return result
}

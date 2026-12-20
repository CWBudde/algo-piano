package reports

import (
	"flag"
	"fmt"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"gonum.org/v1/gonum/dsp/fourier"
	"math"
	"math/bits"
	"path/filepath"
	"slices"
	"strconv"
)

const (
	rate  = 48000
	size  = 4096
	hop   = 2048
	pad   = 3840
	shift = 192
)

var levels = []string{"pp", "mf", "ff"}
var modes = []string{"filtered", "raw"}
var phases = []string{"attack", "transition", "middle", "late", "after"}
var edges = []int{155, 300, 450, 520, 700}

type stereo [2][]float64

func (s stereo) cut(a, b int) stereo { return stereo{s[0][a:b], s[1][a:b]} }
func decode(file string, filtered bool) stereo {
	filter := "anull"
	if filtered {
		filter = "highpass=f=155,highpass=f=155"
	}
	x := kit.Float32s(kit.Output(nil, "ffmpeg", "-v", "error", "-threads", "1", "-filter_threads", "1", "-i", file, "-t", "4", "-af", filter, "-ar", "48000", "-ac", "2", "-f", "f32le", "-"))
	check(len(x)%2 == 0 && len(x) >= 4*rate, file)
	var s stereo
	for i, v := range x {
		s[i%2] = append(s[i%2], v)
	}
	return s
}
func onset(s stereo) int {
	p := make([]float64, 2*rate/96)
	for i := range 2 * rate {
		v := (s[0][i] + s[1][i]) / 2
		p[i/96] += v * v
	}
	threshold := .23 * .23 * slices.Max(p)
	for i := range len(p) - 2 {
		if slices.Min(p[i:i+3]) >= threshold {
			start := (i - 4) * 96
			check(start >= size && start+7*rate/2 <= len(s[0]), "onset")
			return start
		}
	}
	kit.Assert(false, "missing onset")
	return 0
}
func (s stereo) spectrum(n int) []float64 {
	var result []float64
	for i, ch := range s {
		p := kit.PaddedSpectrum(ch, kit.Hann(len(ch)), n)
		if i == 0 {
			result = p
		} else {
			for j, v := range p {
				result[j] = (result[j] + v) / 2
			}
		}
	}
	return result
}
func (s stereo) frames(start int) [][]float64 {
	var out [][]float64
	for i := start; i+size <= start+rate; i += hop {
		out = append(out, s.cut(i, i+size).spectrum(size))
	}
	return out
}
func bin(hz int) int         { return (hz*size + rate - 1) / rate }
func lowField(i int) string  { return fmt.Sprintf("low_%02d_db", i) }
func bandField(i int) string { return fmt.Sprintf("from_%d", edges[i]) }
func measureBody(x stereo, start, key int, level string, spec, after [][]float64) row {
	pre := x.cut(start-size, start).spectrum(size)
	low := func(p []float64) float64 { return kit.Sum(p[:bin(700)]) }
	norm := (low(spec[0]) + low(spec[1])) / 2
	fund := 0.
	for i, v := range spec[0] {
		if math.Abs(float64(i)*rate/size-kit.PitchHz(key)) < 80 {
			fund += (v + spec[1][i]) / 2
		}
	}
	peak := 150 + kit.ArgMax(x.cut(start, start+size+hop).spectrum(rate)[150:700])
	if level == "pp" && key >= 98 {
		orig := read(root("multistart/soft-treble"), "source").where("key", strconv.Itoa(key)).where("view", "power").values("low")
		part := x.cut(start, start+9600)
		power := (kit.Power(part[0]) + kit.Power(part[1])) / 2
		for i, p := range slices.Concat([][]float64{pre}, spec, after) {
			check(closeTo(kit.Sum(p[:bin(1200)])/power, orig[i], 1e-8+1e-9*orig[i]), "soft treble power")
		}
	}
	r := kit.NewObject("key", key, "level", level, "start", start, "peak_hz", peak, "low_h1_db", kit.DB10(norm/fund), "pre_db", kit.DB10(low(pre)/norm), "after_db", kit.DB10(kit.Mean(kit.Map(after, low))/norm))
	for i, p := range spec {
		r.Set(lowField(i), kit.DB10(low(p)/norm))
	}
	return r
}

// Center the finite 155–700 Hz response to avoid shifting the attack.
func bandpass(s stereo) stereo {
	h := make([]float64, 2401)
	for i := range h {
		q := float64(i - 1200)
		if q == 0 {
			h[i] = 2. * (700 - 155) / rate
			continue
		}
		angle := 2 * math.Pi * q / rate
		h[i] = (math.Sin(angle*700) - math.Sin(angle*155)) / (math.Pi * q) * (.42 + .5*math.Cos(math.Pi*q/1200) + .08*math.Cos(math.Pi*q/600))
	}
	n := 1 << bits.Len(uint(len(s[0])+len(h)-2))
	z := kit.RFFT(h, n)
	fft := fourier.NewFFT(n)
	for c, x := range s {
		y := kit.RFFT(x, n)
		for i, v := range z {
			y[i] *= v / complex(float64(n), 0)
		}
		s[c] = fft.Sequence(nil, y)[1200 : 1200+len(x)]
	}
	return s
}

// Select the lag only on the attack and retain it across all later windows.
func compareBody(a, b stereo) (int, []float64) {
	bounds := []int{0, 4096, 10240, 24576, 46080}
	correlation := func(i, lag int) float64 {
		lo, hi := pad+bounds[i], pad+bounds[i+1]
		var dot, x2, y2 float64
		for c := range a {
			x, y := a[c][lo:hi], b[c][lo+lag:hi+lag]
			dot += kit.Dot(x, y)
			x2 += kit.Energy(x)
			y2 += kit.Energy(y)
		}
		return dot / math.Sqrt(x2*y2)
	}
	best, lag := math.Inf(-1), 0
	for j := -shift; j <= shift; j++ {
		if r := correlation(0, j); r > best {
			best, lag = r, j
		}
	}
	return lag, []float64{best, correlation(1, lag), correlation(2, lag), correlation(3, lag)}
}
func pairings() [][2]int {
	var out [][2]int
	for i := range 18 {
		for j := i + 1; j < 18; j++ {
			if i/3 == j/3 || i%3 == j%3 {
				out = append(out, [2]int{i, j})
			}
		}
	}
	return out
}
func extractBody(iowa, central, out string) {
	var strikes, pairs, shares rows
	var tracks [18][2]stereo
	for i := range tracks {
		key, level := trebleKeys[i/3], levels[i%3]
		note := []string{"A5", "C6", "E6", "A6", "D7", "F7"}[i/3]
		path := filepath.Join(iowa, "Piano."+level+"."+note+".aiff")
		if key == 81 && central != "" {
			path = filepath.Join(central, fmt.Sprintf("I81-%d.aiff", i%3))
		}
		start := 0
		for m, mode := range modes {
			s := decode(path, m == 0)
			if m == 0 {
				start = onset(s)
			}
			tracks[i][m] = bandpass(s).cut(start-pad, start+rate)
			spec, after := s.frames(start), s.frames(start+5*rate/2)
			if m == 0 {
				strikes = append(strikes, measureBody(s, start, key, level, spec, after))
			}
			for j, group := range [][][]float64{spec[:2], spec[2:5], spec[5:12], spec[12:], after} {
				r := kit.NewObject("key", key, "level", level, "mode", mode, "window", phases[j])
				var energy [4]float64
				for _, p := range group {
					for b := range energy {
						energy[b] += kit.Sum(p[bin(edges[b]):bin(edges[b+1])])
					}
				}
				for b, v := range energy {
					r.Set(bandField(b), v/kit.Sum(energy[:]))
				}
				shares = append(shares, r)
			}
		}
	}
	for _, pair := range pairings() {
		i, j := pair[0], pair[1]
		r := kit.NewObject("key1", trebleKeys[i/3], "level1", levels[i%3], "key2", trebleKeys[j/3], "level2", levels[j%3])
		for m, mode := range modes {
			lag, values := compareBody(tracks[i][m], tracks[j][m])
			r.Set(mode+"_lag", lag)
			for k, v := range values {
				r.Set(mode+"_"+phases[k], v)
			}
		}
		pairs = append(pairs, r)
	}
	for i, rs := range []rows{strikes, pairs, shares} {
		writeNew(filepath.Join(out, []string{"strikes.csv", "pairs.csv", "bands.csv"}[i]), rs)
	}
}
func body(args []string) {
	fs := flag.NewFlagSet("treble-body", flag.ContinueOnError)
	iowa := fs.String("iowa", "", "Iowa AIFF directory")
	central := fs.String("central", "", "central key cache")
	out := fs.String("out", "", "new CSV directory")
	kit.Check(fs.Parse(args))
	kit.Args(fs.Args(), 0, 0, "prediction treble-body [--iowa dir --out dir [--central dir]]")
	kit.Assert((*iowa == "") == (*out == "") && (*central == "" || *iowa != ""), "use --iowa and --out together, optionally adding --central")
	if *iowa != "" {
		extractBody(*iowa, *central, *out)
	} else {
		*out = root("treblebody")
	}
	bodyReport(read(*out, "strikes"), read(*out, "pairs"), read(*out, "bands"))
}

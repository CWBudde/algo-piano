package struck

import (
	"archive/zip"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const etiRate = 96000

func abovePeak(limit float64) func(float64) bool {
	return func(x float64) bool { return math.Abs(x) > limit }
}

// Last complete 100 ms bin above threshold. Mark observations ending
// above threshold as right-censored in the accompanying flags.
func etiDuration(levels []float64, limit float64) float64 {
	for i := len(levels) - 1; i >= 0; i-- {
		if levels[i] >= limit {
			return float64(i+1) / 10
		}
	}
	return 0
}

// Least squares slope and residual modulation in dB. Ignore the noise floor.
func etiSlope(y []float64, dt, minLevel float64) (float64, float64) {
	var n, t, tt, v, tv, vv float64
	for i, a := range y {
		if a < minLevel {
			continue
		}
		x := float64(i) * dt
		n++
		t += x
		tt += x * x
		v += a
		tv += x * a
		vv += a * a
	}
	if n < 3 {
		return math.NaN(), math.NaN()
	}
	slope := (tv - t*v/n) / (tt - t*t/n)
	return slope, math.Sqrt(max(0, (vv-v*v/n-slope*(tv-t*v/n))/n))
}

// Hann-windowed Goertzel measurement at a single partial.
func etiPartial(x, w []float64, hz float64) float64 {
	c := 2 * math.Cos(2*math.Pi*hz/etiRate)
	var a, b float64
	for i, v := range x {
		a, b = v*w[i]+c*a-b, a
	}
	return 4 * math.Sqrt(max(0, a*a+b*b-c*a*b)) / float64(len(x))
}

func etiFeatures(x []float64, key int) ([]float64, string) {
	const frame = etiRate / 10
	ref := kit.RMS(x[:2*frame])
	levels := make([]float64, len(x)/frame)
	for i := range levels {
		levels[i] = db(kit.RMS(x[i*frame:(i+1)*frame]) / ref)
	}
	flags := []string{}
	last := levels[len(levels)-1]
	if last >= -40 {
		flags = append(flags, "censored40")
	}
	if last >= -20 {
		flags = append(flags, "censored20")
	}
	if len(levels) > 4 && last-levels[len(levels)-2] < -15 {
		flags = append(flags, "steep_end")
	}
	if len(levels) >= 10 {
		tail := levels[len(levels)-10:]
		if kit.Median(tail) > -50 && maxRange(tail) < 3 {
			flags = append(flags, "flat_tail")
		}
	}
	early, _ := etiSlope(levels[2:min(10, len(levels))], .1, -40)
	late, mod := etiSlope(levels[min(10, len(levels)):], .1, -40)
	const n = 1 << 18
	s := x[:min(len(x), 2*etiRate)]
	spec := kit.PaddedSpectrum(s, kit.Hann(len(s)), n)
	f := kit.PitchHz(key)
	center := f * n / etiRate
	lo, hi := int(center*math.Exp2(-1./24)), int(math.Ceil(center*math.Exp2(1./24)))
	j := lo
	for i := lo; i <= hi; i++ {
		if spec[i] > spec[j] {
			j = i
		}
	}
	if j == lo || j == hi {
		flags = append(flags, "pitch_edge")
	}
	a, b, c := db(spec[j-1]), db(spec[j]), db(spec[j+1])
	offset := 0.
	if b > max(a, c) {
		offset = .5 * (a - c) / (a - 2*b + c)
	}
	hz := (float64(j) + offset) * etiRate / n
	attack := kit.PaddedSpectrum(x[:frame], kit.Hann(frame), 16384)
	var total, high float64
	for i, v := range attack {
		total += v
		if i*etiRate > 1000*16384 {
			high += v
		}
	}
	values := []float64{db(kit.Peak(x)), db(ref), float64(len(x)) / etiRate, hz, 1200 * math.Log2(hz/f), etiDuration(levels, -20), etiDuration(levels, -40), early, late, mod, 100 * high / total}
	w := kit.Hann(2 * frame)
	for h := 1; h <= 3; h++ {
		var y []float64
		for i := 2 * frame; i+len(w) <= min(len(x), 5*etiRate); i += len(w) {
			y = append(y, db(etiPartial(x[i:i+len(w)], w, hz*float64(h))/ref))
		}
		slope, _ := etiSlope(y, .2, -40)
		values = append(values, slope)
	}
	return values, strings.Join(flags, "|")
}
func maxRange(x []float64) float64 {
	lo, hi := x[0], x[0]
	for _, v := range x {
		lo = min(lo, v)
		hi = max(hi, v)
	}
	return hi - lo
}
func etiMeasure(args []string) {
	kit.Args(args, 2, 2, "eti-measure ZIP NEWDIR")
	z := kit.Must(zip.OpenReader(args[0]))
	defer z.Close()
	ix := etiCatalog(&z.Reader)
	root := workspace(args[1])
	kit.Check(os.Mkdir(root, 0700))
	rows := make([][]string, 73*42+1)
	rows[0] = strings.Fields("key rank take filename nominal_dbfs peak_dbfs opening_dbfs seconds hz cents t20_s t40_s early_db_s late_db_s modulation_db attack_high_pct h1_db_s h2_db_s h3_db_s flags")
	var lock sync.Mutex
	kit.Parallel(73*42, 4, func(i int) {
		k, r := 28+i/42, 1+i%42
		t := ix[k][r-1]
		x := t.decode(root, etiRate)
		// The kit caches FFT plans with shared scratch buffers.
		lock.Lock()
		defer lock.Unlock()
		v, flags := etiFeatures(x, k)
		row := strings.Fields(fmt.Sprintf("%d %d %d %s %.1f", k, r, t.take, filepath.Base(t.file.Name), -float64(t.attenuation)/10))
		for _, a := range v {
			row = append(row, fmt.Sprintf("%.6f", a))
		}
		rows[i+1] = append(row, flags)
		if r == 42 {
			fmt.Println("measured through MIDI", k)
		}
	})
	writeGapCSV(filepath.Join(root, "measurements.csv"), rows)
}

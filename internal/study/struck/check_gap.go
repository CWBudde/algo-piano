package struck

import (
	"encoding/csv"
	"fmt"
	"maps"
	"math"
	"math/cmplx"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func gapAudio(path string) []float64 {
	x := kit.ReadF32(path)
	x = x[:min(len(x), 5*sr)]
	rms := kit.RMS(x)
	kit.Assert(len(x) >= opening && kit.RMS(x[:opening]) > 0 && rms > 0 && !math.IsInf(rms, 0), "invalid strike %s", path)
	return x
}

// Search half a semitone around the key, then refine the peak in log magnitude.
func gapPitch(x []float64, key int) float64 {
	const n = 1 << 19
	kit.Assert(key >= 0 && key <= 127, "invalid MIDI key %d", key)
	x = x[:min(len(x), 2*sr)]
	bins := kit.RFFT(kit.Windowed(x, kit.Hann(len(x))), n)
	center := kit.PitchHz(key) * n / sr
	lo, hi := int(math.Round(center*math.Exp2(-1./24))), int(math.Round(center*math.Exp2(1./24)))
	j := lo
	for i := lo + 1; i < hi; i++ {
		if cmplx.Abs(bins[i]) > cmplx.Abs(bins[j]) {
			j = i
		}
	}
	logAmp := func(i int) float64 { return math.Log(cmplx.Abs(bins[i]) + 1e-14) }
	a, b, c := logAmp(j-1), logAmp(j), logAmp(j+1)
	offset := 0.
	if b > max(a, c) {
		offset = .5 * (a - c) / (a - 2*b + c)
	}
	return (float64(j) + offset) * sr / n
}

type gapFeatures struct {
	spectrum, attack, levels []float64
	duration                 float64
}

// Match the original comparison's 12 kHz bandwidth and 50% overlap.
func gapSpectrum(x []float64, n int) []float64 {
	w := kit.Hann(n)
	out := make([]float64, 0, (1+(len(x)-n)/(n/2))*(n/4))
	for ; len(x) >= n; x = x[n/2:] {
		bins := kit.RFFT(kit.Windowed(x[:n], w), n)
		for _, v := range bins[:n/4] {
			out = append(out, cmplx.Abs(v))
		}
	}
	return out
}

func gapMeasure(x []float64) gapFeatures {
	const frame = sr / 10
	level := kit.RMS(x[:opening])
	kit.Assert(level > 0 && !math.IsInf(level, 0), "invalid opening level")
	x = kit.Scaled(x, 1/level)
	f := gapFeatures{spectrum: gapSpectrum(x, 4096), attack: gapSpectrum(x[:frame], 512)}
	for ; len(x) >= frame; x = x[frame:] {
		v := db(kit.RMS(x[:frame]))
		f.levels = append(f.levels, v)
		if v >= -40 {
			f.duration = float64(len(f.levels)) / 10
		}
	}
	return f
}

func gapRelative(ref, pred []float64) float64 {
	var sum float64
	for i, x := range ref {
		d := x - pred[i]
		sum += d * d
	}
	return 100 * math.Sqrt(sum) / kit.Norm(ref)
}

type gapErrors struct{ spectral, attack, envelope float64 }

func (ref gapFeatures) compare(pred gapFeatures) gapErrors {
	var total, count float64
	for i, v := range ref.levels {
		if v > -40 {
			total += math.Abs(v - pred.levels[i])
			count++
		}
	}
	return gapErrors{gapRelative(ref.spectrum, pred.spectrum), gapRelative(ref.attack, pred.attack), total / count}
}

type gapInput struct {
	key, layer   int
	audio, poles string
}

func (roots gapRoots) root(fields []string) gapRoot {
	in := gapInput{kit.Must(strconv.Atoi(fields[0])), kit.Must(strconv.Atoi(fields[2])), fields[1], fields[3]}
	if r, ok := roots[in]; ok {
		return r
	}
	r := loadGapRoot(in.key, gapPitch(gapAudio(in.audio), in.key), in.layer, in.poles)
	roots[in] = r
	return r
}

type gapRoots map[gapInput]gapRoot

const caseHeader = "group,lo,lo_audio,lo_layer,lo_json,hi,hi_audio,hi_layer,hi_json,target,reference"

func gapPredictions(lo, hi gapRoot, k, n int) map[string][]float64 {
	mix := gapMix(lo, hi, k, false)
	original := gapRender(mix, n, false)
	results := map[string][]float64{"original": original}
	for _, method := range []string{"damped", "adaptive"} {
		if method == "adaptive" {
			mix = gapMix(lo, hi, k, true)
		}
		y := original
		if slices.ContainsFunc(mix, func(m gapMode) bool { return m.sustain != m.rate }) {
			y = gapRender(mix, n, true)
		}
		kit.Assert(slices.Equal(y[:opening], original[:opening]), "attack changed for key %d", k)
		results[method] = y
	}
	return results
}

func checkGap(args []string) {
	kit.Assert(len(args) == 2, "check-gap CASES.csv NEW.csv")
	rows := gapRows(args[0], caseHeader)
	roots := gapRoots{}
	groups := map[string][]gapErrors{}
	records := [][]string{strings.Fields("group lo target hi reference method seconds spectral_pct attack_pct envelope_db ref40_s pred40_s")}
	for _, row := range rows {
		lo, hi := roots.root(row[1:5]), roots.root(row[5:9])
		k := kit.Must(strconv.Atoi(row[9]))
		kit.Assert(row[10] != row[2] && row[10] != row[6], "reference used as endpoint")
		x := gapAudio(row[10])
		ref := gapMeasure(x)
		predictions := gapPredictions(lo, hi, k, len(x))
		for _, method := range []string{"original", "damped", "adaptive"} {
			y := predictions[method]
			pred := gapMeasure(y)
			e := ref.compare(pred)
			group := row[0] + " " + method
			groups[group] = append(groups[group], e)
			record := []string{row[0], row[1], row[9], row[5], row[10], method}
			for _, v := range []float64{float64(len(x)) / sr, e.spectral, e.attack, e.envelope, ref.duration, pred.duration} {
				kit.Assert(!math.IsNaN(v) && !math.IsInf(v, 0), "invalid score for %s", row[10])
				record = append(record, strconv.FormatFloat(v, 'g', -1, 64))
			}
			records = append(records, record)
		}
	}
	writeGapCSV(args[1], records)
	fmt.Println("Group and method, cases, median spectral %, attack %, envelope dB")
	for _, key := range slices.Sorted(maps.Keys(groups)) {
		es := groups[key]
		fmt.Printf("%s %d %.3f %.3f %.3f\n", key, len(es),
			kit.Median(kit.Map(es, func(e gapErrors) float64 { return e.spectral })),
			kit.Median(kit.Map(es, func(e gapErrors) float64 { return e.attack })),
			kit.Median(kit.Map(es, func(e gapErrors) float64 { return e.envelope })))
	}
}

func writeGapCSV(path string, records [][]string) {
	f := kit.Must(os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600))
	err := csv.NewWriter(f).WriteAll(records)
	closeErr := f.Close()
	kit.Check(err)
	kit.Check(closeErr)
}

// gapProfile includes both measured roots. No hidden target is required.
func gapProfile(args []string) {
	kit.Assert(len(args) == 9, "gap-profile LO_KEY LO_AUDIO LO_LAYER LO_JSON HI_KEY HI_AUDIO HI_LAYER HI_JSON NEW.csv")
	roots := gapRoots{}
	lo, hi := roots.root(args[:4]), roots.root(args[4:8])
	kit.Assert(lo.key < hi.key, "roots must be ordered")
	records := [][]string{strings.Fields("key method cents level1_db level2_db level3_db level4_db tail_db duration40_s")}
	for k := lo.key; k <= hi.key; k++ {
		var renders map[string][]float64
		switch k {
		case lo.key:
			renders = map[string][]float64{"root": gapRender(lo.modes, 5*sr, false)}
		case hi.key:
			renders = map[string][]float64{"root": gapRender(hi.modes, 5*sr, false)}
		default:
			renders = gapPredictions(lo, hi, k, 5*sr)
		}
		for _, method := range slices.Sorted(maps.Keys(renders)) {
			x := renders[method]
			f := gapMeasure(x)
			cents := 1200 * math.Log2(gapPitch(x, k)/kit.PitchHz(k))
			tail := db(kit.RMS(x[len(x)-sr/2:]) / kit.RMS(x[:opening]))
			record := []string{strconv.Itoa(k), method}
			for _, v := range []float64{cents, f.levels[9], f.levels[19], f.levels[29], f.levels[39], tail, f.duration} {
				record = append(record, strconv.FormatFloat(v, 'f', 4, 64))
			}
			records = append(records, record)
		}
	}
	writeGapCSV(args[8], records)
}

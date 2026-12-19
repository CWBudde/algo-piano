package struck

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"math"
	"os"
	"path/filepath"
	"strings"
	texttemplate "text/template"
	"time"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

//go:embed eti_dynamic.html
var etiDynamicPlayer string

func etiDynamicPage(novel bool) []byte {
	var page bytes.Buffer
	kit.Check(kit.Must(texttemplate.New("player").Parse(etiDynamicPlayer)).Execute(&page, novel))
	return page.Bytes()
}

//go:embed eti_dynamic_results.html
var etiDynamicResults string

type etiDynamicRow struct {
	Key, Rank               int
	Model                   string
	Spectrum, Residual, Mid float64
	Onset                   [4]float64
	Bands                   [4]float64
	Pitch, Level, Beat      *float64
	Frames, Params, Updates int
	Millis, Q, C            float64
}

// Aggregate only pairs of detected peaks. Variation of the late level
// difference removes constant gain bias to expose unmatched modulation.
func (r *etiDynamicRow) tracks(ref, fit []etiResonance) {
	var pitch, level, beat float64
	for _, p := range ref {
		best, gap := -1, 5.
		for j, q := range fit {
			if d := math.Abs(q.Hz - p.Hz); d < gap {
				best, gap = j, d
			}
		}
		if best < 0 {
			continue
		}
		q := fit[best]
		var a, b, f float64
		n := 0
		for j, h := range p.TrackHz {
			if j < 8 || h == nil || q.TrackHz[j] == nil {
				continue
			}
			diff := *p.LevelsDB[j] - *q.LevelsDB[j]
			a += diff
			b += diff * diff
			f += math.Abs(1200 * math.Log2(*h / *q.TrackHz[j]))
			n++
		}
		if n < 5 {
			continue
		}
		pitch += f
		level += b
		beat += max(0, b-a*a/float64(n))
		r.Frames += n
	}
	if r.Frames > 0 {
		n := float64(r.Frames)
		r.Pitch = etiEstimate(pitch / n)
		r.Level = etiEstimate(math.Sqrt(level / n))
		r.Beat = etiEstimate(math.Sqrt(beat / n))
	}
}

// Integrated errors over 2–4.5 s, normalized to the recording in each
// band. The four narrow bands were selected from the loud F1 baseline.
func etiDynamicBands(x []float64) [5]float64 {
	fft := etiPowerWindow(19200, 32768)
	var sums [5]float64
	for i := 2 * sr; i+19200 <= 9*sr/2; i += 4800 {
		power := fft(x[i:])
		for j, center := range []float64{900, 612, 1052, 1137, 1485} {
			width := 12.
			if j == 0 {
				width = 600
			}
			lo, hi := int(math.Ceil((center-width)*32768/sr)), int((center+width)*32768/sr)
			sums[j] += kit.Sum(power[lo : hi+1])
		}
	}
	return sums
}

func etiDynamicStrike(fits, web string, key, rank int, raw []float64) []etiDynamicRow {
	x := kit.Scaled(raw, 1/kit.RMS(raw[:opening]))
	id := fmt.Sprintf("%d-%d-", key, rank)
	modes := loadGapRoot(key, kit.PitchHz(key), 0, filepath.Join(fits, id+"1152.json")).modes
	kit.Assert(len(modes) == 1152, "expected capacity fit")
	start := time.Now()
	elapsed := func() float64 { return float64(time.Since(start)) / 1e6 }
	a := gapRender(modes, len(x), false)
	ta := elapsed()
	start = time.Now()
	b, pb, ob := etiDynamicAttack(x, a, modes)
	tb := elapsed()
	start = time.Now()
	c, pc, oc := etiDynamicTrack(x, a, modes)
	tc := elapsed()
	start = time.Now()
	d, pd, od := etiDynamicAttack(x, c, modes)
	td := elapsed()
	start = time.Now()
	e, q, cubic := etiDynamicPickup(x, d)
	te := elapsed()
	rows := []etiDynamicRow{
		{Model: "A", Millis: ta},
		{Model: "B", Params: pb, Updates: ob, Millis: ta + tb},
		{Model: "C", Params: pc, Updates: oc, Millis: ta + tc},
		{Model: "D", Params: pc + pd, Updates: oc + od, Millis: ta + tc + td},
		{Model: "E", Params: pc + pd + 2, Updates: oc + od, Millis: ta + tc + td + te, Q: q, C: cubic},
	}
	signals := [][]float64{a, b, c, d, e}
	peak := kit.Peak(x)
	for _, y := range signals {
		kit.Assert(kit.Finite(y) && len(y) == len(x), "invalid render")
		peak = max(peak, kit.Peak(y))
	}
	save := func(name string, y, image []float64) {
		path := filepath.Join(web, id+name)
		kit.Check(os.WriteFile(path+".wav", etiFloatWAV(y, .8/peak), 0600))
		kit.Check(os.WriteFile(path+".bin", etiSpectrogram(image), 0600))
	}
	save("0", x, x)
	measure := etiDynamicMeasure(x, key, rank)
	for i, y := range signals {
		save(rows[i].Model, y, measure(&rows[i], y, len(modes)))
	}
	return rows
}

func etiDynamicMeasure(x []float64, key, rank int) func(*etiDynamicRow, []float64, int) []float64 {
	ref, tracks, bands := gapMeasure(x), etiResonances(x, key), etiDynamicBands(x)
	return func(r *etiDynamicRow, y []float64, count int) []float64 {
		r.Key, r.Rank = key, rank
		r.Params += count * 4
		r.Updates += count * len(x)
		r.Spectrum = ref.compare(gapMeasure(y)).spectral
		residual := make([]float64, len(x))
		for j := range x {
			residual[j] = x[j] - y[j]
		}

		r.Residual = etiResidualDB(x, residual)
		for j, ms := range []int{5, 10, 20, 50} {
			end := sr * ms / 1000
			r.Onset[j] = etiResidualDB(x[:end], residual[:end])
		}
		errors := etiDynamicBands(residual)
		for j, v := range errors {
			db := kit.DB10(max(1e-24, v) / max(1e-24, bands[j]))
			if j == 0 {
				r.Mid = db
			} else {
				r.Bands[j-1] = db
			}
		}
		r.tracks(tracks, etiResonances(y, key))
		return residual
	}
}

func etiDynamic(args []string) {
	kit.Args(args, 3, 3, "eti-dynamic ZIP CAPACITY_FITS NEWDIR")
	z := kit.Must(zip.OpenReader(args[0]))
	defer func() { kit.Check(z.Close()) }()
	ix := etiCatalog(&z.Reader)
	root := workspace(args[2])
	kit.Check(os.Mkdir(root, 0700))
	web := filepath.Join(root, "listening")
	kit.Check(os.Mkdir(web, 0700))
	var rows []etiDynamicRow
	for _, k := range etiDiagnosisKeys {
		for _, rank := range etiCapacityRanks {
			raw := ix[k][rank-1].decode(root, sr)
			kit.Assert(len(raw) >= 6*sr, "short strike")
			rows = append(rows, etiDynamicStrike(args[1], web, k, rank, raw[:6*sr])...)
			fmt.Println("analyzed", k, rank)
		}
	}
	etiDynamicWrite(root, web, rows, false, etiDynamicPage(false))
}

func etiDynamicWrite(root, web string, rows []etiDynamicRow, reduction bool, player []byte) {
	csv := [][]string{strings.Fields("key rank model spectrum_pct residual_db first5_db first10_db first20_db first50_db mid_db b612_db b1052_db b1137_db b1485_db pitch_cents level_db modulation_db frames parameters osc_updates offline_ms quadratic cubic")}
	for _, r := range rows {
		fields := strings.Fields(fmt.Sprintf("%d %d %s %.6f %.6f", r.Key, r.Rank, r.Model, r.Spectrum, r.Residual))
		for _, v := range []float64{r.Onset[0], r.Onset[1], r.Onset[2], r.Onset[3], r.Mid, r.Bands[0], r.Bands[1], r.Bands[2], r.Bands[3]} {
			fields = append(fields, fmt.Sprintf("%.6f", v))
		}
		for _, p := range []*float64{r.Pitch, r.Level, r.Beat} {
			v := ""
			if p != nil {
				v = fmt.Sprintf("%.6f", *p)
			}
			fields = append(fields, v)
		}
		csv = append(csv, append(fields, strings.Fields(fmt.Sprintf("%d %d %d %.3f %.9g %.9g", r.Frames, r.Params, r.Updates, r.Millis, r.Q, r.C))...))
	}
	writeGapCSV(filepath.Join(root, "scores.csv"), csv)
	kit.Check(os.WriteFile(filepath.Join(root, "results.json"), kit.Must(json.Marshal(rows)), 0600))
	var b bytes.Buffer
	kit.Check(kit.Must(template.New("results").Parse(etiDynamicResults)).Execute(&b, struct {
		Rows      []etiDynamicRow
		Reduction bool
	}{rows, reduction}))
	kit.Check(os.WriteFile(filepath.Join(web, "results.html"), b.Bytes(), 0600))
	kit.Check(os.WriteFile(filepath.Join(web, "index.html"), player, 0600))
}

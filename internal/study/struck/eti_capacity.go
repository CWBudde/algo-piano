package struck

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"html/template"
	"math"
	"os"
	"path/filepath"
	"strings"
	texttemplate "text/template"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

//go:embed eti_capacity.html
var etiCapacityPlayer string

func etiCapacityPage(reduction bool) []byte {
	return etiListeningPage(reduction, nil)
}

func etiListeningPage(reduction bool, choices map[string]int) []byte {
	var page bytes.Buffer
	kit.Check(kit.Must(texttemplate.New("player").Parse(etiCapacityPlayer)).Execute(&page, struct {
		Reduction bool
		Adaptive  map[string]int
	}{reduction, choices}))
	return page.Bytes()
}

//go:embed eti_capacity_results.html
var etiCapacityResults string

// Floating point keeps the subtraction meaningful at high residual gain.
func etiFloatWAV(x []float64, gain float64) []byte {
	le := binary.LittleEndian
	b := make([]byte, 0, 56+4*len(x))
	b = append(b, "RIFF"...)
	b = le.AppendUint32(b, uint32(48+4*len(x)))
	b = append(b, "WAVEfmt "...)
	b = le.AppendUint32(b, 16)
	b = le.AppendUint16(b, 3)
	b = le.AppendUint16(b, 1)
	b = le.AppendUint32(b, sr)
	b = le.AppendUint32(b, 4*sr)
	b = le.AppendUint16(b, 4)
	b = le.AppendUint16(b, 32)
	b = append(b, "fact"...)
	b = le.AppendUint32(b, 4)
	b = le.AppendUint32(b, uint32(len(x)))
	b = append(b, "data"...)
	b = le.AppendUint32(b, uint32(len(x)*4))
	for _, v := range x {
		b = le.AppendUint32(b, math.Float32bits(float32(v*gain)))
	}
	return b
}

// Centered 341 ms windows, one-sided power in dB relative to the
// recording opening. Zero padding at both ends retains the onset.
func etiSpectrogram(x []float64) []byte {
	const size, hop, bins = 16384, 1024, 5121
	power := etiPowerWindow(size, size)
	buf := make([]float64, size)
	out := make([]byte, len(x)/hop*bins)
	for i := range len(x) / hop {
		start := i*hop - size/2
		clear(buf)
		copy(buf[max(0, -start):], x[max(0, start):min(len(x), start+size)])
		for j, v := range power(buf)[:bins] {
			out[i*bins+j] = byte(math.Round(120 + kit.DB10(max(1e-12, min(v, 1)))))
		}
	}
	return out
}

type etiCapacityRow struct {
	Key, Rank, Count                                           int
	Spectral, Attack, Envelope, ResidualDB, OnsetDB, SustainDB float64
	EarlyBandDB, LateBandDB                                    *float64
	Peaks                                                      []etiResonance
}

func etiResidualDB(x, y []float64) float64 {
	return kit.DB20(max(1e-12, kit.RMS(y)/kit.RMS(x)))
}

func etiCapacityStrike(root, web string, k, r int, x []float64) []etiCapacityRow {
	x = kit.Scaled(x, 1/kit.RMS(x[:opening]))
	id := fmt.Sprintf("%d-%d-", k, r)
	signals := [][]float64{x}
	peak := kit.Peak(x)
	for _, n := range etiCounts {
		path := filepath.Join(root, fmt.Sprintf("%s%d.json", id, n))
		modes := loadGapRoot(k, kit.PitchHz(k), 0, path).modes
		kit.Assert(len(modes) == n, "wrong pole count")
		y := gapRender(modes, len(x), false)
		peak = max(peak, kit.Peak(y))
		signals = append(signals, y)
	}
	ref := gapMeasure(x)
	spectrum := etiSpectral(k, x, nil)
	var rows []etiCapacityRow
	for i, y := range signals {
		row := etiCapacityRow{Key: k, Rank: r, Peaks: etiResonances(y, k)}
		image := x
		if i > 0 {
			row.Count = etiCounts[i-1]
			e := ref.compare(gapMeasure(y))
			row.Spectral, row.Attack, row.Envelope = e.spectral, e.attack, e.envelope
			bands := etiSpectral(k, y, &spectrum).Segments
			row.EarlyBandDB, row.LateBandDB = bands[2].BandMAE, bands[3].BandMAE
			image = make([]float64, len(x))
			for j := range x {
				image[j] = x[j] - y[j]
			}
			row.ResidualDB = etiResidualDB(x, image)
			row.OnsetDB = etiResidualDB(x[:sr/10], image[:sr/10])
			row.SustainDB = etiResidualDB(x[opening:], image[opening:])
		}
		path := filepath.Join(web, fmt.Sprintf("%s%d", id, row.Count))
		kit.Check(os.WriteFile(path+".wav", etiFloatWAV(y, .8/peak), 0600))
		kit.Check(os.WriteFile(path+".bin", etiSpectrogram(image), 0600))
		rows = append(rows, row)
	}
	return rows
}

func etiCapacity(args []string) {
	kit.Args(args, 3, 3, "eti-capacity ZIP FITDIR NEWDIR")
	z := kit.Must(zip.OpenReader(args[0]))
	defer func() { kit.Check(z.Close()) }()
	ix := etiCatalog(&z.Reader)
	root := workspace(args[2])
	kit.Check(os.Mkdir(root, 0700))
	web := filepath.Join(root, "listening")
	kit.Check(os.Mkdir(web, 0700))
	var data []etiCapacityRow
	for _, k := range etiDiagnosisKeys {
		for _, r := range etiCapacityRanks {
			x := ix[k][r-1].decode(root, sr)
			kit.Assert(len(x) >= 6*sr, "short strike")
			data = append(data, etiCapacityStrike(args[1], web, k, r, x[:6*sr])...)
			fmt.Println("analyzed", k, r)
		}
	}
	kit.Check(os.WriteFile(filepath.Join(root, "results.json"), kit.Must(json.Marshal(data)), 0600))
	rows := [][]string{strings.Fields("key rank modes spectral_pct attack_pct envelope_db residual_db onset_residual_db sustain_residual_db early_band_db late_band_db")}
	for _, a := range data {
		if a.Count == 0 {
			continue
		}
		row := strings.Fields(fmt.Sprintf("%d %d %d %.6f %.6f %.6f %.6f %.6f %.6f", a.Key, a.Rank, a.Count, a.Spectral, a.Attack, a.Envelope, a.ResidualDB, a.OnsetDB, a.SustainDB))
		for _, v := range []*float64{a.EarlyBandDB, a.LateBandDB} {
			s := ""
			if v != nil {
				s = fmt.Sprintf("%.6f", *v)
			}
			row = append(row, s)
		}
		rows = append(rows, row)
	}
	writeGapCSV(filepath.Join(root, "scores.csv"), rows)
	var b bytes.Buffer
	kit.Check(kit.Must(template.New("capacity").Parse(etiCapacityResults)).Execute(&b, data))
	kit.Check(os.WriteFile(filepath.Join(web, "results.html"), b.Bytes(), 0600))
	kit.Check(os.WriteFile(filepath.Join(web, "index.html"), etiCapacityPage(false), 0600))
}

package struck

import (
	"encoding/csv"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Positive dB/s denotes decay. Do not truncate a regression at the
// floor and inadvertently compare different parts of the note.
func dampingRate(y []float64, floor float64) float64 {
	for _, v := range y {
		if v < floor {
			return math.NaN()
		}
	}
	slope, _ := etiSlope(y, .1, floor)
	return -slope
}

// Remove the smooth trend before testing for periodic modulation.
// Constant, centered linear and centered quadratic terms are orthogonal
// on a complete uniformly sampled window.
func dampingResidual(y []float64) []float64 {
	n := float64(len(y))
	t, q := make([]float64, len(y)), make([]float64, len(y))
	for i := range t {
		t[i] = float64(i) - (n-1)/2
		q[i] = t[i]*t[i] - (n*n-1)/12
	}
	a, b, c := kit.Mean(y), kit.Dot(y, t)/kit.Energy(t), kit.Dot(y, q)/kit.Energy(q)
	out := make([]float64, len(y))
	for i, v := range y {
		out[i] = v - a - b*t[i] - c*q[i]
	}
	return out
}

// Search 0.9–3 Hz (at least three cycles). Project both basis functions
// off the same quadratic. A good match is evidence of envelope ripple,
// not a unique identification of two mechanical modes.
func dampingRipple(y []float64) (hz, r2 float64) {
	if kit.RMS(y) < 1e-8 {
		return 0, 0
	}
	for j := 18; j <= 60; j++ {
		f := float64(j) / 20
		s, c := make([]float64, len(y)), make([]float64, len(y))
		for i := range y {
			s[i], c[i] = math.Sincos(2 * math.Pi * f * .1 * float64(i))
		}
		s, c = dampingResidual(s), dampingResidual(c)
		a, b, d := kit.Energy(s), kit.Dot(s, c), kit.Energy(c)
		u, v := kit.Dot(y, s), kit.Dot(y, c)
		score := (d*u*u - 2*b*u*v + a*v*v) / ((a*d - b*b) * kit.Energy(y))
		if score > r2 {
			hz, r2 = f, score
		}
	}
	return
}

func rhodesDampingCheck(args []string) {
	kit.Args(args, 2, 2, "rhodes-damping-check TRACKS.csv NEW.csv")
	f := kit.Must(os.Open(args[0]))
	defer f.Close()
	rows := kit.Must(csv.NewReader(f).ReadAll())
	kit.Assert(len(rows) > 1 && len(rows[0]) == 5+dampingFrames && rows[0][5] == "db_400ms", "invalid tracks")
	out := [][]string{strings.Fields("key rank held kind hz early late matched_h1_early matched_h1_late rms_db ripple_hz ripple_r2 residual_corr min_early min_late min_full")}
	var fund []float64
	var key, rank string
	for _, row := range rows[1:] {
		y := make([]float64, dampingFrames)
		for i, x := range row[5:] {
			y[i] = kit.Must(strconv.ParseFloat(x, 64))
		}
		if row[3] == "H1" {
			fund = y
			key, rank = row[0], row[1]
		}
		kit.Assert(key == row[0] && rank == row[1], "missing fundamental")
		const floor = -45.
		low := func(x []float64) float64 {
			v := x[0]
			for _, a := range x {
				v = min(a, v)
			}
			return v
		}
		rms, hz, r2, corr := math.NaN(), math.NaN(), math.NaN(), math.NaN()
		if low(y) >= floor {
			u := dampingResidual(y)
			rms = kit.RMS(u)
			hz, r2 = dampingRipple(u)
			if low(fund) >= floor {
				v := dampingResidual(fund)
				if kit.RMS(v) > 1e-8 && rms > 1e-8 {
					corr = kit.Dot(u, v) / math.Sqrt(kit.Energy(u)*kit.Energy(v))
				}
			}
		}
		line := append([]string{}, row[:5]...)
		for _, v := range []float64{dampingRate(y[:9], floor), dampingRate(y[12:], floor), dampingRate(fund[:9], floor), dampingRate(fund[12:], floor), rms, hz, r2, corr, low(y[:9]), low(y[12:]), low(y)} {
			line = append(line, fmt.Sprintf("%.6f", v))
		}
		out = append(out, line)
	}
	writeGapCSV(args[1], out)
}

// Take medians within each key first. At least two of three ranks
// must survive on each side so one weak take cannot decide a contrast.
func dampingContrast(groups [2][]float64) float64 {
	lo, hi := kit.Present(groups[0]), kit.Present(groups[1])
	if len(lo) < 2 || len(hi) < 2 {
		return math.NaN()
	}
	return kit.Median(hi) - kit.Median(lo)
}

func rhodesDampingSummary(args []string) {
	kit.Args(args, 3, 3, "rhodes-damping-summary RATES.csv CONTROL.csv NEW.csv")
	load := func(path string) [][]string {
		f := kit.Must(os.Open(path))
		defer f.Close()
		return kit.Must(csv.NewReader(f).ReadAll())[1:]
	}
	control := load(args[1])
	type keyData struct {
		contrast  [7][2][]float64
		harmonics [4][]float64
		beats     []float64
	}
	var keys [73]keyData
	i := 0
	number := func(v string) float64 { return kit.Must(strconv.ParseFloat(v, 64)) }
	for _, r := range load(args[0]) {
		k, rank := kit.Must(strconv.Atoi(r[0])), kit.Must(strconv.Atoi(r[1]))
		d := &keys[k-28]
		switch r[3] {
		case "H1":
			c := control[i]
			i++
			kit.Assert(c[0] == r[0] && c[1] == r[1], "misaligned damping control")
			if number(r[9]) >= .2 && number(r[11]) >= .6 {
				d.beats = append(d.beats, number(r[10]))
			}
			if rank > 11 && rank < 31 {
				continue
			}
			side := 0
			if rank >= 31 {
				side = 1
			}
			for j, val := range []string{r[5], r[6], c[2], c[3], c[4], c[5], r[5]} {
				if j == 6 && (rank == 1 || rank == 42) {
					continue
				}
				d.contrast[j][side] = append(d.contrast[j][side], number(val))
			}
		case "H2", "H3":
			j := 0
			if r[3] == "H3" {
				j = 2
			}
			for w := range 2 {
				d.harmonics[j+w] = append(d.harmonics[j+w], number(r[5+w])-number(r[7+w]))
			}
		}
	}
	kit.Assert(i == len(control) && i == 73*len(etiTrain[2]), "incomplete panel")
	out := [][]string{strings.Fields("key held recording_early recording_late motion_early motion_late pickup_early pickup_late recording_early_no_extremes h2_minus_h1_early h2_minus_h1_late h3_minus_h1_early h3_minus_h1_late ripple_count repeat_count")}
	for j, d := range keys {
		row := []string{fmt.Sprint(j + 28), fmt.Sprint(rhodesPanelHold(j + 28))}
		for _, g := range d.contrast {
			row = append(row, fmt.Sprintf("%.6f", dampingContrast(g)))
		}
		for _, h := range d.harmonics {
			row = append(row, fmt.Sprintf("%.6f", kit.NaNMedian(h)))
		}
		repeat := 0
		for _, f := range d.beats {
			count := 0
			for _, g := range d.beats {
				if math.Abs(f-g) <= .100001 {
					count++
				}
			}
			repeat = max(repeat, count)
		}
		out = append(out, append(row, fmt.Sprint(len(d.beats)), fmt.Sprint(repeat)))
	}
	writeGapCSV(args[2], out)
}

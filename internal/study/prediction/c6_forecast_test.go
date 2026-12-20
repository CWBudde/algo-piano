package main

import (
	"encoding/csv"
	"fmt"
	"math"
	"math/cmplx"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Indices in the complex demodulation, not in the 4096-sample spectra.
// Skip windows crossing 200 ms when evaluating the forecast.
const (
	c6PrefixEnd = (poleCut-poleWindow/2-poleStart)/poleHop + 1
	c6TailStart = (poleCut + poleWindow/2 - poleStart) / poleHop
)

func c6Poles(k calibration, source string) poleSet {
	path := "spacing-study/source.csv"
	if source == "control" {
		path, source = "spacing-study/simulation.csv", "0"
	}
	data := kit.Must(os.ReadFile(path))
	rows := kit.Must(csv.NewReader(strings.NewReader(string(data))).ReadAll())
	var p poleSet
	found := 0
	for _, r := range rows[1:] {
		if r[0] != strconv.Itoa(k.Held) || r[1] != source || r[2] != "1" || r[3] != "40" || r[4] != "980" {
			continue
		}
		for j := range p {
			p[j] = fundamentalPole{kit.Must(strconv.ParseFloat(r[5+j], 64)) - k.Hz, kit.Must(strconv.ParseFloat(r[8+j], 64))}
		}
		found++
	}
	if found != 1 {
		panic("missing or duplicate archived C6 measurement")
	}
	return p
}

func c6State(p poleSet, x []complex128) residues {
	co, _ := p.project([][]complex128{x})
	if len(co) != 1 {
		panic("singular C6 basis")
	}
	return co[0]
}

func c6Value(p poleSet, co residues, frame int) complex128 {
	var z complex128
	for i, a := range co {
		z += a * p[i].at(float64(frame*poleHop)/frames)
	}
	return z
}

type c6Projection struct {
	prefix, whole residues
	// For each segment store squared norms of target, prediction error,
	// whole-fit error, difference of fits, tail floor and distance to tail fit.
	energy [3][6]float64
}

func projectC6(p poleSet, hz float64, x []float64) c6Projection {
	// Hard slice boundary before computing any response to the future.
	prefix := baseband(x[:poleCut:poleCut], hz)
	q := c6Projection{prefix: c6State(p, prefix)}
	all := baseband(x, hz)
	q.whole = c6State(p, all)
	tail := c6State(p, all[c6TailStart:])
	if len(prefix) != c6PrefixEnd {
		panic("prefix boundary")
	}
	for j, y := range all {
		a, b := c6Value(p, q.prefix, j), c6Value(p, q.whole, j)
		var part int
		var floor, delta complex128
		switch {
		case j < c6PrefixEnd:
			if y != prefix[j] {
				panic("future in prefix")
			}
		case j < c6TailStart:
			part = 1
		default:
			part = 2
			z := c6Value(p, tail, j-c6TailStart)
			floor, delta = y-z, a-z
		}
		for l, v := range [...]complex128{y, y - a, y - b, a - b, floor, delta} {
			q.energy[part][l] += real(v * cmplx.Conj(v))
		}
	}
	return q
}

func c6Errors(out *strings.Builder, held int, basis, channel string, q c6Projection) {
	scale := q.energy[0][0] + q.energy[1][0] + q.energy[2][0]
	for j, row := range q.energy {
		fmt.Fprintf(out, "%d,%s,%s,%s", held, basis, channel, []string{"prefix", "crossing", "tail"}[j])
		for _, v := range row {
			fmt.Fprintf(out, ",%g", v/scale)
		}
		out.WriteByte('\n')
	}
}

// Measure exactly the C6 band from the preceding spacing study. The
// recorded strike supplies one common scale for all three signals.
func c6Levels(out *strings.Builder, k calibration, basis, view string, p poleSet, channels [][]float64, fits []c6Projection) {
	var power [22][3]float64
	var gain float64
	for i, x := range channels {
		gain += kit.Power(x[:poleCut])
		for j, y := range [][]float64{x, p.waveform(k.Hz, fits[i].prefix), p.waveform(k.Hz, fits[i].whole)} {
			for l, spec := range globalfit.FrameSpectra(y) {
				power[l][j] += c6BandPower(k, spec)
			}
		}
	}
	for j, row := range power {
		if j*2048 < poleCut {
			continue
		}
		fmt.Fprintf(out, "%d,%s,%s,%d,%g,%g,%g\n", k.Held, basis, view, j, kit.DB10(row[0]/gain), kit.DB10(row[1]/row[0]), kit.DB10(row[2]/row[0]))
	}
}

func TestC6Forecast(t *testing.T) {
	dir, _, x, idx := unisonReference(t)
	mid, left, right := c6Recordings(t)
	var errs, levels strings.Builder
	for l, i := range idx {
		k := x[i].K
		for _, view := range []string{"mid", "stereo"} {
			signals := [][3][]float64{mid}
			names := []string{"mid"}
			if view == "stereo" {
				signals = [][3][]float64{left, right}
				names = []string{"left", "right"}
			}
			var train [][]complex128
			var held [][]float64
			for _, takes := range signals {
				for j, v := range grandGrid {
					if v != k.Held {
						train = append(train, baseband(takes[j], k.Hz))
					}
				}
				held = append(held, takes[l])
			}
			measured, _ := sharedPoles(train)
			if measured != c6Poles(k, view) {
				t.Fatal("training poles changed", k.Held, view, measured, c6Poles(k, view))
			}
			for _, basis := range []string{"recording", "control"} {
				p := measured
				if basis == "control" {
					p = c6Poles(k, "control")
				}
				fits := make([]c6Projection, len(held))
				for j, y := range held {
					q := projectC6(p, k.Hz, y)
					fits[j] = q
					c6Errors(&errs, k.Held, basis, names[j], q)
					// Independent check after converting back to a real waveform.
					pred, pre := p.forecast(k.Hz, y[:poleCut:poleCut])
					future, floor := p.audit(k.Hz, y, pred)
					a, b := q.energy[0], q.energy[2]
					if !(math.Abs(pre-math.Sqrt(a[1]/a[0])) < 1e-9 && math.Abs(future-math.Sqrt(b[1]/b[0])) < 1e-5 && math.Abs(floor-math.Sqrt(b[4]/b[0])) < 1e-9) {
						t.Fatal("inconsistent projection", k.Held, basis, names[j], pre, future, floor, b)
					}
					t.Log(k.Held, basis, names[j], pre, future, math.Sqrt(b[2]/b[0]), floor)
				}
				c6Levels(&levels, k, basis, view, p, held, fits)
			}
		}
	}
	feltWrite(dir, "energy", "Held,Basis,Channel,Segment,Target,Forecast,Whole,Difference,Floor,Excess", []string{errs.String()})
	feltWrite(dir, "levels", "Held,Basis,View,Frame,RecordedDB,ForecastDB,WholeDB", []string{levels.String()})
}

func TestC6Projection(t *testing.T) {
	const hz = 1051.
	p := poleSet{{-1, 1.1}, {.35, 4.9}, {1.75, 1.3}}
	// A known three-component signal must be identifiable even at the
	// observed frequency separation in the absence of other transients.
	x := p.waveform(hz, residues{1, -.8i, .4 + .5i})
	q := projectC6(p, hz, x)
	tail := q.energy[2]
	if !(tail[1]/tail[0] < 1e-8 && tail[2]/tail[0] < 1e-9 && tail[4]/tail[0] < 1e-9) {
		t.Fatal("noiseless forecast", q.energy)
	}
	if c6PrefixEnd != 29 || c6TailStart != 36 ||
		poleStart+(c6PrefixEnd-1)*poleHop+poleWindow/2 != poleCut ||
		poleStart+c6TailStart*poleHop-poleWindow/2 != poleCut {
		t.Fatal("overlapping forecast")
	}
	for i := poleCut; i < len(x); i++ {
		x[i] *= -1
	}
	changed := projectC6(p, hz, x)
	if changed.prefix != q.prefix || changed.whole == q.whole || changed.energy[0][1] != q.energy[0][1] {
		t.Fatal("future affected prefix or failed to affect hindsight fit")
	}
	tail = changed.energy[2]
	if !(tail[1]/tail[0] > 3.99 && tail[4]/tail[0] < 1e-9 && math.Abs(tail[1]-tail[4]-tail[5]) < 1e-8) {
		t.Fatal("projection floor", tail)
	}
}

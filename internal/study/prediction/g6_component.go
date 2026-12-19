package main

import (
	"fmt"
	"math"
	"math/cmplx"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const g6Target = 1575.5

func nearG6Target(hz float64) bool { return math.Abs(hz-g6Target) < .75 }

// Return the peak-amplitude phasor relative to the window start.
func hannTone(x []float64, hz float64) complex128 {
	w := kit.Hann(len(x))
	step := cmplx.Rect(1, -2*math.Pi*hz/frames)
	var z complex128
	for i := len(x) - 1; i >= 0; i-- {
		z = z*step + complex(x[i]*w[i], 0)
	}
	return z * complex(2/kit.Sum(w), 0)
}

type componentScan struct {
	tone                    complex128
	strongest, peakHz, peak float64
}

// A projection at the target can be large without a distinct local peak.
func scanG6(x []float64) componentScan {
	var s componentScan
	var a, b float64
	for i := -110; i <= 190; i++ {
		f := g6Target + float64(i)/20
		z := hannTone(x, f)
		if i == 0 {
			s.tone = z
		}
		c := cmplx.Abs(z)
		s.strongest = max(s.strongest, c)
		prev := g6Target + float64(i-1)/20
		if b > a && b > c && nearG6Target(prev) && b > s.peak {
			s.peakHz, s.peak = prev, b
		}
		a, b = b, c
	}
	return s
}

// Measure the largest nearby background projection before the hammer.
// This shorter window gives a broad reference, not a significance test.
func g6Background(x []float64) float64 {
	var peak float64
	for i := -3; i <= 3; i++ {
		peak = max(peak, cmplx.Abs(hannTone(x, g6Target+float64(i*frames)/float64(len(x)))))
	}
	return peak
}

type componentFit struct {
	poles         poleSet
	rms, excluded float64
}

func inspectG6(x []float64) componentFit {
	hz := kit.PitchHz(91)
	signals := [][]complex128{baseband(x, hz)}
	p, e := sharedPoles(signals)
	masked := e
	for _, pole := range p {
		if nearG6Target(hz + pole.offset) {
			alt, cost := fitPoleBand(signals, func(offset float64) bool { return nearG6Target(hz + offset) })
			masked = cost
			// The restricted solution is feasible for the unrestricted problem.
			if cost < e {
				p, e = alt, cost
			}
			break
		}
	}
	for j := range p {
		p[j].offset += hz
	}
	return componentFit{p, e, masked}
}

func g6Measurement(x, filtered []float64, start int, v int, name string, lo, hi int) (componentScan, string) {
	begin, end := start+lo*48, start+hi*48
	segment := x[begin:end]
	scan := scanG6(segment)
	bg := g6Background(x[start-150*48 : start-30*48])
	fit := inspectG6(segment)
	level := cmplx.Abs(scan.tone)
	peakHz, relative := "", ""
	if scan.peak > 0 {
		peakHz = fmt.Sprintf("%.2f", scan.peakHz)
		relative = fmt.Sprintf("%.3f", kit.DB20(scan.peak/scan.strongest))
	}
	row := fmt.Sprintf("%d,%s,%d,%d,%s,%s,%.3f,%.3f,%.3f,%.3f", v, name, lo, hi, peakHz, relative, kit.DB20(level), kit.DB20(level/scan.strongest), kit.DB20(bg), kit.DB20(level/bg))
	processed := hannTone(filtered[begin:end], g6Target)
	row += fmt.Sprintf(",%.3f", kit.DB20(cmplx.Abs(processed)/level))
	for _, pole := range fit.poles {
		row += fmt.Sprintf(",%.4f,%.4f", pole.offset, pole.loss)
	}
	row += fmt.Sprintf(",%.6f,%.6f,%.3f", fit.rms, fit.excluded, kit.DB20(fit.excluded/fit.rms))
	return scan, row
}

func g6Channels(raw []float64) [3][]float64 {
	n := len(raw) / 2
	channels := [3][]float64{make([]float64, n), make([]float64, n), make([]float64, n)}
	for i := range n {
		channels[0][i], channels[1][i] = raw[2*i], raw[2*i+1]
		channels[2][i] = (raw[2*i] + raw[2*i+1]) / math.Sqrt2
	}
	return channels
}

func runG6Component(dir string) {
	fmt.Println("velocity,channel,start_ms,end_ms,peak_hz,peak_relative_db,target_dbfs,target_relative_db,background_dbfs,margin_db,filtered_change_db,hz1,loss1,hz2,loss2,hz3,loss3,relative_rms,excluded_rms,exclusion_db,right_minus_left_deg,cancellation_db")
	for layer, v := range grandGrid {
		path := iowaPath(dir, "", 91, layer)
		// Retain the previous onset alignment. Decode the microphones
		// separately without the high-pass chain used for that alignment.
		processed, _, start := iowaStrike(path, 91, layer)
		raw := kit.Float32s(kit.FFmpeg(nil, "-i", path, "-t", "4", "-ar", "48000", "-ac", "2", "-f", "f32le", "-"))
		kit.Assert(start >= 150*48 && start+3*frames <= len(raw)/2 && len(raw) == len(processed), "short G6 take at %d", v)
		channels, filtered := g6Channels(raw), g6Channels(processed)
		var results [9]string
		kit.Parallel(3, 3, func(i int) {
			t := [3][2]int{{0, 1000}, {200, 2000}, {1000, 3000}}[i]
			var scans [3]componentScan
			for ch, name := range []string{"left", "right", "mono"} {
				scans[ch], results[3*i+ch] = g6Measurement(channels[ch], filtered[ch], start, v, name, t[0], t[1])
				if ch < 2 {
					results[3*i+ch] += ",,"
				}
			}
			l, r := scans[0].tone, scans[1].tone
			// Compare with the same magnitudes summed in phase.
			ratio := cmplx.Abs(l+r) / (cmplx.Abs(l) + cmplx.Abs(r))
			results[3*i+2] += fmt.Sprintf(",%.3f,%.3f", cmplx.Phase(r/l)*180/math.Pi, kit.DB20(ratio))
		})
		for _, row := range results {
			fmt.Println(row)
		}
	}
}

//go:build offline

// Package bridge compares forward radiation and a passive board.
package bridge

import (
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/cwbudde/algo-piano/analysis"
	"github.com/cwbudde/algo-piano/internal/fitcommon"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/piano"
	"github.com/cwbudde/algo-piano/preset"
)

const rate = 48000

type take struct {
	note, velocity int
	label          string
	ref            []float64
}

// Run executes the study step with its own flags.
func Run(args []string) {
	fs := flag.NewFlagSet("studies c4 bridge", flag.ExitOnError)
	samples := fs.String("samples", "", "Salamander excerpt directory (docs/multinote-validation.md)")
	out := fs.String("out", "out/bridge", "listening WAV directory")
	_ = fs.Parse(args) // ExitOnError
	if *samples == "" {
		fs.Usage()
		os.Exit(2)
	}
	kit.Check(os.MkdirAll(*out, 0755))
	p, err := preset.LoadJSON("assets/presets/default.json")
	kit.Check(err)
	// Disable the parallel sympathetic and interval networks in both arms
	// so only the experimental bridge can energize the unstruck strings.
	p.ResonanceEnabled = false
	p.CouplingEnabled = false
	var takes []take
	for i, n := range []int{36, 45, 48, 60, 72, 81} {
		for l, v := range []int{100, 108, 118} {
			name := fmt.Sprintf("%sv%d", []string{"C2", "A2", "C3", "C4", "C5", "A5"}[i], 13+l)
			x, sr, e := fitcommon.ReadWAVMono(filepath.Join(*samples, name+".wav"))
			kit.Check(e)
			if sr != rate || len(x) < rate*7/2 {
				panic("expected 3.5 s at 48 kHz")
			}
			takes = append(takes, take{n, v, name, x[:rate*7/2]})
		}
	}
	best, loss := 0., math.Inf(1)
	for _, k := range []float64{.004, .008, .016, .032} {
		sum := 0.
		for _, t := range takes {
			if t.velocity != 108 || t.note != 36 && t.note != 60 && t.note != 72 {
				continue
			}
			y, _, _ := render(p, t, k, axisLoss{})
			sum += score(t, y).Score
		}
		fmt.Fprintf(os.Stderr, "strength %.4f training %.6f\n", k, sum/3)
		if sum < loss {
			best, loss = k, sum
		}
	}
	var axes [2]axisLoss
	for _, t := range takes {
		if t.note == 60 && t.velocity == 108 {
			axes = fitAxes(p, t, best)
		}
	}
	fmt.Println("take,arm,k,score,rtf,beat_sd_db,h1_db_s,h2_db_s,h3_db_s,late_h1_db_s,near_band_db,far_band_db,near_string_db,far_string_db")
	for _, t := range takes {
		fmt.Printf("%s,recording,0,0,0,%s,,\n", t.label, features(t.ref, t.note))
		for i, k := range []float64{0, .016, best, best, best} {
			arm := []string{"forward", "fixed", "fitted", "one", "two"}[i]
			var loss axisLoss
			if i >= 3 {
				loss = axes[i-3]
			}
			y, b, rtf := render(p, t, k, loss)
			m := score(t, y)
			fmt.Printf("%s,%s,%g,%.6f,%.4f,%s,%.2f,%.2f\n", t.label, arm, k, m.Score, rtf, features(y, t.note), dbRatio(b.Energy[1], b.Energy[0]), dbRatio(b.Energy[2], b.Energy[0]))
			if t.velocity == 118 {
				wav := make([]float32, len(y))
				gain := .03 / rms(y[rate/10:rate/2])
				for j, s := range y {
					wav[j] = float32(gain * s)
				}
				kit.Check(fitcommon.WriteMonoFloat32WAV(filepath.Join(*out, t.label+"-"+arm+".wav"), wav, rate))
			}
		}
	}
}

func score(t take, y []float64) analysis.Metrics {
	return analysis.CompareWithOptions(t.ref, y, rate, analysis.Options{MIDINote: t.note})
}

func render(p *piano.Params, t take, k float64, loss axisLoss) ([]float64, *piano.BridgeProbe, float64) {
	start := time.Now()
	a := piano.NewPiano(rate, 16, p)
	notes := [3]int{t.note, t.note + 4, t.note + 20}
	a.NoteOn(t.note, t.velocity)
	for _, n := range notes[1:] {
		a.KeyDown(n)
	}
	b := a.ObserveBridge(notes, k)
	if loss.main > 0 {
		b.SetAxisLoss(loss.main, loss.other)
	}
	y := make([]float64, 0, len(t.ref))
	for len(y) < cap(y) {
		st := a.Process(min(128, cap(y)-len(y)))
		for j := 0; j < len(st); j += 2 {
			y = append(y, .5*(float64(st[j])+float64(st[j+1])))
		}
	}
	return y, b, time.Since(start).Seconds() * rate / float64(len(y))
}

func rms(x []float64) float64 {
	var e float64
	for _, s := range x {
		e += s * s
	}
	return math.Sqrt(e / float64(len(x)))
}

func dbRatio(a, b float64) float64 { return 10 * math.Log10(max(1e-20, a/b)) }

// Log amplitude of a Hann-windowed sinusoidal projection. Recurrences avoid
// evaluating trigonometric functions at every sample.
func track(x []float64, hz float64) []float64 {
	const size = rate / 5
	rot := func(a float64) complex128 { return complex(math.Cos(a), math.Sin(a)) }
	w, h := rot(2*math.Pi*hz/rate), rot(2*math.Pi/(size-1))
	var levels []float64
	for i := rate / 10; i+size <= len(x); i += rate / 20 {
		z, win, sum := complex(1., 0), complex(1., 0), complex(0., 0)
		for _, s := range x[i : i+size] {
			sum += complex(s*(1-real(win)), 0) * z
			z *= w
			win *= h
		}
		levels = append(levels, dbRatio(real(sum)*real(sum)+imag(sum)*imag(sum), size*size))
	}
	return levels
}

func trend(x []float64) (slope, sd float64) {
	var avg, xx, xy float64
	for j, y := range x {
		t := (float64(j) - float64(len(x)-1)/2) * .05
		avg += y
		xx += t * t
		xy += t * y
	}
	avg /= float64(len(x))
	slope = xy / xx
	for j, y := range x {
		t := (float64(j) - float64(len(x)-1)/2) * .05
		d := y - avg - slope*t
		sd += d * d
	}
	return slope, math.Sqrt(sd / float64(len(x)))
}

func power(x []float64) float64 {
	var sum float64
	for _, s := range x {
		sum += math.Pow(10, s/10)
	}
	return sum
}

func features(x []float64, n int) string {
	f := 440 * math.Exp2(float64(n-69)/12)
	y := track(x, f)
	a, beat := trend(y)
	b, _ := trend(track(x, 2*f))
	c, _ := trend(track(x, 3*f))
	tail, _ := trend(y[36:])
	near := dbRatio(power(track(x, f*math.Exp2(4./12))), power(y))
	far := dbRatio(power(track(x, f*math.Exp2(20./12))), power(y))
	return fmt.Sprintf("%.3f,%.3f,%.3f,%.3f,%.3f,%.2f,%.2f", beat, a, b, c, tail, near, far)
}

type axisLoss struct{ main, other float64 }

// Fit the slope and modulation of the isolated C4 fundamental. The early
// and late slopes are separate observations, independent of legacy-v1.
func fitAxes(p *piano.Params, t take, k float64) [2]axisLoss {
	describe := func(x []float64) [3]float64 {
		y := track(x, 440*math.Exp2(float64(t.note-69)/12))
		early, _ := trend(y[:24])
		late, _ := trend(y[36:])
		_, beat := trend(y)
		return [3]float64{early, late, beat}
	}
	target := describe(t.ref)
	var result [2]axisLoss
	for i, grid := range [][]float64{{0}, {.5, 2, 6, 12}} {
		best := math.Inf(1)
		for _, first := range []float64{1, 3, 6, 12, 18} {
			for _, second := range grid {
				loss := axisLoss{first, second}
				y, _, _ := render(p, t, k, loss)
				var err float64
				for j, value := range describe(y) {
					err += math.Pow(value-target[j], 2)
				}
				if err < best {
					best = err
					result[i] = loss
				}
			}
		}
		fmt.Fprintf(os.Stderr, "axes %d loss dB/s %+v training SSE %.6f\n", i+1, result[i], best)
	}
	return result
}

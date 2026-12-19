package struck

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"math/cmplx"
	"os"
	"path/filepath"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// The trace taps the primary axis before the nonlinear pickup. Nothing
// from the diagnostic path feeds back into the hammer or the resonator.
type etiTransitionTrace struct {
	impulses, motion, second []float64
	keepMotion               bool
}

// Magnitude of the normalized contact force transform. A small value
// indicates cancellation between different parts of the contact pulse.
func (t etiTransitionTrace) forceDB(hz float64) float64 {
	var total float64
	var value complex128
	for i, v := range t.impulses {
		total += v
		value += cmplx.Rect(v, -2*math.Pi*hz*float64(i)/(4*sr))
	}
	if total == 0 {
		return transitionDB(0)
	}
	return transitionDB(cmplx.Abs(value) / total)
}
func transitionDB(x float64) float64 { return 20 * math.Log10(max(1e-8, x)) }

type transitionAttack struct {
	Rank, Take                                    int
	Source                                        string
	Bell, Delayed, Upper, Fundamental, BellToFund float64
	Stiffness, DurationMS, ForceDB                float64
}

func transitionMeasure(x []float64, hz []float64, fft func([]float64) []float64) transitionAttack {
	rms := kit.RMS(x[:opening])
	level := func(p []float64, h float64) float64 {
		j := int(math.Round(h * 8192 / sr))
		return transitionDB(math.Sqrt(kit.Sum(p[j-2:j+3])) / rms)
	}
	p := fft(x)
	b, u, f := level(p, hz[0]), level(p, hz[1]), level(p, 40.4)
	return transitionAttack{Bell: b, Upper: u, Fundamental: f, BellToFund: b - f, Delayed: level(fft(x[sr/40:]), hz[0])}
}

type transitionFrame struct {
	Rank, StartMS                 int
	Source                        string
	Low, Mid, High, Air, MidToLow float64
	Partial                       [34]float64
}

// Fixed bands partition 20 Hz to 12 kHz. Frame levels are relative to
// this signal's own opening RMS, including for the displacement trace.
// Mid/low additionally cancels any gain common to an entire frame.
func transitionFrames(rank int, label string, x []float64, fft func([]float64) []float64) []transitionFrame {
	ref := kit.RMS(x[:opening])
	var rows []transitionFrame
	for ms := 200; ms <= 5600; ms += 100 {
		p := fft(x[ms*sr/1000:])
		level := func(lo, hi float64) float64 {
			i := int(math.Ceil(lo * 32768 / sr))
			j := int(math.Ceil(hi * 32768 / sr))
			return transitionDB(math.Sqrt(kit.Sum(p[i:j])) / ref)
		}
		row := transitionFrame{Rank: rank, StartMS: ms, Source: label, Low: level(20, 300), Mid: level(300, 1500), High: level(1500, 4000), Air: level(4000, 12000)}
		row.MidToLow = row.Mid - row.Low
		// Broad harmonic neighborhoods cover small pitch shifts of loud F1.
		for j := range row.Partial {
			center := 43.65 * float64(j+1)
			row.Partial[j] = level(center-18, center+18)
		}
		rows = append(rows, row)
	}
	return rows
}

func etiTransition(args []string) {
	kit.Args(args, 3, 3, "eti-transition ZIP JOINT NEWDIR")
	root := workspace(args[2])
	kit.Check(os.Mkdir(root, 0700))
	z := kit.Must(zip.OpenReader(args[0]))
	defer z.Close()
	ix := etiCatalog(&z.Reader)
	save := func(name string, v any) {
		kit.Check(os.WriteFile(filepath.Join(root, name), kit.Must(json.Marshal(v)), 0600))
	}
	kit.Parallel(2, 2, func(i int) {
		k := 28 + i
		var m jointPatch
		kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(args[1], fmt.Sprintf("%d.json", k)))), &m))
		if k == 28 {
			fft := etiPowerWindow(4096, 8192)
			modes := m.Base.Tine.Base.Orbit.Fork.Modes
			simulated := func(rank int, name string, c jointControl) transitionAttack {
				var trace etiTransitionTrace
				y, stats := m.traceRender(rank, c, opening, &trace)
				v := transitionMeasure(y, modes, fft)
				v.Rank, v.Source, v.Stiffness = rank, name, c.Stiffness
				v.DurationMS, v.ForceDB = stats.DurationMS, trace.forceDB(modes[0])
				return v
			}
			var rows, sweep []transitionAttack
			for rank := 1; rank <= 21; rank++ {
				t := ix[k][rank-1]
				v := transitionMeasure(t.decode(root, sr), modes, fft)
				v.Rank, v.Take, v.Source = rank, t.take, "recording"
				rows = append(rows, v)
				for _, model := range []string{"previous", "hammer21", "joint21"} {
					rows = append(rows, simulated(rank, model, m.at(rank, model)))
				}
			}
			// Hold speed and excitation fixed and vary only stiffness. No fit.
			for j := 0; j <= 240; j++ {
				c := jointControl{math.Exp2(-2 + float64(j)/40), 1, 1}
				sweep = append(sweep, simulated(8, "sweep", c))
			}
			save("e1.json", rows)
			save("contact.json", sweep)
			return
		}
		fft := etiPowerWindow(2*sr/5, 32768)
		var frames []transitionFrame
		for rank := 36; rank <= 42; rank++ {
			x := ix[k][rank-1].decode(root, sr)
			frames = append(frames, transitionFrames(rank, "recording", x, fft)...)
			for _, model := range []string{"previous", "joint21"} {
				trace := etiTransitionTrace{keepMotion: true}
				y, _ := m.traceRender(rank, m.at(rank, model), 6*sr, &trace)
				frames = append(frames, transitionFrames(rank, model, y, fft)...)
				frames = append(frames, transitionFrames(rank, model+"-motion", trace.motion, fft)...)
			}
		}
		save("f1.json", frames)
	})
	etiTransitionReport([]string{root})
}

//go:embed eti_transition.html
var transitionPage []byte

func etiTransitionReport(args []string) {
	kit.Args(args, 1, 1, "eti-transition-report DIR")
	root := workspace(args[0])
	data := map[string]json.RawMessage{}
	for _, name := range []string{"e1", "contact", "f1"} {
		data[name] = kit.Must(os.ReadFile(filepath.Join(root, name+".json")))
	}
	page := bytes.Replace(transitionPage, []byte("TRANSITION_DATA"), kit.Must(json.Marshal(data)), 1)
	out := kit.Must(os.OpenFile(filepath.Join(root, "report.html"), os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600))
	_, err := out.Write(page)
	closeErr := out.Close()
	kit.Check(err)
	kit.Check(closeErr)
}

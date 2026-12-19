//go:build offline

// Package radiation runs the isolated-note DWG decay study.
package radiation

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"time"

	cma "github.com/CWBudde/go-cma-es"
	"github.com/cwbudde/algo-piano/analysis"
	"github.com/cwbudde/algo-piano/internal/fitcommon"
	"github.com/cwbudde/algo-piano/internal/gate"
	"github.com/cwbudde/algo-piano/internal/render"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/piano"
	"github.com/cwbudde/algo-piano/preset"
)

const rate = 48000

type model struct {
	Curve                                       curve
	Board                                       piano.RadiationStudy
	Damping, Detune, Crossfeed, Bridge, Contact float32
	MidDB, MidDecay, HighDB, HighDecay          float64
}
type record struct {
	Note, Velocity    int
	Held              bool
	Reference, Parent string
	AnchorTraining    bool
	Preset            string
	Model             *model
	Captured          bool
	Seed              int64
	Evaluations       int
	Objective         float64
	Metrics           analysis.Metrics
	Seconds           float64
}

func resample(x []float64, from, to int) []float64 {
	a, e := fitcommon.ResampleIfNeeded(x, from, to)
	kit.Check(e)
	return a
}

// Two one-pole crossovers split the radiated sound into complementary
// components. Gains evolve exponentially during sustain and freeze at
// release, after which the string and diffuse damping determine decay.
func synth(p piano.Params, m *model, note, vel, held int, capture bool) []float64 {
	if m != nil {
		p.HighFreqDamping = m.Damping
		p.UnisonDetuneScale = m.Detune
		p.UnisonCrossfeed = m.Crossfeed
		p.BridgeCoupling = m.Bridge
		p.HammerContactTimeScale = m.Contact
	}
	a := piano.NewPiano(rate, 16, &p)
	var low, wide [2]float64
	mid, hi, dm, dh := 1., 1., 1., 1.
	if m != nil {
		if m.Board != (piano.RadiationStudy{}) {
			a.ConfigureRadiationStudy(note, m.Board)
		}
		mid = math.Pow(10, m.MidDB/20)
		hi = math.Pow(10, m.HighDB/20)
		dm = math.Exp(-m.MidDecay / rate)
		dh = math.Exp(-m.HighDecay / rate)
	}
	kl := 1 - math.Exp(-2*math.Pi*400/rate)
	kh := 1 - math.Exp(-2*math.Pi*2500/rate)
	var eq bank
	enabled := m != nil && m.Curve.Q > 0
	if enabled {
		eq = m.Curve.start(note)
	}
	a.NoteOn(note, vel)
	det := render.NewDecayDetector(-90, 6, true)
	y := make([]float64, 0, rate*6)
	var block [256]float32
	for len(y) < 30*rate {
		if held == 0 && len(y) == ((rate*7/2+127)/128)*128 {
			a.NoteOff(note)
			dm = 1
			dh = 1
		}
		n := 128
		if held > 0 {
			n = min(n, held-len(y))
		}
		st := a.Process(n)
		for i := range n {
			if enabled {
				eq.ramp(m.Curve, len(y))
			}
			var mono float64
			for ch := range 2 {
				x := float64(st[2*i+ch])
				if m != nil {
					low[ch] += kl * (x - low[ch])
					wide[ch] += kh * (x - wide[ch])
					x = low[ch] + mid*(wide[ch]-low[ch]) + hi*(x-wide[ch])
				}
				if enabled {
					x = eq.tick(ch, x)
				}
				block[2*i+ch] = float32(x)
				mono += float64(block[2*i+ch]) * .5
			}
			mid *= dm
			hi *= dh
			y = append(y, mono)
		}
		if held > 0 {
			if len(y) >= held {
				break
			}
		} else if len(y) < 2*rate {
			det.Track(block[:])
		} else if det.Update(block[:]) {
			break
		}
	}
	if capture {
		z := resample(resample(y, rate, 44100), 44100, rate)
		return z[:min(len(z), len(y))]
	}
	return y
}

func decode(x []float64) model {
	v := func(i int, lo, hi float64) float64 { return lo + x[i]*(hi-lo) }
	return model{
		Board: piano.RadiationStudy{
			Cents: v(0, -8, 18), ScatterDB: v(1, -15, 15), ScatterDecay: v(2, .03, .95),
			ScatterCorner: v(3, 200, 10000), UpperRelease: v(4, 2, 45), StringRelease: v(5, 2, 42), ModeDB: v(6, -15, 20),
		},
		Damping: float32(v(7, 0, .26)), Detune: float32(v(8, .1, 1.8)), Crossfeed: float32(v(9, 0, .006)), Bridge: float32(v(10, 0, .065)), Contact: float32(v(11, .65, 1.7)),
		MidDB: v(12, -10, 12), MidDecay: v(13, -.45, .65), HighDB: v(14, -12, 9), HighDecay: v(15, -.4, .6),
	}
}

// Run executes the study step with its own flags.
func Run(args []string) {
	fs := flag.NewFlagSet("studies c4 radiation", flag.ExitOnError)
	presetPath := fs.String("preset", "out/finetune/cma-sep-82.json", "DWG preset")
	refPath := fs.String("ref", "reference/c4.wav", "reference")
	note := fs.Int("note", 60, "note")
	vel := fs.Int("velocity", 118, "velocity")
	cap := fs.Bool("capture", false, "simulate 44.1 kHz recording on the 48 kHz renderer")
	held := fs.Bool("held", false, "stop at reference length for held notes")
	load := fs.String("load", "", "study record to replay")
	out := fs.String("out", "", "output prefix")
	seed := fs.Int64("seed", 1, "CMA seed")
	iterations := fs.Int("generations", 0, "CMA generations, zero for replay")
	sigma := fs.Float64("sigma", .1, "normalized CMA step")
	ablate := fs.String("ablate", "", "disable bands, eq, board or piano corrections on replay")
	q := fs.Float64("band-q", 0, "fit a second radiation stage with this Q on a loaded model")
	anchorDir := fs.String("anchors", "", "add held 48 kHz C2, C3 and C5 at layer 14 to the training loss")
	_ = fs.Parse(args) // ExitOnError
	anchors := loadAnchors(*anchorDir)
	supplied := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { supplied[f.Name] = true })
	var best record
	if *load != "" {
		f, e := os.ReadFile(*load)
		kit.Check(e)
		kit.Check(json.Unmarshal(f, &best))
		*presetPath = best.Preset
		if !supplied["note"] && best.Note != 0 {
			*note = best.Note
		}
		if !supplied["velocity"] && best.Velocity != 0 {
			*vel = best.Velocity
		}
		if !supplied["held"] {
			*held = best.Held
		}
		if !supplied["ref"] && best.Reference != "" {
			*refPath = best.Reference
		}
		if !supplied["capture"] {
			*cap = best.Captured
		}
	}
	if *note < 21 || *note > 108 || *vel < 1 || *vel > 127 || !(*sigma > 0 && *sigma <= 1) || *iterations < 0 {
		panic("invalid settings")
	}
	p, e := preset.LoadJSON(*presetPath)
	kit.Check(e)
	piano.ApplyDefaultRoomIR(p)
	if *ablate != "" {
		if best.Model == nil || *iterations > 0 {
			panic("ablation requires a loaded replay")
		}
		m := best.Model
		switch *ablate {
		case "bands":
			m.Curve = curve{}
		case "eq":
			m.MidDB, m.HighDB, m.MidDecay, m.HighDecay = 0, 0, 0, 0
		case "board":
			m.Board = piano.RadiationStudy{}
		case "piano":
			m.Damping = p.HighFreqDamping
			m.Detune = p.UnisonDetuneScale
			m.Crossfeed = p.UnisonCrossfeed
			m.Bridge = p.BridgeCoupling
			m.Contact = p.HammerContactTimeScale
		default:
			panic("unknown ablation")
		}
	}
	ref, sr, e := fitcommon.ReadWAVMono(*refPath)
	kit.Check(e)
	ref = resample(ref, sr, rate)
	length := 0
	if *held {
		length = len(ref)
	}
	spec, e := gate.LoadSpec("assets/thresholds/c4.json")
	kit.Check(e)
	evaluations := 0
	var audio []float64
	score := func(m *model) float64 {
		start := time.Now()
		y := synth(*p, m, *note, *vel, length, *cap)
		sec := time.Since(start).Seconds()
		metrics := analysis.CompareWithOptions(ref, y, rate, analysis.Options{MIDINote: *note})
		breaches, _, _, e := gate.Evaluate(spec, metrics)
		kit.Check(e)
		rise := metrics.AttackRiseDiffMS
		if !metrics.AttackAvailable {
			rise = 150
		}
		loss := metrics.Score + .002*rise
		for _, b := range breaches {
			loss += max(0, b.Got/b.Max-1)
		}
		if len(anchors) > 0 {
			var sum float64
			for _, a := range anchors {
				sum += a.loss(*p, m)
			}
			loss = .5 * (loss + sum/float64(len(anchors)))
		}
		if math.IsNaN(loss) || math.IsInf(loss, 0) {
			panic("invalid objective")
		}
		evaluations++
		if evaluations == 1 || loss < best.Objective {
			best = record{Preset: *presetPath, Model: m, Captured: *cap, Seed: *seed, Objective: loss, Metrics: metrics.Sanitized(), Seconds: sec}
			audio = y
		}
		return loss
	}
	if *iterations == 0 {
		if *q != 0 {
			panic("band fitting needs positive generations")
		}
		score(best.Model)
	} else {
		initial := []float64{.47, .5, .32, .4, .32, .5, .5, .45, .4, .15, .54, .2, .5, .4, .5, .4}
		trial := decode
		if *q != 0 {
			if !(*q >= .25 && *q <= 30) || best.Model == nil {
				panic("band fitting needs Q 0.25 to 30 and an input model")
			}
			base := *best.Model
			initial = make([]float64, 3*bands)
			for i := range initial {
				initial[i] = .5
			}
			trial = func(x []float64) model {
				m := base
				m.Curve.Q = *q
				for i, v := range x {
					m.Curve.DB[i/bands][i%bands] = 24 * (v - .5)
				}
				return m
			}
		} else if best.Model != nil {
			if best.Model.Curve.Q != 0 {
				panic("cannot refit base parameters of band model")
			}
			initial = best.Model.encode()
		}
		c := cma.NewSeparableConfig(len(initial))
		c.Seed = seed
		c.LowerBound, c.UpperBound = 0, 1
		c.InitialSigma = *sigma
		c.InitialMean = initial
		c.BoundaryMethod = cma.BoundaryReflect
		c.MaxIterations = *iterations
		c.ObjectiveFunc = func(x []float64) float64 { m := trial(x); return score(&m) }
		c.ObjectiveFunc(c.InitialMean)
		_, e = cma.Optimize(c)
		kit.Check(e)
	}
	best.Evaluations = evaluations
	best.Note, best.Velocity, best.Held = *note, *vel, *held
	best.Reference, best.Parent, best.AnchorTraining = *refPath, *load, len(anchors) > 0
	if *out != "" {
		b, e := json.MarshalIndent(best, "", "  ")
		kit.Check(e)
		kit.Check(os.WriteFile(*out+".json", b, 0o644))
		var peak float64
		for _, s := range audio {
			peak = max(peak, math.Abs(s))
		}
		if !(peak > 0 && peak < math.Inf(1)) {
			panic("invalid audio")
		}
		wav := make([]float32, len(audio))
		for i, s := range audio {
			wav[i] = float32(.9 * s / peak)
		}
		kit.Check(fitcommon.WriteMonoFloat32WAV(*out+".wav", wav, rate))
	}
	fmt.Printf("%s,%t,%d,%d,%d,%g,%g,%g,%g,%g,%g,%g,%d\n", *presetPath, *cap, *note, *vel, evaluations, best.Metrics.Score, best.Metrics.SpectralRMSEDB, best.Metrics.TimeRMSE, best.Metrics.EnvelopeRMSEDB, best.Metrics.DecayDiffDBPerS, best.Metrics.AttackRiseDiffMS, best.Seconds, len(audio))
}

func (m model) values() []float64 {
	b := m.Board
	return []float64{b.Cents, b.ScatterDB, b.ScatterDecay, b.ScatterCorner, b.UpperRelease, b.StringRelease, b.ModeDB, float64(m.Damping), float64(m.Detune), float64(m.Crossfeed), float64(m.Bridge), float64(m.Contact), m.MidDB, m.MidDecay, m.HighDB, m.HighDecay}
}

func (m model) encode() []float64 {
	x := m.values()
	lo := decode(make([]float64, len(x))).values()
	ones := make([]float64, len(x))
	for i := range ones {
		ones[i] = 1
	}
	hi := decode(ones).values()
	for i, v := range x {
		x[i] = max(0., min(1., (v-lo[i])/(hi[i]-lo[i])))
	}
	return x
}

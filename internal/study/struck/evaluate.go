package struck

import (
	"bytes"
	"encoding/binary"
	"flag"
	"fmt"
	"math"
	"math/cmplx"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// velocities are the midpoints of the no-crossfade SFZ velocity regions,
// softest first.
var velocities = [5]float64{24, 60, 84, 103.5, 119.5}

// pole is a damped partial with one complex amplitude per layer.
type pole struct {
	source   *kit.Object
	hz, rate float64
	X, Y     []float64
}

func polesOf(list []any) []pole {
	return kit.Map(list, func(v any) pole {
		p := v.(*kit.Object)
		return pole{p, p.Float("Hz"), p.Float("Rate"), p.Floats("X"), p.Floats("Y")}
	})
}

func readPoles(root, name string, key, count int) []pole {
	return polesOf(kit.ReadObject(filepath.Join(root, name, fmt.Sprintf("%d-%d.json", key, count))).List("Poles"))
}

// strikeAt predicts the amplitudes of a Rhodes note-on from layers 1, 3 and 5.
// It interpolates magnitudes and shortest-arc phases.
func strikeAt(poles []pole, velocity, bark, boost float64) []complex128 {
	knots := [3]float64{velocities[0], velocities[2], velocities[4]}
	j := int(kit.Number(velocity > knots[1]))
	a := kit.Clip((velocity-knots[j])/(knots[j+1]-knots[j]), 0, 1)
	drive := math.Pow(kit.Clip((velocity-knots[1])/(knots[2]-knots[1]), 0, 1), 2)
	return kit.Map(poles, func(p pole) complex128 {
		lo, hi := complex(p.X[j], p.Y[j]), complex(p.X[j+1], p.Y[j+1])
		soft, loud := cmplx.Abs(lo), cmplx.Abs(hi)
		amp := (1-a)*soft + a*loud
		if bark != 0 || boost != 0 {
			// Keep low modes stable. Upper partials that bloom on harder hits
			// can grow in dB instead of leaking the loud strike into soft notes.
			weight := kit.Clip((p.hz-500)/500, 0, 1)
			if loud > soft {
				amp += bark * weight * (math.Pow(soft, 1-a)*math.Pow(loud, a) - amp)
			}
			amp *= math.Pow(10, boost*drive*weight/20)
		}
		return cmplx.Rect(amp, cmplx.Phase(lo)+a*cmplx.Phase(hi*cmplx.Conj(lo)))
	})
}

// renderPoles plays ten seconds per layer with the given amplitudes.
func renderPoles(root string, poles []pole, layers [][]complex128) [][]float64 {
	list := kit.Map(kit.Range(0, len(poles)), func(i int) *kit.Object {
		return poles[i].source.With("X", kit.Map(layers, func(z []complex128) float64 { return real(z[i]) }),
			"Y", kit.Map(layers, func(z []complex128) float64 { return imag(z[i]) }))
	})
	raw := kit.Output(kit.Encode(kit.NewObject("Poles", list), true), filepath.Join(root, "render"))
	x := make([]float64, len(raw)/8)
	kit.Check(binary.Read(bytes.NewReader(raw), binary.LittleEndian, x))
	kit.Assert(len(x) == len(layers)*10*sr, "unexpected length of the render")
	return kit.Map(kit.Range(0, len(layers)), func(i int) []float64 { return x[i*10*sr:][:10*sr] })
}

func renderFit(root, name string, key, count int) [][]float64 {
	poles := readPoles(root, name, key, count)
	var layers [][]complex128
	if name == "train" {
		for _, v := range []float64{velocities[1], velocities[3]} {
			layers = append(layers, strikeAt(poles, v, 0, 0), strikeAt(poles, v, 1, 0))
		}
	} else {
		for i := range poles[0].X {
			layers = append(layers, kit.Map(poles, func(p pole) complex128 { return complex(p.X[i], p.Y[i]) }))
		}
	}
	return renderPoles(root, poles, layers)
}

func db(v float64) float64 { return kit.DB20(max(v, 1e-10)) }

func spectrum(x []float64, n int) (s []float64) {
	for i := 0; i+n <= len(x); i += n / 2 {
		s = append(s, kit.Map(kit.Spectrum(x[i:i+n], kit.Hann(n)), math.Sqrt)...)
	}
	return s
}

// deviations compares timbre and relative decay independently of the level of
// the samples. Missing tails are empty.
func deviations(x, y []float64) []any {
	x, y = kit.Scaled(x, 1/kit.RMS(x[:opening])), kit.Scaled(y, 1/kit.RMS(y[:opening]))
	stop := min(len(x), 6*sr)
	a, b := spectrum(x[:stop], 2048), spectrum(y[:stop], 2048)
	tail := func(start, end int) any {
		start, end = min(start, len(x)), min(end, len(x))
		if end-start < sr/2 || db(kit.RMS(x[start:end])) < -60 {
			return ""
		}
		return math.Abs(db(kit.RMS(y[start:end]) / kit.RMS(x[start:end])))
	}
	upper := func(z []float64) float64 {
		p := kit.Spectrum(z[:4800], kit.Hann(4800))
		return kit.DB10(max(1e-12, kit.Sum(p[100:])/kit.Sum(p)))
	}
	return []any{100 * kit.RMS(kit.Sub(a, b)) / kit.RMS(a), math.Abs(db(kit.RMS(y[:2400]) / kit.RMS(x[:2400]))),
		tail(sr*7/2, 6*sr), tail(6*sr, 10*sr), math.Abs(upper(x) - upper(y))}
}

// clip fades the last 50 ms and encodes a mono WAV.
func clip(x []float64) []byte {
	x = slices.Clone(x)
	for i, g := range kit.Linspace(1, 0, 2400) {
		x[len(x)-2400+i] *= g
	}
	return kit.EncodeWAV(kit.PCM16(kit.Scaled(x, 32767)), sr, 1)
}

func buildRenderer(root string) {
	program(nil, "go", "build", "-o", filepath.Join(root, "render"), "./scripts/struck-study")
}

// evaluate measures fitted strikes. It predicts Rhodes layers 2 and 4 from 1, 3
// and 5.
func evaluate(args []string) {
	kit.Args(args, 1, -1, "struck evaluate DIR [NAME...]")
	root := workspace(args[0])
	buildRenderer(root)
	names := args[1:]
	if len(names) == 0 {
		names = []string{"rhodes", "train", "hard", "soft", "bells", "glock"}
	}
	for _, name := range names {
		evaluateGroup(root, name)
	}
}

type version struct {
	name    string
	samples []float64
}

func evaluateGroup(root, name string) {
	folder, out := filepath.Join(root, name), kit.MakeDir(root, "listen")
	recordings := filepath.Join(folder, "src")
	if name == "train" {
		recordings = filepath.Join(root, "rhodes", "src")
	}
	var keys []int
	for _, p := range kit.Must(filepath.Glob(filepath.Join(folder, "*-16.json"))) {
		keys = append(keys, kit.Must(strconv.Atoi(strings.TrimSuffix(filepath.Base(p), "-16.json"))))
	}
	slices.Sort(keys)
	var rows []*kit.Object
	for _, key := range keys {
		fits := map[int][][]float64{}
		for _, c := range counts {
			fits[c] = renderFit(root, name, key, c)
		}
		files := kit.Must(filepath.Glob(filepath.Join(recordings, fmt.Sprintf("I%d-*.wav", key))))
		slices.Sort(files)
		for i, path := range files {
			if name == "train" && i%2 == 0 {
				continue
			}
			x := kit.ReadPCM(path)
			x = x[:min(len(x), 10*sr)]
			if length := strings.TrimSuffix(path, ".wav") + ".length"; kit.Exists(length) {
				x = x[:min(len(x), int(kit.Number(string(kit.Must(os.ReadFile(length))))))]
			}
			clips := []version{{"ref", x}}
			variants := []struct {
				group string
				layer int
			}{{name, i}}
			if name == "train" {
				variants[0].group, variants[0].layer = "plain", i-1
				variants = append(variants, variants[0])
				variants[1].group, variants[1].layer = "bark", i
			}
			for _, c := range counts {
				for _, v := range variants {
					y := fits[c][v.layer][:len(x)]
					e := deviations(x, y)
					rows = append(rows, kit.NewObject("group", v.group, "key", key, "layer", i+1, "modes", c,
						"spectral_pct", e[0], "attack_db", e[1], "tail_db", e[2], "late_db", e[3], "upper_db", e[4]))
					clips = append(clips, version{v.group + strconv.Itoa(c), y})
				}
			}
			// One common first-200-ms RMS target, with shared peak headroom.
			gain := .12
			for j, v := range clips {
				clips[j].samples = kit.Scaled(v.samples, 1/kit.RMS(v.samples[:opening]))
				gain = min(gain, .95/kit.Peak(clips[j].samples))
			}
			for _, v := range clips {
				kit.WriteFile(filepath.Join(out, fmt.Sprintf("%s-%d-%d-%s.wav", name, key, i+1, v.name)), clip(kit.Scaled(v.samples, gain)))
			}
		}
	}
	kit.WriteCSV(filepath.Join(root, name+".csv"), rows)
}

// playRhodes writes one strike of the three-layer bank to the standard output.
func playRhodes(args []string) {
	const usage = "struck rhodes [-modes N] [-bark 0..1] [-bark-db DB] DIR 45|55|65 VELOCITY > strike.wav"
	f := flag.NewFlagSet("struck rhodes", flag.ContinueOnError)
	modes := f.Int("modes", 64, "number of modes: 16, 32, 64 or 144")
	bark := f.Float64("bark", 0, "upper-partial response curve, 0 to 1")
	boost := f.Float64("bark-db", 0, "extra upper-partial gain at hard strikes")
	kit.Check(f.Parse(args))
	kit.Args(f.Args(), 3, 3, usage)
	root, key, velocity := workspace(f.Arg(0)), kit.Must(strconv.Atoi(f.Arg(1))), kit.Must(strconv.Atoi(f.Arg(2)))
	kit.Assert(slices.Contains([]int{45, 55, 65}, key) && slices.Contains(counts, *modes) && velocity >= 1 && velocity <= 127 &&
		*bark >= 0 && *bark <= 1 && math.Abs(*boost) <= 24, "Use velocity 1–127, bark 0–1 and bark-db between -24 and 24")
	poles := readPoles(root, "train", key, *modes)
	x := renderPoles(root, poles, [][]complex128{strikeAt(poles, float64(velocity), *bark, *boost)})[0]
	// The reader may stop early.
	_, _ = os.Stdout.Write(clip(kit.Scaled(x, min(.12/kit.RMS(x[:opening]), .95/kit.Peak(x)))))
}

// seedWaveguide stages three recordings, transposed to a key, and the initial
// loops of its waveguide.
func seedWaveguide(folder, recordings string, key int, zone *kit.Object) {
	root := zone.Int("root")
	ratio := kit.Exp2(float64(key-root) / 12)
	suffixes, ok := map[int]string{71: "541", 76: "541", 81: "542"}[root]
	if !ok {
		suffixes = "531"
	}
	for layer, suffix := range strings.Split(suffixes, "") {
		files := kit.Must(filepath.Glob(filepath.Join(recordings, fmt.Sprintf("A_%03d_*_%s.flac", root, suffix))))
		kit.Assert(len(files) == 1, "expected one recording of root %d, layer %s", root, suffix)
		x := kit.Float32s(kit.FFmpeg(nil, "-i", files[0], "-af",
			fmt.Sprintf("aresample=48000,asetrate=%d,aresample=48000", kit.Round(sr*ratio)), "-t", "5.1", "-f", "f32le", "-"))
		// The published bank was fitted to samples scaled in single precision.
		gain := 32000 / float32(kit.Peak(x))
		x, _ = trim(x)
		x = kit.Map(x[:min(len(x), 5*sr)], func(v float64) float64 { return float64(float32(v) * gain) })
		kit.WriteFile(filepath.Join(folder, fmt.Sprintf("I%d-%d.wav", key, layer)), kit.EncodeWAV(kit.PCM16(x), sr, 1))
	}

	// Use the strongest sustained fundamental. The other loops capture faster
	// decay and attack at the same pitch, without piano stretch.
	var best pole
	strongest := -1.
	for _, p := range polesOf(zone.List("poles")) {
		strength := (kit.Energy(p.X) + kit.Energy(p.Y)) / (1 + p.rate)
		if math.Abs(p.hz/kit.PitchHz(root)-1) < .02 && p.rate < 5 && strength > strongest {
			best, strongest = p, strength
		}
	}
	kit.Assert(strongest >= 0, "no sustained fundamental of root %d", root)
	hz := best.hz * ratio
	loss := max(.04, best.rate*ratio-.00047*hz)
	kit.WriteJSON(filepath.Join(folder, strconv.Itoa(key)+".json"), kit.NewObject(
		"Hz", kit.Map(kit.Range(1, 13), func(i int) float64 { return hz * float64(i) }),
		"Loops", [][]float64{{hz, loss, .00001, 0}, {hz, loss + 1.5, .003, 0}, {hz, loss + 24, .012, 0}},
		"Force", kit.Map([]float64{.26, .55, 1}, func(gain float64) []float64 { return append([]float64{gain}, make([]float64, 71)...) }),
		"Attack", []float64{.016, .016, .016}))
}

// Steps are the commands of the study.
var Steps = map[string]func(args []string){
	"dwg":                    fitWaveguide,
	"evaluate":               evaluate,
	"fit":                    fitRhodes,
	"gap":                    gapStudy,
	"check-gap":              checkGap,
	"gap-profile":            gapProfile,
	"gap-cases":              gapCases,
	"eti-bass":               etiBass,
	"eti-capacity-fit":       etiCapacityFit,
	"eti-capacity":           etiCapacity,
	"eti-dynamic":            etiDynamic,
	"eti-voice":              etiVoiceStudy,
	"eti-response":           etiResponse,
	"eti-mechanics-report":   etiMechanicsReport,
	"eti-mechanics":          etiMechanics,
	"eti-fork":               etiFork,
	"eti-orbit-listen":       etiOrbitListen,
	"eti-orbit":              etiOrbit,
	"eti-resonator-listen":   etiResonatorListen,
	"eti-tine-listen":        etiTineListen,
	"eti-impact-listen":      etiImpactListen,
	"eti-impact":             etiImpact,
	"eti-joint-listen":       etiJointListen,
	"rhodes-forecast":        rhodesForecast,
	"rhodes-surface":         rhodesSurface,
	"rhodes-pilot-check":     rhodesPilotCheck,
	"rhodes-register-fit":    rhodesRegisterFit,
	"rhodes-bass-audit":      rhodesBassAudit,
	"rhodes-spring-tune":     rhodesSpringTune,
	"rhodes-decay-data":      rhodesDecayData,
	"rhodes-tuned-fit":       rhodesTunedFit,
	"rhodes-staged":          rhodesStaged,
	"rhodes-stage-loss":      rhodesStageLoss,
	"rhodes-modal-loss":      rhodesModalLoss,
	"rhodes-substitute":      rhodesSubstitute,
	"rhodes-phase-audit":     rhodesPhaseAudit,
	"rhodes-phase-listen":    rhodesPhaseListen,
	"rhodes-sub-listen":      rhodesSubListen,
	"rhodes-loss-listen":     rhodesLossListen,
	"rhodes-damping":         rhodesDamping,
	"rhodes-damping-check":   rhodesDampingCheck,
	"rhodes-damping-control": rhodesDampingControl,
	"rhodes-damping-summary": rhodesDampingSummary,
	"rhodes-pilot":           rhodesPilot,
	"rhodes-pilot-data":      rhodesPilotData,
	"rhodes-panel":           rhodesPanel,
	"rhodes-mount":           rhodesMount,
	"rhodes-geometry":        rhodesGeometry,
	"rhodes-support":         rhodesSupportStudy,
	"rhodes-motion":          rhodesMotion,
	"rhodes-pole":            rhodesPole,
	"rhodes-mechanisms":      rhodesMechanisms,
	"eti-transition":         etiTransition,
	"eti-transition-report":  etiTransitionReport,
	"eti-joint":              etiJoint,
	"eti-tine":               etiTine,
	"eti-resonator":          etiResonator,
	"eti-fork-listen":        etiForkListen,
	"eti-response-listen":    etiResponseListen,
	"eti-novel":              etiNovel,
	"eti-adaptive":           etiAdaptive,
	"eti-reduction":          etiReduction,
	"eti-morph":              etiMorph,
	"eti-morph-listen":       etiMorphListen,
	"eti-direct":             etiDirect,
	"eti-diagnose":           etiDiagnose,
	"eti-diagnosis-report":   etiDiagnosisReport,
	"eti-listen":             etiListen,
	"eti-fit":                etiFit,
	"eti-full-fit":           etiFullFit,
	"eti-full-report":        etiFullReport,
	"eti-full-score":         etiFullScore,
	"eti-report":             etiReport,
	"eti-score":              etiScore,
	"eti-measure":            etiMeasure,
	"metals":                 fitMetals,
	"report":                 report,
	"rhodes":                 playRhodes,
	"verify":                 verify,
}

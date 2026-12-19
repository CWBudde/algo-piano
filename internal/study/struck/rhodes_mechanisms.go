package struck

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"math"
	"math/cmplx"
	"os"
	"path/filepath"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// If a single sinusoid drives a static flux map, each harmonic's phase
// relative to h times the fundamental is fixed modulo sign. Differentiating
// flux and fixed filter phases add constants which cancel between frames.
type rhodesDrift struct {
	Source                   string
	Key, ID, StartMS, H      int
	Hz, RelativeDB, DriftDeg float64
}
type rhodesLine struct {
	phase, level float64
	ok           bool
}

func rhodesPhaseAnalyzer() func([]float64, int, string, int) []rhodesDrift {
	const n = 2 * sr / 5
	const size = 32768
	const step = float64(sr) / size
	fft := etiPowerWindow(n, size)
	w := kit.Hann(n)
	return func(x []float64, k int, name string, id int) []rhodesDrift {
		var rows []rhodesDrift
		nominal := kit.PitchHz(k)
		var prev [13]rhodesLine
		for start := sr; start+n <= min(len(x), 5*sr); start += n {
			frame := x[start : start+n]
			p := fft(frame)
			hz, cur := rhodesPhaseFrame(frame, p, w, nominal, step)
			for h, line := range cur {
				if line.ok && prev[h].ok {
					d := math.Abs(math.Remainder(line.phase-prev[h].phase, math.Pi)) * 180 / math.Pi
					rows = append(rows, rhodesDrift{name, k, id, start * 1000 / sr, h, hz, line.level, d})
				}
			}
			prev = cur
		}
		return rows
	}
}

func rhodesPhaseFrame(frame, p, w []float64, nominal, step float64) (float64, [13]rhodesLine) {
	bin := int(math.Round(nominal / step))
	for i := int(math.Ceil(.95 * nominal / step)); float64(i)*step <= 1.05*nominal; i++ {
		if p[i] > p[bin] {
			bin = i
		}
	}
	var cur [13]rhodesLine
	if p[bin] <= 0 {
		return 0, cur
	}
	a, b, c := math.Log(p[bin-1]), math.Log(p[bin]), math.Log(p[bin+1])
	hz := (float64(bin) + .5*(a-c)/(a-2*b+c)) * step
	if !(math.Abs(hz/nominal-1) < .05) {
		return 0, cur
	}
	total := kit.Sum(p)
	var base float64
	for h := 1; h < len(cur) && float64(h)*hz < 12000; h++ {
		freq := float64(h) * hz
		j := int(math.Round(freq / step))
		power := kit.Sum(p[j-2 : j+3])
		// Require a resolved line above nearby sidebands and the frame floor.
		if power < total*1e-5 || power < 10*(kit.Sum(p[j-10:j-5])+kit.Sum(p[j+6:j+11])) {
			if h == 1 {
				break
			}
			continue
		}
		rot := cmplx.Rect(1, -2*math.Pi*freq/sr)
		z, v := complex(1., 0), complex(0., 0)
		for i, a := range frame {
			v += complex(a*w[i], 0) * z
			z *= rot
		}
		if h == 1 {
			base = cmplx.Phase(v)
			continue
		}
		line := rhodesLine{cmplx.Phase(v) - float64(h)*base, 10 * math.Log10(power/total), true}
		cur[h] = line
	}
	return hz, cur
}

type rhodesAttack struct {
	Key, Rank                                                    int
	Model                                                        string
	OnsetError, BellError, DurationMS, ForceDB, BellDB, TargetDB float64
}

func rhodesMechanisms(args []string) {
	kit.Args(args, 5, 5, "rhodes-mechanisms ZIP JOINT MK2 RHODES_SRC NEWDIR")
	root := workspace(args[4])
	kit.Check(os.Mkdir(root, 0700))
	z := kit.Must(zip.OpenReader(args[0]))
	defer z.Close()
	ix := etiCatalog(&z.Reader)
	var attacks [3][]rhodesAttack
	var drift [37][]rhodesDrift
	kit.Parallel(len(drift), 4, func(i int) {
		k := 28 + i
		phase := rhodesPhaseAnalyzer()
		add := func(x []float64, label string, id int) { drift[i] = append(drift[i], phase(x, k, label, id)...) }
		if k != 28 && k != 29 && k != 45 {
			add(ix[k][40].decode(root, sr), "eti", 41)
			return
		}
		idx := map[int]int{28: 0, 29: 1, 45: 2}[k]
		var m jointPatch
		kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(args[1], fmt.Sprintf("%d.json", k)))), &m))
		modes := m.Base.Tine.Base.Orbit.Fork.Modes
		analyze := jointAnalyzer(modes[0])
		fft := etiPowerWindow(4096, 8192)
		bell := func(x []float64) float64 { return transitionMeasure(x, modes, fft).Bell }
		for _, r := range append(etiHeldRanks(etiJob{key: k, ranks: jointDense}), 7) {
			x := ix[k][r-1].decode(root, sr)
			target := analyze(x)
			add(x, "eti", r)
			for _, model := range []string{"fixed", "hammer21", "joint21"} {
				c := jointControl{m.Base.Models["both"].Stiffness, 1, 1}
				if model != "fixed" {
					c = m.at(r, model)
				}
				var trace etiTransitionTrace
				y, stats := m.traceRender(r, c, 5*sr, &trace)
				add(y, model, r)
				ref, out := bell(x), bell(y)
				attacks[idx] = append(attacks[idx], rhodesAttack{k, r, model, gapRelative(target.attack, analyze(y).attack), math.Abs(ref - out), stats.DurationMS, trace.forceDB(modes[0]), out, ref})
				if model == "fixed" {
					// Only change the pickup projection, preserving the primary motion.
					field := m.Base.Tine.Base.Orbit.Fields["both"]
					single := field
					single.Angle = 0
					m.Base.Tine.Base.Orbit.Fields["both"] = single
					mono, _ := m.render(r, c, 5*sr)
					m.Base.Tine.Base.Orbit.Fields["both"] = field
					add(mono, "single", r)
				}
			}
		}
	})
	var rows []rhodesDrift
	for _, v := range drift {
		rows = append(rows, v...)
	}
	phase := rhodesPhaseAnalyzer()
	for _, line := range strings.Split(strings.TrimSpace(string(kit.Must(os.ReadFile(filepath.Join(args[2], "notes.tsv"))))), "\n") {
		var k, id int
		kit.Must(fmt.Sscan(line, &k, &id))
		if k < 28 || k > 64 {
			continue
		}
		x := kit.Float32s(kit.Must(os.ReadFile(filepath.Join(args[2], "fit", fmt.Sprintf("%d.raw", id)))))
		rows = append(rows, phase(x, k, "kahn", id)...)
	}
	for _, k := range []int{45, 55, 65} {
		for id := 0; id < 5; id++ {
			path := filepath.Join(args[3], fmt.Sprintf("I%d-%d.wav", k, id))
			x := kit.Float32s(kit.FFmpeg(nil, "-i", path, "-ac", "1", "-ar", "48000", "-f", "f32le", "-"))
			rows = append(rows, phase(x, k, "learman", id)...)
		}
	}
	save := func(name string, v any) {
		kit.Check(os.WriteFile(filepath.Join(root, name), kit.Must(json.Marshal(v)), 0600))
	}
	save("phase.json", rows)
	save("attack.json", append(append(attacks[0], attacks[1]...), attacks[2]...))
}

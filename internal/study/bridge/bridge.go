// Package bridge compares bridge couplings of the physical models. See
// scripts/bridge-study.
package bridge

import (
	"fmt"
	"math"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const pageHead = `<!doctype html><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<link rel="icon" href="data:,">
<title>Steinway B · Bridge study</title>
<style>body{background:#19191c;color:#eee;font:16px system-ui;margin:4vw auto;max-width:1100px;padding:1em}
h2{color:#efb67a}section{display:grid;grid-template-columns:repeat(auto-fit,minmax(280px,1fr));gap:1em}
audio{display:block;width:100%;margin-top:.5em}h3{margin-top:2em}p{line-height:1.55}</style>
<h1>Steinway B · Bridge study</h1>
<p>Dry, full keyboard, 48 kHz. In the octave test, listen after the brief C4 tap.
C3 is held silently for three seconds after release. Each row is level matched.
Switch within a row to continue at the same point. Restart a clip to hear its attack.</p>
<script>
// Simple local HTTP servers may ignore Range requests. Use seekable blobs.
document.addEventListener('DOMContentLoaded', () => {
  if (location.protocol === 'file:') return;
  for (const player of document.querySelectorAll('audio')) {
    fetch(player.src).then(r => {
      if (!r.ok) throw Error(r.status);
      return r.blob();
    }).then(blob => {
      if (player.paused && !player.currentTime) {
        player.preload = 'metadata';
        player.src = URL.createObjectURL(blob);
      }
    }).catch(() => {}); // Keep the original URL on failure.
  }
});
document.addEventListener('play', e => {
  const next = e.target;
  for (const player of document.querySelectorAll('audio')) {
    if (player === next || player.paused) continue;
    player.pause();
    if (player.closest('section') === next.closest('section')) next.currentTime = player.currentTime;
  }
}, true);
</script>`

// listen writes matched listening sets from the 48 kHz mono files of
// TestBoardExamples.
func listen(args []string) {
	kit.Args(args, 2, 3, "bridge listen SOURCE DEST [ORIGINAL]")
	source, dest := args[0], kit.MakeDir(args[1])
	modes := [][2]string{{"uncoupled", "Uncoupled"}, {"parallel", "Parallel"}, {"passive", "Physical"}}
	clips := [][2]string{{"octave", "C4 over silent C3"}, {"notes", "C4 and C major"},
		{"prelude", "Rachmaninoff · Prelude in C-sharp minor, excerpt"}}
	if len(args) == 3 {
		modes = [][2]string{{"original", "First physical bridge"}, {"passive", "Revised physical bridge"}, {"parallel", "Parallel"}}
		clips = append([][2]string{{"registers", "Across the keyboard · octave taps over C2, A2, D3, A3, E4 and A4"}}, clips...)
	}
	page := []string{pageHead}
	for _, model := range []string{"dwg", "modal"} {
		page = append(page, "<h2>"+map[string]string{"dwg": "DWG", "modal": "Modal"}[model]+"</h2>")
		for _, c := range clips {
			clip := c[0]
			page = append(page, "<h3>"+c[1]+"</h3><section>")
			signals := make([][]float64, len(modes))
			gain := .08
			for i, m := range modes {
				path := filepath.Join(source, fmt.Sprintf("%s-%s-%s.f32", model, m[0], clip))
				if m[0] == "original" {
					path = filepath.Join(args[2], fmt.Sprintf("%s-passive-%s.f32", model, clip))
				}
				x := kit.ReadF32(path)
				ref := x
				if clip == "octave" {
					ref = x[:4800]
				}
				signals[i] = kit.Scaled(x, 1/kit.RMS(ref))
				kit.Assert(kit.Finite(signals[i]), "%s: invalid samples", path)
				gain = min(gain, .9/kit.Peak(signals[i]))
			}
			for i, m := range modes {
				name := fmt.Sprintf("%s-%s-%s.wav", model, m[0], clip)
				kit.WriteFile(filepath.Join(dest, name), kit.EncodeWAV(kit.PCM16(kit.Scaled(signals[i], gain*32767)), kit.SampleRate, 1))
				page = append(page, fmt.Sprintf(`<label>%s<audio controls preload="none" src="%s"></audio></label>`, m[1], name))
			}
			page = append(page, "</section>")
		}
	}
	kit.WriteFile(filepath.Join(dest, "index.html"), []byte(strings.Join(page, "\n")))
}

// features holds the square root of the magnitude spectrum, and the levels
// after a second and of the first 20 ms.
type features struct {
	spectrum     []float64
	tail, attack float64
}

func db(x []float64) float64 { return kit.DB10(kit.Power(x) + 1e-24) }

func analyze(x []float64) features {
	x = kit.Scaled(x, 1/kit.RMS(x[:9600]))
	f := features{tail: db(x[48000:]), attack: db(x[:960])}
	for i := 0; i+4096 <= len(x); i += 1024 {
		for _, p := range kit.Spectrum(x[i:i+4096], kit.Hann(4096)) {
			f.spectrum = append(f.spectrum, math.Sqrt(math.Sqrt(p)))
		}
	}
	return f
}

// distance returns spectral, tail and attack error.
func (f features) distance(y []float64) [3]float64 {
	g := analyze(y)
	return [3]float64{math.Sqrt(kit.Power(kit.Sub(g.spectrum, f.spectrum)) / kit.Power(f.spectrum)),
		math.Abs(g.tail - f.tail), math.Abs(g.attack - f.attack)}
}

// score compares raw study renders with five prepared recording directories.
func score(args []string) {
	sounds := []string{"steinway", "salamander", "kawai-grand", "meta-upright", "yamaha-c3"}
	kit.Args(args, 1+len(sounds), 1+len(sounds), "bridge score RENDERS STEINWAY YAMAHA_C5 KAWAI META YAMAHA_C3")
	root := args[0]
	for i, sound := range sounds {
		reference := func(note, layer int) features {
			x := kit.ReadPCM(filepath.Join(args[1+i], fmt.Sprintf("I%d-%d.wav", note, layer)))
			return analyze(x[:min(len(x), 96000)])
		}
		for _, model := range []string{"dwg", "modal"} {
			file := func(name string) string { return filepath.Join(root, model+"-"+sound+"-"+name+".f32") }
			notes, layers := []int{48, 55, 60, 67, 72, 81}, []int{0, 2}
			fresh := kit.Exists(file("passive-49-0"))
			if fresh {
				notes, layers = []int{49, 54, 58, 62, 69, 74, 79, 82}, []int{0, 1, 2}
			}
			if !fresh && !kit.Exists(file("passive-48-0")) {
				search(model, sound, file, reference)
				continue
			}
			for _, mode := range []string{"parallel", "passive"} {
				var sum [3]float64
				count := float64(len(notes) * len(layers))
				for _, n := range notes {
					for _, l := range layers {
						for j, v := range reference(n, l).distance(kit.ReadF32(file(fmt.Sprintf("%s-%d-%d", mode, n, l)))) {
							sum[j] += v / count
						}
					}
				}
				fmt.Println(model, sound, mode, kit.Map(sum[:], func(v float64) float64 { return kit.Decimals(v, 5) }))
			}
		}
	}
}

// search selects the coupling and the loss in the bass and in the treble that
// match three notes and the tail of a chord.
func search(model, sound string, file func(string) string, reference func(note, layer int) features) {
	target := db(kit.ReadF32(file("0-1-tail")))
	notes := []int{52, 64, 76}
	scales := []float64{.6, .8, 1, 1.2, 1.5, 2}
	best := [4]float64{math.Inf(1)}
	for _, k := range []float64{.0006, .0012, .0024, .0048} {
		rows := kit.Matrix(4, len(scales)) // per note and for the tail
		for j, s := range scales {
			name := fmt.Sprintf("%s-%s-", kit.Repr(k), strconv.FormatFloat(s, 'f', -1, 64))
			for i, n := range notes {
				d := reference(n, 1).distance(kit.ReadF32(file(name + strconv.Itoa(n))))
				rows[i][j] = 20*d[0] + d[1] + .5*d[2]
			}
			rows[3][j] = db(kit.ReadF32(file(name + "tail")))
		}
		for _, lo := range scales {
			for _, hi := range scales {
				at := func(i, n int) float64 { return kit.Interp(lo+(hi-lo)*float64(n-36)/48, scales, rows[i]) }
				total := .5*math.Abs(at(3, 48)-target) + math.Abs(hi-lo)
				for i, n := range notes {
					total += at(i, n)
				}
				if total < best[0] {
					best = [4]float64{total, k, lo, hi}
				}
			}
		}
	}
	fmt.Println(model, sound, best)
}

// Steps are the commands of the study.
var Steps = map[string]func(args []string){"listen": listen, "score": score}

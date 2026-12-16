package mx100a

import (
	"encoding/base64"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const demoSeconds = 40

// blockPower returns the mean square of successive blocks.
func blockPower(x []float64, size int) []float64 {
	out := make([]float64, len(x)/size)
	for i := range out {
		out[i] = kit.Power(x[i*size : (i+1)*size])
	}
	return out
}

func correlation(a, b []float64) float64 {
	ma, mb := kit.Mean(a), kit.Mean(b)
	a, b = shifted(a, -ma), shifted(b, -mb)
	return kit.Dot(a, b) / (kit.Norm(a) * kit.Norm(b))
}

// playDemo renders the listening score with the engine and compares it with
// the encoded files.
func playDemo(tmp string) {
	o := kit.NewOverlay(kit.Root(), tmp)
	o.Add("piano/mx100a_test.go", here("listen_test.go.in"))
	exe := filepath.Join(tmp, "listen")
	build := exec.Command("go", "test", "-overlay="+o.Write(), "-c", "-o", exe, "./piano")
	build.Dir, build.Stderr = kit.Root(), os.Stderr
	kit.Check(build.Run())
	play := exec.Command(exe, "-test.run", "^TestMX100A$")
	play.Dir, play.Stderr = kit.Root("piano"), os.Stderr
	play.Env = append(os.Environ(), "MX_AUDIO=/dev/stdout", "MX_BANK="+here("modal.json.gz"))
	stream := kit.Must(play.Output())
	const size = demoSeconds * kit.SampleRate * 8
	kit.Assert(len(stream) >= size && strings.TrimSpace(string(stream[size:])) == "PASS", "unexpected player output")
	raw := kit.Float32s(stream[:size])
	fmt.Println("raw peak", kit.Peak(raw))
	paths := []string{"out/mx100a-modal.mp3", "out/algo-piano-meta-upright-modal-rachmaninoff.mp3"}
	for _, path := range paths {
		log := kit.Must(exec.Command("ffmpeg", "-hide_banner", "-i", path, "-af", "ebur128=peak=true", "-f", "null", "-").CombinedOutput())
		_, summary, _ := strings.Cut(string(log), "Summary:")
		fmt.Println(path, summary)
		x := kit.Float32s(kit.FFmpeg(nil, "-i", path, "-f", "f32le", "-"))
		left, right := make([]float64, len(x)/2), make([]float64, len(x)/2)
		for i := range left {
			left[i], right[i] = x[2*i], x[2*i+1]
		}
		fmt.Println("sample peak, L/R correlation, final second RMS dBFS",
			kit.Peak(x), correlation(left, right), floorDB(kit.Power(x[len(x)-2*kit.SampleRate:])))
		if path != paths[0] {
			continue
		}
		kit.Assert(len(x) == len(raw), "%s: %d samples", path, len(x))
		const block = demoSeconds * kit.SampleRate * 2 / 80
		a, b := blockPower(raw, block), blockPower(x, block)
		change := make([]float64, 80)
		var active, activeChange []float64
		for i := range change {
			change[i] = floorDB(b[i]) - floorDB(a[i])
			if floorDB(a[i]) > -60 {
				u, v := raw[i*block:(i+1)*block], x[i*block:(i+1)*block]
				active = append(active, kit.Dot(u, v)/max(1e-14, kit.Norm(u)*kit.Norm(v)))
				activeChange = append(activeChange, change[i])
			}
		}
		fmt.Println("active blocks, correlation percentiles", len(active), percentiles(active, 0, 50, 100))
		fmt.Println("gain percentiles, opening 5s and following 10s medians",
			percentiles(activeChange, 0, 50, 100), kit.Median(change[:10]), kit.Median(change[10:30]))
	}
}

var (
	loudnessLine = regexp.MustCompile(`I:\s+(-?[\d.]+) LUFS`)
	peakLine     = regexp.MustCompile(`Peak:\s+(-?[\d.]+) dBFS`)
)

// meter returns integrated loudness and true peak of a file.
func meter(path string, raw bool) (loudness, peak float64) {
	args := []string{"-hide_banner"}
	if raw {
		args = append(args, "-f", "f32le", "-ar", "48000", "-ac", "2")
	}
	log, err := exec.Command("ffmpeg", append(args, "-i", path, "-af", "ebur128=peak=true", "-f", "null", "-")...).CombinedOutput()
	kit.Assert(err == nil, "ffmpeg: %v\n%s", err, log)
	parts := strings.Split(string(log), "Summary:")
	value := func(r *regexp.Regexp) float64 {
		m := r.FindStringSubmatch(parts[len(parts)-1])
		kit.Assert(m != nil, "no loudness summary for %s", path)
		return kit.Number(m[1])
	}
	return value(loudnessLine), value(peakLine)
}

// comparePage packages synchronized, fixed-gain MP3s of old.f32 and new.f32
// into an offline comparison.
func comparePage(args []string) {
	const usage = "mx100a compare FOLDER DEST [--decay]"
	kit.Args(args, 2, 3, usage)
	decay := slices.Contains(args[2:], "--decay")
	kit.Assert(decay || len(args) == 2, "usage: studies %s", usage)
	folder, dest := args[0], args[1]
	kit.Assert(!kit.Exists(dest), "%s exists", dest)
	kit.MakeDir(dest)
	page := string(kit.Must(os.ReadFile(here("compare.html.in"))))
	if decay {
		page = strings.NewReplacer(
			"A · Original", "A · Previous",
			"B · Revised", "B · Long decay",
			`data-time="0">0:00 · Opening octaves`, `data-time="5.25">0:05 · Right hand`,
			`data-time="5.25">0:05 · Mixed chords`, `data-time="34.2">0:34 · Final chord`,
			"Listen for how long the upper A rings in the opening, then how evenly the following chords fade.",
			"Switch during the right-hand melody. At the final chord, listen to the high E as the lower notes continue ringing.",
		).Replace(page)
	}
	var levels []float64
	for _, f := range [][2]string{{"old", "original"}, {"new", "revised"}} {
		raw := filepath.Join(folder, f[0]+".f32")
		kit.Assert(kit.Must(os.Stat(raw)).Size() == demoSeconds*kit.SampleRate*8, "%s: expected 40 s of stereo", raw)
		loudness, peak := meter(raw, true)
		gain := -21 - loudness
		kit.Assert(peak+gain < -2, "%s: no headroom", raw)
		path := filepath.Join(dest, f[1]+".mp3")
		kit.FFmpeg(nil, "-n", "-f", "f32le", "-ar", "48000", "-ac", "2", "-i", raw,
			"-af", fmt.Sprintf("volume=%.2fdB", gain), "-b:a", "320k", path)
		level, truePeak := meter(path, false)
		fmt.Println(f[1], "gain", gain, "LUFS", level, "dBTP", truePeak)
		kit.Assert(truePeak < -1 && math.Abs(level+21) < .3, "%s: unexpected level", path)
		levels = append(levels, level)
		page = strings.ReplaceAll(page, "__"+strings.ToUpper(f[1])+"__",
			base64.StdEncoding.EncodeToString(kit.Must(os.ReadFile(path))))
	}
	kit.Assert(math.Abs(levels[0]-levels[1]) < .2, "levels differ: %v", levels)
	kit.WriteFile(filepath.Join(dest, "index.html"), []byte(page))
}

package summary

import (
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/summary/audio"
)

func amplitude(x []float64, hz float64) float64 {
	c := 2 * math.Cos(2*math.Pi*hz/rate)
	a, b := 0., 0.
	for _, y := range x {
		a, b = y+c*a-b, a
	}
	return math.Sqrt(a*a + b*b - c*a*b)
}

func inspectG6(path string, start int) {
	raw := kit.Float32s(kit.FFmpeg(nil, "-i", path, "-t", "3", "-ar", "48000", "-ac", "2", "-f", "f32le", "-"))
	fmt.Println(filepath.Base(path), "raw peak dBFS", rounded(db(kit.Peak(raw)), 2))
	for i, x := range audio.Stereo(raw) {
		var rms []float64
		for _, w := range [][2]int{{-7200, -1440}, {0, 9600}, {36000, 45600}} {
			rms = append(rms, db(kit.RMS(x[start+w[0]:start+w[1]])))
		}
		printValues(string("LR"[i])+" raw RMS dBFS pre, attack, late", rms, 2)
		for _, w := range [][2]int{{0, 48000}, {9600, 96000}} {
			z := kit.Windowed(x[start+w[0]:start+w[1]], kit.Hann(w[1]-w[0]))
			mag := kit.Map(kit.Range(15650, 15951), func(k int) float64 { return amplitude(z, float64(k)/10) })
			peak := slices.Max(mag)
			values := kit.Map(peaks(mag, 1, len(mag)-2, 4, true), func(j int) string {
				return fmt.Sprintf("(%s, %s)", kit.Repr(float64(j+15650)/10), rounded(db(mag[j]/peak), 1))
			})
			fmt.Printf("%s %s Hz, relative dB [%s]\n", kit.Repr(float64(w[0])/rate), kit.Repr(float64(w[1])/rate), strings.Join(values, ", "))
		}
	}
}

func g6(args []string) {
	kit.Args(args, 3, 3, "g6 IOWA frames.csv settings")
	d := readDecay(args[1], args[2])
	for _, v := range []int{127, 32, 80} {
		layer := map[int]string{32: "pp", 80: "mf", 127: "ff"}[v]
		inspectG6(filepath.Join(args[0], "Piano."+layer+".G6.aiff"), integer(d.params[take{91, v}]["pre"])+1440)
	}
	scores := d.summarize()
	mono := func(t take) trial { return trial{prediction{t, "recording"}, "mono"} }
	for _, k := range top {
		fmt.Println(k, "minimum margin dB", rounded(scores[mono(take{k, 32})].Float("min_snr"), 2))
	}
	pp := take{91, 32}
	for _, s := range words("resonant fixed_loss joint_loss") {
		fmt.Println(s)
		for _, k := range words("sustain stereo_tail floor20 pooled shape level_bias h1_dip1_ms h1_dip2_ms") {
			avg := mean(kit.Map(models, func(m string) float64 { return scores[trial{prediction{pp, m}, s}].Float(k) }))
			fmt.Println(k, rounded(avg, 5))
		}
	}
	for _, v := range vel {
		ref := d.groups[mono(take{91, v})]
		printValues(fmt.Sprint(v, " recorded 299 to 427 ms change in dB, mono and channel power"), kit.Map(words("h1 stereo_h1"), func(k string) float64 { return db(ref[9][k] / ref[6][k]) }), 2)
	}
	floor := num(d.params[pp]["floor"])
	require(floor > 0, pp)
	var deltas, margins []float64
	fmt.Println("ms margin mono-H1 stereo-H1 resonant-H1 joint-H1 change-in-error")
	for i := 5; i < 22; i++ {
		src := d.groups[mono(pp)][i]
		margin := db(src["level"] / floor)
		avg := func(s, k string) float64 {
			return mean(kit.Map(models, func(m string) float64 { return d.groups[trial{prediction{pp, m}, s}][i].get(k) }))
		}
		delta := avg("joint_loss", "error") - avg("resonant", "error")
		deltas = append(deltas, delta)
		margins = append(margins, margin)
		printValues(kit.Round(float64((i+1)*2048)/48), []float64{margin, src["h1"], src["stereo_h1"], avg("resonant", "h1"), avg("joint_loss", "h1"), delta}, 3)
	}
	expected := mean(kit.Map(models, func(m string) float64 {
		p := prediction{pp, m}
		return scores[trial{p, "joint_loss"}].Float("sustain") - scores[trial{p, "resonant"}].Float("sustain")
	}))
	require(math.Abs(mean(deltas)-expected) <= math.Abs(expected)*1e-9, pp)
	for _, limit := range []int{10, 15, 20} {
		var quiet []float64
		for i, v := range margins {
			if v < float64(limit) {
				quiet = append(quiet, deltas[i])
			}
		}
		sum, q := kit.Sum(deltas), kit.Sum(quiet)
		fmt.Println("below", limit, "dB", len(quiet), "frames, net share", rounded(q/sum, 4), "remaining mean delta", rounded((sum-q)/float64(len(deltas)-len(quiet)), 4))
	}
}

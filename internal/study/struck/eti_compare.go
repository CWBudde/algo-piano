package struck

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"math"
	"os"
	"path/filepath"
	"strconv"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

//go:embed eti_compare.html
var etiCompareHTML string

// Source order is fixed on disk. The player shuffles only the three models.
type etiQuartet [4][]float64

func etiComparePrediction(k int) string {
	switch k {
	case 28, 45:
		return "attack"
	case 29:
		return "trajectory"
	}
	kit.Assert(false, "unexpected comparison key %d", k)
	return ""
}

// Match the four openings before applying one common gain per passage.
// Retain relative recording levels only during the velocity sweep.
func etiCompareSequence(p etiPattern, notes map[int]etiQuartet) etiQuartet {
	var out etiQuartet
	for m := range out {
		out[m] = make([]float64, p.Samples*len(p.Ranks))
	}
	const fade, gap = sr / 25, sr / 50
	end := p.Samples - gap
	for i, r := range p.Ranks {
		level := 1.
		for m, x := range notes[r] {
			kit.Assert(len(x) >= p.Samples, "missing or short rank %d source %d", r, m)
			rms := kit.RMS(x[:opening])
			kit.Assert(rms > 0 && !math.IsInf(rms, 0), "invalid opening at rank %d source %d", r, m)
			if m == 0 && p.ID == "sweep" {
				level = rms
			}
			gain := level / rms
			dst := out[m][i*p.Samples:][:end]
			for j := range dst {
				dst[j] = x[j] * gain
			}
			for j := range fade {
				dst[end-fade+j] *= .5 + .5*math.Cos(math.Pi*float64(j)/fade)
			}
		}
	}
	var peak float64
	for _, x := range out {
		peak = max(peak, kit.Peak(x))
	}
	kit.Assert(peak > 0 && !math.IsInf(peak, 0), "invalid comparison peak")
	for _, x := range out {
		for i := range x {
			x[i] *= .85 / peak
		}
	}
	return out
}

func etiCompareKey(root string, k int, notes map[int]map[string][]float64) {
	etiQuartetKey(root, k, notes, [4]string{"reference", "direct", "shared", etiComparePrediction(k)})
}
func etiQuartetKey(root string, k int, notes map[int]map[string][]float64, sources [4]string) {
	j := etiFullJob(k)
	held := etiHeldRanks(j)
	kit.Assert(len(notes) == len(held), "expected %d strikes for key %d", len(held), k)
	group := make(map[int]etiQuartet, len(held))
	for _, r := range held {
		var quartet etiQuartet
		for i, source := range sources {
			x := notes[r][source]
			kit.Assert(len(x) == 6*sr, "expected six seconds for MIDI %d rank %d %s", k, r, source)
			quartet[i] = x
		}
		group[r] = quartet
	}
	dir := filepath.Join(root, strconv.Itoa(k))
	kit.Check(os.Mkdir(dir, 0700))
	for _, p := range etiPatterns(j) {
		for m, x := range etiCompareSequence(p, group) {
			for i := range x {
				x[i] *= 32767
			}
			path := filepath.Join(dir, fmt.Sprintf("%s-%d.wav", p.ID, m))
			kit.Check(os.WriteFile(path, kit.EncodeWAV(kit.PCM16(x), sr, 1), 0600))
		}
	}
}

func etiComparePage(root string) {
	etiQuartetPage(root, false)
}
func etiQuartetPage(root string, morph bool) {
	var page bytes.Buffer
	kit.Check(kit.Must(template.New("compare").Parse(etiCompareHTML)).Execute(&page, map[string]any{"Patterns": etiPatterns(etiFullJob(28)), "Morph": morph}))
	f := kit.Must(os.OpenFile(filepath.Join(root, "index.html"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600))
	_, err := page.WriteTo(f)
	closeErr := f.Close()
	kit.Check(err)
	kit.Check(closeErr)
}

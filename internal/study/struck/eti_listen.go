package struck

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

//go:embed eti_listen.html
var etiListenHTML string

type etiPattern struct {
	ID      string
	Ranks   []int
	Samples int
}

func etiPatterns(j etiJob) []etiPattern {
	held := etiHeldRanks(j)
	patterns := []etiPattern{{"sweep", held, sr / 2}}
	for i, hi := range j.ranks[1:] {
		// At a tie the renderer selects the upper layer.
		r := (j.ranks[i] + hi + 1) / 2
		patterns = append(patterns, etiPattern{fmt.Sprintf("pair%d", i), []int{r - 1, r, r - 1, r, r - 1, r}, sr * 2 / 5})
	}
	for _, r := range held {
		patterns = append(patterns, etiPattern{fmt.Sprintf("note%d", r), []int{r}, 6 * sr})
	}
	return patterns
}

type etiTrio [3][]float64

// Match each prediction to the reference's opening before sequencing.
// Only the sweep retains the recorded dynamics between ranks.
func etiSequence(p etiPattern, notes map[int]etiTrio) etiTrio {
	var out etiTrio
	for m := range out {
		out[m] = make([]float64, p.Samples*len(p.Ranks))
	}
	for i, r := range p.Ranks {
		note := notes[r]
		level := 1.
		if p.ID == "sweep" {
			level = kit.RMS(note[0][:opening])
		}
		for m, x := range note {
			rms := kit.RMS(x[:opening])
			kit.Assert(rms > 0 && !math.IsInf(rms, 0), "invalid level for rank %d", r)
			dst := out[m][i*p.Samples:][:p.Samples]
			for k := range dst {
				dst[k] = x[k] * (level / rms)
			}
			// Fade the cut, with a short gap before the next onset.
			const fade = sr / 25
			const gap = sr / 50
			end := len(dst) - gap
			clear(dst[end:])
			for k := range fade {
				dst[end-fade+k] *= .5 + .5*math.Cos(math.Pi*float64(k)/fade)
			}
		}
	}
	peak := max(kit.Peak(out[0]), kit.Peak(out[1]), kit.Peak(out[2]))
	kit.Assert(peak > 0 && !math.IsInf(peak, 0), "invalid peak")
	for _, x := range out {
		for i := range x {
			x[i] *= .85 / peak
		}
	}
	return out
}

func etiListenKey(root, fit string, j etiJob, takes []etiTake, patterns []etiPattern) {
	f := kit.PitchHz(j.key)
	notes := map[int]etiTrio{}
	var lo []gapMode
	for i, hiRank := range j.ranks {
		hi := loadGapRoot(j.key, f, i, j.path(fit)).modes
		kit.Assert(len(hi) == 144, "expected 144 modes")
		if i > 0 {
			const n = 6 * sr
			c := etiAlign(lo, hi, f).coherence()
			trajectory, attack := c.renderer(n, true), c.attackRenderer(n)
			l := j.ranks[i-1]
			for r := l + 1; r < hiRank; r++ {
				v := float64(r-l) / float64(hiRank-l)
				x := takes[r-1].decode(root, sr)
				kit.Assert(len(x) >= n, "short strike MIDI %d rank %d", j.key, r)
				notes[r] = etiTrio{slices.Clone(x[:n]), trajectory(v), attack(v)}
			}
		}
		lo = hi
	}
	dir := filepath.Join(root, strconv.Itoa(j.key))
	kit.Check(os.Mkdir(dir, 0700))
	for _, p := range patterns {
		for m, x := range etiSequence(p, notes) {
			for i := range x {
				x[i] *= 32767
			}
			path := filepath.Join(dir, fmt.Sprintf("%s-%d.wav", p.ID, m))
			kit.Check(os.WriteFile(path, kit.EncodeWAV(kit.PCM16(x), sr, 1), 0600))
		}
	}
	fmt.Println("rendered MIDI", j.key)
}

func etiListen(args []string) {
	kit.Args(args, 3, 3, "eti-listen ZIP FITDIR NEWDIR")
	z := kit.Must(zip.OpenReader(args[0]))
	defer func() { kit.Check(z.Close()) }()
	ix := etiCatalog(&z.Reader)
	patterns := etiPatterns(etiFullJob(28))
	var page bytes.Buffer
	kit.Check(kit.Must(template.New("listen").Parse(etiListenHTML)).Execute(&page, patterns))
	root := workspace(args[2])
	kit.Check(os.Mkdir(root, 0700))
	kit.Parallel(20, 3, func(i int) {
		k := 28 + i
		etiListenKey(root, args[1], etiFullJob(k), ix[k], patterns)
	})
	kit.Check(os.WriteFile(filepath.Join(root, "index.html"), page.Bytes(), 0600))
}

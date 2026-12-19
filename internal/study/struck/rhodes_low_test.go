package struck

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

type lowStrike struct {
	Key, Rank int
	Split     string
	X, Y      []float64
	Voice     stagedVoice
	Loss      modeLoss
}

func lowPanel() []lowStrike {
	return strikePanel(false)
}

func lowPanelKey(k int) bool {
	return k < 52 || (rhodesPanelHold(k) && (k-28)%12 < 6)
}

func strikePanel(full bool) []lowStrike {
	var out []lowStrike
	for k := 28; k <= 100; k++ {
		if !full && !lowPanelKey(k) {
			continue
		}
		for _, r := range []int{6, 12, 18, 24, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42} {
			split := "train"
			if rhodesPanelHold(k) {
				split = "key"
			}
			if r == 18 || r == 32 || r == 35 || r == 38 || r == 41 {
				if split == "key" {
					split = "both"
				} else {
					split = "rank"
				}
			}
			if !full && k >= 52 {
				split = "upper"
			}
			out = append(out, lowStrike{Key: k, Rank: r, Split: split})
		}
	}
	return out
}

func (s lowStrike) path() string {
	return filepath.Join(os.Getenv("LOW_ROOT"), "audio", fmt.Sprintf("%d-%d.f32", s.Key, s.Rank))
}

func TestLowPrepare(t *testing.T) {
	root := os.Getenv("LOW_ROOT")
	if root == "" || os.Getenv("LOW_ZIP") == "" {
		t.Skip()
	}
	kit.Check(os.Mkdir(root, 0700))
	kit.Check(os.Mkdir(filepath.Join(root, "audio"), 0700))
	for _, name := range []string{"LOW_REGISTER", "LOW_LOSS"} {
		kit.Check(os.WriteFile(filepath.Join(root, name+".json"), kit.Must(os.ReadFile(os.Getenv(name))), 0600))
	}
	z := kit.Must(zip.OpenReader(os.Getenv("LOW_ZIP")))
	defer z.Close()
	ix := etiCatalog(&z.Reader)
	panel := lowPanel()
	kit.Parallel(len(panel), 5, func(i int) {
		s := panel[i]
		x := ix[s.Key][s.Rank-1].decode(os.TempDir(), sr)
		kit.Check(os.WriteFile(s.path(), kit.EncodeF32(x[:min(len(x), 6*sr)]), 0600))
	})
}

func lowEach(fn func(lowStrike)) {
	root := os.Getenv("LOW_ROOT")
	var base registerParams
	var law modeLoss
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(root, "LOW_REGISTER.json"))), &base))
	kit.Check(json.Unmarshal(kit.Must(os.ReadFile(filepath.Join(root, "LOW_LOSS.json"))), &law))
	p := tunedDecode(base, make([]float64, tunedDim))
	var voice stagedVoice
	lastKey := 0
	for _, s := range lowPanel() {
		if s.Key != lastKey {
			lastKey = s.Key
			voice.v, voice.m, voice.q, _ = p.voice(s.Key, 48)
		}
		s.Voice, s.Loss = voice, law
		x := kit.ReadF32(s.path())
		y, _ := voice.v.renderLoss(voice.m, s.Rank, len(x), voice.q, nil, &law)
		s.X, s.Y = kit.Scaled(x, 1/kit.RMS(x[:opening])), kit.Scaled(y, 1/kit.RMS(y[:opening]))
		fn(s)
	}
}

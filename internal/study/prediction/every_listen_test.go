package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// A private page to listen to the fits of every_board_test.go. It hides which
// clip is the recording, the model with its soundboard and the one without.
// The page holds recordings, so it stays outside Git.

var everyDynamics = []string{"pp", "mf", "ff"}

// everyRun are the velocities of a run from soft to loud. All but 32, 80 and
// 127 lie between the strikes of the fits.
var everyRun = []int{32, 44, 56, 68, 80, 96, 112, 127}

// everyRunKeys cover the range evenly.
var everyRunKeys = []int{43, 48, 55, 60, 65, 72, 79, 82, 88}

type everyTrial struct {
	ID      string   `json:"id"`
	Key     int      `json:"key"`
	Note    string   `json:"note"`
	Dynamic string   `json:"dynamic"`
	Order   string   `json:"order"` // R recording, O own soundboard, N none
	Clips   []string `json:"clips"`
}

type everyScale struct {
	Key   int      `json:"key"`
	Note  string   `json:"note"`
	Order string   `json:"order"`
	Clips []string `json:"clips"`
}

func everyNote(key int) string {
	return fmt.Sprintf("%s%d", strings.Fields("C C♯ D D♯ E F F♯ G G♯ A A♯ B")[key%12], key/12-1)
}

func everyRange(key int) int { return b2i(key > 57) + b2i(key > 76) }

// everyOrder mixes the trials so that each block of nine covers all ranges and
// dynamics, as long as there are enough high keys.
func everyOrder(rng *rand.Rand) (out [][2]int) {
	var left [][2]int
	for _, key := range benchKeys() {
		for l := range everyDynamics {
			left = append(left, [2]int{key, l})
		}
	}
	rng.Shuffle(len(left), func(i, j int) { left[i], left[j] = left[j], left[i] })
	for n := 0; len(left) > 0; n++ {
		i := max(0, slices.IndexFunc(left, func(x [2]int) bool { return everyRange(x[0]) == n%3 && x[1] == n/3%3 }))
		out = append(out, left[i])
		left = slices.Delete(left, i, i+1)
	}
	return out
}

func everyFade(y []float64) {
	for i, g := range kit.Linspace(1, 0, 960) {
		y[len(y)-960+i] *= g
	}
}

func everyClip(y []float64) string {
	y = slices.Clone(y)
	everyFade(y)
	return base64.StdEncoding.EncodeToString(kit.EncodeWAV(kit.PCM16(kit.Scaled(y, 32767)), 48000, 1))
}

// everySound holds the model of one key. It was fitted to recordings, so it
// stays outside Git too.
type everySound struct {
	Field  int
	Strike [3][]float64 // one second each
	Run    []float64
}

func everySoundPath(dir string) string { return filepath.Join(dir, "every-sounds.gob") }

// TestEveryBoardSounds plays the better fit of each key with and without its
// soundboard.
func TestEveryBoardSounds(t *testing.T) {
	if os.Getenv("EVERY_SOUNDS") == "" {
		t.Skip("offline rendering")
	}
	in, d := lawData(t)
	boards := everyBoards(in.dir)
	keys, arms := benchKeys(), len(soloArms)
	out := make([]everySound, arms*len(keys))
	kit.Parallel(len(out), runtime.GOMAXPROCS(0), func(n int) {
		key := keys[n/arms]
		var x freshFit
		var c threeChain
		for s := range heightsSplits {
			y, _ := everyFollowing(in, d, boards, s*len(keys)+n/arms, soloArms[n%arms])
			kit.Assert(y.run.Key == key, "every key")
			if b := benchChains(y.threeFit, in.dir)[0]; s == 0 || b.objective() < c.objective() {
				x, c = y, b
			}
		}
		out[n].Field = x.run.Held
		w := x.worker(&c)
		defer w.close()
		for l, v := range grandGrid {
			out[n].Strike[l] = slices.Clone(w.bench[0].render(c.Keys[0].X, v))
		}
		if !slices.Contains(everyRunKeys, key) {
			return
		}
		for _, v := range everyRun {
			y := slices.Clone(w.bench[0].render(c.Keys[0].X, v)[:24000])
			everyFade(y)
			out[n].Run = append(out[n].Run, y...)
		}
	})
	benchSave(everySoundPath(in.dir), out)
}

// TestEveryBoardListen writes the page to EVERY_LISTEN. It needs the sounds
// above and the recordings of the 28 open keys. It also notes how much louder
// the recordings and the model get from pp to ff.
func TestEveryBoardListen(t *testing.T) {
	page := os.Getenv("EVERY_LISTEN")
	if page == "" {
		t.Skip("offline rendering")
	}
	in, d := lawData(t)
	fresh := freshTargets(in.dir, "keys")
	model := benchRead[[]everySound](everySoundPath(in.dir))
	keys, arms := benchKeys(), len(soloArms)
	kit.Assert(len(model) == arms*len(keys), "every sound")
	sounds := make([][3][3][]float64, len(keys)) // key, kind, dynamic
	levels := make([]string, len(keys))
	kit.Parallel(len(keys), min(4, runtime.GOMAXPROCS(0)), func(i int) {
		key := keys[i]
		kit.Assert(!campaignExclude(key) && !slices.Contains(freshLater, key), "closed key")
		targets := d.Targets[key]
		if slices.Contains(freshKeys, key) {
			targets = fresh[key]
		}
		for l, v := range grandGrid {
			mono := make([]float64, 2*frames)
			iowaTake(iowaPath(os.Getenv("IOWA_DIR"), os.Getenv("IOWA_CENTRAL"), key, l), key, l, mono, nil)
			mono = mono[:frames]
			for f, z := range decaySpectra(mono) {
				kit.Assert(kit.Norm(kit.Sub(z, targets[l].Mono[f])) < 1e-9*(1+kit.Norm(z)), "every recording %d %d", key, l)
			}
			sounds[i][0][l] = mono
			for a := range arms {
				sounds[i][1+a][l] = model[arms*i+a].Strike[l]
			}
			levels[i] += fmt.Sprintf("%d,%d", key, v)
			for a := range sounds[i] {
				levels[i] += fmt.Sprintf(",%.4f", refitLevel(sounds[i][a][l])-refitLevel(sounds[i][a][0]))
			}
			levels[i] += "\n"
		}
	})
	feltWrite(in.dir, "every-levels", "Key,Velocity,Recorded,None,Own", levels)
	rng := rand.New(rand.NewPCG(20270102, uint64(len(keys))))
	var out struct {
		Trials []everyTrial `json:"trials"`
		Runs   []everyScale `json:"runs"`
	}
	const letters = "RNO" // recording, then the order of soloArms
	for _, x := range everyOrder(rng) {
		i, l := slices.Index(keys, x[0]), x[1]
		level, peak := [3][]float64{}, 0.
		for a := range level {
			y := sounds[i][a][l]
			level[a] = kit.Scaled(y, 1/kit.RMS(y[:9600]))
			peak = max(peak, kit.Peak(level[a]))
		}
		gain := min(.12, .9/peak)
		r := everyTrial{ID: fmt.Sprintf("%d-%s", x[0], everyDynamics[l]), Key: x[0], Note: everyNote(x[0]), Dynamic: everyDynamics[l]}
		for _, a := range rng.Perm(3) {
			r.Order += letters[a : a+1]
			r.Clips = append(r.Clips, everyClip(kit.Scaled(level[a], gain)))
		}
		out.Trials = append(out.Trials, r)
	}
	for _, key := range everyRunKeys {
		i := slices.Index(keys, key)
		r := everyScale{Key: key, Note: everyNote(key)}
		for _, n := range rng.Perm(2) {
			a := n + 1
			y := model[arms*i+n].Run
			r.Order += letters[a : a+1]
			r.Clips = append(r.Clips, everyClip(kit.Scaled(y, .8/kit.Peak(y))))
		}
		out.Runs = append(out.Runs, r)
	}
	html := strings.Replace(string(kit.Must(os.ReadFile("every_listen.html"))), "/*DATA*/null", string(kit.Must(json.Marshal(out))), 1)
	kit.Check(os.MkdirAll(filepath.Dir(page), 0o700))
	kit.Check(os.WriteFile(page, []byte(html), 0o600))
}

func TestEveryOrder(t *testing.T) {
	out := everyOrder(rand.New(rand.NewPCG(1, 2)))
	seen := map[[2]int]bool{}
	for n, x := range out {
		if n < 54 && (everyRange(x[0]) != n%3 || x[1] != n/3%3) {
			t.Fatal(n, x)
		}
		seen[x] = true
	}
	if len(out) != 84 || len(seen) != 84 {
		t.Fatal(len(out), len(seen))
	}
	if everyNote(60) != "C4" || everyNote(88) != "E6" {
		t.Fatal(everyNote(60), everyNote(88))
	}
}

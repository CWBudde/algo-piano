package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

var panel = []int{33, 39, 40, 60, 70, 88}

func runShared(a kit.Array, dir string) {
	kit.Check(os.Mkdir(dir, 0700))
	fmt.Println("midi,velocity,model,stage,strength,hammer,spectrum,attack,sustain,envelope_db")
	for held, v := range grid {
		fmt.Fprintln(os.Stderr, "withholding", v)
		var keys []physical.TrainingKey
		for _, key := range panel {
			vel, x := split(a.At(key-21).Rows(), held)
			keys = append(keys, physical.TrainingKey{Key: key, Vel: vel, Train: x, Loss: trainingLoss(x)})
		}
		out, board, err := physical.FitShared(keys, v)
		kit.Check(err)
		fmt.Fprintln(os.Stderr, v, board)
		for i, key := range panel {
			ref := a.At(key - 21).Rows()[held]
			clips := map[string][]float64{"source": ref}
			for step, name := range []string{"previous", "bridge", "board", "hammer"} {
				for j, model := range []string{"modal", "dwg"} {
					y := out[i].Audio[step][j]
					all, start, tail := score(ref, y)
					ripple := kit.RMS(kit.Sub(envelope(ref), envelope(y)))
					strength, h := 0., 0
					if step > 0 {
						strength = out[i].Strength
					}
					if step == 3 {
						h = out[i].Hammer
					}
					fmt.Printf("%d,%d,%s,%s,%.2f,%d,%.8f,%.8f,%.8f,%.6f\n", key, v, model, name, strength, h, all, start, tail, ripple)
					clips[name+"-"+model] = y
				}
			}
			writeClips(dir, key, v, clips)
		}
	}
}

// Match the first 200 ms, then reserve shared peak headroom within a comparison.
func writeClips(dir string, key, v int, clips map[string][]float64) {
	gain := 3000.
	for name, x := range clips {
		if len(x) != 2*frames || !kit.Finite(x) || kit.RMS(x[:9600]) < 1e-14 {
			panic("invalid clip " + name)
		}
		clips[name] = kit.Scaled(x, 1/kit.RMS(x[:9600]))
		gain = min(gain, 30000/kit.Peak(clips[name]))
	}
	for name, x := range clips {
		path := filepath.Join(dir, fmt.Sprintf("%d-%d-%s.wav", key, v, name))
		kit.Check(os.WriteFile(path, kit.EncodeWAV(kit.PCM16(kit.Scaled(x, gain)), frames, 1), 0600))
	}
}

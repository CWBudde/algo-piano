package pnc

import (
	"fmt"
	"math"
	"path/filepath"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// key is a recorded single note.
type key struct {
	name string
	midi int
}

// Acoustic lists the instruments with measured triads.
var Acoustic = []string{"Disk2", "Schimmel", "YamahaMidi"}

// Keys lists the recorded single notes.
var Keys = []key{{"F2", 53}, {"A2", 57}, {"C3", 60}, {"E3", 64}, {"A3", 69}, {"C4", 72}, {"E4", 76}}

func midi(name string) int {
	for _, k := range Keys {
		if k.name == name {
			return k.midi
		}
	}
	kit.Assert(false, "unknown note %s", name)
	return 0
}

// Clean removes rumble below 70 Hz.
func Clean(x []float64) []float64 { return kit.Highpass(x, 70) }

// Onset is the first sample of three successive loud 2 ms blocks.
func Onset(x []float64) int {
	power := make([]float64, len(x)/96)
	peak := 0.0
	for i := range power {
		power[i] = kit.Power(x[96*i : 96*(i+1)])
		peak = max(peak, power[i])
	}
	run := 0
	for i, p := range power {
		if p > .23*.23*peak {
			run++
		} else {
			run = 0
		}
		if run == 3 {
			return (i - 2) * 96
		}
	}
	kit.Assert(false, "no onset")
	return 0
}

type recording struct {
	v    kit.Array
	take [][]float64
}

func loadTakes(path string) recording {
	z := kit.LoadNPZ(path)
	return recording{z["v"], z["x"].Rows()}
}

// cell keeps integer velocities free of decimals in tables.
func (r recording) cell(i int) any {
	if r.v.Type == "<i8" || r.v.Type == "<i4" {
		return int(r.v.Data[i])
	}
	return r.v.Data[i]
}

// prepare writes three trimmed strikes per isolated key and instrument.
func prepare(args []string) {
	kit.Args(args, 1, 1, "pnc prepare DIR")
	for _, piano := range Acoustic {
		folder := filepath.Join(args[0], piano)
		src := kit.MakeDir(folder, "I/src")
		var rows []*kit.Object
		for _, k := range Keys {
			path := filepath.Join(folder, k.name+".npz")
			if !kit.Exists(path) {
				continue
			}
			data := loadTakes(path)
			v := data.v.Data
			lo, hi := v[0], v[0]
			for _, a := range v {
				lo, hi = min(lo, a), max(hi, a)
			}
			goal := kit.Linspace(lo, hi, 3)
			var best []int
			least := math.Inf(1)
			for _, c := range kit.Combinations(len(v), 3) {
				a := []float64{v[c[0]], v[c[1]], v[c[2]]}
				if a[0] == a[1] || a[1] == a[2] || a[0] == a[2] {
					continue
				}
				if d := kit.Energy(kit.Sub(a, goal)); d < least {
					best, least = c, d
				}
			}
			for layer, i := range best {
				y := Clean(data.take[i])
				start := max(0, Onset(y)-384)
				kit.Assert(start+79200 <= len(y), "%s: late onset", path)
				rows = append(rows, kit.NewObject("label", k.name, "midi", k.midi, "layer", layer, "index", i,
					"velocity", data.cell(i), "trim_samples", start, "attack_rms", kit.RMS(y[start:start+9600])))
				pcm := make([]int16, 7*kit.SampleRate)
				peak := kit.Peak(y[start:])
				copy(pcm, kit.PCM16(kit.Map(y[start:], func(s float64) float64 { return s * 30000 / peak })))
				kit.WriteFile(filepath.Join(src, fmt.Sprintf("I%d-%d.wav", k.midi, layer)), kit.EncodeWAV(pcm, kit.SampleRate, 1))
			}
		}
		kit.WriteCSV(filepath.Join(folder, "targets.csv"), rows)
	}
}

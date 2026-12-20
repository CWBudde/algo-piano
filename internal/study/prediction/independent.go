package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

// Normalize both channels with one gain. Combine power separately at each
// time-frequency bin so opposite phases cannot cancel.
func stereoPower(l, r []float64) [][]float64 {
	return channelSpectra(l[:frames], r[:frames])
}

func channelSpectra(l, r []float64) [][]float64 {
	gain := 1 / math.Sqrt((kit.Power(l[:9600])+kit.Power(r[:9600]))/2)
	return scaledChannelSpectra(l, r, gain)
}

func scaledChannelSpectra(l, r []float64, gain float64) [][]float64 {
	a := globalfit.FrameSpectra(kit.Scaled(l, gain))
	b := globalfit.FrameSpectra(kit.Scaled(r, gain))
	for i, x := range a {
		for j, u := range x {
			x[j] = math.Sqrt(.5 * (u*u + b[i][j]*b[i][j]))
		}
	}
	return a
}

func stereoRef(dir string, key, layer int, mono []float64) [][]float64 {
	note := [...]string{"C", "Cs", "D", "Ds", "E", "F", "Fs", "G", "Gs", "A", "As", "B"}[key%12]
	path := filepath.Join(dir, fmt.Sprintf("INSPiano_Vel0%d_%s%d_01.wav", layer+1, note, key/12-1))
	raw := kit.Float32s(kit.FFmpeg(nil, "-threads", "1", "-filter_threads", "1", "-i", path, "-t", "4", "-af", globalfit.Rumble(key), "-ar", "48000", "-ac", "2", "-f", "f32le", "-"))
	mid := make([]float64, len(raw)/2)
	for i := range mid {
		mid[i] = (1 / math.Sqrt2) * (raw[2*i] + raw[2*i+1])
	}
	offset := max(0, globalfit.Onset(mid[:2*frames])-4) * 96
	l, r := make([]float64, frames), make([]float64, frames)
	for i := range l {
		l[i], r[i] = raw[2*(offset+i)], raw[2*(offset+i)+1]
	}
	mismatch := kit.RMS(kit.Sub(mid[offset:offset+frames], mono[:frames])) / kit.RMS(mono[:frames])
	kit.Assert(mismatch < .001, "mono mismatch %s %g", path, mismatch)
	return stereoPower(l, r)
}

var bandIndex = func() (ids [1024]int) {
	for i := range ids {
		hz := float64(i) * frames / 4096
		ids[i] = max(0, int(math.Floor(3*math.Log2(max(1, hz/50)))))
	}
	return
}()

// One-third octave magnitudes with a common floor 60 dB below the
// reference frame norm. Square-root compression reduces peak dominance.
func compressed(a, b [][]float64) float64 {
	var total float64
	for i, x := range a {
		var p, q [24]float64
		for j, u := range x {
			n := bandIndex[j]
			p[n] += u * u
			q[n] += b[i][j] * b[i][j]
		}
		floor := 1e-6 * kit.Power(x) * float64(len(x))
		var err, norm float64
		for j, v := range p {
			u := math.Sqrt(math.Sqrt(max(floor, v)))
			t := math.Sqrt(math.Sqrt(max(floor, q[j])))
			err += (u - t) * (u - t)
			norm += u * u
		}
		total += math.Sqrt(err / max(1e-20, norm))
	}
	return total / float64(len(a))
}

func objective(refs [][][]float64, balance bool) physical.Objective {
	return func(i int, x []float64) (float64, float64) {
		if !kit.Finite(x) || kit.RMS(x[:9600]) < 1e-14 {
			return math.Inf(1), math.Inf(1)
		}
		y := globalfit.FrameSpectra(normalized(x))
		all, attack, _ := distance(refs[i], y)
		if balance {
			all = .5 * (all + compressed(refs[i], y))
		}
		return all, attack
	}
}

func scaleGrid(a kit.Array, held int, velocities []int, exclude func(int) bool) []physical.TrainingKey {
	var keys []physical.TrainingKey
	for k := 21; k <= 108; k++ {
		if exclude(k) {
			continue
		}
		vel, train := splitGrid(a.At(k-21).Rows(), held, velocities)
		keys = append(keys, physical.TrainingKey{Key: k, Vel: vel, Train: train})
	}
	return keys
}

func highShare(s [][]float64) float64 {
	var high, total float64
	for _, frame := range s[:2] {
		for i, v := range frame {
			total += v * v
			if i*frames >= 2000*4096 {
				high += v * v
			}
		}
	}
	return 10 * math.Log10(max(1e-16, high/total))
}

func runIndependent(a kit.Array, dir, mode string) {
	spectra := map[int][][][]float64{}
	for _, key := range panel {
		for l := range grid {
			spectra[key] = append(spectra[key], stereoRef(dir, key, l, a.At(key - 21).Rows()[l]))
		}
	}
	runFolds(a, spectra, mode, grid, reserved)
}

func runFolds(a kit.Array, spectra map[int][][][]float64, mode string, velocities []int, exclude func(int) bool) {
	var wg sync.WaitGroup
	rows := make([]strings.Builder, len(velocities))
	for held, v := range velocities {
		wg.Go(func() {
			keys, balanced := foldKeys(a, held, velocities)
			var stereo []physical.Objective
			for _, k := range panel {
				var refs [][][]float64
				for l := range velocities {
					if l != held {
						refs = append(refs, spectra[k][l])
					}
				}
				stereo = append(stereo, objective(refs, false))
			}
			fmt.Fprintln(os.Stderr, "scale", v)
			scale := kit.Must(physical.StiffnessScale(scaleGrid(a, held, velocities, exclude), v))
			fmt.Fprintln(os.Stderr, "search", v)
			arms := []physical.Refinement{
				{Name: "joint"}, {Name: "stereo", Loss: stereo}, {Name: "balanced", Loss: balanced}, {Name: "stiffness", Scale: scale},
			}
			if mode != "independent" {
				arms = []physical.Refinement{{Name: "combined", Loss: balanced, Scale: scale}}
			}
			if mode == "moderator" {
				arms = append(arms, physical.Refinement{Name: "moderator", Loss: balanced, Scale: scale, Moderator: true})
			}
			arms[0].Spatial = mode == "spatial"
			out, reports, err := physical.Independent(keys, v, arms)
			kit.Check(err)
			names := kit.Map(arms, func(a physical.Refinement) string { return a.Name })
			if mode == "spatial" {
				names = []string{"combined", "uniform", "spatial", "loaded"}
			}
			for step, name := range names {
				fmt.Fprintln(os.Stderr, v, name, reports[step])
				for i, key := range panel {
					ref := a.At(key - 21).Rows()[held]
					mono := globalfit.FrameSpectra(normalized(ref))
					sr := spectra[key][held]
					r := out[step][i]
					for j, x := range r.Audio {
						y := globalfit.FrameSpectra(normalized(x))
						all, attack, sustain := distance(mono, y)
						power, _, _ := distance(sr, y)
						fmt.Fprintf(&rows[held], "%d,%d,%s,%s,%.8f,%.8f,%.8f,%.8f,%.8f,%.5f,%.5f,%.9g,%.9g,%.6f\n", key, v, []string{"modal", "dwg"}[j], name, all, attack, sustain, power, compressed(mono, y), highShare(y)-highShare(mono), highShare(y)-highShare(sr), r.Stiffness, scale[key], r.Position)
					}
				}
			}
		})
	}
	wg.Wait()
	fmt.Println("midi,velocity,model,stage,spectrum,attack,sustain,stereo_error,band_error,brightness_db,stereo_brightness_db,stiffness,trend,position")
	for i := range rows {
		fmt.Print(rows[i].String())
	}
}

func foldKeys(a kit.Array, held int, velocities []int) ([]physical.TrainingKey, []physical.Objective) {
	return foldPanel(a, held, velocities, panel)
}

func foldPanel(a kit.Array, held int, velocities, selected []int) ([]physical.TrainingKey, []physical.Objective) {
	var keys []physical.TrainingKey
	var balanced []physical.Objective
	for _, k := range selected {
		vel, x := splitGrid(a.At(k-21).Rows(), held, velocities)
		keys = append(keys, physical.TrainingKey{Key: k, Vel: vel, Train: x, Loss: trainingLoss(x)})
		balanced = append(balanced, objective(kit.Map(x, func(y []float64) [][]float64 { return globalfit.FrameSpectra(normalized(y)) }), true))
	}
	return keys, balanced
}

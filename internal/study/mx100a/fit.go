// Package mx100a extends six measured keys of a Yamaha MX100A Disklavier to a
// full Modal keyboard, with five prepared piano libraries as references. See
// scripts/pnc-study/mx100a. Run its steps from the repository root.
package mx100a

import (
	"fmt"
	"maps"
	"math"
	"path/filepath"
	"slices"
	"sort"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const (
	low, high = 21, 108
	keyCount  = high - low + 1
	target    = "mx100a"
	upright   = "meta-upright"
	headroom  = 3000. / 32768 // RMS of the loudest strike
)

var (
	observedKeys = []int{57, 60, 64, 69, 72, 76}
	velocities   = []int{32, 80, 127}
	libraries    = []string{"steinway", "salamander", "yamaha-c3", "kawai-grand", upright}
	orderCuts    = []float64{1.5, 2.5, 4.5, 8.5, 16.5}
)

// bank maps MIDI keys to notes.
type bank map[int]*kit.Object

func (b bank) keys() []int { return slices.Sorted(maps.Keys(b)) }

func (b bank) only(keys []int) bank {
	out := bank{}
	for _, k := range keys {
		out[k] = b[k]
	}
	return out
}

func load(path string) bank {
	o := kit.ReadObject(path)
	out := bank{}
	for _, k := range o.Keys() {
		out[int(kit.Number(k))] = o.Object(k)
	}
	return out
}

func (b bank) save(path string) {
	o := kit.NewObject()
	for _, k := range b.keys() {
		o.Set(fmt.Sprint(k), b[k])
	}
	kit.WriteJSON(path, o)
}

func here(name string) string { return kit.Root("scripts/pnc-study/mx100a", name) }

func libraryBank(name string) bank {
	suffix := ""
	if name != "steinway" {
		suffix = "-" + name
	}
	return load(kit.Root("scripts/steinway-physical/full-range/banks/modal" + suffix + ".json.gz"))
}

func measuredKey(k int) bool { return slices.Contains(observedKeys, k) }

// keysOf lists the recorded keys of an instrument.
func keysOf(name string) []int {
	if name == target {
		return observedKeys
	}
	return kit.Range(low, high+1)
}

// nearest is the distance to the closest measured key.
func nearest(k int) int {
	d := math.MaxInt
	for _, o := range observedKeys {
		d = min(d, max(k-o, o-k))
	}
	return d
}

// render plays one second per strike, or measures all 127 velocities.
func render(exe string, b bank, rate int, sweep bool) [][][]float64 {
	jobs := kit.Map(b.keys(), func(k int) kit.Job {
		j := kit.Job{Model: "modal", Note: k, Key: b[k], Rate: rate, Samples: rate, Vel: velocities}
		if sweep {
			j.Samples, j.Vel, j.RMS = rate/5, kit.Range(1, 128), true
		}
		return j
	})
	return kit.Render(exe, jobs)
}

func strikes(exe string, b bank) [][][]float64 { return render(exe, b, kit.SampleRate, false) }

// wav reads the first second of a prepared recording in full scale.
func wav(folder string, k, layer int) []float64 {
	x := kit.ReadPCM(filepath.Join(folder, fmt.Sprintf("I%d-%d.wav", k, layer)))
	y := make([]float64, kit.SampleRate)
	copy(y, x)
	return kit.Scaled(y, 1./32768)
}

func layers(folder string, k int) [][]float64 {
	return kit.Map([]int{0, 1, 2}, func(i int) []float64 { return wav(folder, k, i) })
}

// source describes the prepared recordings of one instrument.
type source struct {
	outer, middle string
	roots         map[int][]int
}

func (s source) folder(scratch string, k int) string {
	if k >= 48 && k <= 83 {
		return filepath.Join(scratch, s.middle)
	}
	return filepath.Join(scratch, s.outer)
}

// unseen reports whether no layer of key k shares its original recording with
// a measured key.
func (s source) unseen(k int) bool {
	for _, o := range observedKeys {
		for i, r := range s.roots[k] {
			if s.roots[o][i] == r {
				return false
			}
		}
	}
	return true
}

// Roots returns the originally recorded key per key and layer of a library.
func Roots(library string) map[int][]int { return readSources(here("sources.json"))[library].roots }

func readSources(path string) map[string]source {
	o := kit.ReadObject(path)
	out := map[string]source{}
	for _, name := range o.Keys() {
		v := o.Object(name)
		s := source{v.Text("outer"), v.Text("middle"), map[int][]int{}}
		if v.Has("roots") {
			roots := v.Object("roots")
			for _, k := range roots.Keys() {
				s.roots[int(kit.Number(k))] = kit.Map(roots.Floats(k), func(r float64) int { return int(r) })
			}
		}
		out[name] = s
	}
	return out
}

// features returns the relative attack spectrum in six order bands and the
// loss over 600 ms, all in dB, for each layer.
func features(x [][]float64, k int) [][]float64 {
	return kit.Map(x, func(s []float64) []float64 {
		power := kit.Spectrum(s[:9600], kit.Hann(9600))
		band := make([]float64, 6)
		for i, p := range power[:2400] {
			band[sort.SearchFloat64s(orderCuts, float64(i*5)/kit.PitchHz(k))] += p
		}
		total := kit.Sum(band)
		out := kit.Map(band, func(p float64) float64 { return kit.DB10(p/total + 1e-4) })
		return append(out, kit.DB10(kit.Power(s[:9600])/(kit.Power(s[28800:38400])+1e-14)))
	})
}

// profile holds features per key, layer and feature.
type profile map[int][][]float64

// adapt predicts a full keyboard from the features of the measured keys. Only
// those enter the target side of this function. Without a fixed donor it
// returns the library closest to the observations.
func adapt(observed profile, names []string, donors map[string]profile, banks map[string]bank, donor string) (string, bank) {
	const nf = 7
	offsets := map[string][][]float64{}
	least := math.Inf(1)
	best := ""
	for _, d := range names {
		offset := kit.Matrix(3, nf)
		sum := 0.0
		for v := range 3 {
			for f := range nf {
				delta := kit.Map(observedKeys, func(k int) float64 { return observed[k][v][f] - donors[d][k][v][f] })
				offset[v][f] = kit.Median(delta)
				sum += kit.Sum(kit.Abs(delta))
			}
		}
		offsets[d] = offset
		if sum < least {
			least, best = sum, d
		}
	}
	if donor == "" {
		donor = best
	}
	result := bank{}
	for k := low; k <= high; k++ {
		if measuredKey(k) {
			continue
		}
		// The ensemble predicts a trajectory, the donor supplies coherent
		// complex poles, tuning and unison structure at this exact pitch.
		delta := kit.Matrix(3, nf)
		for v := range 3 {
			for f := range nf {
				delta[v][f] = kit.Median(kit.Map(names, func(d string) float64 {
					return donors[d][k][v][f] + offsets[d][v][f]
				})) - donors[donor][k][v][f]
			}
		}
		weight := .65 * math.Exp(-float64(nearest(k))/48)
		loss := kit.Clip(1+weight*kit.Median(kit.Column(delta, 6))/
			max(6, kit.Median(kit.Column(donors[donor][k], 6))), .75, 1.3)
		note := banks[donor][k]
		poles := kit.Map(note.List("Poles"), func(p any) any {
			o := p.(*kit.Object)
			b := sort.SearchFloat64s(orderCuts, o.Float("Hz")/kit.PitchHz(k))
			scaled := func(part string) []float64 {
				x := slices.Clone(o.Floats(part))
				for v := range x {
					x[v] *= kit.FromDB(kit.Clip(weight*delta[v][b], -5, 5))
				}
				return x
			}
			return kit.NewObject("Hz", o.Get("Hz"), "Rate", o.Float("Rate")*loss, "X", scaled("X"), "Y", scaled("Y"))
		})
		result[k] = kit.NewObject("Poles", poles, "Corr", note.Get("Corr"), "Shift", note.Get("Shift"))
	}
	return donor, result
}

// calibrate levels each key and velocity to the RMS targets at both rates.
func calibrate(exe string, b bank, targets [][]float64) {
	keys := b.keys()
	for _, r := range []struct {
		rate  int
		field string
	}{{48000, "Adjust"}, {44100, "Adjust44"}} {
		// Explicit unity prevents 44.1 kHz from inheriting the 48 kHz gain.
		for _, k := range keys {
			b[k].Set(r.field, kit.Fill(128, 1))
		}
		power := render(exe, b, r.rate, true)
		for i, k := range keys {
			gain := []float64{1}
			for v, t := range targets[i] {
				kit.Assert(power[i][v][0] > 0, "silent key %d", k)
				gain = append(gain, t/math.Sqrt(power[i][v][0]))
			}
			b[k].Set(r.field, gain)
		}
		step, worst, peak := math.Inf(1), 0., 0.
		for i, key := range render(exe, b, r.rate, true) {
			for v, s := range key {
				if v > 0 {
					step = min(step, kit.DB10(s[0]/key[v-1][0]))
				}
				worst = max(worst, math.Abs(kit.DB20(math.Sqrt(s[0])/targets[i][v])))
				peak = max(peak, s[1])
			}
		}
		fmt.Println(r.rate, "minimum step dB, maximum error dB, peak", step, worst, peak)
		kit.Assert(step > 0 && worst < .01 && peak < 1, "calibration failed")
	}
}

func build(exe string, profiles map[string]profile, banks map[string]bank, measured profile, folder string) {
	sparse := load("out/pnc-dynamics/Disk2/banks/modal.json.gz")
	kit.Assert(slices.Equal(sparse.keys(), observedKeys), "unexpected keys %v", sparse.keys())
	donor, fitted := adapt(measured, libraries, profiles, banks, upright)
	// Fold the prior study's velocity-band gains into the three anchor
	// excitations so this is a regular 144-pole Modal bank.
	for k, note := range sparse {
		gains := note.Object("Dynamics").List("Band")
		note.Delete("Dynamics")
		for _, p := range note.List("Poles") {
			pole := p.(*kit.Object)
			band := min(11, max(0, int(pole.Float("Hz")/kit.PitchHz(k)+.5)-1))
			for _, part := range []string{"X", "Y"} {
				x := pole.Floats(part)
				for i, v := range velocities {
					x[i] *= kit.Numbers(gains[v])[band]
				}
				pole.Set(part, x)
			}
		}
		fitted[k] = note
	}
	kit.Assert(len(fitted) == keyCount, "expected 88 keys")
	// Preserve the measured dynamic curves. Transfer only the broad register
	// envelope of the upright, suppressing donor key irregularities.
	rows := kit.ReadCSV("out/pnc-study/Disk2/targets.csv")
	kit.Assert(len(rows) == 18, "expected 18 targets")
	anchors := []float64{32, 80, 127}
	curves := map[int][]float64{}
	for i, k := range observedKeys {
		y := make([]float64, 3)
		for j, r := range rows[3*i : 3*i+3] {
			kit.Assert(r.Int("midi") == k && r.Int("velocity") == 30*(j+1), "unexpected target %s", kit.Encode(r, true))
			y[j] = math.Log(r.Float("attack_rms"))
		}
		curves[k] = kit.PCHIP(anchors, y, kit.Map(kit.Range(1, 128), func(v int) float64 { return float64(max(32, v)) }))
	}
	envelope := kit.Map(render(exe, banks[donor], kit.SampleRate, true), func(key [][]float64) float64 {
		return math.Log(key[79][0]) / 2
	})
	smooth := make([]float64, keyCount)
	for i := range smooth {
		smooth[i] = kit.Median(envelope[max(i-6, 0):min(keyCount, i+7)])
	}
	center := kit.Median(kit.Map(observedKeys, func(k int) float64 { return smooth[k-low] }))
	levels := kit.Matrix(keyCount, 127)
	top := math.Inf(-1)
	for i := range levels {
		for v := range levels[i] {
			if c, ok := curves[i+low]; ok {
				levels[i][v] = c[v]
			} else {
				levels[i][v] = .5*(smooth[i]-center) +
					kit.Median(kit.Map(observedKeys, func(k int) float64 { return curves[k][v] }))
			}
			top = max(top, levels[i][v])
		}
	}
	for i := range levels {
		for v := range levels[i] {
			levels[i][v] = math.Exp(levels[i][v]-top) * headroom * min(1, float64(v+1)/32)
		}
	}
	calibrate(exe, fitted, levels)
	fitted.save(filepath.Join(folder, "modal.json.gz"))
}

// fit builds the extrapolated bank or validates the method by leaving out one
// library at a time.
func fit(args []string) {
	const usage = "mx100a fit SCRATCH build|validate"
	kit.Args(args, 2, 2, usage)
	kit.Assert(args[1] == "build" || args[1] == "validate", "usage: studies %s", usage)
	folder := args[0]
	exe := filepath.Join(folder, "render")
	sources := readSources(filepath.Join(folder, "sources.json"))
	banks, profiles := map[string]bank{}, map[string]profile{}
	recordings := map[string]map[int][][]float64{}
	for _, name := range append(slices.Clone(libraries), target) {
		if name != target {
			banks[name] = libraryBank(name)
		}
		profiles[name], recordings[name] = profile{}, map[int][][]float64{}
		for _, k := range keysOf(name) {
			x := layers(sources[name].folder(folder, k), k)
			recordings[name][k] = x
			profiles[name][k] = features(x, k)
		}
	}
	if args[1] == "build" {
		build(exe, profiles, banks, profiles[target], folder)
	} else {
		validate(exe, profiles, banks, recordings, sources, folder)
	}
}

// metrics is an independent score: third-octave amplitudes over five 200 ms
// windows per layer, and the loss over 600 ms.
func metrics(x [][]float64, k int) (spectrum [][]float64, loss []float64) {
	for _, s := range x {
		level := kit.RMS(s[:9600])
		var row []float64
		for w := range 5 {
			power := kit.Spectrum(kit.Scaled(s[9600*w:9600*(w+1)], 1/level), kit.Hann(9600))
			last, sum := 0, 0.0
			for i := 4; i < 2400; i++ {
				band := int(math.Floor(3 * math.Log2(float64(i)/4)))
				if band != last {
					row = append(row, math.Sqrt(sum))
					last, sum = band, 0
				}
				sum += power[i]
			}
			row = append(row, math.Sqrt(sum))
		}
		spectrum = append(spectrum, row)
	}
	return spectrum, kit.Column(features(x, k), 6)
}

func without(names []string, name string) []string {
	return slices.DeleteFunc(slices.Clone(names), func(n string) bool { return n == name })
}

func validate(exe string, profiles map[string]profile, banks map[string]bank,
	recordings map[string]map[int][][]float64, sources map[string]source, folder string) {
	var rows [][]any
	for _, name := range libraries {
		donor, adapted := adapt(profiles[name], without(libraries, name), profiles, banks, "")
		keys := slices.DeleteFunc(adapted.keys(), func(k int) bool { return !sources[name].unseen(k) })
		type pair struct{ spectrum, loss [3]float64 }
		scores := make([][]pair, 3)
		fmt.Print(name, " ", donor, " ", len(keys))
		for b, variant := range []bank{banks[donor], adapted, banks[name]} {
			output := strikes(exe, variant.only(keys))
			scores[b] = make([]pair, len(keys))
			kit.Parallel(len(keys), 8, func(i int) {
				ref, refLoss := metrics(recordings[name][keys[i]], keys[i])
				got, gotLoss := metrics(output[i], keys[i])
				for v := range 3 {
					scores[b][i].spectrum[v] = kit.Norm(kit.Sub(ref[v], got[v])) / kit.Norm(ref[v])
					scores[b][i].loss[v] = math.Abs(refLoss[v] - gotLoss[v])
				}
			})
			s, l := 0.0, 0.0
			for _, p := range scores[b] {
				s += kit.Sum(p.spectrum[:])
				l += kit.Sum(p.loss[:])
			}
			n := float64(3 * len(keys))
			fmt.Print(" ", []string{"donor", "adapted", "full"}[b], " ", s/n, " ", l/n)
		}
		fmt.Println()
		for i, k := range keys {
			for j, v := range velocities {
				row := []any{name, donor, k, v, sources[name].roots[k][j]}
				for b := range scores {
					row = append(row, kit.Decimals(scores[b][i].spectrum[j], 6))
				}
				for b := range scores {
					row = append(row, kit.Decimals(scores[b][i].loss[j], 6))
				}
				rows = append(rows, row)
			}
		}
	}
	kit.WriteTable(filepath.Join(folder, "validation.csv"), []string{"target", "donor", "key", "velocity", "source_key",
		"baseline", "adapted", "full", "baseline_db", "adapted_db", "full_db"}, rows)
}

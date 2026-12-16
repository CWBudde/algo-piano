package physical

import (
	"fmt"
	"math"
	"math/cmplx"
	"path/filepath"
	"slices"
	"strconv"

	"gonum.org/v1/gonum/mat"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

func rounded(x []float64, n int) []float64 {
	return kit.Map(x, func(v float64) float64 { return kit.Decimals(v, n) })
}

// capacityScore compares training and withheld velocities of fits with
// different mode counts in DIR, and of the published waveguide stages.
func capacityScore(args []string) {
	kit.Args(args, 1, 1, "physical capacity-score DIR")
	scoreWaveguides()
	scoreModes(args[0])
}

// heard holds the magnitude frames of a strike and its level after a second.
type heard struct {
	frames [][]float64
	late   float64
}

func hear(x []float64) heard {
	kit.Assert(len(x) == 96000 && kit.Finite(x), "invalid strike")
	x = kit.Scaled(x, 1/kit.RMS(x[:9600]))
	var window [4096]float64
	for i := range window {
		window[i] = (1 - math.Cos(2*math.Pi*float64(i)/4096)) / 4096
	}
	h := heard{late: kit.DB20(max(1e-10, kit.RMS(x[48000:])))}
	for i := 0; i+4096 <= len(x); i += 2048 {
		h.frames = append(h.frames, kit.Map(kit.Spectrum(x[i:i+4096], window[:])[:1024], math.Sqrt))
	}
	return h
}

// distance returns spectral error, its first two frames and late level error.
func (h heard) distance(g heard) [3]float64 {
	d := make([]float64, len(h.frames))
	for i, a := range h.frames {
		d[i] = math.Sqrt(kit.Energy(kit.Sub(a, g.frames[i])) / max(.003, kit.Energy(a)))
	}
	return [3]float64{kit.Mean(d), kit.Mean(d[:2]), math.Abs(h.late - g.late)}
}

// wins counts for each measure how often the later result is lower.
func wins(a, b [][3]float64) (n [3]int) {
	for i := range a {
		for j := range n {
			if b[i][j] < a[i][j] {
				n[j]++
			}
		}
	}
	return n
}

func averages(x [][3]float64) []float64 {
	return kit.Map([]int{0, 1, 2}, func(j int) float64 {
		return kit.Mean(kit.Map(x, func(v [3]float64) float64 { return v[j] }))
	})
}

func scoreModes(root string) {
	counts := []int{48, 96, 144}
	keys := capacityKeys()
	type result struct {
		key, velocity int
		scores        [3]float64
	}
	results := map[int][]result{}
	var rows [][]any
	for _, n := range keys {
		for layer, v := range []int{32, 80, 127, 56} {
			if v == 56 && n >= 96 {
				continue
			}
			ref := kit.ReadPCM(filepath.Join(root, fmt.Sprintf("meta/src/I%d-%d.wav", n, layer)))
			source := hear(ref[:min(len(ref), 96000)])
			for _, m := range counts {
				d := source.distance(hear(kit.ReadF32(filepath.Join(root, fmt.Sprintf("%d/%d/%d.f32", m, n, v)))))
				kit.Assert(kit.Finite(d[:]), "non-finite metric")
				rows = append(rows, []any{m, n, v, d[0], d[1], d[2]})
				results[m] = append(results[m], result{n, v, d})
			}
		}
	}
	kit.WriteTable(filepath.Join(root, "errors.csv"), []string{"modes", "note", "velocity", "spectrum", "attack", "late"}, rows)
	for _, g := range []struct {
		name   string
		lo, hi int
	}{{"bass", 21, 47}, {"middle", 48, 83}, {"treble", 84, 108}, {"all", 21, 108}} {
		for _, held := range []bool{false, true} {
			values := make([][][3]float64, len(counts))
			kind := map[bool]string{false: "train", true: "hold"}[held]
			for i, m := range counts {
				for _, r := range results[m] {
					if r.key >= g.lo && r.key <= g.hi && held == (r.velocity == 56) {
						values[i] = append(values[i], r.scores)
					}
				}
				fmt.Println(g.name, kind, m, len(values[i]), rounded(averages(values[i]), 5))
			}
			fmt.Println("wins 48 to 96, 96 to 144", wins(values[0], values[1]), wins(values[1], values[2]))
		}
	}
}

func scoreWaveguides() {
	rows := kit.ReadCSV(kit.Root("scripts/kawai-dwg/results/selection.csv"))
	var stages [][][3]float64
	for _, stage := range []string{"original", "test-24", "test-48"} {
		sum := make([][3]float64, 27)
		count := 0
		for _, r := range rows {
			if n := r.Int("key"); r.Text("stage") == stage && n >= 21 && n <= 47 {
				count++
				for j, name := range []string{"Spectrum", "Attack", "Late"} {
					sum[n-21][j] += r.Float(name) / 3
				}
			}
		}
		kit.Assert(count == 81, "%s: %d strikes", stage, count)
		stages = append(stages, sum)
		fmt.Println(stage, "mean", rounded(averages(sum), 5))
	}
	for i, b := range stages[1:] {
		a := stages[i]
		gain := kit.Map([]int{0, 1, 2}, func(j int) float64 {
			return kit.Median(kit.Map(kit.Range(0, len(a)), func(k int) float64 { return a[k][j] - b[k][j] }))
		})
		fmt.Println("wins", wins(a, b), "median improvement", rounded(gain, 5))
	}
}

// contrastStart writes the published Meta Upright waveguides in the format of
// the fitters.
func contrastStart(args []string) {
	kit.Args(args, 1, 1, "physical contrast-start WORK")
	bank := kit.ReadObject(globalfit.BankPath("dwg", "meta-upright"))
	for _, n := range bank.Keys() {
		bank.Set(n, bank.Object(n).With("Spatial", true, "Contact", .72, "Split", 1./3))
	}
	kit.WriteFile(filepath.Join(kit.MakeDir(args[0]), "start.json"), kit.Encode(bank, false))
}

// forces returns the complex excitation of three layers, strings and 12
// partials.
func forces(note *kit.Object) (z [3][3][12]complex128) {
	for l, row := range note.Rows("Force") {
		kit.Assert(len(row) == 72, "unexpected excitation")
		for j := range 3 {
			for k := range 12 {
				z[l][j][k] = complex(row[24*j+2*k], row[24*j+2*k+1])
			}
		}
	}
	return z
}

// rotationError is the phase left between adjacent layers of a partial after
// the stored rotation.
func rotationError(z [3][3][12]complex128, layer, k int, angle float64) float64 {
	var inner complex128
	for j := range 3 {
		inner += cmplx.Conj(z[layer][j][k]) * z[layer+1][j][k]
	}
	return math.Abs(cmplx.Phase(inner * cmplx.Exp(complex(0, -angle))))
}

func verifyContrast(note *kit.Object) {
	for _, name := range []string{"Adjust", "Adjust44"} {
		a := note.Floats(name)
		kit.Assert(len(a) == 128 && kit.Finite(a[1:]) && slices.Min(a[1:]) > 0, "invalid %s", name)
	}
	// At 48 kHz, the raw force should already have the target anchor RMS.
	for _, v := range []int{32, 80, 127} {
		kit.Assert(math.Abs(note.Floats("Adjust")[v]-1) < 1e-4, "anchor gain at velocity %d", v)
	}
	z := forces(note)
	for l, row := range note.Rows("Rotate") {
		for k, angle := range row {
			kit.Assert(rotationError(z, l, k, angle) < 1e-8, "inconsistent rotation of partial %d", k+1)
		}
	}
}

// contrastCheck verifies the reduced solutions and prints both warm starts at
// equal budgets.
func contrastCheck(args []string) {
	kit.Args(args, 1, 1, "physical contrast-check WORK")
	minimum, anchor := math.Inf(1), 0.
	for _, s := range []struct {
		stage string
		keys  []int
	}{{"refine", []int{36, 47}}, {"attack", []int{84, 108}}} {
		for _, key := range s.keys {
			for repeat := range 2 {
				var start float64
				var costs, spectra []any
				for i, variant := range []string{"legacy", "contrasts"} {
					folder := filepath.Join(args[0], variant, s.stage, fmt.Sprintf("key-%d-%d", key, repeat))
					loss := table(filepath.Join(folder, "loss.log"))
					kit.Assert(len(loss) == 1 && len(loss[0]) == 3, "%s: unexpected loss.log", folder)
					v := numbers(loss[0])
					if i == 0 {
						start = v[1]
					}
					kit.Assert(int(v[0]) == key && v[2] <= v[1] && v[1] == start, "%s: inconsistent losses %v", folder, v)
					costs = append(costs, v[2])
					e, ok := readEvaluation(folder, []int{key})[key]
					kit.Assert(ok, "%s: level falls with velocity", folder)
					spectra = append(spectra, overLayers(e, measure(7)))
					for _, m := range e {
						anchor = max(anchor, math.Abs(m[13]))
					}
					kit.Assert(anchor <= .25, "%s: anchor error %v dB", folder, anchor)
					for _, f := range table(filepath.Join(folder, "sweep.log")) {
						minimum = min(minimum, kit.Number(f[3]))
					}
					if variant == "contrasts" {
						verifyContrast(kit.ReadObject(filepath.Join(folder, "final.json")).Object(strconv.Itoa(key)))
					}
				}
				fmt.Println(slices.Concat([]any{s.stage, key, repeat, start}, costs, spectra)...)
			}
		}
	}
	fmt.Println("minimum rise, maximum absolute anchor error (dB)", minimum, anchor)
}

// dimensions reads the ten banks of the physical models and measures isolated
// renders of the probe in memory.
func dimensions(args []string) {
	kit.Args(args, 1, 1, "physical dimensions PROBE")
	sounds := []string{"steinway", "salamander", "kawai-grand", "meta-upright", "yamaha-c3"}
	raw := kit.Output(nil, args[0], sounds...)
	const strikeLength, modelLength = 19200, 88 * 5 * 19200
	kit.Assert(len(raw) == 4*2*len(sounds)*modelLength, "unexpected probe output")
	keys := kit.Range(globalfit.Low, globalfit.Low+globalfit.KeyCount)
	et := kit.Map(keys, kit.PitchHz)
	var singular [][]float64
	var orders []int
	var angles [][]float64
	rates, slowest, fastest := 0, 0, 0
	for i, name := range sounds {
		fmt.Println(name)
		// For libraries sampled in minor thirds, exclude all shifted
		// derivatives.
		step := 1
		if name == "salamander" || name == "yamaha-c3" {
			step = 3
		}
		dwg, modal := globalfit.Bank("dwg", name), globalfit.Bank("modal", name)
		loop := func(j int) []float64 {
			return kit.Map(dwg, func(d *kit.Object) float64 { return kit.Median(kit.Column(d.Rows("Loops"), j)) })
		}
		relative := kit.Map(kit.Range(0, len(keys)), func(i int) float64 { return 1200 * math.Log2(loop(0)[i]/et[i]) })
		predict("pitch cents", relative, step)
		predict("B", kit.Map(loop(3), math.Log2), step)
		predict("loss", kit.Map(loop(1), math.Log2), step)
		predict("treble", kit.Map(loop(2), math.Log2), step)
		predict("shift cycles", kit.Map(kit.Range(0, len(keys)), func(i int) float64 { return modal[i].Floats("Shift")[0] * et[i] }), step)
		if name == "meta-upright" {
			fmt.Println("B 95-97", loop(3)[74:77])
		}
		spectra := make([][]float64, len(modal))
		kit.Parallel(len(modal), 4, func(i int) { spectra[i] = conditioning(modal[i].List("Poles")) })
		singular = append(singular, spectra...)
		for _, d := range modal {
			for _, p := range d.List("Poles") {
				r := p.(*kit.Object).Float("Rate")
				rates++
				slowest += int(kit.Number(r == .19))
				fastest += int(kit.Number(r == 145))
			}
		}
		mismatched := 0
		for _, d := range dwg {
			order, delta := spatialOrder(d)
			orders, angles = append(orders, order), append(angles, delta)
			mismatched += int(kit.Number(slices.Max(delta) > 1e-5))
		}
		fmt.Println("rotation mismatches", mismatched)
		for m, model := range []string{"dwg", "modal"} {
			start := 4 * (2*i + m) * modelLength
			brightness(kit.Float32s(raw[start:start+4*modelLength]), et, model, step, strikeLength)
		}
	}
	fmt.Println("rates", rates, slowest, fastest)
	for _, cutoff := range []float64{.01, .001, .0001} {
		weak, notes := 0, 0
		for _, sv := range singular {
			n := 0
			for _, v := range sv {
				n += int(kit.Number(v < cutoff))
			}
			weak += n
			notes += int(kit.Number(n > 0))
		}
		fmt.Println(cutoff, weak, notes)
	}
	short, missing := 0, 5280
	var last []int
	for i, k := range orders {
		short += int(kit.Number(k < 12))
		missing -= k
		if i%88 == 87 {
			last = append(last, k)
		}
	}
	fmt.Println("orders", short, missing, last)
	diff := slices.Concat(angles...)
	above := func(limit float64) (n int) {
		for _, v := range diff {
			n += int(kit.Number(v > limit))
		}
		return n
	}
	fmt.Println("rotate", len(diff), above(1e-5), above(.1), slices.Max(diff))
}

// predict compares a value with the mean of its neighbors and with the median
// of all other keys.
func predict(label string, x []float64, step int) {
	var y []float64
	for i := 0; i < len(x); i += step {
		y = append(y, x[i])
	}
	var flat, near []float64
	wins := 0
	for i := 1; i+1 < len(y); i++ {
		near = append(near, math.Abs(y[i]-(y[i+1]+y[i-1])/2))
		flat = append(flat, math.Abs(y[i]-kit.Median(slices.Concat(y[:i], y[i+1:]))))
		wins += int(kit.Number(near[i-1] < flat[i-1]))
	}
	fmt.Println(label, "flat, local, wins, n", kit.Decimals(kit.Median(flat), 4), kit.Decimals(kit.Median(near), 4), wins, len(near))
}

// conditioning returns the relative singular values of the unit-normalized
// damped exponentials of a note, over two seconds at 48 kHz and with both
// frequency signs.
func conditioning(poles []any) []float64 {
	n := len(poles)
	z := make([]complex128, n)
	seen := map[complex128]bool{}
	for i, v := range poles {
		p := v.(*kit.Object)
		z[i] = complex(-p.Float("Rate"), 2*math.Pi*p.Float("Hz"))
		seen[z[i]] = true
		kit.Assert(kit.Energy(p.Floats("X"))+kit.Energy(p.Floats("Y")) > 0, "silent mode")
	}
	kit.Assert(len(seen) == 144, "expected 144 distinct modes")
	inner := func(a, b complex128) complex128 {
		s := (cmplx.Conj(a) + b) / kit.SampleRate
		return expm1(95232*s) / expm1(s)
	}
	norm := kit.Map(z, func(v complex128) float64 { return math.Sqrt(real(inner(v, v))) })
	// Sums and differences of the conjugate pairs turn the Hermitian Gram
	// matrix into a real one with the same eigenvalues.
	gram := mat.NewSymDense(2*n, nil)
	for i := range n {
		for j := range n {
			scale := complex(1/(norm[i]*norm[j]), 0)
			a, b := inner(z[i], z[j])*scale, inner(z[i], cmplx.Conj(z[j]))*scale
			if i <= j {
				gram.SetSym(i, j, real(a+b))
				gram.SetSym(n+i, n+j, real(a-b))
			}
			gram.SetSym(i, n+j, imag(a-b))
		}
	}
	var eig mat.EigenSym
	kit.Assert(eig.Factorize(gram, false), "eigenvalues did not converge")
	values := eig.Values(nil)
	top := slices.Max(values)
	return kit.Map(values, func(v float64) float64 { return math.Sqrt(max(0, v) / top) })
}

// expm1 is exp(z)−1 without cancellation for small z.
func expm1(z complex128) complex128 {
	s, c := math.Sincos(imag(z))
	h := math.Sin(imag(z) / 2)
	return complex(math.Expm1(real(z))*c-2*h*h, math.Exp(real(z))*s)
}

// spatialOrder returns the number of partials that a waveguide can support at
// 44.1 kHz, and their rotation errors.
func spatialOrder(d *kit.Object) (order int, delta []float64) {
	hz := d.Floats("Hz")
	length := int(44100/hz[0] + .5)
	for _, k := range []string{"Adjust", "Adjust44"} {
		kit.Assert(slices.Min(d.Floats(k)[1:]) > 0, "invalid %s", k)
	}
	z, rotate := forces(d), d.Rows("Rotate")
	var active []int
	for k, f := range hz[:12] {
		if f < 19404 && 2*(k+1)+1 <= length {
			active = append(active, k)
			continue
		}
		for l := range z {
			for j := range z[l] {
				kit.Assert(z[l][j][k] == 0, "excitation of an unsupported partial")
			}
		}
	}
	for l := range 2 {
		for _, k := range active {
			delta = append(delta, rotationError(z, l, k, rotate[l][k]))
		}
	}
	return len(active), delta
}

// brightness checks level and spectral centroid of five velocities per key.
func brightness(x, et []float64, model string, step, length int) {
	const half = 9600
	bright, rise, decay := make([][]float64, 88), make([]float64, 88), make([]float64, 88)
	window := kit.Hann(half)
	anchor := 0.
	for n := range 88 {
		var rms []float64
		for v := range 5 {
			y := x[(5*n+v)*length:][:length]
			early, late := kit.Power(y[:half]), kit.Power(y[half:])
			kit.Assert(early > 0 && late > 0 && kit.Finite([]float64{early, late}), "silent strike")
			rms = append(rms, math.Sqrt(early))
			kit.Assert(v == 0 || rms[v] > rms[v-1], "level falls with velocity")
			if v == 2 {
				decay[n] = 10 * math.Log10(late/early)
			}
			weighted, sum := 0., 0.
			for i, p := range kit.Spectrum(y[:half], window) {
				weighted += p * 5 * float64(i)
				sum += p
			}
			bright[n] = append(bright[n], math.Log2(weighted/sum/et[n]))
		}
		for i, level := range []float64{.26, .55, 1} {
			anchor = max(anchor, math.Abs(kit.DB20(rms[2*i]/(level*globalfit.Headroom))))
		}
		rise[n] = bright[n][4] - bright[n][0]
	}
	fmt.Println(model, "max anchor dB", anchor)
	harder, ordered, strict := 0, 0, 0
	for _, b := range bright {
		harder += int(kit.Number(b[4] > b[0]))
		ordered += int(kit.Number(b[2] > b[0] && b[4] > b[2]))
		strict += int(kit.Number(b[1] > b[0] && b[2] > b[1] && b[3] > b[2] && b[4] > b[3]))
	}
	steps := kit.Map([]int{0, 2}, func(v int) float64 {
		return kit.Median(kit.Map(bright, func(b []float64) float64 { return b[v+2] - b[v] }))
	})
	fmt.Println(model, "brighter hard, ordered anchors, ordered five, median steps", harder, ordered, strict, steps)
	predict(model+" brightness", kit.Column(bright, 2), step)
	predict(model+" hard-soft", rise, step)
	predict(model+" decay dB", decay, step)
}

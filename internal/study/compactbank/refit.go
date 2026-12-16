package compactbank

import (
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"gonum.org/v1/gonum/mat"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const frame = 2048

// power returns the power of 1024 bins in frames centered 1024 samples apart.
func power(x []float64) [][]float64 {
	padded := make([]float64, len(x)+frame)
	copy(padded[frame/2:], x)
	window := kit.Hann(frame + 1)[:frame]
	var out [][]float64
	for i := 0; i+frame <= len(padded); i += frame / 2 {
		p := kit.Spectrum(padded[i:i+frame], window)[:frame/2]
		for j := range p {
			p[j] += 1e-20
		}
		out = append(out, p)
	}
	return out
}

// harmonic renders the fitted partials of a voice.
func harmonic(v *kit.Object) []float64 {
	y := make([]float64, v.Int("Samples"))
	hop, rate := v.Float("Hop"), v.Float("Rate")
	for _, value := range v.List("Modes") {
		m := value.(*kit.Object)
		index, controls := m.Floats("Index"), m.Rows("Controls")
		omega := 2 * math.Pi * m.Float("Hz") / rate
		for j := 1; j < len(index); j++ {
			a, b := controls[j-1], controls[j]
			start, end := index[j-1]*hop, index[j]*hop
			for i := int(start); i < min(int(end), len(y)); i++ {
				t := (float64(i) - start) / (end - start)
				s, c := math.Sincos(omega * float64(i))
				y[i] += c*(a[0]+t*(b[0]-a[0])) - s*(a[1]+t*(b[1]-a[1]))
			}
		}
	}
	return y
}

// conditional estimates the diffuse power left after the fitted carriers, with
// bounded updates to keep a few strong transients from dominating a band. It
// returns the noise amplitudes at the knots of the voice.
func conditional(ref, carrier [][]float64, v *kit.Object, bands int) [][]float64 {
	width := frame / 2 / bands
	level := kit.Matrix(len(ref), bands)
	for i := range ref {
		for b := range bands {
			bins := ref[i][b*width:][:width]
			tonal := carrier[i][b*width:][:width]
			target := kit.Map(bins, math.Log)
			l := kit.Mean(target)
			for range 8 {
				noise := math.Exp(l)
				slope, curvature := 0., 0.
				for k := range bins {
					sum := tonal[k] + noise
					g := noise / sum
					slope += kit.Clip(math.Log(sum)-target[k], -3, 3) * g
					curvature += g * g
				}
				n := float64(width)
				l -= kit.Clip(slope/n/(.02+curvature/n), -1, 1)
			}
			level[i][b] = l
		}
	}

	knots := v.Floats("Knots")
	basis := kit.Matrix(len(ref), len(knots))
	for j := range knots {
		unit := make([]float64, len(knots))
		unit[j] = 1
		for i := range basis {
			basis[i][j] = kit.Interp(float64(i), knots, unit)
		}
	}
	weights := leastSquares(basis, level)
	gain := 1.32 / (math.Sqrt(.375) * v.Float("Gain"))
	rows := kit.Map(weights, func(row []float64) []float64 {
		return kit.Map(row, func(w float64) float64 { return math.Exp(w*.5) * gain })
	})
	// Cap low-frequency onset energy at the original grouped band RMS.
	old := v.Rows("Noise")
	limit := int(math.Ceil(4000 * float64(bands) / v.Float("Rate")))
	group := len(old[0]) / bands
	for i := range min(5, len(rows)) {
		for b := range min(limit, bands) {
			rows[i][b] = min(rows[i][b], kit.RMS(old[i][b*group:][:group]))
		}
	}
	return rows
}

// leastSquares returns the minimum-norm solution, because the last knot can lie
// beyond the last frame.
func leastSquares(a, b [][]float64) [][]float64 {
	var svd mat.SVD
	kit.Assert(svd.Factorize(kit.Dense(a), mat.SVDThin), "singular values did not converge")
	var x mat.Dense
	svd.SolveTo(&x, kit.Dense(b), svd.Rank(float64(max(len(a), len(a[0])))*0x1p-52))
	rows, _ := x.Dims()
	return kit.Map(kit.Range(0, rows), func(i int) []float64 { return slices.Clone(x.RawRowView(i)) })
}

func refitStrike(path string) {
	v := kit.ReadObject(path)
	base := strings.TrimSuffix(path, ".json")
	pcm, rate, channels := kit.DecodeWAV(kit.Must(os.ReadFile(base + ".wav")))
	kit.Assert(rate == v.Int("Rate") && channels == 1 && len(pcm) == v.Int("Samples"), "expected matching mono PCM16 reference for %s", path)
	ref, carrier := power(kit.Scaled(pcm, 1./32768)), power(harmonic(v))
	for _, variant := range []string{"binary", "32", "64", "128"} {
		noise := v.Rows("Noise")
		if variant != "binary" {
			noise = conditional(ref, carrier, v, kit.Must(strconv.Atoi(variant)))
		}
		create(filepath.Join(kit.MakeDir(filepath.Dir(path), variant), filepath.Base(base)+".bin"), encodeVoice(v, noise))
	}
}

var strikeName = regexp.MustCompile(`-[012]\.json$`)

// directories parses the flags and the prepared directories of a step.
func directories(f *flag.FlagSet, args []string) []string {
	kit.Check(f.Parse(args))
	kit.Assert(f.NArg() > 0, "expected at least one prepared directory")
	return f.Args()
}

// refit fits the diffuse component of prepared strikes again and encodes CPB1
// candidates.
func refit(args []string) {
	f := flag.NewFlagSet("compact refit", flag.ContinueOnError)
	workers := f.Int("workers", 4, "parallel fits")
	for _, dir := range directories(f, args) {
		files := slices.DeleteFunc(kit.Must(filepath.Glob(filepath.Join(dir, "*.json"))), func(p string) bool { return !strikeName.MatchString(p) })
		kit.Assert(len(files) > 0, "no fitted strikes in %s", dir)
		kit.Parallel(len(files), *workers, func(i int) { refitStrike(files[i]) })
		fmt.Println(filepath.Base(dir), len(files))
	}
}

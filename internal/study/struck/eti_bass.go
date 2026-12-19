package struck

import (
	"archive/zip"
	"fmt"
	"math"
	"math/cmplx"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"gonum.org/v1/gonum/mat"
)

// Fixed-pole least squares for the actual rendered waveform. Compute the
// Gram matrix once per key. Each pair of real oscillators needs only the
// sum and difference frequencies, including the squared onset window.
func etiGram(modes []gapMode, n int) *mat.Cholesky {
	rise := gapRender([]gapMode{{z: 1}}, min(n, 768), false)
	sum := func(rate, hz float64) complex128 {
		logStep := complex(-rate/sr, 2*math.Pi*hz/sr)
		step := cmplx.Exp(logStep)
		z, v := complex(1., 0), complex(0., 0)
		for _, w := range rise {
			v += complex(w*w, 0) * z
			z *= step
		}
		if step == 1 {
			return v + complex(float64(n-len(rise)), 0)
		}
		return v + z*(1-cmplx.Exp(logStep*complex(float64(n-len(rise)), 0)))/(1-step)
	}
	g := mat.NewSymDense(2*len(modes), nil)
	for i, a := range modes {
		for j, b := range modes[:i+1] {
			d := sum(a.rate+b.rate, a.hz-b.hz)
			s := sum(a.rate+b.rate, a.hz+b.hz)
			g.SetSym(2*i, 2*j, real(d+s)/2)
			g.SetSym(2*i+1, 2*j+1, real(d-s)/2)
			g.SetSym(2*i, 2*j+1, imag(d-s)/2)
			g.SetSym(2*i+1, 2*j, -imag(d+s)/2)
		}
	}
	for i := range 2 * len(modes) {
		g.SetSym(i, i, g.At(i, i)+.002)
	}
	var chol mat.Cholesky
	kit.Assert(chol.Factorize(g), "singular modal basis")
	return &chol
}

// Only excitation changes. The target recording is used here, so this is
// a reconstruction control, never a held-out prediction.
func etiProject(chol *mat.Cholesky, modes []gapMode, x []float64) []gapMode {
	y := kit.Scaled(x, 1/kit.RMS(x[:opening]))
	for i, w := range gapRender([]gapMode{{z: 1}}, 768, false) {
		y[i] *= w
	}
	rhs := make([]float64, 2*len(modes))
	for i, m := range modes {
		step := cmplx.Rect(math.Exp(-m.rate/sr), -2*math.Pi*m.hz/sr)
		z, v := complex(1., 0), complex(0., 0)
		for _, a := range y {
			v += complex(a, 0) * z
			z *= step
		}
		rhs[2*i], rhs[2*i+1] = real(v), imag(v)
	}
	var coeff mat.VecDense
	kit.Check(chol.SolveVecTo(&coeff, mat.NewVecDense(len(rhs), rhs)))
	out := slices.Clone(modes)
	for i := range out {
		out[i].z = complex(coeff.AtVec(2*i), coeff.AtVec(2*i+1))
	}
	return out
}

func etiCombine(magnitude, phase []gapMode) []gapMode {
	out := slices.Clone(magnitude)
	for i := range out {
		out[i].z = cmplx.Rect(cmplx.Abs(magnitude[i].z), cmplx.Phase(phase[i].z))
	}
	return out
}

func etiBass(args []string) {
	method := ""
	if len(args) == 5 {
		switch args[0] {
		case "split", "phase", "coherence", "trajectory", "attack", "transient", "group":
			method, args = args[0], args[1:]
		}
	}
	kit.Args(args, 4, 4, "eti-bass [split|phase|coherence|trajectory|attack|transient|group] ZIP FITDIR MIDI NEW.csv")
	heldOnly := method != ""
	coherent := method == "coherence" || method == "trajectory" || method == "attack" || method == "transient" || method == "group"
	z := kit.Must(zip.OpenReader(args[0]))
	defer func() { kit.Check(z.Close()) }()
	k := kit.Must(strconv.Atoi(args[2]))
	kit.Assert(k >= 28 && k <= 47, "expected bass MIDI 28..47")
	takes := etiCatalog(&z.Reader)[k]
	j := etiFullJob(k)
	var anchors [][]gapMode
	for i := range j.ranks {
		modes := loadGapRoot(k, kit.PitchHz(k), i, j.path(args[1])).modes
		kit.Assert(len(modes) == 144, "expected 144 modes")
		anchors = append(anchors, modes)
	}
	const n = 6 * sr
	read := func(r int) []float64 {
		t := takes[r-1]
		x := t.decode(filepath.Dir(args[3]), sr)
		kit.Assert(len(x) >= n, "short bass strike %s", t.file.Name)
		return slices.Clone(x[:n])
	}
	var projected [43][]gapMode
	var audio [43][]float64
	if !heldOnly {
		chol := etiGram(anchors[0], n)
		for r := 1; r <= 42; r++ {
			audio[r] = read(r)
			projected[r] = etiProject(chol, anchors[0], audio[r])
		}
	}
	var alignments []etiAlignment
	var predictors []func(float64) []float64
	if method == "phase" || coherent {
		for i := 1; i < len(anchors); i++ {
			f := kit.PitchHz(k)
			a := etiAlign(anchors[i-1], anchors[i], f)
			if coherent {
				c := a.coherence()
				var render func(float64) []float64
				switch method {
				case "group":
					render = c.groupRenderer(n)
				case "transient":
					render = c.transientRenderer(n)
				case "attack":
					render = c.attackRenderer(n)
				default:
					render = c.renderer(n, method == "trajectory")
				}
				predictors = append(predictors, render)
				jump := func(x, y []gapMode) gapErrors {
					return gapMeasure(gapRender(x, n, false)).compare(gapMeasure(gapRender(y, n, false)))
				}
				base := jump(a.lo, a.hi)
				mid := gapMeasure(render(math.Nextafter(.5, 0))).compare(gapMeasure(render(.5)))
				_, fund := c.fallback[1]
				fmt.Printf("midpoint %d %d %d %t %d %.6f %.6f %.6f %.6f %.6f %.6f\n", k, j.ranks[i-1], j.ranks[i], fund, len(c.fallback), base.spectral, base.attack, base.envelope, mid.spectral, mid.attack, mid.envelope)
				continue
			}
			alignments = append(alignments, a)
			fmt.Printf("MIDI %d ranks %d-%d lag %.3f ms fundamental degrees at 0/1/3/5 s %.3f %.3f %.3f %.3f\n", k, j.ranks[i-1], j.ranks[i], 1000*a.delay, a.fundamentalDrift(f, 0), a.fundamentalDrift(f, 1), a.fundamentalDrift(f, 3), a.fundamentalDrift(f, 5))
		}
	}
	rows := [][]string{strings.Fields("key rank method spectral_pct attack_pct envelope_db filename")}
	for r := 1; r <= 42; r++ {
		i, anchor := slices.BinarySearch(j.ranks, r)
		if heldOnly && anchor {
			continue
		}
		if heldOnly {
			audio[r] = read(r)
		}
		ref := gapMeasure(audio[r])
		audio[r] = nil
		scoreAudio := func(method string, x []float64) {
			e := ref.compare(gapMeasure(x))
			v := e.spectral + e.attack + e.envelope
			kit.Assert(!math.IsNaN(v) && !math.IsInf(v, 0), "invalid score")
			rows = append(rows, strings.Fields(fmt.Sprintf("%d %d %s %.6f %.6f %.6f %s", k, r, method, e.spectral, e.attack, e.envelope, filepath.Base(takes[r-1].file.Name))))
		}
		score := func(method string, m []gapMode) { scoreAudio(method, gapRender(m, n, false)) }
		if anchor {
			score("training", anchors[i])
			continue
		}
		l, h := j.ranks[i-1], j.ranks[i]
		t := float64(r-l) / float64(h-l)
		if coherent {
			scoreAudio(method, predictors[i-1](t))
			continue
		}
		blend := etiBlend(anchors[i-1], anchors[i], t, true)
		near := anchors[i-1+int(math.Round(t))]
		if method == "phase" {
			a := alignments[i-1]
			score("lag", a.blend(t, false))
			score("lag-harmonic", a.blend(t, true))
			continue
		}
		if method == "split" {
			score("magnitude-only", etiCombine(blend, near))
			score("phase-only", etiCombine(near, blend))
			continue
		}
		score("polar", blend)
		score("complex", etiBlend(anchors[i-1], anchors[i], t, false))
		score("nearest", near)
		score("target", projected[r])
		for _, polar := range []bool{true, false} {
			name := "complex"
			if polar {
				name = "polar"
			}
			score("wide-"+name, etiBlend(projected[l], projected[h], t, polar))
			score("adjacent-"+name, etiBlend(projected[r-1], projected[r+1], .5, polar))
		}
	}
	writeGapCSV(args[3], rows)
	fmt.Println("diagnosed MIDI", k)
}

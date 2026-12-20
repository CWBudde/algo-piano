package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Reuse the fit-gap windows, including their median over training folds.
// Keep the remaining high bins separate to bound missed upper partials.
const (
	softLow = iota
	softH1
	softUpper
	softHigh
	softOther
	softBands
)

type softMask [1024]int
type softEnergy [softBands]float64

func softBins(folds []calibration) softMask {
	var bins softMask
	hz := kit.Median(kit.Map(folds, func(c calibration) float64 { return c.Hz }))
	for i, h := range gapBins(folds) {
		f := float64(i) * frames / 4096
		switch {
		case h == 1:
			bins[i] = softH1
		case h >= 2:
			bins[i] = softUpper
		case f < 1200:
			bins[i] = softLow
		case f >= 1.5*hz:
			bins[i] = softHigh
		default:
			bins[i] = softOther
		}
	}
	return bins
}

func (bins *softMask) energy(x []float64) (e softEnergy) {
	for i, v := range x {
		e[bins[i]] += v * v
	}
	return e
}

// Divide the squared residual by the same denominator in every band.
// Contributions then sum to the original (unsquared) frame distance.
// Within H1 separate changes of norm from redistribution among bins.
func (bins *softMask) parts(ref, y []float64) (parts softEnergy, level float64) {
	d := kit.Sub(y, ref)
	scale := kit.Norm(d) * max(1, kit.Norm(ref))
	if scale == 0 {
		return parts, 0
	}
	parts = bins.energy(d)
	for i := range parts {
		parts[i] /= scale
	}
	delta := math.Sqrt(bins.energy(y)[softH1]) - math.Sqrt(bins.energy(ref)[softH1])
	return parts, delta * delta / scale
}

func TestSoftTrebleParts(t *testing.T) {
	bins := softBins([]calibration{{Hz: 2800}})
	if bins[32] != softLow || bins[239] != softH1 || bins[478] != softUpper || bins[410] != softHigh || bins[185] != softOther {
		t.Fatal("wrong bands")
	}
	ref := make([]float64, len(bins))
	ref[239] = 2
	for _, j := range []int{32, 239, 240, 478, 410, 185} {
		y := make([]float64, len(bins))
		y[j] = 2
		p, l := bins.parts(ref, y)
		total := 0.
		for _, x := range p {
			total += x
		}
		if math.Abs(total-kit.Norm(kit.Sub(y, ref))/2) > 1e-12 || (j == 240 && (l != 0 || p[softH1] == 0)) || (j != 240 && math.Abs(l-p[softH1]) > 1e-12) {
			t.Fatal(j, p, l)
		}
	}
}

var softViews = []string{"mono", "power", "left", "right"}

// The benchmark normalizes using the complete first 200 ms, even though
// the first Hann frame has a null at onset. Retain the timing and broad
// frequency content of that energy without changing the scoring window.
func softAttack(out *strings.Builder, key int, name string, channels ...[]float64) {
	var total, first, low, high, sub float64
	var power [9600]float64
	const size = 16384
	for _, x := range channels {
		total += kit.Energy(x[:9600])
		first += kit.Energy(x[:480])
		for i, v := range x[:9600] {
			power[i] += v * v
		}
		for i, z := range kit.RFFT(x[:9600], size) {
			e := real(z)*real(z) + imag(z)*imag(z)
			if i != 0 && i != size/2 {
				e *= 2
			}
			hz := float64(i) * frames / size
			if hz < 1200 {
				low += e / size
				if hz < 155 {
					sub += e / size
				}
			} else if hz >= 12000 {
				high += e / size
			}
		}
	}
	var peak, acc, sum float64
	var start, end int
	for i, p := range power {
		acc += p
		if i >= 480 {
			acc -= power[i-480]
		}
		peak = max(peak, acc)
		sum += p
		if sum < .05*total {
			start = i + 1
		}
		if sum < .95*total {
			end = i + 1
		}
	}
	fmt.Fprintf(out, "%d,%s,%.12g,%.12g,%.12g,%.12g,%.12g,%.12g\n", key, name, first/total, peak/total, float64(end-start)/48, sub/total, low/total, high/total)
}

func TestSoftTrebleAttack(t *testing.T) {
	// A delayed 10 ms rectangular pulse has no energy in the first
	// 10 ms, but its peak window contains all of it in either polarity.
	x := make([]float64, 9600)
	for i := 960; i < 1440; i++ {
		x[i] = 1
	}
	var out strings.Builder
	softAttack(&out, 98, "power", x, kit.Scaled(x, -1))
	if !strings.HasPrefix(out.String(), "98,power,0,1,9,") {
		t.Fatal(out.String())
	}
}

// Match the benchmark crop and gains. Apply the same gain to the quiet
// windows as to the strike, preserving the contrast with the background.
func softSource(k int, bins *softMask, target multiTarget, log, attack *strings.Builder) [4][][]float64 {
	path := iowaPath(os.Getenv("IOWA_DIR"), os.Getenv("IOWA_CENTRAL"), k, 0)
	raw, mid, start := iowaStrike(path, k, 0)
	kit.Assert(start >= 4096 && start+7*frames/2 <= len(mid), "missing background windows for %d", k)
	left, right := make([]float64, len(mid)), make([]float64, len(mid))
	for i := range mid {
		left[i], right[i] = raw[2*i], raw[2*i+1]
	}
	softAttack(attack, k, "mono", mid[start:])
	softAttack(attack, k, "power", left[start:], right[start:])
	gain := 1 / math.Sqrt((kit.Power(left[start:start+9600])+kit.Power(right[start:start+9600]))/2)
	var views [4][][]float64
	for _, s := range []struct {
		name      string
		offset, n int
	}{{"before", -4096, 4096}, {"strike", 0, frames}, {"after", 5 * frames / 2, frames}} {
		i := start + s.offset
		spectra := func(x []float64) [][]float64 {
			return globalfit.FrameSpectra(kit.Scaled(x[i:i+s.n], 1/kit.RMS(x[start:start+9600])))
		}
		power := scaledChannelSpectra(left[i:i+s.n], right[i:i+s.n], gain)
		v := [4][][]float64{spectra(mid), power, spectra(left), spectra(right)}
		if s.name == "strike" {
			views = v
			for j, x := range v[0] {
				kit.Assert(slices.Equal(x, target.Mono[j]) && slices.Equal(v[1][j], target.Power[j]), "source mismatch")
			}
		}
		for m, rows := range v {
			for j, x := range rows {
				e := bins.energy(x)
				peak := slices.Index(x, slices.Max(x))
				fmt.Fprintf(log, "%d,%s,%s,%d,%d,%.12g,%.12g,%.12g,%.12g,%.12g\n", k, softViews[m], s.name, j, peak, e[0], e[1], e[2], e[3], e[4])
			}
		}
	}
	return views
}

func TestSoftTrebleReplay(t *testing.T) {
	out := os.Getenv("SOFT_OUT")
	if out == "" {
		t.Skip("offline replay of saved treble fits")
	}
	data, _, _ := multiData(t)
	var src, scores, attack strings.Builder
	fmt.Fprintln(&attack, "key,signal,first_10ms,peak_10ms,span90_ms,below_155,below_1200,above_12000")
	fmt.Fprintln(&src, "key,view,window,frame,peak_bin,low,h1,upper,high,other")
	fmt.Fprintln(&scores, "run,steps,key,fold,solver,view,frame,low,h1,upper,high,other,h1_level,model_low,model_h1,model_upper")
	masks := map[int]*softMask{}
	refs := map[int][4][][]float64{}
	for _, k := range []int{98, 101} {
		var folds []calibration
		for _, c := range data.Seed {
			if c.Key == k {
				folds = append(folds, c)
			}
		}
		bins := softBins(folds)
		masks[k] = &bins
		refs[k] = softSource(k, &bins, data.Targets[k][0], &src, &attack)
	}
	for _, run := range []struct {
		name, dir string
		mode      multiSearch
	}{{"fixed", os.Getenv("SOFT_FIXED"), fixedProtocol}, {"regularized", os.Getenv("SOFT_REGULARIZED"), regularizedProtocol}} {
		if run.dir == "" {
			t.Fatal("need both private multistart directories")
		}
		parent := campaignHash(data)
		for n, stage := range fixedStages {
			fit := run.mode.load(run.dir, n, parent)
			multiCheck(t, data.Seed, fit)
			parent = campaignHash(fit)
			if n < 5 {
				continue
			}
			primary := run.mode == fixedProtocol && stage == "steps-248"
			for _, row := range fit.Best {
				c := row.Key
				bins := masks[c.Key]
				if bins == nil || (!primary && c.Held != 32) {
					continue
				}
				reference := primary && c.Held == 32
				for j, solver := range []string{"modal", "dwg"} {
					signal := c.Render(32, j == 1)
					if reference {
						softAttack(&attack, c.Key, solver, signal)
					}
					y := decaySpectra(signal)
					for m, ref := range refs[c.Key] {
						if m >= 2 && !reference {
							continue
						}
						for i, x := range ref {
							p, l := bins.parts(x, y[i])
							e := bins.energy(y[i])
							fmt.Fprintf(&scores, "%s,%s,%d,%d,%s,%s,%d,%.12g,%.12g,%.12g,%.12g,%.12g,%.12g,%.12g,%.12g,%.12g\n", run.name, strings.TrimPrefix(stage, "steps-"), c.Key, c.Held, solver, softViews[m], i, p[0], p[1], p[2], p[3], p[4], l, e[0], e[1], e[2])
						}
					}
				}
			}
		}
	}
	kit.Check(os.WriteFile(filepath.Join(out, "source.csv"), []byte(src.String()), 0600))
	kit.Check(os.WriteFile(filepath.Join(out, "attack.csv"), []byte(attack.String()), 0600))
	kit.Check(os.WriteFile(filepath.Join(out, "scores.csv"), []byte(scores.String()), 0600))
}

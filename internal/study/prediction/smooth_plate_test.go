package main

import (
	"fmt"
	"math"
	"math/cmplx"
	"os"
	"runtime"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/coupling"
)

// Does the computed plate drain energy from the right notes? Its resonances
// are as dense and as strong on average as those of a grand, but their
// frequencies are not measured. A note that happens to lie on one fades
// much faster than its neighbours. The plate has one at 195 Hz, next to the
// fundamental of 55 at 196 Hz.
//
// An early look at the 28 plain keys from 43 to 88 found no relation between
// the fade of a fundamental in the recordings and the one that the plate
// gives to wires moving together. That look suggested this test. It used the
// fits with the present plate and no other plate.
//
// If nobody knows where the resonances lie, the best guess is their average.
// Compare three plates:
//
//	present  sharp resonances where the earlier studies put them
//	smooth   the same, each plateWide spacings wide, so that none stands out
//	moved    sharp ones, all higher by half their spacing
//
// Nothing is fitted to choose between them. The mean loss to the plate stays
// the same. moved shows what another arbitrary arrangement does.
//
// Strings and hammer of each key follow with the same effort and random
// numbers for each plate. The soundboard that radiates the sound stays the
// present one. Both were fitted with the present plate, which favours it.
//
// The rules were fixed before the first fit with another plate.
//
//  1. smooth is better if its mean over 28 keys, both fits and three dynamics
//     is at least plateGain below that of present.
//  2. This must hold in direction for the 13 fresh and the 15 known keys, and
//     in both fits.
//  3. It must not be luck. smooth must also be better than moved.
//  4. All settings with smooth keep the limits of level and velocity.
//
// All four must hold. Key 55 and the fades are reported and decide nothing.
const (
	plateGain   = .01
	plateWide   = 2
	plateRounds = 400
	plateChains = 8
)

const plateSpacing = 1 / .057 // Hz, as in plateSpec.build

var plateArms = []string{"present", "smooth", "moved"}

func plateOf(arm string) mobilityBoard {
	b := gaugeBoard(mobilityPlates[0].board())
	b.Modes = slices.Clone(b.Modes)
	for j := range b.Modes[:80] { // the rest are bins without own resonances
		m := &b.Modes[j]
		switch arm {
		case "present":
		case "smooth":
			m.Loss = max(m.Loss, math.Pi*plateWide*plateSpacing)
		case "moved":
			m.Hz += plateSpacing / 2
		default:
			panic("plate arm")
		}
	}
	return b
}

// with replaces the plate under all keys.
func (p speedPanel) with(b mobilityBoard) speedPanel {
	p.b, p.shape = b, nil
	for _, k := range p.keys {
		p.shape = append(p.shape, b.Shapes[k.Key])
	}
	return p
}

// plateFade is the fade in dB/s that the plate gives to three wires moving
// together at hz.
func plateFade(b mobilityBoard, key int, hz float64) float64 {
	f := kit.PitchHz(key)
	return 20 / math.Ln10 * 4 * f * f * coupling.ScaleMass(key) * real(b.response(key, key, hz))
}

// plateRecorded is the fade of a partial over one second in dB/s, by a line
// through its level, and this level.
func plateRecorded(z [][]float64, hz, width float64) (fade, energy float64) {
	var x, y []float64
	for i := 1; i < 22; i++ {
		var s float64
		for j, a := range z[i] {
			if math.Abs(float64(j)*48000/4096-hz) < width {
				s += a * a
			}
		}
		energy += s
		x, y = append(x, float64(i)*2048/48000), append(y, kit.DB10(s+1e-9))
	}
	var xy, xx float64
	mx, my := kit.Mean(x), kit.Mean(y)
	for i := range x {
		xy += (x[i] - mx) * (y[i] - my)
		xx += (x[i] - mx) * (x[i] - mx)
	}
	return -xy / xx, energy
}

type plateFit struct {
	freshFit
	from *threeFit
	arm  string
}

// plateLoad prepares the fits that keep selects by their number.
func plateLoad(in lawInput, d multiInput, keep func(n int) bool) (out []plateFit) {
	n := 0
	for _, held := range heightsSplits {
		for _, key := range benchKeys() {
			var from freshFit
			for _, arm := range plateArms {
				n++
				if !keep(n - 1) {
					continue
				}
				if from.threeFit == nil {
					from = benchWhole(in, d, key, held)
				}
				x := plateFit{from, from.threeFit, arm}
				g, s := *from.threeFit, *from.secondFit
				b := plateOf(arm)
				g.secondFit, g.plate, g.name = &s, &b, "plate-"+arm
				s.run.panel = s.run.panel.with(b)
				p := s.run.panel
				s.run.support = coupling.NewSupport(p.keys, s.run.index, p.b.Modes, p.shape, 120, p.mass)
				s.body = newSecondBody(p, s.run.index, s.run.support)
				x.threeFit = &g
				out = append(out, x)
			}
		}
	}
	return out
}

// TestSmoothPlateFit lets strings and hammer follow. REFIT_SHARD=i/n assigns
// every nth of 168 fits to one process. Finished fits are kept.
func TestSmoothPlateFit(t *testing.T) {
	if os.Getenv("REFIT_SHARD") == "" {
		t.Skip("offline fit")
	}
	in, d := lawData(t)
	var shard, shards int
	kit.Must(fmt.Sscanf(os.Getenv("REFIT_SHARD"), "%d/%d", &shard, &shards))
	for _, f := range plateLoad(in, d, func(n int) bool { return n%shards == shard }) {
		if kit.Exists(f.path(in.dir)) {
			continue
		}
		chains := benchChains(f.from, in.dir)
		kit.Assert(len(chains) == plateChains, "plate chains")
		old := chains[0].objective()
		start := make([]float64, len(chains))
		kit.Parallel(len(chains), runtime.GOMAXPROCS(0), func(i int) {
			c := chains[i].clone()
			w := f.worker(&c)
			w.score(&c, nil)
			c.Touch[0] = c.excess() <= omitTol && w.smooth(&c, nil)
			w.close()
			c.Tried, c.Accepted = 0, 0
			start[i] = c.objective()
			chains[i] = f.climb(f.numbers(9, i), plateRounds, c)
		})
		kit.Assert(f.arm != "present" || math.Abs(start[0]-old) < 1e-6, "plate start")
		limitsSave(f.path(in.dir), threeState{len(f.stages()), chains})
		best := &chains[threeOrder(chains)[0]]
		t.Logf("%s %d %d: %.5f -> %.5f, passes %v", f.name, f.run.Key, f.run.Held, start[0], best.objective(), omitPasses(&best.lawChain))
	}
}

// TestSmoothPlateVerify solves the best chain of every fit directly.
func TestSmoothPlateVerify(t *testing.T) {
	if os.Getenv("PLATE_VERIFY") == "" {
		t.Skip("offline scores")
	}
	in, d := lawData(t)
	fits := plateLoad(in, d, func(int) bool { return true })
	ledger, scores, fades := make([]string, len(fits)), make([]string, len(fits)), make([]string, len(fits))
	kit.Parallel(len(fits), runtime.GOMAXPROCS(0), func(n int) {
		f := fits[n]
		ledger[n], scores[n] = f.rows(f.in, f.d)
		if f.arm != "present" || f.run.Held != heightsSplits[0] {
			return
		}
		k := benchChains(f.from, in.dir)[0].Keys[0].X.K
		for m := 1; m <= 4; m++ {
			hz := k.Hz * float64(m) * math.Sqrt((1+k.B*float64(m*m))/(1+k.B))
			var fade, energy float64
			for l := range grandGrid {
				x, e := plateRecorded(f.refs[l].power, hz, min(60, .45*k.Hz))
				fade, energy = fade+x/3, energy+e/3
			}
			fades[n] += fmt.Sprintf("%d,%d,%.6g,%.6g,%.6g", k.Key, m, hz, kit.DB10(energy), fade)
			for _, arm := range plateArms {
				fades[n] += fmt.Sprintf(",%.6g", plateFade(plateOf(arm), k.Key, hz))
			}
			fades[n] += "\n"
		}
	})
	feltWrite(in.dir, "plate-chains", threeColumns, ledger)
	feltWrite(in.dir, "plate-scores", threeScores, scores)
	feltWrite(in.dir, "plate-fades", "Key,Partial,Hz,Level,Recorded,Present,Smooth,Moved", fades)
}

func TestSmoothPlate(t *testing.T) {
	present, smooth, moved := plateOf("present"), plateOf("smooth"), plateOf("moved")
	if want := gaugeBoard(mobilityPlates[0].board()); !slices.Equal(want.Modes, present.Modes) {
		t.Fatal("present plate")
	}
	// The mean loss stays, but no note stands out.
	mean := func(b mobilityBoard) (sum float64) {
		for key := 43; key <= 88; key++ {
			for hz := 150.; hz < 1300; hz++ {
				sum += real(b.response(key, key, hz)) / (46 * 1150)
			}
		}
		return
	}
	peak := func(b mobilityBoard) (top float64) {
		for key := 43; key <= 60; key++ {
			var x []float64
			for hz := 150.; hz < 600; hz++ {
				x = append(x, real(b.response(key, key, hz)))
				if x[len(x)-1] <= 0 {
					t.Fatal("active plate")
				}
			}
			top = max(top, slices.Max(x)/kit.Mean(x))
		}
		return
	}
	a, b, c := mean(present), mean(smooth), mean(moved)
	if math.Abs(b/a-1) > .1 || math.Abs(c/a-1) > .1 {
		t.Fatal(a, b, c)
	}
	if x, y := peak(present), peak(smooth); !(y < .5*x) {
		t.Fatal(x, y)
	}
	if x, y := plateFade(present, 55, 196), plateFade(smooth, 55, 196); !(x > 2*y && y > 0) {
		t.Fatal(x, y)
	}
	if cmplx.Abs(smooth.response(55, 60, 200)-smooth.response(60, 55, 200)) > 1e-15 {
		t.Fatal("reciprocity")
	}
	// A steady fade is read back.
	z := make([][]float64, 22)
	for i := range z {
		z[i] = make([]float64, 2049)
		z[i][17] = math.Pow(10, -20*float64(i)*2048/48000/20)
	}
	if x, _ := plateRecorded(z, 200, 30); math.Abs(x-20) > 1e-3 {
		t.Fatal(x)
	}
}

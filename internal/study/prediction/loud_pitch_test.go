package main

import (
	"fmt"
	"math"
	"math/cmplx"
	"os"
	"runtime"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/coupling"
)

// Does a loud note start sharp and settle, as the tension of its strings
// predicts? In own_strings_test.go loudness seemed to change the strings. A
// string that vibrates widely is longer and so tighter. Its pitch rises with
// the energy of the vibration and falls back as the note fades. The model
// leaves this out. No fit is needed to look for it.
//
// Compare the fundamental of two strikes on one key. Strings of fixed tension
// beat alike at any loudness, and the phase between both strikes stays or
// moves evenly if the tuning drifted between the recordings. The glide of a
// strike is how much sharper it is than pp early on, less the same later. A
// constant difference in tuning cancels.
//
// Measure all plain development keys. Predict the glide from the energy of
// the first two partials in the fits of three_dynamics_test.go to all three
// dynamics, the measures of the strings and steel, with nothing fitted. The
// fundamental counts one and a half times for itself, because its own tension
// swings along with it. The same fits show the glide that linear strings
// produce because the hammer strikes the three wires differently.
//
// Loudness raises the tension as predicted if
//
//  1. the glide at ff is positive on at least pitchKeys of the 18 keys, which
//     chance gives in 5% of cases,
//  2. the median glide of mf over all keys lies between zero and that of ff,
//  3. on the nine keys from 60 to 84 the median glide at ff, less that of
//     linear strings, is pitchLeast to pitchMost times the predicted one.
//
// The rule was fixed before the first measurement.
const (
	pitchKeys   = 13
	pitchLeast  = .25
	pitchMost   = 2.
	pitchFrom   = 480 // samples after the crop begins
	pitchEarly  = 40  // steps of tonesHop, 0.2 s
	pitchLater  = 90  // the later part begins
	pitchLatest = 180
)

var pitchPlain = []int{43, 46, 50, 53, 57, 60, 62, 64, 67, 70, 73, 76, 81, 84, 88, 93, 98, 101}

// pitchBand is the fundamental in all channels, one row per step.
func pitchBand(hz float64, channels ...[]float64) [][]complex128 {
	w := kit.Hann(tonesWindow)
	out := make([][]complex128, pitchLatest+1)
	for i := range out {
		at := pitchFrom + i*tonesHop
		for _, x := range channels {
			var z complex128
			for j, a := range w {
				z += cmplx.Rect(a*x[at+j], -2*math.Pi*hz*float64(at+j)/frames)
			}
			out[i] = append(out[i], z)
		}
	}
	return out
}

// pitchGlide is in cents. Steps count by how alike both microphones are.
func pitchGlide(hz float64, loud, soft [][]complex128) float64 {
	turn := func(from, to int) float64 {
		cross := func(i int) complex128 {
			return inner(soft[i], loud[i]) / complex(math.Sqrt(real(inner(soft[i], soft[i]))*real(inner(loud[i], loud[i]))), 0)
		}
		var sum complex128
		for i := from; i < to; i++ {
			sum += cross(i+1) * cmplx.Conj(cross(i))
		}
		return cmplx.Phase(sum) / (2 * math.Pi) * frames / tonesHop
	}
	return 1200 / math.Ln2 * (turn(0, pitchEarly) - turn(pitchLater, pitchLatest)) / hz
}

// pitchStretch is the glide in cents of the mean tension for a course of
// energy in one wire. Each step covers the same window as pitchBand.
func pitchStretch(key int, hz float64, energy func(sample int) float64) float64 {
	mean := func(from, to int) float64 {
		var sum float64
		for i := from; i <= to; i++ {
			sum += energy(pitchFrom+i*tonesHop+tonesWindow/2) / float64(to-from+1)
		}
		return sum
	}
	return 1200 / math.Ln2 * coupling.ScaleStretch(key, hz) * (mean(0, pitchEarly) - mean(pitchLater, pitchLatest))
}

// pitchTake reads one second of a recording in both microphones.
func pitchTake(d multiInput, k, l int) (left, right []float64) {
	kit.Assert(!campaignExclude(k), "pitch key")
	raw, mid, start := iowaStrike(iowaPath(os.Getenv("IOWA_DIR"), os.Getenv("IOWA_CENTRAL"), k, l), k, l)
	// It must be the recording behind the reference.
	for i, z := range globalfit.FrameSpectra(kit.Scaled(mid[start:start+frames], 1/kit.RMS(mid[start:start+9600]))) {
		kit.Assert(kit.Norm(kit.Sub(z, d.Targets[k][l].Mono[i])) < 1e-6*kit.Norm(z), "pitch source %d %d", k, l)
	}
	for i := start; i < start+frames; i++ {
		left, right = append(left, raw[2*i]), append(right, raw[2*i+1])
	}
	return
}

// TestLoudPitchPartials was added after the result and decides nothing. A
// tighter string raises all partials by the same interval. A different
// mixture of the wires moves each partial in its own way. A glide that is not
// the same in both microphones is no property of the strings alone.
func TestLoudPitchPartials(t *testing.T) {
	in, d := lawData(t)
	kit.Assert(os.Getenv("IOWA_DIR") != "", "needs the original recordings")
	at := map[int]calibration{}
	for _, x := range in.x {
		at[x.K.Key] = x.K
	}
	rows := make([]string, len(pitchPlain))
	kit.Parallel(len(rows), 4, func(n int) {
		k := at[pitchPlain[n]]
		var x [3][2][]float64
		for l := range grandGrid {
			x[l][0], x[l][1] = pitchTake(d, k.Key, l)
		}
		for h := 1; h <= 4; h++ {
			hz := k.Hz * float64(h) * math.Sqrt((1+k.B*float64(h*h))/(1+k.B))
			for side, channels := range [][]int{{0, 1}, {0}, {1}} {
				var band [3][][]complex128
				for l := range band {
					var y [][]float64
					for _, c := range channels {
						y = append(y, x[l][c])
					}
					band[l] = pitchBand(hz, y...)
				}
				rows[n] += fmt.Sprintf("%d,%d,%s,%.5g,%.5g\n", k.Key, h, []string{"both", "left", "right"}[side], pitchGlide(hz, band[1], band[0]), pitchGlide(hz, band[2], band[0]))
			}
		}
	})
	feltWrite(in.dir, "pitch-partials", "Key,Partial,Side,Middle,Loud", rows)
}

func TestLoudPitchMeasure(t *testing.T) {
	in, d := lawData(t)
	kit.Assert(os.Getenv("IOWA_DIR") != "", "needs the original recordings")
	hz := map[int]float64{}
	for _, x := range in.x {
		hz[x.K.Key] = x.K.Hz
	}
	rows := make([]string, len(pitchPlain))
	kit.Parallel(len(rows), 4, func(n int) {
		k := pitchPlain[n]
		kit.Assert(hz[k] > 0, "pitch key")
		var band [3][][]complex128
		for l := range grandGrid {
			left, right := pitchTake(d, k, l)
			band[l] = pitchBand(hz[k], left, right)
		}
		rows[n] = fmt.Sprintf("%d,%.6g,%.5g,%.5g\n", k, hz[k], pitchGlide(hz[k], band[1], band[0]), pitchGlide(hz[k], band[2], band[0]))
	})
	feltWrite(in.dir, "pitch-measured", "Key,Hz,Middle,Loud", rows)

	fits := threeLoad(in, d, func(n int) bool { return threeArms[n%len(threeArms)] == "all" })
	rows = make([]string, len(fits))
	kit.Parallel(len(fits), min(4, runtime.GOMAXPROCS(0)), func(n int) {
		f := fits[n]
		s := limitsRead[threeState](f.path(in.dir))
		c := s.Chains[threeOrder(s.Chains)[0]]
		p := c.Keys[0]
		k := p.X.K
		var band [3][][]complex128
		var stretch, work [3]float64
		i := keyIndices(in.s, k.Key)[slices.Index(grandGrid, f.run.Held)]
		panel, at := feltPanel(in.s, in.s.Keys[i], p.X)
		for l, v := range grandGrid {
			h, z, a, trace := p.Loss.TraceImpact(p.X.S, panel.keys, at, oldSpeed(k, v), launchG, letOff, panel.b.Modes, panel.shape, 120, panel.mass)
			kit.Assert(a.MaxResidual < 1e-10 && trace.MaxResidual < 1e-10, "pitch energy")
			work[l] = a.Work
			stretch[l] = pitchStretch(k.Key, k.Hz, func(i int) float64 { return (1.5*trace.Steps[i][0].Energy + trace.Steps[i][1].Energy) / 3 })
			bank := in.s.Bodies[i]
			bank.Impact.apply(k, v, h, z)
			band[l] = pitchBand(k.Hz, bank.mix(k, z, h))
		}
		rows[n] = fmt.Sprintf("%d,%d,%d,%.5g,%.5g,%.5g,%.5g,%.5g,%.5g,%.5g\n", k.Key, f.run.Held, f.run.Stream, work[0], work[1], work[2],
			pitchGlide(k.Hz, band[1], band[0]), pitchGlide(k.Hz, band[2], band[0]), stretch[1]-stretch[0], stretch[2]-stretch[0])
	})
	feltWrite(in.dir, "pitch-model", "Key,Field,Stream,WorkSoft,WorkMiddle,WorkLoud,LinearMiddle,LinearLoud,StretchMiddle,StretchLoud", rows)
}

// Two beating wires with a known glide and another tuning.
func TestLoudPitch(t *testing.T) {
	const hz = 440.
	note := func(glide, tuning float64) [][]complex128 {
		var x [2][]float64
		phase := [2]float64{.3, 1.9}
		for i := range frames {
			s := float64(i) / frames
			for j, detune := range []float64{0, .6} {
				phase[j] += 2 * math.Pi * hz * math.Exp2((tuning+detune+glide*math.Exp(-8*s))/1200) / frames
			}
			a, b := math.Exp(-2*s)*math.Sin(phase[0]), .6*math.Exp(-1.5*s)*math.Sin(phase[1])
			x[0], x[1] = append(x[0], a+b), append(x[1], a-.5*b)
		}
		return pitchBand(hz, x[0], x[1])
	}
	soft := note(0, 0)
	if g := pitchGlide(hz, note(0, 1.5), soft); math.Abs(g) > 1e-3 {
		t.Fatal("tuning", g)
	}
	want := 2 / coupling.ScaleStretch(69, hz) / (1200 / math.Ln2)
	course := pitchStretch(69, hz, func(i int) float64 { return want * math.Exp(-8*float64(i)/frames) })
	if g := pitchGlide(hz, note(2, 1.5), soft); math.Abs(g/course-1) > .05 {
		t.Fatal("glide", g, course)
	}
	// Middle C with 10 mJ in a wire, worked out by hand.
	if c := 1200 / math.Ln2 * .01 * coupling.ScaleStretch(60, 261.63); c < 1 || c > 5 {
		t.Fatal("stretch", c)
	}
}

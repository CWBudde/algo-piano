package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// How much of the late error in the treble is background noise of the
// recordings? On 98 and 101 the largest part at pp lies far below the note
// and shrinks with the strike.
//
// Measure the background twice in every recording of the development keys:
// just before the strike, and long after it. The first may contain the
// movement of the key, the second a remaining tone or the room. The smaller
// one counts. Everything passes the same filter, crop and gain as the
// strike itself.
//
// The background matters if both points hold at pp on 98 and on 101.
//
//  1. In the later low band it reaches at least half of the recorded energy.
//     Average its share, at most one, over the later frames and both views.
//  2. The later low part of the distance falls by at least a quarter when
//     its power is added to that of the model. Nothing is fitted.
//
// Noise is random. Its mean power predicts a magnitude only up to a scatter,
// so even if the low band held nothing else, its part would fall by only 52%.
// The earlier proposal asked for half and could hardly have been met.
//
// The rule was fixed before the first measurement here. An earlier study had
// found the late low band of the pp strikes within 2 dB of a later window,
// so it was not blind. Distances use heard strikes only.
const (
	backgroundShare = .5
	backgroundFall  = .25
	backgroundLate  = 120000 // samples after the crop begins, 2.5 s
	backgroundEnd   = 147456
	backgroundBlur  = 4 // bins to each side
)

// backgroundTake holds one recording. The first index of each power
// spectrum is the view, mono or stereo power.
type backgroundTake struct {
	ref       view
	pre, late [2][]float64
	frames    int // before the strike
	level     float64
}

// backgroundPower averages the power per bin over all frames.
func backgroundPower(z [][]float64) []float64 {
	p := make([]float64, 1024)
	for _, f := range z {
		for j, a := range f {
			p[j] += a * a / float64(len(z))
		}
	}
	return p
}

func backgroundRead(path string, k, l int) (b backgroundTake) {
	kit.Assert(!campaignExclude(k), "reserved key")
	raw, mid, start := iowaStrike(path, k, l)
	left, right := make([]float64, len(mid)), make([]float64, len(mid))
	for i := range mid {
		left[i], right[i] = raw[2*i], raw[2*i+1]
	}
	open := func(x []float64) []float64 { return x[start : start+9600] }
	mono := 1 / kit.RMS(open(mid))
	both := 1 / math.Sqrt((kit.Power(open(left))+kit.Power(open(right)))/2)
	at := func(a, z int) view {
		return view{globalfit.FrameSpectra(kit.Scaled(mid[a:z], mono)), scaledChannelSpectra(left[a:z], right[a:z], both)}
	}
	b.ref, b.level = at(start, start+frames), -kit.DB20(mono)
	late := at(start+backgroundLate, start+backgroundEnd)
	b.late = [2][]float64{backgroundPower(late.mono), backgroundPower(late.power)}
	if start >= 4096 {
		pre := at(start%2048, start)
		b.frames = len(pre.mono)
		b.pre = [2][]float64{backgroundPower(pre.mono), backgroundPower(pre.power)}
	}
	return
}

func backgroundBand(k calibration, p []float64, band int) (sum float64) {
	for j, v := range p {
		if limitsBand(k, j) == band {
			sum += v
		}
	}
	return
}

// backgroundPart is the mean share of a background in the later frames of
// one band of the recording.
func backgroundPart(k calibration, p [2][]float64, ref view, band int) (share float64) {
	for v, z := range [2][][]float64{ref.mono, ref.power} {
		noise := backgroundBand(k, p[v], band)
		for _, f := range z[2:] {
			share += min(1, noise/backgroundBand(k, backgroundPower([][]float64{f}), band)) / float64(2*len(z[2:]))
		}
	}
	return
}

// spectrum smooths the background before the strike and lowers it where the
// later one has less energy in the low band.
func (b *backgroundTake) spectrum(k calibration) (out [2][]float64) {
	for v, p := range b.pre {
		scale := min(1, backgroundBand(k, b.late[v], 0)/backgroundBand(k, p, 0))
		for j := range p {
			row := p[max(0, j-backgroundBlur):min(len(p), j+backgroundBlur+1)]
			out[v] = append(out[v], scale*kit.Mean(row))
		}
	}
	return
}

// backgroundParts is limitsParts with a background added to the power of the
// model.
func backgroundParts(k calibration, y []float64, ref view, noise [2][]float64) (part [6]float64) {
	z := globalfit.FrameSpectra(kit.Scaled(y, 1/kit.RMS(y[:9600])))
	for i := range z {
		for v, r := range [][]float64{ref.mono[i], ref.power[i]} {
			var sum [3]float64
			for j, a := range z[i] {
				d := math.Sqrt(a*a+noise[v][j]) - r[j]
				sum[limitsBand(k, j)] += d * d
			}
			total := kit.Sum(sum[:])
			for b, e := range sum {
				part[3*b2i(i > 1)+b] += e / math.Sqrt(total) / max(1, kit.Norm(r)) / 44
			}
		}
	}
	return
}

func TestBackgroundMeasure(t *testing.T) {
	in, d := lawData(t)
	dir, central := os.Getenv("IOWA_DIR"), os.Getenv("IOWA_CENTRAL")
	kit.Assert(dir != "", "needs the original recordings")
	keys := slices.Sorted(slices.Values(slices.Concat(campaignPanels...)))
	kit.Assert(len(keys) == 24, "background keys")
	takes := make([]backgroundTake, 3*len(keys))
	kit.Parallel(len(takes), 4, func(n int) {
		k, l := keys[n/3], n%3
		takes[n] = backgroundRead(iowaPath(dir, central, k, l), k, l)
		want := d.Targets[k][l]
		for i, f := range takes[n].ref.mono {
			kit.Assert(kit.Norm(kit.Sub(f, want.Mono[i])) < 1e-6*kit.Norm(f) && kit.Norm(kit.Sub(takes[n].ref.power[i], want.Power[i])) < 1e-6*kit.Norm(f), "different recording")
		}
	})
	var levels []string
	for n, b := range takes {
		seed := slices.IndexFunc(d.Seed, func(k calibration) bool { return k.Key == keys[n/3] })
		k := calibration{Key: keys[n/3], Hz: d.Seed[seed].Hz}
		for band := range 3 {
			var level [4]float64 // before, long after, first and last later frame, in dB on the scale of the file
			var pre float64
			if b.frames > 0 {
				level[0] = b.level + kit.DB10(backgroundBand(k, b.pre[0], band))
				pre = backgroundPart(k, b.pre, b.ref, band)
			}
			level[1] = b.level + kit.DB10(backgroundBand(k, b.late[0], band))
			level[2] = b.level + kit.DB10(backgroundBand(k, backgroundPower(b.ref.mono[2:7]), band))
			level[3] = b.level + kit.DB10(backgroundBand(k, backgroundPower(b.ref.mono[17:]), band))
			levels = append(levels, fmt.Sprintf("%d,%d,%d,%d,%.9g,%.9g,%.9g,%.9g,%.9g,%.12g,%.12g\n", k.Key, grandGrid[n%3], band, b.frames, b.level, level[0], level[1], level[2], level[3], pre, backgroundPart(k, b.late, b.ref, band)))
		}
	}
	feltWrite(in.dir, "levels", "Key,Velocity,Band,Frames,Opening,Before,After,Early,Late,ShareBefore,ShareAfter", levels)

	fits := secondLoad(in, d, secondKeys, []string{"two"}, func(int) bool { return true })
	for _, f := range secondLoad(in, d, middleDirectionKeys, []string{"one"}, func(int) bool { return true }) {
		f.arm = "old"
		fits = append(fits, f)
	}
	scores := make([]string, len(fits))
	kit.Parallel(len(fits), runtime.GOMAXPROCS(0), func(n int) {
		f := fits[n]
		c := f.start()
		if f.arm == "two" {
			state := limitsRead[secondState](f.path(in.dir))
			kit.Assert(state.Stage == len(secondStages), "background stage")
			c = &state.Chains[omitBest(state.Chains)[0]]
			f.check(c)
		}
		p := c.Keys[0]
		w := f.worker(p)
		defer w.close()
		var heard float64
		for l, v := range grandGrid {
			if v == f.run.Held {
				continue
			}
			b := takes[3*slices.Index(keys, f.run.Key)+l]
			y := w.bench.render(p.X, v)
			plain := limitsParts(p.X.K, y, b.ref)
			noisy := backgroundParts(p.X.K, y, b.ref, b.spectrum(p.X.K))
			heard += kit.Sum(plain[:]) / 2
			row := fmt.Sprintf("%s,%d,%d,%d,%d", f.arm, f.run.Key, f.run.Held, f.run.Stream, v)
			for _, x := range append(plain[:], noisy[:]...) {
				row += fmt.Sprintf(",%.12g", x)
			}
			scores[n] += row + "\n"
		}
		kit.Assert(math.Abs(heard-c.objective()) < 1e-6, "background objective")
	})
	feltWrite(in.dir, "scores", "Arm,Key,Held,Stream,Velocity,EarlyBelow,EarlyAround,EarlyAbove,LateBelow,LateAround,LateAbove,NoisyEarlyBelow,NoisyEarlyAround,NoisyEarlyAbove,NoisyLateBelow,NoisyLateAround,NoisyLateAbove", scores)
}

// backgroundMatch compares the low band of the later frames of two spectra.
// Level is the energy of a over that of b in dB, averaged over the frames.
// Miss is the relative distance that remains with the best common gain.
func backgroundMatch(k calibration, a, b [][]float64) (level, miss float64) {
	var ab, aa, bb float64
	for i := 2; i < len(b); i++ {
		var x, y float64
		for j := range b[i] {
			if limitsBand(k, j) == 0 {
				ab, x, y = ab+a[i][j]*b[i][j], x+a[i][j]*a[i][j], y+b[i][j]*b[i][j]
			}
		}
		aa, bb = aa+x, bb+y
		level += kit.DB10(x/y) / float64(len(b)-2)
	}
	return level, math.Sqrt(max(0, 1-ab*ab/(aa*bb)))
}

// What is wrong with the low sound of the model? Compare it with the same
// recording, and that recording with the same key at another dynamic and with
// the neighbour on the panel at the same dynamic. This was added after the
// verdict, reads heard strikes only and decides nothing.
func TestBackgroundLow(t *testing.T) {
	in, d := lawData(t)
	var rows []string
	keys := []int{88, 93, 98, 101}
	neighbour := map[int]int{88: 93, 93: 88, 98: 101, 101: 98}
	for _, f := range secondLoad(in, d, keys, []string{"two"}, func(int) bool { return true }) {
		state := limitsRead[secondState](f.path(in.dir))
		p := state.Chains[omitBest(state.Chains)[0]].Keys[0]
		w := f.worker(p)
		k := p.X.K
		var train []int
		for l, v := range grandGrid {
			if v != f.run.Held {
				train = append(train, l)
			}
		}
		for i, l := range train {
			y := w.bench.render(p.X, grandGrid[l])
			ref := d.Targets[k.Key][l].Mono
			level, miss := backgroundMatch(k, globalfit.FrameSpectra(kit.Scaled(y, 1/kit.RMS(y[:9600]))), ref)
			_, other := backgroundMatch(k, d.Targets[k.Key][train[1-i]].Mono, ref)
			_, near := backgroundMatch(k, d.Targets[neighbour[k.Key]][l].Mono, ref)
			rows = append(rows, fmt.Sprintf("%d,%d,%d,%d,%.9g,%.9g,%.9g,%.9g\n", k.Key, f.run.Held, f.run.Stream, grandGrid[l], level, miss, other, near))
		}
		w.close()
	}
	feltWrite(in.dir, "low", "Key,Held,Stream,Velocity,Level,Miss,Other,Neighbour", rows)
}

// A recording of noise alone has a share near one, and adding its power to a
// silent model lowers the distance by 52%. A tenth of its amplitude explains
// a hundredth of its energy.
func TestBackground(t *testing.T) {
	rng := rand.New(rand.NewPCG(5, 6))
	noise := func(n int) []float64 {
		x := make([]float64, n)
		for i := range x {
			x[i] = rng.NormFloat64()
		}
		return x
	}
	k := calibration{Hz: 2350}
	z, far := globalfit.FrameSpectra(noise(frames)), backgroundPower(globalfit.FrameSpectra(noise(20*frames)))
	ref, p := view{z, z}, [2][]float64{far, far}
	quiet := [2][]float64{kit.Scaled(far, .01), kit.Scaled(far, .01)}
	if s := backgroundPart(k, p, ref, 0); s < .9 {
		t.Fatal(s)
	}
	if s := backgroundPart(k, quiet, ref, 0); math.Abs(s-.01) > .001 {
		t.Fatal(s)
	}
	tone := make([]float64, frames)
	for i := range tone {
		tone[i] = 1e-9 * math.Sin(float64(i))
	}
	none := [2][]float64{make([]float64, 1024), make([]float64, 1024)}
	tiny := kit.Scaled(tone, 1)
	copy(tiny[:4096], noise(4096)) // sets the gain and ends before the later frames
	plain, same, added := limitsParts(k, tiny, ref), backgroundParts(k, tiny, ref, none), backgroundParts(k, tiny, ref, p)
	for i, v := range plain {
		if math.Abs(v-same[i]) > 1e-9 {
			t.Fatal(i, v, same[i])
		}
	}
	fall := 1 - kit.Sum(added[3:])/kit.Sum(plain[3:])
	if math.Abs(fall-.52) > .03 {
		t.Fatal(fall)
	}
}

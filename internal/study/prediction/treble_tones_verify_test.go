package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"runtime"
	"slices"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// tonesViews is the least distance of one signal from both views of a strike.
func tonesViews(ref view, hz float64) (around float64) {
	for i := 2; i < len(ref.mono); i++ {
		var sum float64
		for j, a := range ref.mono[i] {
			if limitsBand(calibration{Hz: hz}, j) == 1 {
				sum += (a - ref.power[i][j]) * (a - ref.power[i][j])
			}
		}
		around += math.Sqrt(sum) / max(1, kit.Norm(ref.mono[i]), kit.Norm(ref.power[i])) / 44
	}
	return
}

// The only step that reads an omitted strike. All fits are frozen.
func TestTrebleTonesVerify(t *testing.T) {
	in, d := lawData(t)
	takes := tonesRead(in.dir)
	loaded := limitsLoad(in, d, tonesKeys)
	var fits, tones, scores, random []string
	for _, key := range tonesKeys {
		hz := in.tonesHz(key)
		var refs [3]view
		for l := range grandGrid {
			m, p := takes[key][l].scales()
			refs[l] = takes[key][l].views(m, p)
		}
		for _, held := range heightsSplits {
			omit := slices.Index(grandGrid, held)
			loud := 3 - omit // the other one of mf and ff
			add := func(source string, count, stream, l int, y view) {
				around, near := tonesDistance(y, refs[l], hz)
				scores = append(scores, fmt.Sprintf("%s,%d,%d,%d,%d,%d,%.12g,%.12g\n", source, count, key, held, stream, grandGrid[l], around, near))
			}
			own := func(set []tone, l int) view {
				level, _ := tonesSolve(set, newTonesBand(takes[key][l], hz))
				m, p := takes[key][l].scales()
				return tonesRender(set, level, hz).views(m, p)
			}
			results := limitsRead[map[int]tonesResult](tonesResults(in.dir, key, held))
			for _, n := range tonesCounts {
				r := results[n]
				kit.Assert(len(r.Tones) == n && len(r.Cost) == tonesStarts(n), "tones results")
				var bands []tonesBand
				for l, v := range grandGrid {
					if v != held {
						bands = append(bands, newTonesBand(takes[key][l], hz))
					}
				}
				var left float64
				for _, b := range bands {
					_, rest := tonesSolve(r.Tones, b)
					left += real(inner(rest, rest)) / 2
				}
				kit.Assert(math.Abs(left-r.Cost[0]) < 1e-9, "tones objective %g %g", left, r.Cost[0])
				fits = append(fits, fmt.Sprintf("%d,%d,%d,%d,%.12g,%.12g,%.12g\n", key, held, n, len(r.Cost), math.Sqrt(r.Cost[0]), math.Sqrt(r.Cost[4]), math.Sqrt(r.Cost[len(r.Cost)/2])))
				for i, p := range r.Tones {
					tones = append(tones, fmt.Sprintf("%d,%d,%d,%d,%.6g,%.6g\n", key, held, n, i, 1200*math.Log2(1+p.Offset/hz), p.Decay))
				}
				for l := range grandGrid {
					add("own", n, 0, l, own(r.Tones, l))
				}
				add("copied", n, 0, omit, own(r.Tones, loud))
				if n != 3 && n != 6 {
					continue
				}
				learned, _ := tonesDistance(own(r.Tones, omit), refs[omit], hz)
				dist := make([]float64, tonesDraws)
				kit.Parallel(len(dist), runtime.GOMAXPROCS(0), func(i int) {
					rng := rand.New(rand.NewPCG(uint64(key*1000+held), uint64(1000*n+i)))
					set := slices.Clone(r.Tones)
					lo, hi := set[0].Offset, set[n-1].Offset
					for j := range set {
						set[j].Offset = lo + (hi-lo)*rng.Float64()
					}
					dist[i], _ = tonesDistance(own(set, omit), refs[omit], hz)
				})
				beaten := 0
				for _, v := range dist {
					beaten += b2i(learned < v)
				}
				slices.Sort(dist)
				random = append(random, fmt.Sprintf("%d,%d,%d,%d,%.12g,%.12g,%.12g,%d\n", key, held, n, tonesDraws, learned, dist[0], kit.Median(dist), beaten))
			}
			add("recording", 0, 0, omit, refs[loud])
			scores = append(scores, fmt.Sprintf("views,0,%d,%d,0,%d,%.12g,\n", key, held, held, tonesViews(refs[omit], hz)))
			for _, f := range loaded {
				if f.run.Key != key || f.run.Held != held {
					continue
				}
				model := func(name string, c *lawChain) {
					p := c.Keys[0]
					i := keyIndices(in.s, key)[omit]
					panel, at := feltPanel(in.s, in.s.Keys[i], p.X)
					h, z, a := p.Loss.Impact(p.X.S, panel.keys, at, oldSpeed(p.X.K, held), launchG, letOff, panel.b.Modes, panel.shape, 120, panel.mass, false)
					kit.Assert(a.MaxResidual < 1e-10, "tones energy")
					bank := in.s.Bodies[i]
					bank.Impact.apply(p.X.K, held, h, z)
					y := bank.mix(p.X.K, z, h)
					v := globalfit.FrameSpectra(kit.Scaled(y, 1/kit.RMS(y[:9600])))
					add(name, 0, f.run.Stream, omit, view{v, v})
				}
				model("strings", f.start())
				if key != 88 {
					chains := limitsRead[[]lawChain](f.path(in.dir, "wide"))
					model("wide", &chains[omitBest(chains)[0]])
				}
			}
		}
	}
	feltWrite(in.dir, "fits", "Key,Held,Count,Starts,Left,Fifth,Median", fits)
	feltWrite(in.dir, "tones", "Key,Held,Count,Tone,Cents,Decay", tones)
	feltWrite(in.dir, "scores", "Source,Count,Key,Held,Stream,Velocity,Around,Near", scores)
	feltWrite(in.dir, "random", "Key,Held,Count,Draws,Learned,Least,Median,Beaten", random)
}

// How far the fundamental falls within the second, in dB. The two frames
// are centred at 85 and 853 ms. This only describes the recordings.
func TestTrebleTonesFades(t *testing.T) {
	in, _ := lawData(t)
	takes := tonesRead(in.dir)
	var rows []string
	for _, key := range tonesKeys {
		peak := in.tonesHz(key) * 4096 / 48000
		for l, v := range grandGrid {
			m, p := takes[key][l].scales()
			var level []float64
			for _, i := range []int{1, 19} {
				var e float64
				for j, a := range takes[key][l].views(m, p).power[i] {
					if math.Abs(float64(j)-peak) <= tonesNear {
						e += a * a
					}
				}
				level = append(level, kit.DB10(e))
			}
			rows = append(rows, fmt.Sprintf("%d,%d,%.9g,%.9g\n", key, v, level[0], level[1]))
		}
	}
	feltWrite(in.dir, "fades", "Key,Velocity,Early,Late", rows)
}

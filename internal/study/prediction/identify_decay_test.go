package main

import (
	"math"
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/globalfit"
	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// The four disjoint groups of frame starts cover 213–853 ms. Early
// excitation and absolute recording gain cancel in each within-band ratio.
type decayTrack struct {
	lo, hi int
	db     [4]float64
}

func bandHistory(s [][]float64, lo, hi int) [4]float64 {
	var levels [4]float64
	for i := range levels {
		for _, frame := range s[5+4*i : 9+4*i] {
			for _, x := range frame[lo:hi] {
				levels[i] += x * x
			}
		}
		levels[i] = 10 * math.Log10(max(1e-30, levels[i]))
	}
	return levels
}

func sustained(h [4]float64) bool {
	if h[3] < h[0]-30 {
		return false
	}
	for j := 1; j < 4; j++ {
		if h[j] < h[j-1]-12 {
			return false
		}
	}
	return true
}

func lossTracks(c calibration, s [][]float64) []decayTrack {
	all := bandHistory(s, 0, len(s[0]))
	if !sustained(all) {
		return nil
	}
	width := kit.Clip(.33*c.Hz, 18, 55)
	var tracks []decayTrack
	for n := 1.; n <= 12; n++ {
		hz := c.Hz * n * math.Sqrt((1+c.B*n*n)/(1+c.B))
		if hz+width >= 12000 {
			break
		}
		lo := max(1, int(math.Ceil((hz-width)*4096/frames)))
		hi := int((hz+width)*4096/frames) + 1
		h := bandHistory(s, lo, hi)
		if h[0] >= all[0]-22 && h[3] >= all[3]-30 && h[3] >= h[0]-35 {
			tracks = append(tracks, decayTrack{lo, hi, h})
		}
	}
	return tracks
}

func trackError(target []decayTrack, y [][]float64) float64 {
	var sum float64
	for _, b := range target {
		h := bandHistory(y, b.lo, b.hi)
		for j := 1; j < 4; j++ {
			sum += min(12., math.Abs(h[j]-h[0]-(b.db[j]-b.db[0])))
		}
	}
	return sum / float64(3*len(target))
}

func identifyLoss(seed []calibration, train [][]trainingPair) ([]calibration, int) {
	checkIdentificationSplit(seed, train)
	out := slices.Clone(seed)
	counts := make([]int, len(seed))
	kit.Parallel(len(seed), 8, func(i int) {
		c := seed[i]
		var targets [][]decayTrack
		for _, t := range train[i] {
			targets = append(targets, lossTracks(c, t.ref.power))
		}
		// Require both training dynamics for key-specific loss identification.
		if len(targets) != 2 || len(targets[0]) == 0 || len(targets[1]) == 0 {
			return
		}
		best := math.Inf(1)
		for _, base := range []float64{0, -.35, .35} {
			for _, slope := range []float64{0, -.08, .08} {
				t := c
				t.Base = kit.Clip(c.Base+base, .15, 12)
				t.Slope = kit.Clip(c.Slope+slope, 0, 1.5)
				var cost float64
				for j, x := range train[i] {
					for _, wave := range []bool{false, true} {
						y := t.Render(x.velocity, wave)
						cost += trackError(targets[j], globalfit.FrameSpectra(normalized(y)))
						counts[i]++
					}
				}
				if cost < best {
					best, out[i] = cost, t
				}
			}
		}
	})
	total := 0
	for _, n := range counts {
		total += n
	}
	return out, total
}

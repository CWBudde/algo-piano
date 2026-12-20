package main

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

type observation struct {
	Key, Held                                                 int
	Solver                                                    string
	RenderUS                                                  int64
	Score, Mono, Power, Attack, Sustain, Cents, Decay, Excess float64
}
type metrics struct {
	Score, Mono, Power, Attack, Sustain, Cents, Decay, MaxExcess float64
}

// Interpolate the strongest fundamental-region peak of the Hann-windowed
// first second. This is a pitch proxy, especially for beating or weak H1.
func campaignPitch(x []float64, key int) float64 {
	const size = 131072
	p := kit.PaddedSpectrum(x[:frames], kit.Hann(frames), size)
	center := kit.PitchHz(key) * size / frames
	return peakOffset(p, center)
}

func peakOffset(p []float64, center float64) float64 {
	offset, _, _ := campaignPeak(p, center)
	return offset
}

// Also expose peak power and whether the maximum is inside the search
// interval. The campaign pitch score itself retains every observation.
func campaignPeak(p []float64, center float64) (offset, power float64, interior bool) {
	left, right := int(math.Floor(center*math.Exp2(-70./1200))), int(math.Ceil(center*math.Exp2(70./1200)))
	k := left
	for j := left + 1; j <= right; j++ {
		if p[j] > p[k] {
			k = j
		}
	}
	a, b, c := math.Log(p[k-1]), math.Log(p[k]), math.Log(p[k+1])
	delta := 0.
	if d := a - 2*b + c; d < 0 {
		delta = kit.Clip(.5*(a-c)/d, -.5, .5)
	}
	return 1200 * math.Log2((float64(k)+delta)/center), p[k], k > left && k < right
}
func campaignDecay(x []float64) float64 {
	return kit.DB20(kit.RMS(x[33600:43200]) / kit.RMS(x[9600:19200]))
}

func measureCampaign(keys []calibration, a kit.Array, refs map[int][][][]float64) []observation {
	out := make([]observation, 2*len(keys))
	kit.Parallel(len(keys), 8, func(i int) {
		k := keys[i]
		l := slices.Index(grandGrid, k.Held)
		ref := a.At(k.Key - 21).Rows()[l][:frames]
		pitch, decay := campaignPitch(ref, k.Key), campaignDecay(ref)
		mono := decaySpectra(ref)
		for j := range 2 {
			out[2*i+j] = observeCampaign(k, j, multiTarget{mono, refs[k.Key][l]}, pitch, decay, k.Render)
		}
	})
	return out
}

func observeCampaign(k calibration, j int, ref multiTarget, pitch, decay float64, render func(int, bool) []float64) observation {
	start := time.Now()
	x := render(k.Held, j == 1)
	elapsed := time.Since(start).Microseconds()
	y := decaySpectra(x)
	m, attack, sustain := distance(ref.Mono, y)
	power, _, _ := distance(ref.Power, y)
	name := []string{"modal", "dwg"}[j]
	return observation{k.Key, k.Held, name, elapsed, .5 * (m + power), m, power, attack, sustain, math.Abs(campaignPitch(x, k.Key) - pitch), math.Abs(campaignDecay(x) - decay), k.EnergyExcess(j == 1)}
}

func summarize(rows []observation) metrics {
	var m metrics
	var pitch, decay []float64
	for _, r := range rows {
		m.Score += r.Score
		m.Mono += r.Mono
		m.Power += r.Power
		m.Attack += r.Attack
		m.Sustain += r.Sustain
		m.MaxExcess = max(m.MaxExcess, r.Excess)
		pitch = append(pitch, r.Cents)
		decay = append(decay, r.Decay)
	}
	n := float64(len(rows))
	m.Score /= n
	m.Mono /= n
	m.Power /= n
	m.Attack /= n
	m.Sustain /= n
	m.Cents, m.Decay = kit.Median(pitch), kit.Median(decay)
	return m
}

func decision(base, next []observation) (int, []string) {
	if len(base) != 144 || len(next) != len(base) {
		panic("incomplete campaign panel")
	}
	var reasons []string
	a, b := summarize(base), summarize(next)
	if b.Score > .99*a.Score {
		reasons = append(reasons, "gain below 1%")
	}
	if b.MaxExcess > 1e-10 {
		reasons = append(reasons, "energy")
	}
	if b.Attack > 1.02*a.Attack || b.Sustain > 1.02*a.Sustain || b.Mono > 1.02*a.Mono || b.Power > 1.02*a.Power {
		reasons = append(reasons, "view or window")
	}
	if b.Cents > a.Cents+.25 || b.Decay > a.Decay+.25 {
		reasons = append(reasons, "pitch or decay")
	}
	// Use absolute per-key guard too, so very small errors cannot dominate.
	var sums [140][2]float64
	for i, r := range next {
		prev := base[i]
		if prev.Held != r.Held || prev.Key != r.Key || prev.Solver != r.Solver {
			panic("unpaired observations")
		}
		for _, group := range []int{r.Key, 110 + slices.Index(grandGrid, r.Held), 120 + slices.Index([]string{"modal", "dwg"}, r.Solver)} {
			sums[group][0] += prev.Score
			sums[group][1] += r.Score
		}
	}
	wins := 0
	for i, s := range sums {
		if s[0] == 0 {
			continue
		}
		if i < 110 {
			if s[1] < s[0]-1e-10 {
				wins++
			}
			if s[1]-s[0] > max(.15*s[0], .05*6) {
				reasons = append(reasons, fmt.Sprintf("key %d", i))
			}
		} else if s[1] > 1.03*s[0] {
			reasons = append(reasons, "dynamic or solver")
		}
	}
	if wins < 13 {
		reasons = append(reasons, "fewer than 13 keys")
	}
	return wins, reasons
}

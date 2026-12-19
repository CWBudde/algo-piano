package struck

import (
	"math"
	"math/cmplx"
	"slices"
)

const etiHop = sr / 40 // 25 ms

// Each level is centered one hop after the start of its 50 ms window.
// Hold the first and last estimates across the two half windows.
func etiLevels(group []gapMode, n int) []float64 {
	modes := slices.Clone(group)
	step := make([]complex128, len(modes))
	const dt = float64(etiHop) / sr
	for i, m := range modes {
		step[i] = cmplx.Rect(math.Exp(-m.rate*dt), 2*math.Pi*m.hz*dt)
	}
	levels := make([]float64, n/etiHop-1)
	for j := range levels {
		levels[j] = math.Sqrt(max(0, etiWindowInner(modes, modes, 2*dt)))
		for i := range modes {
			modes[i].z *= step[i]
		}
	}
	return levels
}

type etiTrack struct {
	phaseOffset float64
	lo, hi      []gapMode
	left, right []float64
}

// Cache only anchor-derived envelopes. Keep group order deterministic.
func (c etiCoherence) tracks(n int) []etiTrack {
	var tracks []etiTrack
	index := map[int]int{}
	for i, m := range c.lo {
		if _, ok := c.fallback[m.harmonic]; !ok {
			continue
		}
		j, ok := index[m.harmonic]
		if !ok {
			j = len(tracks)
			index[m.harmonic] = j
			tracks = append(tracks, etiTrack{})
		}
		g := &tracks[j]
		g.lo = append(g.lo, m)
		g.hi = append(g.hi, c.hi[i])
	}
	for i := range tracks {
		g := &tracks[i]
		g.left, g.right = etiLevels(g.lo, n), etiLevels(g.hi, n)
	}
	return tracks
}

func (g etiTrack) add(out []float64, t float64) {
	near, levels := g.lo, g.left
	if t >= .5 {
		near, levels = g.hi, g.right
	}
	x := gapRender(near, len(out), false)
	if g.phaseOffset != 0 {
		etiRotateAttack(x, near, (t-math.Round(t))*g.phaseOffset)
	}
	g.addScaled(out, x, levels, t)
}

func (g etiTrack) addScaled(out, x, levels []float64, t float64) {
	gain := func(i int) float64 {
		i = min(max(i, 0), len(levels)-1)
		if levels[i] == 0 {
			return 1
		}
		// Limit boost through deep beat nulls in the selected anchor.
		return min(4, ((1-t)*g.left[i]+t*g.right[i])/levels[i])
	}
	for start := 0; start < len(out); start += etiHop {
		j := start / etiHop
		a, b := gain(j-1), gain(j)
		for i := start; i < min(start+etiHop, len(out)); i++ {
			out[i] += x[i] * (a + (b-a)*float64(i-start)/etiHop)
		}
	}
}

func (c etiCoherence) renderer(n int, trajectory bool) func(float64) []float64 {
	if !trajectory {
		return func(t float64) []float64 { return gapRender(c.interpolate(t), n, false) }
	}
	return c.trajectoryRenderer(n, c.tracks(n))
}

func (c etiCoherence) trajectoryRenderer(n int, tracks []etiTrack) func(float64) []float64 {
	return func(t float64) []float64 {
		modes := c.blend(t, true)
		if t == 0 || t == 1 {
			return gapRender(modes, n, false)
		}
		modes = slices.DeleteFunc(modes, func(m gapMode) bool { _, ok := c.fallback[m.harmonic]; return ok })
		out := gapRender(modes, n, false)
		for _, g := range tracks {
			g.add(out, t)
		}
		return out
	}
}

package physical

import (
	"math"
	"slices"
)

type lossFit struct {
	profile bridgeProfile
	mode    sharedMode
	strings []keyMechanics
}

func (f lossFit) at(i, key int) keyMechanics {
	m := f.strings[i]
	m.bridgeCorner, m.strength = f.profile.corner, f.profile.strength(key)
	m.resonance = f.mode.load(key)
	return m
}

// Alternate independent loss coordinates with shared port coordinates.
// Both arms receive the same number of per-string searches.
func (f lossFit) refine(keys []int, score func(int, keyMechanics) float64, shared bool) lossFit {
	f.strings = slices.Clone(f.strings)
	for _, step := range []float64{1, .5, .25, .125} {
		total := 0.
		for i, key := range keys {
			best := f.at(i, key)
			cost := score(i, best)
			try := func(m keyMechanics) {
				if m == best {
					return
				}
				if c := score(i, m); c < cost {
					best, cost = m, c
				}
			}
			// Paired proposals allow redistributing loss between the
			// fundamental and higher partials without a large level jump.
			seed := best
			for _, d := range []float64{-1, 0, 1} {
				for _, s := range []float64{-1, 0, 1} {
					m := seed
					m.s.loss = min(12, max(.15, seed.s.loss+d*step))
					m.s.slope = min(1.5, max(0., seed.s.slope+s*.25*step))
					try(m)
				}
			}
			if best.damping.lag > 0 {
				seed = best
				for _, d := range []float64{-1, 1} {
					m := seed
					m.damping.weight = min(4, max(-4., seed.damping.weight+d*.5*step))
					try(m)
				}
			}
			f.strings[i] = best
			total += cost
		}
		if !shared || step == .125 {
			continue
		}
		try := func(t lossFit) {
			cost := 0.
			for i, key := range keys {
				cost += score(i, t.at(i, key))
				if cost >= total {
					return
				}
			}
			if cost < total {
				f, total = t, cost
			}
		}
		for j := range f.profile.gain {
			seed := f
			for _, sign := range []float64{-1, 1} {
				t := seed
				t.profile.gain[j] = min(4, max(0., seed.profile.gain[j]+sign*step))
				if t.profile != seed.profile {
					try(t)
				}
			}
		}
		seed := f
		for _, sign := range []float64{-1, 1} {
			t := seed
			t.profile.corner = min(2400, max(600., seed.profile.corner*math.Exp2(sign*.5*step)))
			try(t)
		}
		if f.mode.spacing == 0 {
			continue
		}
		for j := range 3 {
			seed = f
			for _, sign := range []float64{-1, 1} {
				t := seed
				switch j {
				case 0:
					t.mode.mix = min(1, max(0., seed.mode.mix+sign*.25*step))
				case 1:
					t.mode.hz = seed.mode.hz * math.Exp2(sign*step/24)
				case 2:
					t.mode.q = min(24, max(4., seed.mode.q*math.Exp2(sign*.5*step)))
				}
				if t.mode != seed.mode {
					try(t)
				}
			}
		}
	}
	return f
}

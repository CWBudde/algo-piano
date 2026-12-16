package compact

import (
	"math"
	"slices"

	cma "github.com/CWBudde/go-cma-es"
)

// A correction has three registers and three times (onset, sustain and
// tail). All gains are bounded. Pole frequencies and noise phases stay fixed.
type correction [18]float64

func (c correction) gain(hz, t float64) float64 {
	i := 0
	if hz >= 500 {
		i++
	}
	if hz >= 2000 {
		i++
	}
	u := min(2., t/0.4)
	if t > .4 {
		u = 1 + min(1., (t-.4)/3.1)
	}
	j := min(1, int(u))
	k := 3*i + j
	return math.Exp2((c[k]*(1-(u-float64(j))) + c[k+1]*(u-float64(j)) - .5) * 3)
}

func (c correction) apply(v voice) voice {
	v.Noise = slices.Clone(v.Noise)
	for i, row := range v.Noise {
		v.Noise[i] = slices.Clone(row)
		k := i
		if len(v.Knots) > 0 {
			k = v.Knots[i]
		}
		t := float64(k*(noiseN/2)) / float64(v.Rate)
		for b, a := range row {
			hz := (float64(b) + .5) * float64(v.Rate) / float64(2*len(row))
			v.Noise[i][b] = a * float32(c.gain(hz, t))
		}
	}
	v.Poles = slices.Clone(v.Poles)
	for i, p := range v.Poles {
		k := 9
		if p.Hz >= 500 {
			k += 3
		}
		if p.Hz >= 2000 {
			k += 3
		}
		a := math.Exp2(c[k] - .5)
		v.Poles[i].Real *= a
		v.Poles[i].Imag *= a
		v.Poles[i].Loss *= math.Exp2(c[k+1] - .5)
		v.Poles[i].Release *= math.Exp2(4 * (c[k+2] - .5))
	}
	return v
}

func refine(v voice, ref []float64, iterations int, seed int64) (voice, int) {
	n := len(correction{})
	if len(v.Poles) == 0 {
		n = 9
	}
	c := cma.NewSeparableConfig(n)
	c.MaxIterations = iterations
	c.Seed = &seed
	c.LowerBound, c.UpperBound = 0, 1
	c.InitialMean = make([]float64, n)
	for i := range c.InitialMean {
		c.InitialMean[i] = .5
	}
	c.InitialSigma = .09
	c.BoundaryMethod = cma.BoundaryReflect
	best := v
	loss := math.Inf(1)
	count := 0
	c.ObjectiveFunc = func(x []float64) float64 {
		var adj correction
		copy(adj[:], x)
		candidate := adj.apply(v)
		y := candidate.render(v.Note, v.Gain, v.Seed)
		m := measure(ref, at48(y, v.Rate), v.Note)
		rise := m.AttackRiseDiffMS
		if !m.AttackAvailable {
			rise = 150
		}
		value := m.Score + .002*rise + .01*max(0, m.SpectralRMSEDB-9.5)
		if value < loss {
			best = candidate
			loss = value
		}
		count++
		return value
	}
	c.ObjectiveFunc(c.InitialMean)
	_, err := cma.Optimize(c)
	check(err)
	return best, count
}

// Strong, closely spaced harmonics can bias the diffuse estimator during
// the attack. Scale only the low bands at their stored control times.
func (v *voice) shapeOnset(gain float64) {
	for i, row := range v.Noise {
		k := i
		if len(v.Knots) > 0 {
			k = v.Knots[i]
		}
		t := float64(k*(noiseN/2)) / float64(v.Rate)
		scale := math.Pow(gain, min(1., max(0., (.18-t)/.1)))
		for b, a := range row {
			if (float64(b)+.5)*float64(v.Rate)/float64(2*len(row)) < 2000 {
				row[b] = float32(float64(a) * scale)
			}
		}
	}
}

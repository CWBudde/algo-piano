package physical

import (
	"math"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

// Symmetric three-tap loss with compensated group delay. The absolute
// coefficient sum is one. The existing base decay keeps the loop lossy.
type lossShape struct {
	lag    int
	weight float64
}

func (l lossShape) loss(f, hz float64) float64 {
	return -hz * math.Log1p((l.weight*math.Cos(2*math.Pi*f*float64(l.lag)/rate)-math.Abs(l.weight))/hz)
}
func (l lossShape) filter(hz float64) func(float64) float64 {
	return l.meteredFilter(hz, nil)
}

func (l lossShape) meteredFilter(hz float64, meter *wireMeter) func(float64) float64 {
	if l.lag == 0 {
		return nil
	}
	buf := make([]float64, 2*l.lag)
	i := 0
	tap := .5 * math.Abs(l.weight) / hz
	if meter != nil {
		meter.extra = func() float64 { return firStorage(buf, i, tap) }
	}
	return func(x float64) float64 {
		y := (1-math.Abs(l.weight)/hz)*buf[(i+l.lag)%len(buf)] + .5*l.weight/hz*(x+buf[i])
		if meter != nil && meter.on {
			meter.loss += meter.scale * firLoss(x, buf[(i+l.lag)%len(buf)], buf[i], y, tap)
		}
		buf[i] = x
		i = (i + 1) % len(buf)
		return y
	}
}

type observation struct{ hz, loss, weight float64 }

// Within-partial ratios cancel static radiation gain. Use the median
// across strikes to reduce sensitivity to individual beats and noise.
func observations(s stringFit, train [][]float64) []observation {
	var obs []observation
	for n := 1.; n <= 32; n++ {
		f := s.partial(n)
		if f > 12000 {
			break
		}
		var slopes, levels []float64
		for _, x := range train {
			var xy float64
			for j := -3; j <= 3; j++ {
				start := rate/2 + j*4800
				amp := component(x[start:start+9600], f)
				xy += float64(j) * math.Log(max(amp, 1e-20))
				if j == -3 {
					levels = append(levels, amp/(4800*kit.RMS(x[:9600])))
				}
			}
			slopes = append(slopes, kit.Clip(-xy/2.8, .15, 12))
		}
		if w := kit.Median(levels); w > .01 {
			obs = append(obs, observation{f, kit.Median(slopes), w})
		}
	}
	return obs
}

func fitLoss(g group, obs []observation) group {
	if len(obs) < 2 {
		return g
	}
	best := math.Inf(1)
	out := g
	for _, fraction := range []float64{0, .025, .05, .075, .1, .125, .15, .175, .2} {
		lag := int(math.Round(fraction * rate / g.s.hz))
		for k := -16; k <= 16; k++ {
			if (lag == 0) != (k == 0) {
				continue
			}
			l := lossShape{lag, float64(k) * .25}
			var sum, w float64
			residual := func(o observation) float64 { return o.loss - g.s.slope*o.hz*o.hz/1e6 - l.loss(o.hz, g.s.hz) }
			for _, o := range obs {
				sum += o.weight * residual(o)
				w += o.weight
			}
			base := kit.Clip(sum/w, .15, 12)
			cost := .02 * w * l.weight * l.weight
			for _, o := range obs {
				d := residual(o) - base
				cost += o.weight * d * d
			}
			if cost < best {
				best = cost
				out.s.loss = base
				out.damping = l
			}
		}
	}
	return out
}

// PartialDecay measures the effective loss in dB/s around the first four
// nominal partials, independently of the pitch and damping used by the fit.
// Use seven 200 ms windows centered at 300, 400, ... 900 ms.
func PartialDecay(key int, x []float64) (out [4]float64) {
	for i := range out {
		f := kit.PitchHz(key) * float64(i+1)
		for j := -3; j <= 3; j++ {
			start := rate/2 + j*4800
			amp := component(x[start:start+9600], f)
			out[i] -= float64(j) * kit.DB20(max(amp, 1e-20)) / 2.8
		}
	}
	return out
}

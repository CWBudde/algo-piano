package physical

import "math"

// One common resonance. A strike and its reaction both project onto
// the mode shape, so the driving-point strength uses its square.
type sharedMode struct {
	hz, q, mix    float64
	node, spacing int
}

type modeLoad struct{ hz, q, mix, strength float64 }

func (m sharedMode) load(key int) modeLoad {
	if m.mix == 0 {
		return modeLoad{}
	}
	d := absDistance(key, m.node) % m.spacing
	d = min(d, m.spacing-d)
	shape := math.Sin(math.Pi * float64(d) / float64(m.spacing))
	return modeLoad{m.hz, m.q, m.mix, 4 * shape * shape}
}

func absDistance(a, b int) int { return max(a-b, b-a) }

type modePort struct {
	filter            ribMode
	x1, x2, loss, mix float64
}

func (l modeLoad) port(hz float64, n int, wave bool, fs float64) *modePort {
	return &modePort{filter: bandMode(l.hz, l.q, fs), loss: newPort(hz, l.strength/float64(n), wave, fs).loss, mix: l.mix}
}

// 1-2*bandpass is allpass. Interpolate two passive reflections driven
// by the same input. A node contributes the identity in this branch.
func (p *modePort) blend(x float64, dim int, delta float64) float64 {
	v := p.filter.advance(x - p.x2)
	p.x2, p.x1 = p.x1, x
	return (1-p.mix)*delta - 2*p.mix*min(p.loss, 1/float64(dim))*v
}

func searchMode(keys []int, loss func(int, modeLoad) float64) sharedMode {
	type point struct {
		i    int
		load modeLoad
	}
	cache := map[point]float64{}
	var best sharedMode
	cost := math.Inf(1)
	try := func(m sharedMode) {
		total := 0.
		for i, key := range keys {
			l := m.load(key)
			if l.strength == 0 {
				l.hz, l.q = 1200, 12
			}
			x := point{i, l}
			e, ok := cache[x]
			if !ok {
				e = loss(i, l)
				cache[x] = e
			}
			total += e
			if total >= cost {
				return
			}
		}
		if total < cost {
			best, cost = m, total
		}
	}
	try(sharedMode{})
	for _, mix := range []float64{.25, .5, .75, 1} {
		for midi := 85; midi <= 92; midi++ {
			hz := 440 * math.Exp2(float64(midi-69)/12)
			for _, q := range []float64{4, 12, 24} {
				for _, spacing := range []int{3, 4, 6, 8} {
					for node := 85; node < 85+spacing; node++ {
						try(sharedMode{hz, q, mix, node, spacing})
					}
				}
			}
		}
	}
	return best
}

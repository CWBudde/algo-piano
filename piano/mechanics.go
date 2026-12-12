package piano

import "math"

// A burst of low-pass filtered noise represents the key action or the
// heavier, slower pedal mechanism. Each source owns its random stream.
type mechanicalBurst struct {
	rng                 uint32
	duration, remaining int
	pole, decay         float32
	filtered, level     float32
}

func newMechanicalBurst(rate int, seconds, cutoff float32, seed uint32) mechanicalBurst {
	sr := float32(max(1, rate))
	n := max(1, int(seconds*sr))
	return mechanicalBurst{
		rng: seed, duration: n,
		pole:  expf(-2 * math.Pi * cutoff / sr),
		decay: expDecayPerSample(80, n),
	}
}

// A continuous pedal can send many small changes before the next callback.
// Accumulate travel, bounded by the sound of one full movement.
func (b *mechanicalBurst) trigger(level, travel float32) {
	if level > 0 && travel > 0 {
		b.level = minf(level, b.level+level*travel)
		b.remaining = b.duration
	}
}

func (b *mechanicalBurst) mix(dst []float32) {
	if b.remaining == 0 {
		return
	}
	n := min(len(dst), b.remaining)
	for i := range n {
		noise := float32(int32(xorshift32(&b.rng))) / (1 << 31)
		b.filtered += (1 - b.pole) * (noise - b.filtered)
		dst[i] += b.level * b.filtered
		b.level *= b.decay
	}
	b.remaining -= n
	if b.remaining == 0 {
		b.level, b.filtered = 0, 0
	}
}
